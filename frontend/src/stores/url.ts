import { defineStore } from 'pinia';
import { apiClient } from '@/services/api';
import type { ShortenURLRequest, ShortenURLResponse, UpdateURLRequest, URLListResponse } from '@/types/api';

interface URLState {
  lastCreated: ShortenURLResponse | null;
  items: ShortenURLResponse[];
  loading: boolean;
  error: string | null;
}

function upsert(items: ShortenURLResponse[], item: ShortenURLResponse): ShortenURLResponse[] {
  const existingIndex = items.findIndex((candidate) => candidate.shortCode === item.shortCode);
  if (existingIndex === -1) {
    return [item, ...items];
  }
  const next = [...items];
  next.splice(existingIndex, 1, item);
  return next;
}

export const useURLStore = defineStore('urls', {
  state: (): URLState => ({
    lastCreated: null,
    items: [],
    loading: false,
    error: null,
  }),
  actions: {
    async shorten(payload: ShortenURLRequest) {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.post<ShortenURLResponse>('/urls', payload);
        this.lastCreated = data;
        this.items = upsert(this.items, data);
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to shorten URL';
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async fetchURLs(silent = false) {
      if (!silent) {
        this.loading = true;
      }
      this.error = null;
      try {
        const { data } = await apiClient.get<URLListResponse>('/urls?limit=100');
        this.items = data.items;
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to fetch URLs';
      } finally {
        if (!silent) {
          this.loading = false;
        }
      }
    },
    async updateURL(shortCode: string, payload: UpdateURLRequest) {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.patch<ShortenURLResponse>(`/urls/${shortCode}`, payload);
        this.items = upsert(this.items, data);
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to update URL';
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async pauseURL(shortCode: string) {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.post<ShortenURLResponse>(`/urls/${shortCode}/pause`);
        this.items = upsert(this.items, data);
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to pause URL';
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async reactivateURL(shortCode: string) {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.post<ShortenURLResponse>(`/urls/${shortCode}/reactivate`);
        this.items = upsert(this.items, data);
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to reactivate URL';
        throw error;
      } finally {
        this.loading = false;
      }
    },
  },
});
