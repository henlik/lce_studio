import { pendingMaintenance } from "./draftStorage.ts";
import { authenticatedUserID, clearAuthSession, getAuthGeneration, getCSRFToken, subscribeAuth, unsafeMethod } from "./auth.ts";
import type { ValidationIssue } from "./types";
export class APIError extends Error {
  issues: ValidationIssue[];
  status: number;
  constructor(message: string, issues: ValidationIssue[] = [], status = 0) {
    super(message);
    this.issues = issues;
    this.status = status;
  }
}
export async function api<T>(
  path: string,
  method = "GET",
  body?: unknown,
  options?: APIOptions,
): Promise<T> {
  return request<T>(
    path,
    method,
    body === undefined ? undefined : JSON.stringify(body),
    options,
  );
}
export async function apiRawJson<T>(
  path: string,
  body: string,
  method = "POST",
  options?: APIOptions,
): Promise<T> {
  return request<T>(path, method, body, options);
}
export interface APIOptions { timeoutMs?: number }
let epoch: Promise<string> | undefined;
let paused = false;
const active = new Set<Promise<unknown>>();
const controllers = new Set<AbortController>();
let authGeneration = getAuthGeneration();
subscribeAuth(() => {
  const next = getAuthGeneration();
  if (next === authGeneration) return;
  authGeneration = next;
  epoch = undefined;
  paused = false;
  for (const controller of controllers) controller.abort();
});
export async function pauseStudioRequests() { paused = true; await Promise.allSettled([...active]); }
export function resumeStudioRequests() { paused = false; }
function studioEpoch() {
  return epoch ||= send<{epoch: string}>("/studio/status", "GET").then(v => v.epoch).catch(e => { epoch = undefined; throw e; });
}
function request<T>(path: string, method: string, body?: string, options?: APIOptions): Promise<T> {
  // Sign-in must work before the authenticated epoch or draft store exists.
  if (path.startsWith("/auth/") || path.startsWith("/studio/")) return send<T>(path, method, body, undefined, options);
  const generation = getAuthGeneration();
  const task = (async () => {
    if (paused || await pendingMaintenance()) throw new APIError("Backup/reset is in progress. Finish or cancel it before continuing.");
    if (generation !== getAuthGeneration()) throw new APIError("The signed-in account changed. Open this action again.");
    const version = await studioEpoch();
    if (generation !== getAuthGeneration()) throw new APIError("The signed-in account changed. Open this action again.");
    if (paused) throw new APIError("Studio requests are paused for backup/reset.");
    return send<T>(path, method, body, version, options);
  })();
  active.add(task); void task.then(() => active.delete(task), () => active.delete(task));
  return task;
}
async function send<T>(
  path: string,
  method: string,
  body?: string,
  version?: string,
  options?: APIOptions,
): Promise<T> {
  const owner = authenticatedUserID();
  let generation = getAuthGeneration();
  const current = () => {
    if (generation !== getAuthGeneration()) throw new APIError("The signed-in account changed. Open this action again.");
  };
  const controller = new AbortController();
  const duration = options?.timeoutMs ?? (path.startsWith("/studio/") && unsafeMethod(method) ? 120_000 : 30_000);
  let timedOut = false;
  const timer = setTimeout(() => { timedOut = true; controller.abort(); }, duration);
  controllers.add(controller);
  try {
    let response: Response;
    try {
      const csrf = unsafeMethod(method) ? getCSRFToken() : undefined;
      response = await fetch(`/api${path}`, {
        method,
        credentials: "same-origin",
        headers: {
          ...(body === undefined ? {} : { "Content-Type": "application/json" }),
          ...(version ? { "X-Studio-Epoch": version } : {}),
          ...(csrf ? { "X-CSRF-Token": csrf } : {}),
        },
        body,
        signal: controller.signal,
      });
    } catch {
      if (timedOut) throw new APIError("The request timed out. Check the server connection, then retry.");
      if (controller.signal.aborted) throw new APIError("The request was cancelled because the signed-in account changed.");
      throw new APIError("Cannot reach the Go server. Start the backend, then reconnect.");
    }
    // A late response from an older account/session must neither clear the new
    // session nor deliver its data, even when transport abort arrived too late.
    current();
    const protectedResponse = !path.startsWith("/auth/") && path !== "/health";
    const responseOwner = response.headers.get("X-Studio-User");
    if (protectedResponse && ((response.ok && (!owner || responseOwner !== owner)) || (responseOwner && responseOwner !== owner))) {
      controllers.delete(controller);
      // The cookie may already belong to a correctly signed-in peer. Only this
      // stale tab needs to close; do not invalidate that peer's fresh UI again.
      clearAuthSession("The browser account changed or the server could not confirm your identity. Check your session before continuing.", { broadcast: false });
      throw new APIError("The response belongs to a different or unconfirmed studio account. Sign in again.", [], 401);
    }
    if (response.status === 401 && path !== "/auth/login" && path !== "/auth/setup") {
      // Clear identity even if a proxy supplies a non-JSON 401. Keep this
      // response readable while aborting other requests from the old account.
      controllers.delete(controller);
      clearAuthSession("Your session ended. Sign in again to continue.");
      // This response intentionally cleared its own session. A later account
      // change while reading its body still invalidates the old response.
      generation = getAuthGeneration();
    }
    if (response.status === 204) return undefined as T;
    let payload: any;
    try { payload = await response.json(); }
    catch {
      current();
      if (timedOut) throw new APIError("The request timed out while reading the server response. Retry when the connection is available.");
      throw new APIError("The backend returned an unexpected response. Check that the Go server is running.", [], response.status);
    }
    current();
    if (!response.ok) {
      throw new APIError(payload?.error || `Request failed (${response.status})`, payload?.issues || [], response.status);
    }
    return payload as T;
  } finally {
    clearTimeout(timer);
    controllers.delete(controller);
  }
}
