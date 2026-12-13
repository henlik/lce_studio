<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from "vue";
import App from "../App.vue";
import type { AuthPermissions, AuthUser } from "../auth";
import { initializeUserDrafts } from "../draftStorage";
import { notifications, pendingActions } from "../composables/useNotifications";
import AuthSessionControl from "./AuthSessionControl.vue";
import RoleAccess from "./RoleAccess.vue";
const props = defineProps<{ user: AuthUser; permissions?: AuthPermissions }>();
const ready = ref(false), error = ref("");
const accountHeader = ref<HTMLElement | null>(null), accountHeight = ref(0);
let headerObserver: ResizeObserver | undefined;
let generation = 0;
async function initialize() {
  const token = ++generation;
  ready.value = false; error.value = "";
  try {
    await initializeUserDrafts(props.user);
    if (token === generation) ready.value = true;
  } catch (failure) {
    if (token === generation) error.value = (failure as Error).message;
  }
}
watch(() => props.user.id, initialize, { immediate: true });
onMounted(() => {
  headerObserver = new ResizeObserver(() => { accountHeight.value = accountHeader.value?.getBoundingClientRect().height || 0; });
  if (accountHeader.value) headerObserver.observe(accountHeader.value);
});
onBeforeUnmount(() => { generation++; headerObserver?.disconnect(); notifications.splice(0); pendingActions.clear(); });
</script>
<template>
 <div class="user-workspace" :style="{'--account-bar-height':accountHeight+'px'}">
  <div ref="accountHeader" class="workspace-account-header"><AuthSessionControl /></div>
  <RoleAccess v-if="ready" :write="!!permissions?.write"><App :can-maintain="!!permissions?.maintenance" :can-write="!!permissions?.write" /></RoleAccess>
  <section v-else class="workspace-loading" :aria-busy="!error">
    <p v-if="error" role="alert">Your browser workspace could not be opened: {{ error }}</p>
    <p v-else role="status">Opening your browser workspace…</p>
    <button v-if="error" @click="initialize">Retry browser workspace</button>
  </section>
 </div>
</template>
<style scoped>.user-workspace{min-width:0}.workspace-account-header{position:sticky;top:0;z-index:50}.user-workspace :deep(.studio-shell .app-rail){top:var(--account-bar-height)}.user-workspace :deep(.studio-shell.rail-expanded .app-rail){max-height:calc(100dvh - var(--account-bar-height))}.user-workspace :deep(.studio-shell .rail-scrim){top:var(--account-bar-height)}.workspace-loading{padding:40px 24px;font:14px/1.6 system-ui,sans-serif;color:#294454}.workspace-loading button{padding:9px 13px;border:1px solid #85b1a6;border-radius:5px;background:#eef8f3;color:#285c50;cursor:pointer}</style>
