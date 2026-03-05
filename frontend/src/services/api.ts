import axios from 'axios';

const API_KEY_STORAGE = 'url_shortener_api_key';
const WORKSPACE_STORAGE = 'url_shortener_workspace_id';
const ORG_STORAGE = 'url_shortener_org_id';
const SESSION_STORAGE = 'url_shortener_session_token';

function readStorage(key: string, fallback = ''): string {
  if (typeof window === 'undefined') {
    return fallback;
  }
  const value = window.localStorage.getItem(key);
  return value?.trim() || fallback;
}

const defaultApiKey = import.meta.env.VITE_API_KEY || '';
const defaultWorkspace = import.meta.env.VITE_WORKSPACE_ID || '';
const defaultOrg = import.meta.env.VITE_ORG_ID || '';
const defaultSessionToken = '';

const apiBaseURL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1';

function resolvePublicBaseURL(): string {
  const override = import.meta.env.VITE_PUBLIC_API_BASE_URL;
  if (typeof override === 'string' && override.trim().length > 0) {
    return override.trim().replace(/\/+$/, '');
  }
  return apiBaseURL.replace(/\/api\/v1\/?$/, '').replace(/\/+$/, '');
}

export function getAPIKey(): string {
  return readStorage(API_KEY_STORAGE, defaultApiKey);
}

export function setAPIKey(apiKey: string): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.setItem(API_KEY_STORAGE, apiKey.trim());
}

export function getWorkspaceID(): string {
  return readStorage(WORKSPACE_STORAGE, defaultWorkspace);
}

export function setWorkspaceID(workspaceID: string): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.setItem(WORKSPACE_STORAGE, workspaceID.trim());
}

export function getOrgID(): string {
  return readStorage(ORG_STORAGE, defaultOrg);
}

export function setOrgID(orgID: string): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.setItem(ORG_STORAGE, orgID.trim());
}

export function getSessionToken(): string {
  return readStorage(SESSION_STORAGE, defaultSessionToken);
}

export function setSessionToken(token: string): void {
  if (typeof window === 'undefined') {
    return;
  }
  if (!token.trim()) {
    window.localStorage.removeItem(SESSION_STORAGE);
    return;
  }
  window.localStorage.setItem(SESSION_STORAGE, token.trim());
}

export function clearSessionToken(): void {
  if (typeof window === 'undefined') {
    return;
  }
  window.localStorage.removeItem(SESSION_STORAGE);
}

export const apiClient = axios.create({
  baseURL: apiBaseURL,
  timeout: 10_000,
});

export const publicApiClient = axios.create({
  baseURL: resolvePublicBaseURL(),
  timeout: 10_000,
});

function ensureCorrelation(config: any) {
  config.headers = config.headers || {};
  if (!config.headers['X-Correlation-ID']) {
    config.headers['X-Correlation-ID'] = typeof crypto !== 'undefined' && 'randomUUID' in crypto ? crypto.randomUUID() : Date.now().toString(36);
  }
}

apiClient.interceptors.request.use((config) => {
  ensureCorrelation(config);
  const sessionToken = getSessionToken();
  if (sessionToken) {
    config.headers.Authorization = `Bearer ${sessionToken}`;
    delete config.headers['X-API-Key'];
    return config;
  }
  config.headers['X-API-Key'] = getAPIKey();
  return config;
});

publicApiClient.interceptors.request.use((config) => {
  ensureCorrelation(config);
  return config;
});
