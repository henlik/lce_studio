<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { api } from "../api";
import { assertPasswordLength, getAuthState, setAuthSession, startAuthSynchronization, subscribeAuth, type AuthSession } from "../auth";

const stopSynchronization = startAuthSynchronization();
const emit = defineEmits<{ session: [session: AuthSession] }>();
const state = ref(getAuthState());
const loading = ref(true), busy = ref(false), error = ref("");
const username = ref(""), displayName = ref(""), password = ref(""), setupToken = ref("");
const setup = computed(() => !!state.value.session?.setupRequired);
let generation = 0, disposed = false;
const unsubscribe = subscribeAuth(value => {
  generation++;
  state.value = value;
  password.value = "";
  setupToken.value = "";
  if (value.session) emit("session", value.session);
});

async function refresh() {
  if (busy.value) return;
  loading.value = true;
  error.value = "";
  const token = ++generation;
  try {
    const session = await api<AuthSession>("/auth/session");
    if (!disposed && token === generation) setAuthSession(session);
  } catch (failure) {
    if (!disposed && token === generation) error.value = (failure as Error).message;
  } finally {
    if (!disposed) loading.value = false;
  }
}

async function signIn() {
  if (busy.value) return;
  busy.value = true;
  error.value = "";
  const token = ++generation;
  try {
    assertPasswordLength(password.value, setup.value ? 15 : 1);
    const body = setup.value
      ? { setupToken: setupToken.value, username: username.value.trim(), displayName: displayName.value.trim(), password: password.value }
      : { username: username.value.trim(), password: password.value };
    const session = await api<AuthSession>(setup.value ? "/auth/setup" : "/auth/login", "POST", body);
    if (!disposed && token === generation) setAuthSession(session, { broadcast: true });
  } catch (failure) {
    if (!disposed) error.value = (failure as Error).message;
  } finally {
    password.value = "";
    setupToken.value = "";
    if (!disposed) busy.value = false;
  }
}

onMounted(refresh);
onBeforeUnmount(() => { disposed = true; generation++; unsubscribe(); stopSynchronization(); });
</script>

<template>
  <div v-if="loading" class="auth-screen" role="status">Checking your SDL STUDIO session…</div>
  <slot v-else-if="state.session?.authenticated && state.session.user"
    :user="state.session.user" :permissions="state.session.permissions" />
  <main v-else class="auth-screen">
    <section class="auth-card" aria-labelledby="auth-heading" :aria-busy="busy">
      <div class="auth-brand"><span class="auth-logo"><img src="/logo.png" alt="SDL STUDIO logo" width="512" height="512" /></span><span>SDL STUDIO</span></div>
      <h1 id="auth-heading">{{ setup ? "Set up the administrator" : "Sign in to your studio" }}</h1>
      <p v-if="setup">Create the first local administrator using the setup token supplied by the studio operator.</p>
      <p v-else>Use the local account provided by your administrator.</p>
      <p v-if="state.message" class="auth-notice" role="status">{{ state.message }}</p>
      <p v-if="error" class="auth-error" role="alert">{{ error }}</p>
      <form @submit.prevent="signIn">
        <fieldset :disabled="busy">
          <label v-if="setup">Setup token<input v-model="setupToken" type="password" autocomplete="off" required spellcheck="false" /></label>
          <label>Username<input v-model="username" autocomplete="username" required maxlength="64" autocapitalize="none" spellcheck="false" /></label>
          <label v-if="setup">Display name<input v-model="displayName" autocomplete="name" required maxlength="120" /></label>
          <label>Password<input v-model="password" type="password" :autocomplete="setup ? 'new-password' : 'current-password'" required /></label>
          <p v-if="setup" class="auth-help">Use 15–128 characters. The administrator can create additional accounts after setup.</p>
          <button type="submit">{{ busy ? "Please wait…" : setup ? "Create administrator" : "Sign in" }}</button>
        </fieldset>
      </form>
      <button class="auth-retry" type="button" :disabled="busy" @click="refresh">Check connection again</button>
    </section>
  </main>
</template>

<style scoped>
.auth-screen{min-height:100dvh;box-sizing:border-box;display:grid;place-items:center;padding:24px;background:linear-gradient(145deg,var(--brand-surface,#eef1fb),#fff 62%,#fff8e4);color:var(--brand-primary,#101f64);font:14px/1.55 system-ui,sans-serif}.auth-card{box-sizing:border-box;width:min(450px,100%);padding:30px;background:#fff;border:1px solid var(--brand-border,#cdd4ef);border-top:4px solid var(--brand-amber,#ffb600);border-radius:14px;box-shadow:0 14px 50px #101f6412}.auth-brand{display:flex;align-items:center;gap:16px;font-size:20px;font-weight:750;color:var(--brand-primary,#101f64);letter-spacing:.06em}.auth-logo{display:flex;align-items:center;justify-content:center;width:96px;height:68px;flex-shrink:0;overflow:hidden;border:1px solid var(--brand-border,#cdd4ef);border-radius:10px;background:#fff}.auth-logo img{display:block;width:126px;height:126px;max-width:none;flex-shrink:0}.auth-card h1{font-size:24px;line-height:1.3;margin:18px 0 12px}.auth-card p{color:#5b6482}.auth-card fieldset{border:0;padding:0;margin:0;min-width:0}.auth-card label{display:grid;gap:6px;margin:15px 0;font-size:13px;font-weight:600}.auth-card input{box-sizing:border-box;width:100%;min-width:0;padding:10px;border:1px solid var(--brand-border,#cdd4ef);border-radius:6px;font:inherit;color:var(--brand-primary,#101f64);background:#fff}.auth-card button{padding:10px 15px;border:1px solid var(--brand-primary,#101f64);border-radius:6px;background:var(--brand-primary,#101f64);color:#fff;font:inherit;cursor:pointer}.auth-card button:not(:disabled):hover{background:var(--brand-primary-hover,#1b2d8e)}.auth-card button:disabled{opacity:.6;cursor:wait}.auth-card button[type=submit]{width:100%;margin-top:8px}.auth-card .auth-retry{background:transparent;color:var(--brand-primary,#101f64);border-color:transparent;font-size:12px;margin-top:14px}.auth-card .auth-retry:not(:disabled):hover{background:var(--brand-surface,#eef1fb)}.auth-card .auth-error{padding:10px;background:#fff1ef;color:#a1372e;border-radius:6px;overflow-wrap:anywhere}.auth-card .auth-notice{padding:10px;background:#fff6df;color:#705c2b;border-radius:6px}.auth-card .auth-help{font-size:12px}.auth-card input:focus-visible,.auth-card button:focus-visible{outline:3px solid var(--brand-focus,#c78100);outline-offset:2px}@media(max-width:500px){.auth-screen{padding:14px}.auth-card{padding:22px}.auth-brand{font-size:18px;gap:12px}.auth-logo{width:76px;height:58px}.auth-logo img{width:106px;height:106px}}
</style>
