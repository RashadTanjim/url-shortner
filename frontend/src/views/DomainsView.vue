<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { apiClient } from '@/services/api';
import type { CustomDomain, DomainListResponse } from '@/types/api';

const loading = ref(false);
const error = ref<string | null>(null);
const items = ref<CustomDomain[]>([]);

const createForm = reactive({
  domainName: '',
  hostedZoneId: '',
});

const verifyForm = reactive({
  domainName: '',
  token: '',
});

async function loadDomains() {
  loading.value = true;
  error.value = null;
  try {
    const { data } = await apiClient.get<DomainListResponse>('/domains');
    items.value = data.items;
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to load domains';
  } finally {
    loading.value = false;
  }
}

async function createDomain() {
  loading.value = true;
  error.value = null;
  try {
    await apiClient.post('/domains', {
      domainName: createForm.domainName,
      hostedZoneId: createForm.hostedZoneId || undefined,
    });
    createForm.domainName = '';
    createForm.hostedZoneId = '';
    await loadDomains();
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to create domain';
  } finally {
    loading.value = false;
  }
}

async function verifyDomain() {
  loading.value = true;
  error.value = null;
  try {
    await apiClient.post(`/domains/${encodeURIComponent(verifyForm.domainName)}/verify`, {
      token: verifyForm.token,
    });
    verifyForm.domainName = '';
    verifyForm.token = '';
    await loadDomains();
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to verify domain';
  } finally {
    loading.value = false;
  }
}

onMounted(loadDomains);
</script>

<template>
  <section class="space-y-6">
    <article class="card p-6">
      <h2 class="mb-4 font-display text-2xl font-bold">
        Custom Domains
      </h2>
      <p class="mb-4 text-sm text-slate-600">
        Register tenant domains and verify ownership for branded short links.
      </p>
      <div class="grid gap-3 md:grid-cols-2">
        <input
          v-model="createForm.domainName"
          class="input"
          placeholder="tenant.example.com"
          type="text"
        >
        <input
          v-model="createForm.hostedZoneId"
          class="input"
          placeholder="Hosted Zone ID (optional)"
          type="text"
        >
      </div>
      <button
        class="btn-primary mt-3"
        type="button"
        @click="createDomain"
      >
        Register Domain
      </button>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Verify Domain
      </h3>
      <div class="grid gap-3 md:grid-cols-2">
        <input
          v-model="verifyForm.domainName"
          class="input"
          placeholder="tenant.example.com"
          type="text"
        >
        <input
          v-model="verifyForm.token"
          class="input"
          placeholder="Verification token"
          type="text"
        >
      </div>
      <button
        class="btn-secondary mt-3"
        type="button"
        @click="verifyDomain"
      >
        Verify
      </button>
      <p
        v-if="error"
        class="mt-3 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ error }}
      </p>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Domain Inventory
      </h3>
      <div class="overflow-x-auto">
        <table class="min-w-full text-left text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-slate-500">
              <th class="py-2 pr-4">
                Domain
              </th>
              <th class="py-2 pr-4">
                Status
              </th>
              <th class="py-2 pr-4">
                Token
              </th>
              <th class="py-2">
                Target
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="item in items"
              :key="item.domainName"
              class="border-b border-slate-100"
            >
              <td class="py-3 pr-4 font-semibold">
                {{ item.domainName }}
              </td>
              <td class="py-3 pr-4">
                {{ item.status }}
              </td>
              <td class="py-3 pr-4 font-mono text-xs">
                {{ item.verificationToken || '-' }}
              </td>
              <td class="py-3">
                {{ item.cloudFrontTarget || '-' }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p
        v-if="loading"
        class="mt-3 text-sm text-slate-500"
      >
        Loading...
      </p>
    </article>
  </section>
</template>
