// Acceptance clients authenticate exactly as browser clients do. Credentials
// are supplied by the operator/isolated CI job, never by application defaults.
const sessions = new Map();
const nativeFetch = globalThis.fetch;

export async function testSession(base) {
  const origin = new URL(base).origin;
  if (sessions.has(origin)) return sessions.get(origin);
  const pending = (async () => {
    const username = process.env.STUDIO_TEST_USERNAME;
    const password = process.env.STUDIO_TEST_PASSWORD;
    if (!username || !password) throw new Error('Set STUDIO_TEST_USERNAME and STUDIO_TEST_PASSWORD to an authorized test account.');
    const initial = await nativeFetch(`${origin}/api/auth/session`, {signal:AbortSignal.timeout(15000)});
    if (!initial.ok) throw new Error(`Cannot inspect authentication (${initial.status}).`);
    const state = await initial.json();
    const setup = state.setupRequired;
    const setupToken = process.env.STUDIO_SETUP_TOKEN;
    if (setup && !setupToken) throw new Error('Create the first administrator, or supply STUDIO_SETUP_TOKEN for this disposable test studio.');
    const response = await nativeFetch(`${origin}/api/auth/${setup?'setup':'login'}`, {
      method:'POST', headers:{'Content-Type':'application/json'},
      body:JSON.stringify({username,password,...(setup?{setupToken,displayName:'Acceptance administrator'}:{})}),
      signal:AbortSignal.timeout(20000),
    });
    const user = await response.json();
    if (!response.ok || !user.authenticated) throw new Error(`Acceptance sign-in failed: ${user.error || response.status}`);
    const cookie = response.headers.getSetCookie().map(v=>v.split(';',1)[0]).join('; ');
    if (!cookie || !user.csrfToken) throw new Error('Sign-in did not return a session cookie and CSRF value.');
    return {cookie,csrf:user.csrfToken};
  })();
  sessions.set(origin,pending);
  try {return await pending;} catch(error) {sessions.delete(origin);throw error;}
}

export async function authenticatedFetch(input, options={}) {
  const url = new URL(typeof input==='string'?input:input.url);
  const session = await testSession(url.origin);
  const headers = new Headers(options.headers);
  headers.set('Cookie',session.cookie);
  if (!['GET','HEAD','OPTIONS'].includes((options.method||'GET').toUpperCase())) headers.set('X-CSRF-Token',session.csrf);
  return nativeFetch(input,{...options,headers});
}
