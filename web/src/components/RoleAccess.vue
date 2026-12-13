<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { viewerButtonAllowed, viewerInputAllowed } from "../viewerAccess";
const props = defineProps<{ write: boolean; reason?: string }>();
const host = ref<HTMLElement | null>(null);
let observer: MutationObserver | undefined;
const locked = new Map<HTMLElement, { disabled?: boolean; readOnly?: boolean; title: string }>();
function label(element: HTMLElement) {
  return [element.textContent, element.getAttribute("aria-label"), element.getAttribute("title"), element.closest("label")?.textContent].filter(Boolean).join(" ").trim();
}
function allowed(element: HTMLElement) {
  if (element.closest("[data-auth-controls]")) return true;
  if (element instanceof HTMLButtonElement) {
    const navigation = !!element.closest("nav,[role=tablist],.ribbon-navigation,.canvas-controls,.config-breadcrumbs,.config-file-tabs,.file-tree,.tree-component,.tree-contents,.workflow-hierarchy,.workflow-stages,.replay-controls");
    return viewerButtonAllowed(label(element), navigation, element.hasAttribute("data-readonly-action"));
  }
  return viewerInputAllowed(element.getAttribute("type") || "", label(element), element.hasAttribute("data-readonly-action"));
}
function restore() {
  for (const [element, previous] of locked) {
    if (previous.disabled !== undefined) (element as HTMLButtonElement).disabled = previous.disabled;
    if (previous.readOnly !== undefined) (element as HTMLInputElement).readOnly = previous.readOnly;
    element.title = previous.title;
  }
  locked.clear();
}
function guard() {
  if (!host.value) return;
  if (props.write) { restore(); return; }
  for (const element of host.value.querySelectorAll<HTMLElement>("button,input,select,textarea")) {
    if (allowed(element)) continue;
    if (!locked.has(element)) locked.set(element, { disabled: (element as HTMLButtonElement).disabled, readOnly: "readOnly" in element ? (element as HTMLInputElement).readOnly : undefined, title: element.title });
    if (element instanceof HTMLInputElement && ["text", "number", "password", "email"].includes(element.type) || element instanceof HTMLTextAreaElement) {
      if (!(element as HTMLInputElement).readOnly) (element as HTMLInputElement).readOnly = true;
    } else if (!(element as HTMLButtonElement).disabled) (element as HTMLButtonElement).disabled = true;
    if (!element.title) element.title = props.reason || "Viewer access: an engineer account is required to edit or execute.";
  }
}
function stopEditing(event: Event) {
  if (props.write || !(event.target instanceof Element)) return;
  const element = event.target.closest<HTMLElement>("input,textarea,select,[contenteditable]");
  if (element && !allowed(element)) { event.preventDefault(); event.stopPropagation(); }
}
function key(event: KeyboardEvent) {
  if (props.write || !(event.target instanceof Element) || !event.target.closest(".monaco-editor,[contenteditable=true]")) return;
  const browsing = ["ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown", "Home", "End", "PageUp", "PageDown", "Escape", "Tab", "Shift", "Control", "Alt", "Meta"];
  if (browsing.includes(event.key) || (event.ctrlKey || event.metaKey) && ["a", "c", "f"].includes(event.key.toLowerCase())) return;
  event.preventDefault(); event.stopPropagation();
}
function pointer(event: PointerEvent) {
  if (props.write || !(event.target instanceof Element)) return;
  const node = event.target.closest<HTMLElement>(".vue-flow__node,.vue-flow__handle,svg [role=button]");
  if (!node) return;
  // Existing SVG canvases select on Enter as well as on pointerdown. Use that
  // inspection path without starting their drag-to-edit handlers.
  if (node.matches("svg [role=button]")) node.dispatchEvent(new KeyboardEvent("keydown", { key: "Enter", bubbles: true }));
  event.preventDefault(); event.stopPropagation();
}
function drop(event: DragEvent) {
  if (props.write) return;
  event.preventDefault(); event.stopPropagation();
}
onMounted(() => {
  observer = new MutationObserver(guard);
  if (host.value) observer.observe(host.value, { subtree: true, childList: true, attributes: true, attributeFilter: ["disabled", "readonly", "aria-label", "title"] });
  guard();
});
watch(() => props.write, () => nextTick(guard));
onBeforeUnmount(() => { observer?.disconnect(); });
</script>
<template><div ref="host" class="role-access" :class="{'viewer-access':!write}" @beforeinput.capture="stopEditing" @change.capture="stopEditing" @keydown.capture="key" @pointerdown.capture="pointer" @drop.capture="drop" @dragstart.capture="drop"><slot /></div></template>
<style scoped>.role-access{min-width:0}.viewer-access :deep(input[readonly]),.viewer-access :deep(textarea[readonly]){cursor:text}.viewer-access :deep(button:disabled){cursor:not-allowed}</style>
