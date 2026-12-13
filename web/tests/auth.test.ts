import test from "node:test";
import assert from "node:assert/strict";
import { assertPasswordLength, authenticatedUserID, clearAuthSession, getAuthState, getCSRFToken, rolePermissions, setAuthSession, subscribeAuth, unsafeMethod, type AuthSession } from "../src/auth.ts";
import { viewerButtonAllowed, viewerInputAllowed } from "../src/viewerAccess.ts";

const session = (role: "admin" | "engineer" | "viewer" = "engineer"): AuthSession => ({ authenticated: true, setupRequired: false, user: { id: "owner", username: "owner", displayName: "Owner", role, active: true }, csrfToken: "memory-only-csrf" });

test("password bounds count Unicode code points, including astral characters", () => {
  assert.doesNotThrow(() => assertPasswordLength("🌍".repeat(15)));
  assert.throws(() => assertPasswordLength("🌍".repeat(14)), /15 to 128/);
  assert.doesNotThrow(() => assertPasswordLength("🌍".repeat(128)));
  assert.throws(() => assertPasswordLength("🌍".repeat(129)), /15 to 128/);
  assert.doesNotThrow(() => assertPasswordLength("x", 1));
  assert.throws(() => assertPasswordLength("🌍".repeat(129), 1), /1 to 128/);
});

test("session state stays in memory, derives role permissions and drops sensitive values on sign-out", () => {
  const previous = Object.getOwnPropertyDescriptor(globalThis, "localStorage");
  Object.defineProperty(globalThis, "localStorage", { configurable: true, get() { throw Error("session data must not use localStorage"); } });
  try {
    const observed: string[] = [], stop = subscribeAuth(value => observed.push(value.session?.user?.id || ""));
    setAuthSession(session());
    assert.equal(authenticatedUserID(), "owner");
    assert.equal(getCSRFToken(), "memory-only-csrf");
    assert.deepEqual(getAuthState().session?.permissions, { write: true, manageUsers: false, maintenance: false });
    clearAuthSession("Session expired");
    assert.equal(getCSRFToken(), undefined);
    assert.equal(authenticatedUserID(), "");
    assert.equal(getAuthState().session?.user, undefined);
    assert.equal(getAuthState().message, "Session expired");
    assert.deepEqual(observed.slice(-2), ["owner", ""]);
    stop();
  } finally {
    if (previous) Object.defineProperty(globalThis, "localStorage", previous);
    else delete (globalThis as any).localStorage;
    clearAuthSession();
  }
});

test("unknown roles or authenticated sessions without CSRF are rejected", () => {
  clearAuthSession();
  assert.throws(() => setAuthSession({ ...session(), csrfToken: undefined }), /incomplete/);
  assert.throws(() => setAuthSession({ ...session(), user: { ...session().user!, role: "unknown" as any } }), /incomplete/);
  assert.equal(getAuthState().session?.authenticated, false);
  assert.deepEqual(rolePermissions("admin"), { write: true, manageUsers: true, maintenance: true });
  assert.deepEqual(rolePermissions("viewer"), { write: false, manageUsers: false, maintenance: false });
  assert.equal(unsafeMethod("PATCH"), true);
  assert.equal(unsafeMethod("get"), false);
});

test("viewer controls preserve browsing and reject authoring even inside navigation containers", () => {
  for (const label of ["Save system", "Install version", "Run all tests", "Add testbench", "Extract primitive", "Check connections", "Reset studio"]) assert.equal(viewerButtonAllowed(label, true), false, label);
  for (const label of ["Architecture", "Source", "Components"]) assert.equal(viewerButtonAllowed(label, true), true, label);
  for (const label of ["Export JSON", "Previous", "Hide inspector", "Saved executions"]) assert.equal(viewerButtonAllowed(label), true, label);
  assert.equal(viewerInputAllowed("text", "Component name"), false);
  assert.equal(viewerInputAllowed("text", "Search explorer"), true);
  assert.equal(viewerInputAllowed("range", "Trace step"), true);
});

// The label of saved data is user content, so it cannot determine whether a
// control is permitted to inspect that data. Explicit safe-action markers win.
test("marked saved-data controls accept arbitrary labels while unmarked writes remain disabled", () => {
  for (const label of ["17/11/2026 · 4 tasks", "Run failed · 2026-11-17", "Delete queue · 1.0.0", "Untitled"]) {
    assert.equal(viewerButtonAllowed(label, false, true), true, label);
  }
  for (const label of ["Save system", "Run model", "Delete component", "Install version"]) {
    assert.equal(viewerButtonAllowed(label, false, false), false, label);
  }
  assert.equal(viewerInputAllowed("select", "Installed version", true), true);
  assert.equal(viewerInputAllowed("select", "Change owner definition", false), false);
});
