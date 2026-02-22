import axios from 'axios';

const API_KEY_STORAGE = 'url_shortener_api_key';
const WORKSPACE_STORAGE = 'url_shortener_workspace_id';
const ORG_STORAGE = 'url_shortener_org_id';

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

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 10_000,
});

apiClient.interceptors.request.use((config) => {
  config.headers = config.headers || {};
  config.headers['X-API-Key'] = getAPIKey();
  if (!config.headers['X-Correlation-ID']) {
    config.headers['X-Correlation-ID'] = typeof crypto !== 'undefined' && 'randomUUID' in crypto ? crypto.randomUUID() : Date.now().toString(36);
  }
  return config;
});
