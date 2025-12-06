<script setup lang="ts">
import { onMounted } from 'vue';
import { useURLStore } from '@/stores/url';

const store = useURLStore();

onMounted(() => {
  store.fetchURLs();
});
</script>

<template>
  <section class="card p-6">
    <h2 class="mb-4 font-display text-2xl font-bold">Dashboard</h2>
    <p class="mb-4 text-sm text-slate-600">All shortened URLs for your API key.</p>
    <div class="overflow-x-auto">
      <table class="min-w-full text-left text-sm">
        <thead>
          <tr class="border-b border-slate-200 text-slate-500">
            <th class="py-2 pr-4">Short URL</th>
            <th class="py-2 pr-4">Original URL</th>
            <th class="py-2">Created</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in store.items" :key="item.shortCode" class="border-b border-slate-100">
            <td class="py-3 pr-4 font-semibold">{{ item.shortUrl }}</td>
            <td class="max-w-xl truncate py-3 pr-4">{{ item.originalUrl }}</td>
            <td class="py-3">{{ new Date(item.createdAt * 1000).toLocaleString() }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </section>
</template>
