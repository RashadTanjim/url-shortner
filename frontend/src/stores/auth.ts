import { defineStore } from 'pinia';
import { apiClient, clearSessionToken, getAPIKey, getSessionToken, publicApiClient, setOrgID, setSessionToken, setWorkspaceID } from '@/services/api';
import type { AuthUser, GoogleSignInResponse, Principal, SessionProfileResponse } from '@/types/api';

interface AuthState {
  user: AuthUser | null;
  principal: Principal | null;
  loading: boolean;
  error: string | null;
  initialized: boolean;
}

function extractError(error: any, fallback: string): string {
  return error?.response?.data?.error || fallback;
}

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    user: null,
    principal: null,
    loading: false,
    error: null,
    initialized: false,
  }),
  getters: {
    googleClientID: () => import.meta.env.VITE_GOOGLE_CLIENT_ID || '',
    isSessionAuthenticated: () => getSessionToken().length > 0,
    isAuthenticated(state): boolean {
      return state.principal !== null || getAPIKey().length > 0;
    },
  },
  actions: {
    async bootstrap() {
      if (this.initialized) {
        return;
      }
      if (!getSessionToken()) {
        this.initialized = true;
        return;
      }
      await this.fetchProfile();
    },
    async signInWithGoogle(idToken: string) {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await publicApiClient.post<GoogleSignInResponse>('/api/v1/auth/google', {
          idToken,
        });
        setSessionToken(data.accessToken);
        this.principal = data.principal;
        this.user = data.user;
        setWorkspaceID(data.user.workspaceId);
        setOrgID(data.user.orgId);
        this.initialized = true;
      } catch (error: any) {
        this.error = extractError(error, 'Failed to sign in with Google');
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async fetchProfile() {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.get<SessionProfileResponse>('/auth/me');
        this.principal = data.principal;
        this.user = data.user || null;
        if (data.user) {
          setWorkspaceID(data.user.workspaceId);
          setOrgID(data.user.orgId);
        }
      } catch (error: any) {
        clearSessionToken();
        this.principal = null;
        this.user = null;
        this.error = extractError(error, 'Failed to load session profile');
      } finally {
        this.loading = false;
        this.initialized = true;
      }
    },
    async signOut() {
      this.loading = true;
      this.error = null;
      try {
        if (getSessionToken()) {
          await apiClient.post('/auth/logout');
        }
      } catch (error: any) {
        this.error = extractError(error, 'Failed to sign out cleanly');
      } finally {
        clearSessionToken();
        this.principal = null;
        this.user = null;
        this.loading = false;
        this.initialized = true;
      }
    },
  },
});
