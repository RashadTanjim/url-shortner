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
</script>

<template>
  <section class="card p-6">
    <h2 class="mb-4 font-display text-2xl font-bold">Dashboard</h2>
    <p class="mb-4 text-sm text-slate-600">All shortened URLs with click performance snapshots.</p>

    <div class="overflow-x-auto">
      <table class="min-w-full text-left text-sm">
        <thead>
          <tr class="border-b border-slate-200 text-slate-500">
            <th class="py-2 pr-4">Short URL</th>
            <th class="py-2 pr-4">Original URL</th>
            <th class="py-2 pr-4">Clicks</th>
            <th class="py-2 pr-4">Created</th>
            <th class="py-2">Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in store.items" :key="item.shortCode" class="border-b border-slate-100">
            <td class="py-3 pr-4 font-semibold">{{ item.shortUrl }}</td>
            <td class="max-w-lg truncate py-3 pr-4">{{ item.originalUrl }}</td>
            <td class="py-3 pr-4 font-semibold text-brand-dark">{{ item.clickCount }}</td>
            <td class="py-3 pr-4">{{ new Date(item.createdAt * 1000).toLocaleString() }}</td>
            <td class="py-3">
              <button class="btn-secondary py-2" type="button" @click="openAnalytics(item.shortCode)">Analytics</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
