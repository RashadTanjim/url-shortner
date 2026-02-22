<script setup lang="ts">
import { onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useURLStore } from '@/stores/url';

const store = useURLStore();
const router = useRouter();

onMounted(() => {
  store.fetchURLs();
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
  <section class="card p-6">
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
  </section>
</template>
