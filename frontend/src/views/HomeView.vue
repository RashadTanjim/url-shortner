<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue';
import QRCode from 'qrcode';
import { useURLStore } from '@/stores/url';

const store = useURLStore();

const form = reactive({
  originalUrl: '',
  customAlias: '',
  customDomain: '',
  ttlSeconds: 3600,
  redirectType: 301 as 301 | 302,
  password: '',
  oneTime: false,
});

const qrDataURL = ref('');
const copied = ref(false);

const shortResult = computed(() => store.lastCreated);

async function submit() {
  await store.shorten({
    originalUrl: form.originalUrl,
    customAlias: form.customAlias || undefined,
    customDomain: form.customDomain || undefined,
    ttlSeconds: form.ttlSeconds || undefined,
    redirectType: form.redirectType,
    password: form.password || undefined,
    oneTime: form.oneTime,
  });

  if (store.lastCreated?.shortUrl) {
    qrDataURL.value = await QRCode.toDataURL(store.lastCreated.shortUrl, {
      width: 220,
      margin: 1,
    });
  }
}

async function copyShortUrl() {
  if (!store.lastCreated?.shortUrl) return;
  await navigator.clipboard.writeText(store.lastCreated.shortUrl);
  copied.value = true;
  setTimeout(() => {
    copied.value = false;
  }, 1400);
}

onMounted(() => {
  store.fetchURLs();
});
</script>

<template>
  <section class="grid gap-6 lg:grid-cols-[1.1fr_0.9fr]">
    <article class="card p-6 sm:p-8">
      <p class="mb-2 text-xs uppercase tracking-widest text-brand-dark">
        Create Short URL
      </p>
      <h2 class="mb-6 font-display text-3xl font-bold">
        Enterprise link controls
      </h2>
      <form
        class="space-y-4"
        @submit.prevent="submit"
      >
        <div>
          <label class="mb-2 block text-sm font-semibold">Original URL</label>
          <input
            v-model="form.originalUrl"
            class="input"
            placeholder="https://example.com/very/long/path"
            required
            type="url"
          >
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-2 block text-sm font-semibold">Custom Alias</label>
            <input
              v-model="form.customAlias"
              class="input"
              placeholder="campaign-q4"
              type="text"
            >
          </div>
          <div>
            <label class="mb-2 block text-sm font-semibold">Custom Domain</label>
            <input
              v-model="form.customDomain"
              class="input"
              placeholder="tenant.example.com"
              type="text"
            >
          </div>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-2 block text-sm font-semibold">TTL (seconds)</label>
            <input
              v-model.number="form.ttlSeconds"
              class="input"
              min="0"
              type="number"
            >
          </div>
          <div>
            <label class="mb-2 block text-sm font-semibold">Redirect Type</label>
            <select
              v-model.number="form.redirectType"
              class="input"
            >
              <option :value="301">
                301 Permanent
              </option>
              <option :value="302">
                302 Temporary
              </option>
            </select>
          </div>
        </div>

        <div class="grid gap-4 sm:grid-cols-2">
          <div>
            <label class="mb-2 block text-sm font-semibold">Link Password (optional)</label>
            <input
              v-model="form.password"
              class="input"
              placeholder="secret"
              type="password"
            >
          </div>
          <label class="mt-8 inline-flex items-center gap-2 text-sm font-semibold text-slate-700">
            <input
              v-model="form.oneTime"
              type="checkbox"
            >
            One-time link
          </label>
        </div>

        <button
          :disabled="store.loading"
          class="btn-primary w-full sm:w-auto"
          type="submit"
        >
          <span v-if="store.loading">Creating...</span>
          <span v-else>Shorten URL</span>
        </button>
      </form>

      <p
        v-if="store.error"
        class="mt-4 rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ store.error }}
      </p>
    </article>

    <article class="card p-6 sm:p-8">
      <p class="mb-2 text-xs uppercase tracking-widest text-brand-dark">
        Latest Result
      </p>
      <template v-if="shortResult">
        <h3 class="mb-3 truncate text-xl font-bold">
          {{ shortResult.shortUrl }}
        </h3>
        <p class="mb-4 text-sm text-slate-600">
          {{ shortResult.originalUrl }}
        </p>

        <div class="mb-4 flex flex-wrap gap-2">
          <span class="rounded-full bg-slate-100 px-2 py-1 text-xs font-semibold">Risk {{ shortResult.riskScore }}</span>
          <span
            v-if="shortResult.oneTime"
            class="rounded-full bg-amber-100 px-2 py-1 text-xs font-semibold text-amber-900"
          >One-time</span>
          <span
            v-if="shortResult.requiresAuth"
            class="rounded-full bg-blue-100 px-2 py-1 text-xs font-semibold text-blue-900"
          >Password</span>
          <span
            :class="shortResult.isActive ? 'bg-emerald-100 text-emerald-900' : 'bg-red-100 text-red-900'"
            class="rounded-full px-2 py-1 text-xs font-semibold"
          >{{ shortResult.isActive ? 'Active' : 'Paused' }}</span>
        </div>

        <div class="mb-4 flex flex-wrap gap-2">
          <button
            class="btn-primary"
            type="button"
            @click="copyShortUrl"
          >
            <span v-if="copied">Copied</span>
            <span v-else>Copy URL</span>
          </button>
          <a
            :href="shortResult.shortUrl"
            class="btn-secondary"
            rel="noreferrer"
            target="_blank"
          >Open</a>
        </div>

        <img
          v-if="qrDataURL"
          :src="qrDataURL"
          alt="QR code for shortened URL"
          class="w-44 rounded-xl border border-slate-200 bg-white p-2"
        >
      </template>
      <p
        v-else
        class="text-sm text-slate-600"
      >
        Create a short URL to view quick actions and QR code.
      </p>
    </article>
  </section>
</template>
