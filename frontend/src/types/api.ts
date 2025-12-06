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
  clickCount: number;
  expiresAt?: number;
}

export interface URLListResponse {
  items: ShortenURLResponse[];
  nextKey?: string;
}

export interface MetricCount {
  name: string;
  count: number;
}

export interface TimeSeriesPoint {
  bucket: string;
  total: number;
  unique: number;
}

export interface URLAnalyticsResponse {
  shortCode: string;
  from: number;
  to: number;
  granularity: 'minute' | 'hour' | 'day';
  totalClicks: number;
  uniqueClicks: number;
  timeSeries: TimeSeriesPoint[];
  topCountries: MetricCount[];
  topReferrers: MetricCount[];
}
