import { defineStore } from 'pinia';
import { apiClient } from '@/services/api';
import type { AnalyticsExportJob, ExportListResponse, URLAnalyticsResponse } from '@/types/api';

interface AnalyticsState {
  current: URLAnalyticsResponse | null;
  exports: AnalyticsExportJob[];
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
    exports: [],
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
    async requestExport(shortCode: string, from: number, to: number, webhookUrl?: string, scheduleEvery?: number) {
      this.loading = true;
      this.error = null;
      try {
        await apiClient.post('/exports', {
          shortCode,
          from,
          to,
          format: 'csv',
          webhookUrl: webhookUrl?.trim() ? webhookUrl.trim() : undefined,
          scheduleEvery: scheduleEvery && scheduleEvery > 0 ? scheduleEvery : undefined,
        });
        await this.fetchExports();
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to request export';
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async fetchExports() {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.get<ExportListResponse>('/exports');
        this.exports = data.items;
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to load exports';
      } finally {
        this.loading = false;
      }
    },
  },
});
