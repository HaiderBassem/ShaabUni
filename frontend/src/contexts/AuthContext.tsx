// =============================================================================
// ShaabUni — Authentication Context
// Manages user session, JWT token, login/logout actions.
// =============================================================================

import {
  createContext,
  useContext,
  useState,
  useEffect,
  useCallback,
  type ReactNode,
} from "react";
import axios from "axios";
import apiClient, { TOKEN_KEY, USER_KEY } from "@/api/axios";
import type { AuthUser, LoginResponse } from "@/types";

// ---------------------------------------------------------------------------
// Context Shape
// ---------------------------------------------------------------------------

interface AuthContextType {
  /** The currently authenticated user, or null if logged out. */
  user: AuthUser | null;

  /** The raw JWT token string, or null. */
  token: string | null;

  /** True while the auth state is being restored from localStorage. */
  isLoading: boolean;

  /** True if a user is authenticated. */
  isAuthenticated: boolean;

  /** Authenticate with username/password. Throws on failure. */
  login: (username: string, password: string) => Promise<void>;

  /** Clear session and redirect to login. */
  logout: () => void;
}

const AuthContext = createContext<AuthContextType | undefined>(undefined);

// ---------------------------------------------------------------------------
// Provider
// ---------------------------------------------------------------------------

interface AuthProviderProps {
  children: ReactNode;
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [user, setUser] = useState<AuthUser | null>(null);
  const [token, setToken] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);

  // Restore session from localStorage on mount.
  useEffect(() => {
    try {
      const savedToken = localStorage.getItem(TOKEN_KEY);
      const savedUser = localStorage.getItem(USER_KEY);

      if (savedToken && savedUser) {
        const parsed: AuthUser = JSON.parse(savedUser) as AuthUser;
        setToken(savedToken);
        setUser(parsed);
      }
    } catch {
      // Corrupted data — clear and start fresh.
      localStorage.removeItem(TOKEN_KEY);
      localStorage.removeItem(USER_KEY);
    } finally {
      setIsLoading(false);
    }
  }, []);

  // ---------- Login ----------
  const login = useCallback(async (username: string, password: string) => {
    const response = await apiClient.post<LoginResponse>("/login", {
      username,
      password,
    });

    // The backend wraps successful responses in { success: true, data: {...} }.
    // Axios auto-parses JSON, so response.data is the outer envelope.
    // Check if the response has the nested data structure.
    const raw = response.data as LoginResponse | { success: boolean; data: LoginResponse };
    const loginData: LoginResponse =
      "data" in raw && "success" in raw
        ? (raw as { success: boolean; data: LoginResponse }).data
        : (raw as LoginResponse);

    const authUser: AuthUser = {
      user_id: loginData.user_id,
      username: loginData.username,
      roles: loginData.roles,
      employee_id: loginData.employee_id,
      student_id: loginData.student_id,
    };

    // Persist to localStorage.
    localStorage.setItem(TOKEN_KEY, loginData.token);
    localStorage.setItem(USER_KEY, JSON.stringify(authUser));

    setToken(loginData.token);
    setUser(authUser);
  }, []);

  // ---------- Logout ----------
  const logout = useCallback(() => {
    localStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(USER_KEY);
    setToken(null);
    setUser(null);
  }, []);

  // ---------- Derived State ----------
  const isAuthenticated = !!user && !!token;

  // ---------- Error Extraction Helper (exported for consumers) ----------
  const value: AuthContextType = {
    user,
    token,
    isLoading,
    isAuthenticated,
    login,
    logout,
  };

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

// ---------------------------------------------------------------------------
// Hook
// ---------------------------------------------------------------------------

/**
 * useAuth returns the authentication context.
 * Must be used inside an <AuthProvider>.
 */
export function useAuth(): AuthContextType {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error("useAuth must be used within an AuthProvider");
  }
  return context;
}

// ---------------------------------------------------------------------------
// Utility: Extract error message from Axios/API errors
// ---------------------------------------------------------------------------

/**
 * Extracts a user-friendly error message from an API error response.
 * Handles the backend's { success: false, error: "..." } envelope.
 */
export function getErrorMessage(error: unknown): string {
  if (axios.isAxiosError(error)) {
    const data = error.response?.data as
      | { error?: string; message?: string }
      | undefined;

    if (data?.error) return data.error;
    if (data?.message) return data.message;

    if (error.response?.status === 401) {
      return "اسم المستخدم أو كلمة المرور غير صحيحة";
    }
    if (error.response?.status === 403) {
      return "ليس لديك صلاحية للوصول";
    }
    if (error.response?.status === 500) {
      return "خطأ في الخادم. يرجى المحاولة لاحقاً";
    }
    if (!error.response) {
      return "لا يمكن الاتصال بالخادم. تحقق من الاتصال بالإنترنت";
    }
  }
  if (error instanceof Error) return error.message;
  return "حدث خطأ غير متوقع";
}
