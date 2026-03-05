<script setup lang="ts">
import {
  ArcElement,
  CategoryScale,
  Chart as ChartJS,
  Legend,
  LineElement,
  LinearScale,
  PointElement,
  Title,
  Tooltip,
} from 'chart.js';
import { computed, onBeforeUnmount, onMounted, reactive, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { Line, Pie } from 'vue-chartjs';
import { useAnalyticsStore } from '@/stores/analytics';
import { useAuthStore } from '@/stores/auth';
import { useURLStore } from '@/stores/url';

ChartJS.register(Title, Tooltip, Legend, LineElement, PointElement, CategoryScale, LinearScale, ArcElement);

const route = useRoute();
const urlStore = useURLStore();
const analyticsStore = useAnalyticsStore();
const authStore = useAuthStore();

const selectedShortCode = ref('');
const exportWebhookURL = ref('');
const exportScheduleEvery = ref<number | null>(null);
const liveMode = ref(true);
const liveRefreshSeconds = ref(10);
const lastUpdatedAt = ref<number | null>(null);
let liveRefreshTimer: ReturnType<typeof setInterval> | null = null;
const filters = reactive({
  granularity: 'hour' as 'minute' | 'hour' | 'day',
  from: Math.floor(Date.now() / 1000) - 24 * 3600,
  to: Math.floor(Date.now() / 1000),
});

const lineData = computed(() => {
  const points = analyticsStore.current?.timeSeries || [];
  return {
    labels: points.map((point) => point.bucket),
    datasets: [
      {
        label: 'Total Clicks',
        data: points.map((point) => point.total),
        borderColor: '#0f766e',
        backgroundColor: 'rgba(15, 118, 110, 0.18)',
        tension: 0.24,
      },
      {
        label: 'Unique IPs',
        data: points.map((point) => point.unique),
        borderColor: '#1d4ed8',
        backgroundColor: 'rgba(29, 78, 216, 0.18)',
        tension: 0.24,
      },
    ],
  };
});

const pieData = computed(() => {
  const countries = analyticsStore.current?.topCountries || [];
  return {
    labels: countries.map((item) => item.name),
    datasets: [
      {
        data: countries.map((item) => item.count),
        backgroundColor: ['#0f766e', '#14b8a6', '#1d4ed8', '#f59e0b', '#ef4444', '#8b5cf6'],
      },
    ],
  };
});

const lineOptions = {
  responsive: true,
  maintainAspectRatio: false,
};

const pieOptions = {
  responsive: true,
  maintainAspectRatio: false,
};

const selectedURL = computed(() => urlStore.items.find((item) => item.shortCode === selectedShortCode.value));
const lastUpdatedLabel = computed(() => {
  if (!lastUpdatedAt.value) {
    return 'not loaded';
  }
  return new Date(lastUpdatedAt.value).toLocaleTimeString();
});

async function loadAnalytics() {
  if (!selectedShortCode.value) return;
  await analyticsStore.fetchURLAnalytics(selectedShortCode.value, {
    from: filters.from,
    to: filters.to,
    granularity: filters.granularity,
  });
  lastUpdatedAt.value = Date.now();
}

async function requestExport() {
  if (!selectedShortCode.value) {
    return;
  }
  await analyticsStore.requestExport(
    selectedShortCode.value,
    filters.from,
    filters.to,
    exportWebhookURL.value,
    exportScheduleEvery.value || undefined,
  );
}

function stopLiveRefresh() {
  if (liveRefreshTimer) {
    clearInterval(liveRefreshTimer);
    liveRefreshTimer = null;
  }
}

function startLiveRefresh() {
  stopLiveRefresh();
  if (!liveMode.value || !authStore.isAuthenticated || !selectedShortCode.value) {
    return;
  }
  const intervalMS = Math.max(2, liveRefreshSeconds.value) * 1000;
  liveRefreshTimer = setInterval(async () => {
    if (!selectedShortCode.value) {
      return;
    }
    filters.to = Math.floor(Date.now() / 1000);
    try {
      await loadAnalytics();
    } catch {
      // Keep previous chart visible and retry on next tick.
    }
  }, intervalMS);
}

watch(
  () => route.query.shortCode,
  (queryShortCode) => {
    if (typeof queryShortCode === 'string') {
      selectedShortCode.value = queryShortCode;
    }
  },
  { immediate: true },
);

onMounted(async () => {
  if (urlStore.items.length === 0) {
    await urlStore.fetchURLs();
  }

  if (!selectedShortCode.value && urlStore.items.length > 0) {
    selectedShortCode.value = urlStore.items[0].shortCode;
  }

  await Promise.all([loadAnalytics(), analyticsStore.fetchExports()]);
  startLiveRefresh();
});

watch(
  () => [liveMode.value, liveRefreshSeconds.value, selectedShortCode.value],
  () => {
    startLiveRefresh();
  },
);

onBeforeUnmount(() => {
  stopLiveRefresh();
});
</script>

<template>
  <section class="space-y-6">
    <article class="card p-6">
      <div class="mb-5 flex flex-wrap items-end gap-3">
        <div class="min-w-56 flex-1">
          <label class="mb-2 block text-sm font-semibold">Short URL</label>
          <select
            v-model="selectedShortCode"
            class="input"
          >
            <option
              disabled
              value=""
            >
              Select URL
            </option>
            <option
              v-for="item in urlStore.items"
              :key="item.shortCode"
              :value="item.shortCode"
            >
              {{ item.shortUrl }}
            </option>
          </select>
        </div>

        <div>
          <label class="mb-2 block text-sm font-semibold">Granularity</label>
          <select
            v-model="filters.granularity"
            class="input min-w-32"
          >
            <option value="minute">
              Minute
            </option>
            <option value="hour">
              Hour
            </option>
            <option value="day">
              Day
            </option>
          </select>
        </div>

        <div>
          <label class="mb-2 block text-sm font-semibold">From (Unix)</label>
          <input
            v-model.number="filters.from"
            class="input min-w-36"
            type="number"
          >
        </div>

        <div>
          <label class="mb-2 block text-sm font-semibold">To (Unix)</label>
          <input
            v-model.number="filters.to"
            class="input min-w-36"
            type="number"
          >
        </div>

        <button
          class="btn-primary"
          type="button"
          @click="loadAnalytics"
        >
          Refresh
        </button>
      </div>

      <div class="mb-4 flex flex-wrap items-center gap-3 rounded-xl border border-slate-200 bg-slate-50 px-3 py-2 text-sm">
        <label class="inline-flex items-center gap-2 font-semibold">
          <input
            v-model="liveMode"
            type="checkbox"
          >
          Live mode
        </label>
        <input
          v-model.number="liveRefreshSeconds"
          class="input max-w-28"
          min="2"
          type="number"
        >
        <span class="text-slate-600">seconds</span>
        <span class="text-slate-500">Last updated: {{ lastUpdatedLabel }}</span>
      </div>

      <div class="mb-4 grid gap-3 lg:grid-cols-[1fr_16rem_auto]">
        <input
          v-model="exportWebhookURL"
          class="input"
          placeholder="Webhook URL (optional)"
          type="url"
        >
        <input
          v-model.number="exportScheduleEvery"
          class="input"
          min="0"
          placeholder="Schedule seconds (optional)"
          type="number"
        >
        <button
          class="btn-secondary"
          type="button"
          @click="requestExport"
        >
          Request/Schedule CSV Export
        </button>
      </div>

      <p
        v-if="analyticsStore.error"
        class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ analyticsStore.error }}
      </p>

      <div
        v-if="analyticsStore.current"
        class="grid gap-3 sm:grid-cols-3"
      >
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            Selected
          </p>
          <p class="mt-1 truncate text-sm font-semibold">
            {{ selectedURL?.shortUrl || analyticsStore.current.shortCode }}
          </p>
        </div>
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            Total Clicks
          </p>
          <p class="mt-1 text-2xl font-bold text-brand-dark">
            {{ analyticsStore.current.totalClicks }}
          </p>
        </div>
        <div class="rounded-xl border border-slate-200 bg-slate-50 p-4">
          <p class="text-xs uppercase tracking-wide text-slate-500">
            Unique IPs
          </p>
          <p class="mt-1 text-2xl font-bold text-blue-700">
            {{ analyticsStore.current.uniqueClicks }}
          </p>
        </div>
      </div>
    </article>

    <article class="grid gap-6 lg:grid-cols-[1.4fr_0.6fr]">
      <div class="card p-6">
        <h3 class="mb-4 font-display text-xl font-bold">
          Clicks Over Time
        </h3>
        <div class="h-80">
          <Line
            :data="lineData"
            :options="lineOptions"
          />
        </div>
      </div>

      <div class="card p-6">
        <h3 class="mb-4 font-display text-xl font-bold">
          Top Countries
        </h3>
        <div class="h-80">
          <Pie
            :data="pieData"
            :options="pieOptions"
          />
        </div>
      </div>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Top Referrers
      </h3>
      <div class="overflow-x-auto">
        <table class="min-w-full text-left text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-slate-500">
              <th class="py-2 pr-4">
                Referrer
              </th>
              <th class="py-2">
                Clicks
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="referrer in analyticsStore.current?.topReferrers || []"
              :key="referrer.name"
              class="border-b border-slate-100"
            >
              <td class="py-3 pr-4">
                {{ referrer.name }}
              </td>
              <td class="py-3 font-semibold text-brand-dark">
                {{ referrer.count }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Export Jobs
      </h3>
      <div class="overflow-x-auto">
        <table class="min-w-full text-left text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-slate-500">
              <th class="py-2 pr-4">
                Export ID
              </th>
              <th class="py-2 pr-4">
                URL
              </th>
              <th class="py-2 pr-4">
                Status
              </th>
              <th class="py-2 pr-4">
                Requested
              </th>
              <th class="py-2 pr-4">
                Next Run
              </th>
              <th class="py-2">
                Artifact
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="job in analyticsStore.exports"
              :key="job.exportId"
              class="border-b border-slate-100"
            >
              <td class="py-3 pr-4 font-mono text-xs">
                {{ job.exportId }}
              </td>
              <td class="py-3 pr-4">
                {{ job.shortCode }}
              </td>
              <td class="py-3 pr-4">
                {{ job.status }}
              </td>
              <td class="py-3 pr-4">
                {{ new Date(job.requestedAt * 1000).toLocaleString() }}
              </td>
              <td class="py-3 pr-4">
                {{ job.nextRunAt ? new Date(job.nextRunAt * 1000).toLocaleString() : '-' }}
              </td>
              <td class="py-3">
                {{ job.s3Key || '-' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </article>
  </section>
</template>
