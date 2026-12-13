<script setup lang="ts">
import { computed, defineAsyncComponent, provide, ref, toRef, watch } from 'vue';
import { embeddedAspectDraft } from '../composables/useAspectDraft';
import { componentTaskContext, nativeComponentIssuePath, type ComponentTask } from '../composables/useComponentTask';
import type { WorkspaceDraft } from '../composables/useWorkspaceDraft';
import type { DesignAspect } from '../componentDesignTypes';
import { aspectBodyFromEditor, aspectEditorSeed } from '../componentAspectState';
const props = withDefaults(defineProps<{ aspect: DesignAspect; ownerName: string; state?: Record<string, any>; draft: WorkspaceDraft; task?: ComponentTask; focusPath?: string; focusNonce?: number }>(), { task: 'implement' });
const emit = defineEmits<{ update: [body: Record<string, any>, state: Record<string, any>]; 'update:task': [task: ComponentTask] }>();
const editors = { component: defineAsyncComponent(() => import('./BehaviorWorkbench.vue')), data: defineAsyncComponent(() => import('./DataWorkbench.vue')), state: defineAsyncComponent(() => import('./StateWorkbench.vue')), messages: defineAsyncComponent(() => import('./DeliveryWorkbench.vue')), workflow: defineAsyncComponent(() => import('./WorkflowWorkbench.vue')) };
const problem = ref('');
let seed: Record<string, any> = {};
try { seed = aspectEditorSeed(props.aspect, props.state); } catch (error) { problem.value = (error as Error).message; }
const owner = props.aspect;
let semantic = problem.value ? '' : JSON.stringify(aspectBodyFromEditor(owner, seed)), retainedBody = owner.body;
const taskViews = ref<Partial<Record<ComponentTask, string>>>({ ...props.state?.componentTaskViews });
let lastSnapshot = seed;
function update(snapshot: Record<string, any>) {
  lastSnapshot = snapshot;
  const body = aspectBodyFromEditor(owner, snapshot), next = JSON.stringify(body);
  if (next !== semantic) { semantic = next; retainedBody = body; }
  emit('update', retainedBody, { ...snapshot, componentTaskViews: { ...taskViews.value } });
}
provide(embeddedAspectDraft, { seed, parent: props.draft, update });
provide(componentTaskContext, {
  task: computed(() => props.task), ownerName: toRef(props, 'ownerName'), views: taskViews,
  focusPath: computed(() => props.focusPath ? nativeComponentIssuePath(props.focusPath) : undefined), focusNonce: toRef(props, 'focusNonce'),
  requestTask: task => emit('update:task', task),
});
watch(taskViews, () => update(lastSnapshot), { deep: true });
</script>
<template>
  <section class="embedded-component-aspect" :data-component-task="task">
    <p v-if="problem" role="alert">{{ problem }}</p>
    <component v-else :is="editors[aspect.kind]" />
  </section>
</template>
<style scoped>
.embedded-component-aspect{min-width:0}.embedded-component-aspect :deep(.behavior-workbench),.embedded-component-aspect :deep(.data-workbench),.embedded-component-aspect :deep(.state-workbench),.embedded-component-aspect :deep(.workflow-workbench){padding:0;border:0}
</style>
