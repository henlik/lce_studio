<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, ref, watch } from "vue";
import { api } from "../api";
import { assertPasswordLength, clearAuthSession, getAuthState, subscribeAuth } from "../auth";
import { flushWorkspaceDrafts } from "../composables/useWorkspaceDraft";
import UserAdministration from "./UserAdministration.vue";

const state = ref(getAuthState()), panel = ref<"" | "password" | "users">("");
const busy = ref(false), error = ref(""), currentPassword = ref(""), newPassword = ref("");
const dialog = ref<HTMLDialogElement | null>(null);
const user = computed(() => state.value.session?.user);
const unsubscribe = subscribeAuth(value => { state.value = value; });
let returnFocus: HTMLElement | null = null;
watch(panel, async value => {
  error.value = ""; currentPassword.value = ""; newPassword.value = "";
  if (value) {
    returnFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
    await nextTick();
    if (panel.value && dialog.value && !dialog.value.open) dialog.value.showModal();
  } else {
    dialog.value?.close();
    returnFocus?.focus();
  }
});
async function logout() {
  if (busy.value) return;
  busy.value = true; error.value = "";
  try {
    await flushWorkspaceDrafts();
    await api("/auth/logout", "POST", {});
    clearAuthSession("You signed out.");
  } catch (failure) { error.value = (failure as Error).message; }
  finally { busy.value = false; }
}
async function password() {
  if (busy.value) return;
  busy.value = true; error.value = "";
  try {
    assertPasswordLength(currentPassword.value, 1);
    assertPasswordLength(newPassword.value);
    await flushWorkspaceDrafts();
    await api("/auth/password", "POST", { currentPassword: currentPassword.value, newPassword: newPassword.value });
    clearAuthSession("Password changed. Sign in with your new password.");
  } catch (failure) { error.value = (failure as Error).message; }
  finally { busy.value = false; currentPassword.value = ""; newPassword.value = ""; }
}
onBeforeUnmount(() => { dialog.value?.close(); unsubscribe(); });
</script>

<template>
  <div v-if="user" class="session-control" data-auth-controls>
    <span><strong>{{ user.displayName || user.username }}</strong> <small>{{ user.role === 'admin' ? 'Administrator' : user.role === 'engineer' ? 'Engineer' : 'Viewer' }}</small></span>
    <span v-if="user.role === 'viewer'" class="viewer-description">Read-only access</span>
    <div class="session-actions">
      <button v-if="state.session?.permissions?.manageUsers" :disabled="busy" @click="panel='users'">Manage accounts</button>
      <button :disabled="busy" @click="panel='password'">Change password</button>
      <button :disabled="busy" @click="logout">{{ busy && !panel ? 'Signing out…' : 'Sign out' }}</button>
    </div>
    <p v-if="error && !panel" role="alert" class="account-error">{{ error }}</p>
    <dialog ref="dialog" class="account-dialog" :aria-labelledby="panel === 'users' ? 'users-heading' : 'password-heading'" @cancel.prevent="panel=''">
      <header><strong>{{ panel === 'users' ? 'Account administration' : 'Your password' }}</strong><button type="button" aria-label="Close account settings" :disabled="busy" @click="panel=''">Close</button></header>
      <div class="account-dialog-body">
        <UserAdministration v-if="panel === 'users'" />
        <form v-else-if="panel === 'password'" @submit.prevent="password">
          <h2 id="password-heading">Change your password</h2>
          <p>Changing your password signs out every session for your account.</p>
          <p v-if="error" role="alert" class="account-error">{{ error }}</p>
          <fieldset :disabled="busy"><label>Current password<input v-model="currentPassword" type="password" required autocomplete="current-password" /></label>
            <label>New password<input v-model="newPassword" type="password" required autocomplete="new-password" /></label>
            <p>Use 15–128 characters.</p><button type="submit">{{ busy ? 'Changing password…' : 'Save new password' }}</button>
          </fieldset>
        </form>
      </div>
    </dialog>
  </div>
</template>

<style scoped>
.session-control{display:flex;gap:14px;align-items:center;flex-wrap:wrap;box-sizing:border-box;padding:9px 18px;background:var(--brand-primary,#101f64);color:#fff;font:12px/1.5 system-ui,sans-serif;min-width:0}.session-control>span{overflow-wrap:anywhere}.session-control small{display:inline-block;margin-left:8px;padding:2px 7px;border:1px solid #7584b9;border-radius:10px;color:var(--brand-on-primary-muted,#e0e6ff)}.session-control .viewer-description{color:var(--brand-amber-soft,#ffd36d)}.session-actions{display:flex;gap:7px;flex-wrap:wrap;margin-left:auto}.session-control button{padding:6px 10px;border:1px solid #7283bb;border-radius:5px;color:#fff;background:var(--brand-primary-hover,#1b2d8e);font:inherit;cursor:pointer}.session-actions button:not(:disabled):hover{background:var(--brand-amber,#ffb600);border-color:var(--brand-amber,#ffb600);color:var(--brand-primary,#101f64)}.session-control button:disabled{opacity:.6;cursor:wait}.session-control button:focus-visible{outline:2px solid var(--brand-amber,#ffb600);outline-offset:2px}.session-control input:focus-visible{outline:2px solid var(--brand-focus,#c78100);outline-offset:2px}.session-control>.account-error{margin:0;flex-basis:100%;color:#ffe1dc}.account-dialog{box-sizing:border-box;width:min(700px,calc(100vw - 26px));max-height:calc(100dvh - 28px);padding:0;border:1px solid var(--brand-border,#cdd4ef);border-radius:10px;background:#fff;color:var(--brand-ink,#172343);overflow:hidden}.account-dialog::backdrop{background:#101949a8}.account-dialog[open]{display:flex;flex-direction:column}.account-dialog header{padding:13px 16px;background:var(--brand-surface,#eef1fb);display:flex;align-items:center;justify-content:space-between;gap:12px;flex:none;box-shadow:inset 0 3px var(--brand-amber,#ffb600)}.account-dialog header button,.account-dialog-body button{color:var(--brand-primary,#101f64);background:var(--brand-surface,#eef1fb);border-color:var(--brand-border,#cdd4ef)}.account-dialog header button:not(:disabled):hover,.account-dialog-body button:not(:disabled):hover{background:#e1e6f7;border-color:#8595cc}.account-dialog-body button[type=submit]{background:var(--brand-primary,#101f64);border-color:var(--brand-primary,#101f64);color:#fff}.account-dialog-body button[type=submit]:not(:disabled):hover{background:var(--brand-primary-hover,#1b2d8e);border-color:var(--brand-primary-hover,#1b2d8e)}.account-dialog-body{padding:18px;overflow:auto;min-height:0;overscroll-behavior:contain}.account-dialog-body h2{font-size:20px;color:var(--brand-primary,#101f64)}.account-dialog-body form{font-size:13px}.account-dialog-body fieldset{border:0;margin:0;padding:0;min-width:0}.account-dialog-body label{display:grid;gap:6px;margin:15px 0}.account-dialog-body input{box-sizing:border-box;width:100%;min-width:0;border:1px solid var(--brand-border,#cdd4ef);border-radius:5px;padding:9px;font:inherit;color:var(--brand-ink,#172343)}.account-dialog-body .account-error{background:#fff0ef;color:#a1372e;padding:10px;border-radius:6px}@media(max-width:600px){.session-control{padding:9px 12px;gap:8px}.session-actions{margin-left:0}.account-dialog-body{padding:12px}}
</style>
