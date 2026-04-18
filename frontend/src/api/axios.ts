// =============================================================================
// ShaabUni — Axios HTTP Client
// Configured with JWT interceptor and automatic 401 logout.
// =============================================================================

import axios from "axios";

const API_BASE_URL = "http://localhost:8080/api/v1";

const TOKEN_KEY = "shaabuni_token";
const USER_KEY = "shaabuni_user";

/**
 * Pre-configured Axios instance for all API communication.
 * - Base URL points to the Go backend.
 * - JSON content type by default.
 * - Request interceptor: attaches JWT from localStorage.
 * - Response interceptor: handles 401 Unauthorized (auto-logout).
 */
const apiClient = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    "Content-Type": "application/json",
  },
  timeout: 15000,
});

// ---------------------------------------------------------------------------
// Request Interceptor — Attach JWT Token
// ---------------------------------------------------------------------------
apiClient.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) {
      config.headers.Authorization = `Bearer ${token}`;
    }
    return config;
  },
  (error: unknown) => {
    return Promise.reject(error);
  }
);

// ---------------------------------------------------------------------------
// Response Interceptor — Handle 401 Unauthorized
// ---------------------------------------------------------------------------
apiClient.interceptors.response.use(
  (response) => response,
  (error: unknown) => {
    if (axios.isAxiosError(error) && error.response?.status === 401) {
      // Clear stored credentials and redirect to login.
      localStorage.removeItem(TOKEN_KEY);
      localStorage.removeItem(USER_KEY);

      // Only redirect if we're not already on the login page.
      if (window.location.pathname !== "/login") {
        window.location.href = "/login";
      }
    }
    return Promise.reject(error);
  }
);

export { TOKEN_KEY, USER_KEY };
export default apiClient;
