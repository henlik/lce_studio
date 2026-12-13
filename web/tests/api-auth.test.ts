import test, { afterEach } from "node:test";
import assert from "node:assert/strict";
import { api, apiRawJson, APIError } from "../src/api.ts";
import { clearAuthSession, getAuthState, setAuthSession } from "../src/auth.ts";

const originalFetch = globalThis.fetch;
afterEach(() => { globalThis.fetch = originalFetch; clearAuthSession(); });
const signedIn = (id = "engineer") => setAuthSession({ authenticated: true, setupRequired: false, user: { id, username: id, displayName: id, role: "engineer", active: true }, csrfToken: id + "-csrf" });

test("session discovery bypasses epoch and IndexedDB and uses the same-origin cookie", async () => {
  clearAuthSession();
  const calls: string[] = [];
  globalThis.fetch = (async (url, options) => {
    calls.push(String(url));
    assert.equal(options?.credentials, "same-origin");
    assert.equal((options?.headers as Record<string, string>)["X-CSRF-Token"], undefined);
    return Response.json({ authenticated: false, setupRequired: true });
  }) as typeof fetch;
  assert.deepEqual(await api("/auth/session"), { authenticated: false, setupRequired: true });
  assert.deepEqual(calls, ["/api/auth/session"]);
});

test("unsafe authenticated requests carry current CSRF, including raw JSON and maintenance", async () => {
  signedIn();
  const calls: string[] = [];
  globalThis.fetch = (async (url, options) => {
    calls.push(String(url));
    const headers = options?.headers as Record<string, string>;
    assert.equal(headers["X-CSRF-Token"], "engineer-csrf");
    assert.equal(headers["Content-Type"], "application/json");
    assert.equal(options?.credentials, "same-origin");
    assert.ok(options?.signal instanceof AbortSignal);
    return new Response(null, { status: 204, headers: { "X-Studio-User": "engineer" } });
  }) as typeof fetch;
  await apiRawJson("/auth/password", '{"currentPassword":"old","newPassword":"next"}');
  await api("/studio/backup", "POST", {});
  assert.deepEqual(calls, ["/api/auth/password", "/api/studio/backup"]);
});

test("expired sessions clear identity and CSRF while wrong credentials retain the sign-in form", async () => {
  signedIn();
  globalThis.fetch = (async () => Response.json({ error: "Session expired" }, { status: 401 })) as typeof fetch;
  await assert.rejects(api("/auth/users"), (error: unknown) => error instanceof APIError && error.status === 401);
  assert.equal(getAuthState().session?.authenticated, false);
  assert.equal(getAuthState().session?.csrfToken, undefined);
  assert.match(getAuthState().message, /Sign in again/);
  signedIn();
  await assert.rejects(api("/auth/login", "POST", { username: "wrong", password: "wrong" }), /Session expired/);
  assert.equal(getAuthState().session?.authenticated, true);
});

test("finite timeouts abort stalled transport and permit a subsequent request", async () => {
  let aborted = false;
  globalThis.fetch = ((_url, options) => new Promise((_resolve, reject) => {
    options?.signal?.addEventListener("abort", () => { aborted = true; reject(new DOMException("Aborted", "AbortError")); });
  })) as typeof fetch;
  await assert.rejects(api("/auth/session", "GET", undefined, { timeoutMs: 5 }), /timed out/);
  assert.equal(aborted, true);
  globalThis.fetch = (async () => Response.json({ authenticated: false, setupRequired: false })) as typeof fetch;
  assert.equal((await api<any>("/auth/session")).authenticated, false);
});

test("switching accounts aborts an older account's pending request", async () => {
  signedIn("first");
  globalThis.fetch = ((_url, options) => new Promise((_resolve, reject) => {
    options?.signal?.addEventListener("abort", () => reject(new DOMException("Aborted", "AbortError")));
  })) as typeof fetch;
  const pending = api("/auth/users");
  signedIn("second");
  await assert.rejects(pending, /account changed/);
});


test("late 401 from an old account cannot clear a newly signed-in account", async () => {
  signedIn("first");
  let finish!: (value: Response) => void;
  // Some responses are already buffered when abort fires. Deliberately ignore
  // AbortSignal here to exercise the identity fence, not transport behavior.
  globalThis.fetch = (() => new Promise(resolve => { finish = resolve; })) as typeof fetch;
  const pending = api("/auth/users");
  signedIn("second");
  finish(Response.json({ error: "Old session expired" }, { status: 401 }));
  await assert.rejects(pending, /account changed/);
  assert.equal(getAuthState().session?.user?.id, "second");
  assert.equal(getAuthState().session?.csrfToken, "second-csrf");
});

test("a body buffered across an account switch is discarded before reaching its old caller", async () => {
  signedIn("first");
  let finish!: (value: unknown) => void;
  let reading = false;
  globalThis.fetch = (async () => ({ status: 200, ok: true, headers: new Headers({ "X-Studio-User": "first" }), json: () => { reading = true; return new Promise(resolve => { finish = resolve; }); } })) as typeof fetch;
  const pending = api("/studio/status");
  while (!reading) await Promise.resolve();
  signedIn("second");
  finish({ epoch: "old-account-data" });
  await assert.rejects(pending, /account changed/);
  assert.equal(getAuthState().session?.user?.id, "second");
});

test("rotating a session for the same account invalidates older requests", async () => {
  signedIn("same");
  let finish!: (value: Response) => void;
  globalThis.fetch = (() => new Promise(resolve => { finish = resolve; })) as typeof fetch;
  const pending = api("/auth/users");
  setAuthSession({ ...getAuthState().session!, csrfToken: "new-session-csrf" });
  finish(Response.json([{ id: "old-session-response" }]));
  await assert.rejects(pending, /account changed/);
  assert.equal(getAuthState().session?.csrfToken, "new-session-csrf");
});

test("protected success responses require the current server identity, while forbidden responses keep their status", async () => {
  for (const serverOwner of ["other-account", ""]) {
    signedIn("engineer");
    globalThis.fetch = (async () => Response.json({ secret: "discard" }, { headers: serverOwner ? { "X-Studio-User": serverOwner } : {} })) as typeof fetch;
    await assert.rejects(api("/studio/status"), /different or unconfirmed/);
    assert.equal(getAuthState().session?.authenticated, false);
  }
  signedIn("engineer");
  globalThis.fetch = (async () => Response.json({ epoch: "current" }, { headers: { "X-Studio-User": "engineer" } })) as typeof fetch;
  assert.deepEqual(await api("/studio/status"), { epoch: "current" });
  globalThis.fetch = (async () => Response.json({ error: "Role forbidden" }, { status: 403 })) as typeof fetch;
  await assert.rejects(api("/studio/backups"), (error: unknown) => error instanceof APIError && error.status === 403);
  assert.equal(getAuthState().session?.user?.id, "engineer");
});
