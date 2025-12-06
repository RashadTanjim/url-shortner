import axios from 'axios';

const apiKey = import.meta.env.VITE_API_KEY || 'demo-key';

export const apiClient = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080/api/v1',
  timeout: 10_000,
  headers: {
    'X-API-Key': apiKey,
  },
});
