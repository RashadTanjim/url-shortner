<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const authStore = useAuthStore();
const route = useRoute();
const router = useRouter();

const buttonContainer = ref<HTMLDivElement | null>(null);
const localError = ref('');
const renderingButton = ref(false);

function redirectTarget(): string {
  if (typeof route.query.redirect === 'string' && route.query.redirect.startsWith('/')) {
    return route.query.redirect;
  }
  return '/';
}

function loadGoogleScript(): Promise<void> {
  if (typeof window === 'undefined') {
    return Promise.resolve();
  }
  if (window.google?.accounts?.id) {
    return Promise.resolve();
  }
  return new Promise((resolve, reject) => {
    const existing = document.querySelector<HTMLScriptElement>('script[data-google-identity="true"]');
    if (existing) {
      existing.addEventListener('load', () => resolve(), { once: true });
      existing.addEventListener('error', () => reject(new Error('failed to load google identity script')), { once: true });
      return;
    }
    const script = document.createElement('script');
    script.src = 'https://accounts.google.com/gsi/client';
    script.async = true;
    script.defer = true;
    script.dataset.googleIdentity = 'true';
    script.onload = () => resolve();
    script.onerror = () => reject(new Error('failed to load google identity script'));
    document.head.appendChild(script);
  });
}

async function renderGoogleButton() {
  if (renderingButton.value || !buttonContainer.value) {
    return;
  }
  renderingButton.value = true;
  try {
    await loadGoogleScript();
    if (!window.google?.accounts?.id || !authStore.googleClientID) {
      return;
    }
    window.google.accounts.id.initialize({
      client_id: authStore.googleClientID,
      callback: async (response) => {
        const credential = response.credential?.trim();
        if (!credential) {
          localError.value = 'Google did not return a credential token.';
          return;
        }
        try {
          await authStore.signInWithGoogle(credential);
          await router.replace(redirectTarget());
        } catch {
          localError.value = authStore.error || 'Google sign-in failed';
        }
      },
    });
    window.google.accounts.id.renderButton(buttonContainer.value, {
      type: 'standard',
      theme: 'outline',
      size: 'large',
      text: 'signin_with',
      shape: 'pill',
      width: 320,
    });
  } catch (error) {
    localError.value = error instanceof Error ? error.message : 'Failed to initialize Google sign-in';
  } finally {
    renderingButton.value = false;
  }
}

onMounted(async () => {
  await authStore.bootstrap();
  if (authStore.isAuthenticated) {
    await router.replace(redirectTarget());
    return;
  }
  await renderGoogleButton();
});
</script>

<template>
  <section class="mx-auto max-w-xl">
    <article class="card space-y-5 p-8">
      <p class="text-xs uppercase tracking-widest text-brand-dark">
        Portal Login
      </p>
      <h2 class="font-display text-3xl font-bold text-slate-900">
        Sign in with Google
      </h2>
      <p class="text-sm text-slate-600">
        Use your organization Google account to access dashboard analytics, API keys, and workspace controls.
      </p>

      <div
        v-if="authStore.googleClientID"
        ref="buttonContainer"
        class="flex justify-start"
      />
      <p
        v-else
        class="rounded-xl border border-amber-200 bg-amber-50 px-3 py-2 text-sm text-amber-900"
      >
        `VITE_GOOGLE_CLIENT_ID` is not configured. Set it to enable Google sign-in.
      </p>

      <p
        v-if="localError || authStore.error"
        class="rounded-xl border border-red-200 bg-red-50 px-3 py-2 text-sm text-red-700"
      >
        {{ localError || authStore.error }}
      </p>
    </article>
  </section>
</template>
