<script setup lang="ts">
import { onMounted, ref } from "vue";
import { api } from "../api";
import { assertPasswordLength, clearAuthSession, getAuthState, setAuthSession, type AuthUser, type Role } from "../auth";
import { flushWorkspaceDrafts } from "../composables/useWorkspaceDraft";

const users = ref<AuthUser[]>([]), busy = ref(false), error = ref(""), notice = ref("");
const username = ref(""), displayName = ref(""), password = ref(""), role = ref<Role>("engineer");
const edited = ref<Record<string, { displayName: string; role: Role; active: boolean; password: string }>>({});

async function refresh() {
  const rows = await api<AuthUser[]>("/auth/users");
  users.value = rows;
  edited.value = Object.fromEntries(rows.map(user => [user.id, { displayName: user.displayName, role: user.role, active: user.active, password: "" }]));
}
async function action(work: () => Promise<void>) {
  if (busy.value) return;
  busy.value = true; error.value = ""; notice.value = "";
  try { await work(); } catch (failure) { error.value = (failure as Error).message; }
  finally { busy.value = false; }
}
async function create() {
  await action(async () => {
    assertPasswordLength(password.value);
    await api<AuthUser>("/auth/users", "POST", { username: username.value.trim(), displayName: displayName.value.trim(), password: password.value, role: role.value });
    username.value = ""; displayName.value = ""; password.value = "";
    await refresh(); notice.value = "Account created. Give the initial password to its owner through your normal private channel.";
  });
}
async function save(user: AuthUser, reset = false) {
  await action(async () => {
    const values = edited.value[user.id]!;
    if (reset) assertPasswordLength(values.password);
    const patch = reset ? { password: values.password } : { displayName: values.displayName.trim(), role: values.role, active: values.active };
    if (getAuthState().session?.user?.id === user.id) await flushWorkspaceDrafts();
    const updated = await api<AuthUser>("/auth/users/" + encodeURIComponent(user.id), "PATCH", patch);
    const session = getAuthState().session;
    if (session?.user?.id === user.id) {
      if (reset || !updated.active || updated.role !== user.role) {
        clearAuthSession("Your account changed. Sign in again to continue.");
        return;
      }
      setAuthSession({ ...session, user: updated });
    }
    await refresh(); notice.value = reset ? "Password reset. Existing sessions for this account have ended." : "Account updated.";
  });
}
onMounted(() => action(refresh));
</script>

<template>
  <section class="user-admin" :aria-busy="busy" aria-labelledby="users-heading">
    <h2 id="users-heading">Local accounts</h2>
    <p>Administrators manage accounts and backups. Engineers author, install and run models. Viewers inspect saved information.</p>
    <p v-if="error" role="alert" class="account-error">{{ error }}</p><p v-if="notice" role="status">{{ notice }}</p>
    <form @submit.prevent="create"><fieldset :disabled="busy"><legend>Create account</legend>
      <label>Username<input v-model="username" required maxlength="64" autocomplete="off" autocapitalize="none" spellcheck="false" /></label>
      <label>Display name<input v-model="displayName" required maxlength="120" /></label>
      <label>Initial password<input v-model="password" required type="password" autocomplete="new-password" /></label>
      <label>Role<select v-model="role" aria-label="Role"><option value="engineer">Engineer</option><option value="viewer">Viewer</option><option value="admin">Administrator</option></select></label>
      <button type="submit">Create account</button>
    </fieldset></form>
    <button type="button" :disabled="busy" @click="action(refresh)">Refresh accounts</button>
    <fieldset v-for="user in users" :key="user.id" :disabled="busy" class="existing-user"><legend>{{ user.username }}</legend>
      <label>Display name<input v-model="edited[user.id]!.displayName" required maxlength="120" /></label>
      <label>Role<select v-model="edited[user.id]!.role" aria-label="Role"><option value="admin">Administrator</option><option value="engineer">Engineer</option><option value="viewer">Viewer</option></select></label>
      <label class="active-choice"><input v-model="edited[user.id]!.active" type="checkbox" />Account active</label>
      <button type="button" @click="save(user)">Save {{ user.username }}</button>
      <form @submit.prevent="save(user, true)"><label>New password for {{ user.username }}<input v-model="edited[user.id]!.password" type="password" required autocomplete="new-password" /></label><button type="submit">Reset password</button></form>
    </fieldset>
    <p class="account-help">Passwords use 15–128 characters. Role changes, disabling an account and password resets end its existing sessions. The last active administrator must remain available.</p>
  </section>
</template>

<style scoped>
.user-admin{min-width:0;color:#2a4555;font:13px/1.5 system-ui,sans-serif}.user-admin h2{font-size:20px}.user-admin p{overflow-wrap:anywhere}.user-admin fieldset{min-width:0;border:1px solid #c4d5de;border-radius:8px;padding:14px;margin:16px 0}.user-admin legend{font-weight:700;padding:0 5px;overflow-wrap:anywhere}.user-admin label{display:grid;gap:5px;margin:10px 0}.user-admin input:not([type=checkbox]),.user-admin select{box-sizing:border-box;min-width:0;width:100%;font:inherit;border:1px solid #afc6d0;border-radius:5px;padding:8px;background:#fff;color:#2a4555}.user-admin .active-choice{display:flex;gap:8px;align-items:center}.user-admin button{padding:8px 12px;border:1px solid #86b0a5;border-radius:5px;background:#f0f7f4;color:#235f50;font:inherit;cursor:pointer}.user-admin button:disabled{opacity:.6;cursor:wait}.user-admin form form{margin-top:15px}.account-error{padding:10px;border-radius:6px;background:#fff0ef;color:#a1372e}.account-help{font-size:12px;color:#637c89}.user-admin input:focus-visible,.user-admin button:focus-visible,.user-admin select:focus-visible{outline:2px solid #499b8a;outline-offset:2px}
</style>
