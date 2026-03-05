<script setup lang="ts">
import {
  CategoryScale,
  Chart as ChartJS,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  Title,
  Tooltip,
} from 'chart.js';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { Line } from 'vue-chartjs';
import { useURLStore } from '@/stores/url';

ChartJS.register(Title, Tooltip, Legend, LineElement, PointElement, CategoryScale, LinearScale);

const store = useURLStore();
const router = useRouter();
const pollEveryMs = 5_000;
const maxSeriesPoints = 60;
const liveLabels = ref<string[]>([]);
const liveEvents = ref<number[]>([]);
const liveTotalClicks = ref<number[]>([]);
const liveRunning = ref(false);
let pollTimer: ReturnType<typeof setInterval> | undefined;
let previousTotalClicks: number | null = null;

const chartData = computed(() => ({
  labels: liveLabels.value,
  datasets: [
    {
      label: 'Click Events / 5s',
      data: liveEvents.value,
      borderColor: '#0f766e',
      backgroundColor: 'rgba(15, 118, 110, 0.18)',
      tension: 0.28,
      yAxisID: 'events',
    },
    {
      label: 'Total Clicks',
      data: liveTotalClicks.value,
      borderColor: '#1d4ed8',
      backgroundColor: 'rgba(29, 78, 216, 0.18)',
      tension: 0.2,
      yAxisID: 'totals',
    },
  ],
}));

const chartOptions = {
  responsive: true,
  maintainAspectRatio: false,
  animation: false,
  scales: {
    events: {
      type: 'linear',
      position: 'left' as const,
      beginAtZero: true,
      ticks: {
        precision: 0,
      },
    },
    totals: {
      type: 'linear',
      position: 'right' as const,
      grid: {
        drawOnChartArea: false,
      },
      beginAtZero: true,
      ticks: {
        precision: 0,
      },
    },
  },
};

const latestEvents = computed(() => {
  if (liveEvents.value.length === 0) {
    return 0;
  }
  return liveEvents.value[liveEvents.value.length - 1];
});

const currentTotalClicks = computed(() => {
  if (liveTotalClicks.value.length === 0) {
    return store.items.reduce((sum, item) => sum + item.clickCount, 0);
  }
  return liveTotalClicks.value[liveTotalClicks.value.length - 1];
});

const monitoredAPIs = computed(() => store.items.length);

function appendLivePoint(totalClicks: number) {
  const now = new Date();
  const label = now.toLocaleTimeString([], { hour12: false });
  let delta = 0;
  if (previousTotalClicks !== null) {
    delta = totalClicks - previousTotalClicks;
    if (delta < 0) {
      delta = 0
    }
  }
  previousTotalClicks = totalClicks;

  liveLabels.value.push(label);
  liveEvents.value.push(delta);
  liveTotalClicks.value.push(totalClicks);

  if (liveLabels.value.length > maxSeriesPoints) {
    liveLabels.value.shift();
    liveEvents.value.shift();
    liveTotalClicks.value.shift();
  }
}

async function refreshRealtime(silent: boolean) {
  await store.fetchURLs(silent);
  const totalClicks = store.items.reduce((sum, item) => sum + item.clickCount, 0);
  appendLivePoint(totalClicks);
}

async function startRealtime() {
  liveRunning.value = true;
  await refreshRealtime(false);
  pollTimer = setInterval(() => {
    void refreshRealtime(true);
  }, pollEveryMs);
}

function stopRealtime() {
  liveRunning.value = false;
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = undefined;
  }
}

onMounted(async () => {
  await startRealtime();
});

onUnmounted(() => {
  stopRealtime();
});

function openAnalytics(shortCode: string) {
  router.push({ path: '/analytics', query: { shortCode } });
}

async function toggleActive(shortCode: string, isActive: boolean) {
  if (isActive) {
    await store.pauseURL(shortCode);
  } else {
    await store.reactivateURL(shortCode);
  }
}

