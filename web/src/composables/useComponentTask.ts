import { computed, inject, nextTick, onScopeDispose, watch, type InjectionKey, type Ref } from 'vue';

export type ComponentTask = 'implement' | 'verify';
export interface ComponentTaskView { id: string; label: string }
export interface ComponentTaskContext {
  task: Readonly<Ref<ComponentTask>>;
  ownerName: Readonly<Ref<string>>;
  views: Ref<Partial<Record<ComponentTask, string>>>;
  focusPath: Readonly<Ref<string | undefined>>;
  focusNonce: Readonly<Ref<number | undefined>>;
  requestTask: (task: ComponentTask) => void;
}
export const componentTaskContext: InjectionKey<ComponentTaskContext> = Symbol('owned-component-task');

/** Convert an owned-document diagnostic into the existing engine editor's paths. */
export function nativeComponentIssuePath(path: string): string {
  const body = path.match(/(?:^|\.)body(?:\.|$)/);
  let native = body ? path.slice((body.index || 0) + body[0].length) : path;
  native = native.replace(/^(contract|machine|model|workflow)\.\1(?=\.|$)/, '$1');
  native = native.replace(/^bundle\.packages\[\d+\]\.package(?=\.|$)/, 'package');
  return native;
}

export function focusComponentSource(root: Element | null): void {
  requestAnimationFrame(() => {
    const source = root?.querySelector<HTMLTextAreaElement>('textarea.advanced-json, textarea.json-editor, textarea.state-json-editor, textarea.wf-json-editor');
    source?.scrollIntoView({ block: 'center', behavior: 'smooth' });
    source?.focus({ preventScroll: true });
  });
}

/** Adapt a native editor view without owning its model, draft writer or runtime session. */
export function useComponentTask<T extends string>(
  tab: Ref<T>,
  profiles: Record<ComponentTask, readonly ComponentTaskView[]>,
  ready: Promise<unknown>,
  focusIssue?: (issue: { path: string; message: string }) => void,
  openSource?: () => void,
) {
  const context = inject(componentTaskContext, null);
  const task = computed(() => context?.task.value || 'implement');
  const views = computed(() => context ? profiles[task.value] : []);
  let restored = false, disposed = false, switching = false;
  function selectTask() {
    if (!context || !restored || disposed) return;
    const choices = profiles[context.task.value];
    const saved = context.views.value[context.task.value];
    const selected = choices.find(view => view.id === saved)?.id || choices[0]?.id;
    if (selected) {
      switching = true;
      tab.value = selected as T;
      switching = false;
      context.views.value = { ...context.views.value, [context.task.value]: selected };
    }
  }
  watch(() => context?.task.value, selectTask, { flush: 'sync' });
  watch(tab, value => {
    if (!context || !restored || switching) return;
    const owner = (['implement', 'verify'] as const).find(name => profiles[name].some(view => view.id === value));
    if (!owner) return;
    context.views.value = { ...context.views.value, [owner]: value };
    if (owner !== context.task.value) context.requestTask(owner);
  }, { flush: 'sync' });
  async function focus() {
    const path = context?.focusPath.value, nonce = context?.focusNonce.value;
    if (!path || !restored || disposed) return;
    await nextTick();
    if (disposed || context?.focusPath.value !== path || context.focusNonce.value !== nonce) return;
    if (path === '$source') openSource?.();
    else focusIssue?.({ path, message: '' });
  }
  watch(() => [context?.focusPath.value, context?.focusNonce.value], focus);
  void ready.then(() => {
    if (disposed) return;
    restored = true;
    // A pre-task draft can recover its current native view into the matching task.
    if (context) {
      const owner = (['implement', 'verify'] as const).find(name => profiles[name].some(view => view.id === tab.value));
      if (owner && !context.views.value[owner]) context.views.value = { ...context.views.value, [owner]: tab.value };
    }
    selectTask();
    void focus();
  });
  onScopeDispose(() => { disposed = true; });
  return { embedded: !!context, task, views };
}
