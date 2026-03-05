export interface ShortenURLRequest {
  originalUrl: string;
  customAlias?: string;
  customDomain?: string;
  ttlSeconds?: number;
  redirectType?: 301 | 302;
  password?: string;
  oneTime?: boolean;
}

export interface UpdateURLRequest {
  originalUrl?: string;
  expiresAt?: number;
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

export interface APIKeyCreateRequest {
  userId: string;
  workspaceId: string;
  orgId: string;
  role: 'admin' | 'analyst' | 'developer';
  scopes: string[];
  ttlSeconds?: number;
}

export interface APIKeyRotateRequest {
  ttlSeconds?: number;
}

export interface APIKeyResponse {
  apiKeyId: string;
  workspaceId: string;
  orgId: string;
  userId: string;
  role: string;
  scopes: string[];
  createdAt: number;
  expiresAt?: number;
  lastRotatedAt?: number;
  isActive: boolean;
}

export interface APIKeyIssueResponse extends APIKeyResponse {
  plaintextKey: string;
}

export interface APIKeyListResponse {
  items: APIKeyResponse[];
}

export interface CustomDomain {
  domainName: string;
  workspaceId: string;
  orgId: string;
  status: string;
  certificateArn?: string;
  hostedZoneId?: string;
  validationName?: string;
  validationType?: string;
  validationValue?: string;
  cloudFrontTarget?: string;
  verificationToken?: string;
  createdAt: number;
  verifiedAt?: number;
  isActive: boolean;
}

export interface DomainListResponse {
  items: CustomDomain[];
}

export interface AnalyticsExportJob {
  exportId: string;
  workspaceId: string;
  orgId: string;
  shortCode: string;
  format: string;
  status: string;
  isScheduled: boolean;
  scheduleEvery?: number;
  nextRunAt?: number;
  lastRunAt?: number;
  requestedAt: number;
  requestedBy: string;
  fromUnix: number;
  toUnix: number;
  s3Bucket?: string;
  s3Key?: string;
  webhookUrl?: string;
  completedAt?: number;
  failureReason?: string;
}

export interface ExportListResponse {
  items: AnalyticsExportJob[];
}

export interface AuthUser {
  userId: string;
  email: string;
  name: string;
  pictureUrl?: string;
  orgId: string;
  workspaceId: string;
  role: string;
  scopes: string[];
  lastLoginAt: number;
  emailVerified: boolean;
}

export interface Principal {
  apiKeyId: string;
  userId: string;
  orgId: string;
  workspaceId: string;
  role: string;
  scopes: string[];
}

export interface GoogleSignInResponse {
  accessToken: string;
  tokenType: string;
  expiresAt: number;
  user: AuthUser;
  principal: Principal;
}

export interface SessionProfileResponse {
  user?: AuthUser;
  principal: Principal;
}