async function editDestination(shortCode: string, currentURL: string) {
  const nextURL = window.prompt('New destination URL', currentURL);
  if (!nextURL || nextURL.trim() === '' || nextURL.trim() === currentURL) {
    return;
  }
  await store.updateURL(shortCode, { originalUrl: nextURL.trim() });
}
</script>

<template>
  <section class="space-y-6">
    <article class="card p-6">
      <div class="mb-4 flex flex-wrap items-center justify-between gap-3">
        <h2 class="font-display text-2xl font-bold">
          Realtime API Click Events
        </h2>
        <span
          :class="liveRunning ? 'bg-emerald-100 text-emerald-900' : 'bg-slate-200 text-slate-700'"
          class="rounded-full px-3 py-1 text-xs font-semibold"
        >
          {{ liveRunning ? 'Live' : 'Paused' }}
        </span>
      </div>
      <p class="mb-4 text-sm text-slate-600">
        Timeseries of your APIs click events, updated every 5 seconds after authentication.
      </p>
      <div class="mb-4 grid gap-3 sm:grid-cols-3">
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            APIs Monitored
          </p>
          <p class="mt-1 text-2xl font-bold text-slate-900">
            {{ monitoredAPIs }}
          </p>
        </div>
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            New Events (Last 5s)
          </p>
          <p class="mt-1 text-2xl font-bold text-emerald-700">
            {{ latestEvents }}
          </p>
        </div>
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            Total Clicks
          </p>
          <p class="mt-1 text-2xl font-bold text-blue-700">
            {{ currentTotalClicks }}
          </p>
        </div>
      </div>
      <div class="h-80">
        <Line
          :data="chartData"
          :options="chartOptions"
        />
      </div>
    </article>

    <article class="card p-6">
      <h2 class="mb-4 font-display text-2xl font-bold">
        Dashboard
      </h2>
      <p class="mb-4 text-sm text-slate-600">
        Manage links, pause/reactivate traffic, and open analytics.
      </p>

      <p
        v-if="store.error"
        class="mb-4 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ store.error }}
      </p>

      <div class="overflow-x-auto">
        <table class="min-w-full text-left text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-slate-500">
              <th class="py-2 pr-4">
                Short URL
              </th>
              <th class="py-2 pr-4">
                Domain
              </th>
              <th class="py-2 pr-4">
                Original URL
              </th>
              <th class="py-2 pr-4">
                Clicks
              </th>
              <th class="py-2 pr-4">
                Status
              </th>
              <th class="py-2">
                Actions
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in store.items"
              :key="item.shortCode"
              class="border-b border-slate-100"
            >
              <td class="py-3 pr-4 font-semibold">
                {{ item.shortUrl }}
              </td>
              <td class="py-3 pr-4">
                {{ item.domain || 'default' }}
              </td>
              <td class="max-w-lg truncate py-3 pr-4">
                {{ item.originalUrl }}
              </td>
              <td class="py-3 pr-4 font-semibold text-brand-dark">
                {{ item.clickCount }}
              </td>
              <td class="py-3 pr-4">
                <span
                  :class="item.isActive ? 'bg-emerald-100 text-emerald-900' : 'bg-red-100 text-red-900'"
                  class="rounded-full px-2 py-1 text-xs font-semibold"
                >
                  {{ item.isActive ? 'Active' : 'Paused' }}
                </span>
              </td>
              <td class="py-3">
                <div class="flex flex-wrap gap-2">
                  <button
                    class="btn-secondary py-2"
                    type="button"
                    @click="openAnalytics(item.shortCode)"
                  >
                    Analytics
                  </button>
                  <button
                    class="btn-secondary py-2"
                    type="button"
                    @click="editDestination(item.shortCode, item.originalUrl)"
                  >
                    Edit
                  </button>
                  <button
                    class="btn-secondary py-2"
                    type="button"
                    @click="toggleActive(item.shortCode, item.isActive)"
                  >
                    {{ item.isActive ? 'Pause' : 'Reactivate' }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </article>
  </section>
</template>
