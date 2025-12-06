import { defineStore } from 'pinia';
import { apiClient } from '@/services/api';
import type { ShortenURLRequest, ShortenURLResponse, URLListResponse } from '@/types/api';

interface URLState {
  lastCreated: ShortenURLResponse | null;
  items: ShortenURLResponse[];
  loading: boolean;
  error: string | null;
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
        this.items.unshift(data);
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to shorten URL';
        throw error;
      } finally {
        this.loading = false;
      }
    },
    async fetchURLs() {
      this.loading = true;
      this.error = null;
      try {
        const { data } = await apiClient.get<URLListResponse>('/urls?limit=50');
        this.items = data.items;
      } catch (error: any) {
        this.error = error?.response?.data?.error || 'Failed to fetch URLs';
      } finally {
        this.loading = false;
      }
    },
  },
});
