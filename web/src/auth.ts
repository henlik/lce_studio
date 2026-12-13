export type Role = "admin" | "engineer" | "viewer";

export interface AuthUser {
  id: string;
  username: string;
  displayName: string;
  role: Role;
  active: boolean;
}
export interface AuthPermissions {
  write: boolean;
  manageUsers: boolean;
  maintenance: boolean;
}
export interface AuthSession {
  authenticated: boolean;
  setupRequired: boolean;
  user?: AuthUser;
  csrfToken?: string;
  permissions?: AuthPermissions;
}
export interface AuthState {
  session: AuthSession | null;
  message: string;
}

// Authentication stays in the server's HttpOnly cookie. UI identity and the
// CSRF value live only in memory, never in localStorage or sessionStorage.
let state: AuthState = { session: null, message: "" };
let generation = 0;
let publishChange: (() => void) | undefined;
export function getAuthGeneration(): number { return generation; }

// Browser cookies are shared between tabs, while identity and draft ownership
// are tab-local. Publish only an opaque nonce so peers discard stale UI state;
// ordinary session discovery never sends this notification.
export function startAuthSynchronization(): () => void {
  if (typeof window === "undefined" || publishChange) return () => {};
  const key = "lce-studio-auth-change-v1";
  let channel: BroadcastChannel | undefined;
  const invalidate = () => clearAuthSession("The studio session changed in another tab. Check your session before continuing.", { broadcast: false });
  try {
    if (typeof window.BroadcastChannel === "function") {
      channel = new window.BroadcastChannel(key);
      channel.onmessage = event => {
        if (event.data?.type === "session-changed" && typeof event.data.nonce === "string") invalidate();
      };
    }
  } catch { /* Storage events provide a fallback when channels are unavailable. */ }
  const storage = (event: StorageEvent) => {
    if (event.key === key && event.newValue) invalidate();
  };
  window.addEventListener("storage", storage);
  publishChange = () => {
    const nonce = crypto.randomUUID();
    try {
      if (channel) { channel.postMessage({ type: "session-changed", nonce }); return; }
    } catch { /* Fall back to a nonce-only storage event. */ }
    try { window.localStorage.setItem(key, nonce); } catch { /* Response identity checks still reject stale tabs. */ }
  };
  return () => {
    channel?.close();
    window.removeEventListener("storage", storage);
    publishChange = undefined;
  };
}
const listeners = new Set<(value: AuthState) => void>();
export function rolePermissions(role: Role): AuthPermissions {
  return { write: role !== "viewer", manageUsers: role === "admin", maintenance: role === "admin" };
}
export function getAuthState(): AuthState { return state; }
export function subscribeAuth(listener: (value: AuthState) => void): () => void {
  listeners.add(listener);
  listener(state);
  return () => listeners.delete(listener);
}
export function setAuthSession(session: AuthSession, options: { broadcast?: boolean } = {}): void {
  if (session.authenticated && (!session.user || !session.csrfToken ||
      !["admin", "engineer", "viewer"].includes(session.user.role))) {
    throw new Error("The server returned an incomplete sign-in session. Try signing in again.");
  }
  const normalized: AuthSession = session.authenticated && session.user
    ? { ...session, permissions: session.permissions || rolePermissions(session.user.role) }
    : { authenticated: false, setupRequired: !!session.setupRequired };
  if (state.session?.user?.id !== normalized.user?.id || state.session?.csrfToken !== normalized.csrfToken || !!state.session?.authenticated !== normalized.authenticated) generation++;
  state = { session: normalized, message: "" };
  for (const listener of listeners) listener(state);
  if (options.broadcast) publishChange?.();
}
export function clearAuthSession(message = "", options: { broadcast?: boolean } = {}): void {
  generation++;
  state = { session: { authenticated: false, setupRequired: false }, message };
  for (const listener of listeners) listener(state);
  if (options.broadcast !== false) publishChange?.();
}
export function getCSRFToken(): string | undefined {
  return state.session?.authenticated ? state.session.csrfToken : undefined;
}
export function authenticatedUserID(): string {
  return state.session?.authenticated ? state.session.user?.id || "" : "";
}
export function unsafeMethod(method: string): boolean {
  return !["GET", "HEAD", "OPTIONS"].includes(method.toUpperCase());
}

// HTML minlength/maxlength count UTF-16 units, while the server counts Unicode
// characters. Apply the same bounds here so astral characters are not truncated.
export function assertPasswordLength(password: string, minimum = 15): void {
  const count = Array.from(password).length;
  if (count < minimum || count > 128) throw new Error(`Password must contain ${minimum} to 128 characters.`);
}
