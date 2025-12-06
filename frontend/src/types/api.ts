export interface ShortenURLRequest {
  originalUrl: string;
  customAlias?: string;
  ttlSeconds?: number;
  redirectType?: 301 | 302;
}

export interface ShortenURLResponse {
  shortCode: string;
  shortUrl: string;
  originalUrl: string;
  createdAt: number;
  expiresAt?: number;
}

export interface URLListResponse {
  items: ShortenURLResponse[];
  nextKey?: string;
}
