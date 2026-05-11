import type { ApiAuthSession } from "./api";

const AUTH_STORAGE_KEY = "accounting.auth.session";
export const AUTH_TOKEN_COOKIE_NAME = "accounting_auth_token";

export function readStoredAuthSession(): ApiAuthSession | null {
  if (typeof window === "undefined") {
    return null;
  }

  const rawSession = window.localStorage.getItem(AUTH_STORAGE_KEY);
  if (!rawSession) {
    return null;
  }

  try {
    const session = JSON.parse(rawSession) as ApiAuthSession;
    if (!session.token || !session.user?.email || new Date(session.expiresAt).getTime() <= Date.now()) {
      clearStoredAuthSession();
      return null;
    }
    return session;
  } catch {
    clearStoredAuthSession();
    return null;
  }
}

export function storeAuthSession(session: ApiAuthSession) {
  if (typeof window === "undefined") {
    return;
  }

  window.localStorage.setItem(AUTH_STORAGE_KEY, JSON.stringify(session));
  window.document.cookie = `${AUTH_TOKEN_COOKIE_NAME}=${encodeURIComponent(session.token)}; path=/; expires=${new Date(session.expiresAt).toUTCString()}; SameSite=Lax`;
}

export function clearStoredAuthSession() {
  if (typeof window === "undefined") {
    return;
  }

  window.localStorage.removeItem(AUTH_STORAGE_KEY);
  window.document.cookie = `${AUTH_TOKEN_COOKIE_NAME}=; path=/; max-age=0; SameSite=Lax`;
}
