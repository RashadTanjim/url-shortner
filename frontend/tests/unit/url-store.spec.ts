import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createPinia, setActivePinia } from 'pinia';
import { useURLStore } from '@/stores/url';
import { apiClient } from '@/services/api';

describe('useURLStore', () => {
  beforeEach(() => {
    setActivePinia(createPinia());
    vi.restoreAllMocks();
  });

  it('shortens URL and updates state', async () => {
    const store = useURLStore();

    vi.spyOn(apiClient, 'post').mockResolvedValue({
      data: {
        shortCode: 'abc123',
        shortUrl: 'https://sho.rt/abc123',
        originalUrl: 'https://example.com',
        createdAt: 1730000000,
        clickCount: 0,
        isActive: true,
        oneTime: false,
        riskScore: 10,
        requiresAuth: false,
      },
    });

    await store.shorten({ originalUrl: 'https://example.com' });

    expect(store.lastCreated?.shortCode).toBe('abc123');
    expect(store.items[0].shortUrl).toBe('https://sho.rt/abc123');
    expect(store.error).toBeNull();
  });

  it('fetches existing URLs', async () => {
    const store = useURLStore();

    vi.spyOn(apiClient, 'get').mockResolvedValue({
      data: {
        items: [
          {
            shortCode: 'xyz789',
            shortUrl: 'https://sho.rt/xyz789',
            originalUrl: 'https://example.com/a',
            createdAt: 1730000000,
            clickCount: 2,
            isActive: true,
            oneTime: false,
            riskScore: 10,
            requiresAuth: false,
          },
        ],
      },
    });

    await store.fetchURLs();

    expect(store.items).toHaveLength(1);
    expect(store.items[0].clickCount).toBe(2);
  });

  it('updates and toggles URL state', async () => {
    const store = useURLStore();
    store.items = [
      {
        shortCode: 'xyz789',
        shortUrl: 'https://sho.rt/xyz789',
        originalUrl: 'https://example.com/a',
        createdAt: 1730000000,
        clickCount: 2,
        isActive: true,
        oneTime: false,
        riskScore: 10,
        requiresAuth: false,
      },
    ];

    vi.spyOn(apiClient, 'patch').mockResolvedValue({
      data: {
        ...store.items[0],
        originalUrl: 'https://example.com/updated',
      },
    });
    vi.spyOn(apiClient, 'post')
      .mockResolvedValueOnce({
        data: {
          ...store.items[0],
          isActive: false,
        },
      })
      .mockResolvedValueOnce({
        data: {
          ...store.items[0],
          isActive: true,
        },
      });

    await store.updateURL('xyz789', { originalUrl: 'https://example.com/updated' });
    expect(store.items[0].originalUrl).toBe('https://example.com/updated');

    await store.pauseURL('xyz789');
    expect(store.items[0].isActive).toBe(false);

    await store.reactivateURL('xyz789');
    expect(store.items[0].isActive).toBe(true);
  });
});
