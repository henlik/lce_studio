<script setup lang="ts">
import AuthGate from "./components/AuthGate.vue";
import UserWorkspace from "./components/UserWorkspace.vue";
</script>
<template>
  <AuthGate v-slot="{user,permissions}">
    <UserWorkspace :key="user.id" :user="user" :permissions="permissions" />
  </AuthGate>
</template>
