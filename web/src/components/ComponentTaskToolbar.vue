<script setup lang="ts">
import { computed, inject } from 'vue';
import { componentTaskContext } from '../composables/useComponentTask';
import type { ComponentTaskView } from '../composables/useComponentTask';
defineProps<{ active: string; views: readonly ComponentTaskView[] }>();
const context = inject(componentTaskContext, null);
const viewLabel = computed(() => context ? `${context.ownerName.value} ${context.task.value} views` : 'Owned implementation views');
const emit = defineEmits<{ select: [view: string] }>();
</script>
<template>
  <div class="component-task-toolbar">
    <nav :aria-label="viewLabel"><button v-for="view in views" :key="view.id" data-readonly-action type="button" :aria-current="active === view.id ? 'page' : undefined" @click="emit('select', view.id)">{{ view.label }}</button></nav>
    <div class="component-task-commands"><slot /></div>
  </div>
</template>
<style scoped>
.component-task-toolbar{display:flex;align-items:center;justify-content:space-between;flex-wrap:wrap;gap:8px 16px;margin:0 0 12px;padding:8px;border:1px solid #dce6ed;border-radius:8px;background:#fff;min-width:0}.component-task-toolbar nav,.component-task-commands{display:flex;align-items:center;flex-wrap:wrap;gap:6px;min-width:0}.component-task-toolbar nav button{border:0;border-radius:5px;padding:8px 10px;background:transparent;color:#4b687a;cursor:pointer;font-size:12px}.component-task-toolbar nav button[aria-current=page]{background:#eaf6f1;color:#16715d}.component-task-toolbar :deep(button){font-size:12px}.component-task-commands :deep(.state-actions),.component-task-commands :deep(.wf-actions){margin:0;padding:0;border:0;gap:6px}
</style>
