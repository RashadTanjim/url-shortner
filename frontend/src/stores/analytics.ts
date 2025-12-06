import { defineStore } from 'pinia';
import { apiClient } from '@/services/api';
import type { URLAnalyticsResponse } from '@/types/api';

interface AnalyticsState {
  current: URLAnalyticsResponse | null;
  loading: boolean;
  error: string | null;
}

interface AnalyticsParams {
  from: number;
  to: number;
  granularity: 'minute' | 'hour' | 'day';
}

export const useAnalyticsStore = defineStore('analytics', {
  state: (): AnalyticsState => ({
    current: null,
    loading: false,
    error: null,
  }),
  actions: {
    async fetchURLAnalytics(shortCode: string, params: AnalyticsParams) {
      this.loading = true;
      this.error = null;
      try {
        const query = new URLSearchParams({
          from: String(params.from),
          to: String(params.to),
          granularity: params.granularity,
        });
        const { data } = await apiClient.get<URLAnalyticsResponse>(`/urls/${shortCode}/analytics?${query.toString()}`);
        this.current = data;
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to load analytics';
        throw error;
      } finally {
        this.loading = false;
      }
    },
  },
});
