<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue';
import { apiClient, getAPIKey, getOrgID, getWorkspaceID, setAPIKey, setOrgID, setWorkspaceID } from '@/services/api';
import type { APIKeyCreateRequest, APIKeyIssueResponse, APIKeyListResponse, APIKeyResponse } from '@/types/api';

const loading = ref(false);
const error = ref<string | null>(null);
const keys = ref<APIKeyResponse[]>([]);
const latestPlaintext = ref('');

const authForm = reactive({
  apiKey: getAPIKey(),
  workspaceId: getWorkspaceID(),
  orgId: getOrgID(),
});

const createForm = reactive({
  userId: 'user-admin',
  role: 'developer' as 'admin' | 'analyst' | 'developer',
  scopes: 'links:read,links:write,analytics:read,domains:read,domains:write',
  ttlSeconds: 86400,
});

function normalizeScopes(raw: string): string[] {
  return raw
    .split(',')
    .map((item) => item.trim())
    .filter((item) => item.length > 0);
}

function persistAuth() {
  setAPIKey(authForm.apiKey);
  setWorkspaceID(authForm.workspaceId);
  setOrgID(authForm.orgId);
}

async function fetchKeys() {
  loading.value = true;
  error.value = null;
  try {
    const { data } = await apiClient.get<APIKeyListResponse>('/api-keys');
    keys.value = data.items;
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to load API keys';
  } finally {
    loading.value = false;
  }
}

async function createKey() {
  loading.value = true;
  error.value = null;
  try {
    persistAuth();
    const payload: APIKeyCreateRequest = {
      userId: createForm.userId,
      workspaceId: authForm.workspaceId,
      orgId: authForm.orgId,
      role: createForm.role,
      scopes: normalizeScopes(createForm.scopes),
      ttlSeconds: createForm.ttlSeconds || undefined,
    };
    const { data } = await apiClient.post<APIKeyIssueResponse>('/api-keys', payload);
    latestPlaintext.value = data.plaintextKey;
    await fetchKeys();
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to create API key';
  } finally {
    loading.value = false;
  }
}

async function rotateKey(apiKeyId: string) {
  loading.value = true;
  error.value = null;
  try {
    const { data } = await apiClient.post<APIKeyIssueResponse>(`/api-keys/${apiKeyId}/rotate`, {
      ttlSeconds: createForm.ttlSeconds || undefined,
    });
    latestPlaintext.value = data.plaintextKey;
    await fetchKeys();
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to rotate key';
  } finally {
    loading.value = false;
  }
}

async function deactivateKey(apiKeyId: string) {
  loading.value = true;
  error.value = null;
  try {
    await apiClient.post(`/api-keys/${apiKeyId}/deactivate`);
    await fetchKeys();
  } catch (requestError: any) {
    error.value = requestError?.response?.data?.error || 'Failed to deactivate key';
  } finally {
    loading.value = false;
  }
}

onMounted(async () => {
  persistAuth();
  await fetchKeys();
});
</script>

<template>
  <section class="space-y-6">
    <article class="card p-6">
      <h2 class="mb-4 font-display text-2xl font-bold">
        Auth Context
      </h2>
      <p class="mb-4 text-sm text-slate-600">
        Set your active API key and tenant context for all dashboard requests.
      </p>
      <div class="grid gap-3 md:grid-cols-3">
        <input
          v-model="authForm.apiKey"
          class="input"
          placeholder="Active X-API-Key"
          type="text"
        >
        <input
          v-model="authForm.workspaceId"
          class="input"
          placeholder="Workspace ID"
          type="text"
        >
        <input
          v-model="authForm.orgId"
          class="input"
          placeholder="Org ID"
          type="text"
        >
      </div>
      <div class="mt-3 flex gap-2">
        <button
          class="btn-primary"
          type="button"
          @click="persistAuth"
        >
          Save Context
        </button>
        <button
          class="btn-secondary"
          type="button"
          @click="fetchKeys"
        >
          Reload Keys
        </button>
      </div>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Create API Key
      </h3>
      <div class="grid gap-3 md:grid-cols-2">
        <input
          v-model="createForm.userId"
          class="input"
          placeholder="User ID"
          type="text"
        >
        <select
          v-model="createForm.role"
          class="input"
        >
          <option value="admin">
            admin
          </option>
          <option value="analyst">
            analyst
          </option>
          <option value="developer">
            developer
          </option>
        </select>
        <input
          v-model="createForm.scopes"
          class="input md:col-span-2"
          placeholder="Comma-separated scopes"
          type="text"
        >
        <input
          v-model.number="createForm.ttlSeconds"
          class="input"
          min="0"
          placeholder="TTL seconds"
          type="number"
        >
      </div>
      <button
        class="btn-primary mt-3"
        type="button"
        @click="createKey"
      >
        Create Key
      </button>

      <p
        v-if="latestPlaintext"
        class="mt-3 rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
      >
        New key (shown once): <span class="font-mono">{{ latestPlaintext }}</span>
      </p>
      <p
        v-if="error"
        class="mt-3 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ error }}
      </p>
    </article>

    <article class="card p-6">
      <h3 class="mb-4 font-display text-xl font-bold">
        Existing Keys
      </h3>
      <div class="overflow-x-auto">
        <table class="min-w-full text-left text-sm">
          <thead>
            <tr class="border-b border-slate-200 text-slate-500">
              <th class="py-2 pr-4">
                API Key ID
              </th>
              <th class="py-2 pr-4">
                Role
              </th>
              <th class="py-2 pr-4">
                Scopes
              </th>
              <th class="py-2 pr-4">
                Active
              </th>
              <th class="py-2">
                Actions
              </th>
            </tr>
          </thead>
          <tbody>
            <tr
              v-for="key in keys"
              :key="key.apiKeyId"
              class="border-b border-slate-100"
            >
              <td class="py-3 pr-4 font-mono text-xs">
                {{ key.apiKeyId }}
              </td>
              <td class="py-3 pr-4">
                {{ key.role }}
              </td>
              <td class="py-3 pr-4">
                {{ key.scopes.join(', ') }}
              </td>
              <td class="py-3 pr-4">
                {{ key.isActive ? 'yes' : 'no' }}
              </td>
              <td class="py-3">
                <div class="flex gap-2">
                  <button
                    class="btn-secondary py-2"
                    type="button"
                    @click="rotateKey(key.apiKeyId)"
                  >
                    Rotate
                  </button>
                  <button
                    class="btn-secondary py-2"
                    type="button"
                    @click="deactivateKey(key.apiKeyId)"
                  >
                    Deactivate
                  </button>
                </div>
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
