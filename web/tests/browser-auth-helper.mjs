import assert from 'node:assert/strict';

export async function loginBrowser(context, base) {
  const username = process.env.STUDIO_TEST_USERNAME, password = process.env.STUDIO_TEST_PASSWORD;
  assert.ok(username && password, 'STUDIO_TEST_USERNAME and STUDIO_TEST_PASSWORD are required for browser acceptance.');
  const response = await context.request.post(base + '/api/auth/login', { headers: { Origin: new URL(base).origin }, data: { username, password } });
  assert.equal(response.status(), 200, 'The browser acceptance account must sign in successfully.');
  const session = await response.json();
  assert.equal(session.authenticated, true);
  return session;
}
