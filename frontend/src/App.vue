<script setup lang="ts">
import { onMounted } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const authStore = useAuthStore();
const router = useRouter();

async function signOut() {
  await authStore.signOut();
  await router.push('/login');
}

onMounted(async () => {
  await authStore.bootstrap();
});
</script>

<template>
  <div class="mx-auto min-h-screen max-w-6xl px-4 py-8 sm:px-6">
    <header class="mb-8 flex flex-col gap-4 rounded-2xl border border-slate-200 bg-white/90 p-6 shadow">
      <div class="flex items-center justify-between">
        <h1 class="font-display text-2xl font-bold text-slate-900">
          Enterprise URL Shortener
        </h1>
        <div class="flex items-center gap-3">
          <p
            v-if="authStore.user?.email"
            class="text-sm text-slate-600"
          >
            {{ authStore.user.email }}
          </p>
          <button
            v-if="authStore.isSessionAuthenticated"
            class="btn-secondary py-2"
            type="button"
            @click="signOut"
          >
            Sign out
          </button>
          <RouterLink
            v-else
            class="btn-secondary py-2"
            to="/login"
          >
            Sign in
          </RouterLink>
          <span class="rounded-full bg-brand-light px-3 py-1 text-xs font-semibold text-brand-dark">Vue 3 + Pinia</span>
        </div>
      </div>
      <nav
        v-if="authStore.isAuthenticated"
        class="flex flex-wrap gap-2 text-sm font-semibold"
      >
        <RouterLink
          class="rounded-full px-4 py-2 hover:bg-slate-100"
          active-class="bg-slate-900 text-white"
          to="/"
        >
          Home
        </RouterLink>
        <RouterLink
          class="rounded-full px-4 py-2 hover:bg-slate-100"
          active-class="bg-slate-900 text-white"
          to="/dashboard"
        >
          Dashboard
        </RouterLink>
        <RouterLink
          class="rounded-full px-4 py-2 hover:bg-slate-100"
          active-class="bg-slate-900 text-white"
          to="/analytics"
        >
          Analytics
        </RouterLink>
        <RouterLink
          class="rounded-full px-4 py-2 hover:bg-slate-100"
          active-class="bg-slate-900 text-white"
          to="/api-keys"
        >
          API Keys
        </RouterLink>
        <RouterLink
          class="rounded-full px-4 py-2 hover:bg-slate-100"
          active-class="bg-slate-900 text-white"
          to="/domains"
        >
          Domains
        </RouterLink>
      </nav>
    </header>

    <main>
      <RouterView />
    </main>
  </div>
</template>
