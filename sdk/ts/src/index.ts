export interface ClientConfig {
  baseUrl: string;
  apiKey: string;
}

export interface ShortenURLRequest {
  originalUrl: string;
  customAlias?: string;
  customDomain?: string;
  ttlSeconds?: number;
  redirectType?: 301 | 302;
  password?: string;
  oneTime?: boolean;
}

export interface ShortenURLResponse {
  shortCode: string;
  shortUrl: string;
  originalUrl: string;
  createdAt: number;
  updatedAt?: number;
  clickCount: number;
  expiresAt?: number;
  isActive: boolean;
  domain?: string;
  oneTime: boolean;
  riskScore: number;
  requiresAuth: boolean;
}

export class URLShortenerClient {
  private readonly baseUrl: string;
  private readonly apiKey: string;

  constructor(config: ClientConfig) {
    this.baseUrl = config.baseUrl.replace(/\/$/, '');
    this.apiKey = config.apiKey;
  }

  async shorten(request: ShortenURLRequest): Promise<ShortenURLResponse> {
    return this.request<ShortenURLResponse>('POST', '/urls', request);
  }

  async listURLs(): Promise<{ items: ShortenURLResponse[]; nextKey?: string }> {
    return this.request('GET', '/urls?limit=100');
  }

  async getAnalytics(shortCode: string, from: number, to: number, granularity: 'minute' | 'hour' | 'day' = 'hour') {
    return this.request('GET', `/urls/${encodeURIComponent(shortCode)}/analytics?from=${from}&to=${to}&granularity=${granularity}`);
  }

  private async request<T>(method: string, path: string, body?: unknown): Promise<T> {
    const response = await fetch(`${this.baseUrl}${path}`, {
      method,
      headers: {
        'Content-Type': 'application/json',
        'X-API-Key': this.apiKey,
      },
      body: body ? JSON.stringify(body) : undefined,
    });

    if (!response.ok) {
      const payload = (await response.json().catch(() => ({}))) as { error?: string };
      throw new Error(payload.error || `request failed with status ${response.status}`);
    }
    return (await response.json()) as T;
  }
}
