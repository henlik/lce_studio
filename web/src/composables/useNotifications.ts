import { onBeforeUnmount, reactive, watch, type Ref } from "vue";
export const notifications = reactive<
  { id: number; text: string; kind: "success" | "error" | "info" }[]
>([]);
export const pendingActions = reactive(new Map<string, string>());
const actionOwners = new Map<symbol,{scope:string;value:string}>();
let sequence = 0;
export function toast(
  text: string,
  kind: "success" | "error" | "info" = "success",
) {
  if (!text) return;
  const id = ++sequence;
  notifications.push({ id, text, kind });
  if (notifications.length > 5) notifications.shift();
  window.setTimeout(() => dismissToast(id), kind === "error" ? 12000 : 5500);
}
export function dismissToast(id: number) {
  const i = notifications.findIndex((n) => n.id === id);
  if (i >= 0) notifications.splice(i, 1);
}
export function useActionFeedback(
  scope: string,
  busy: Ref<string>,
  notice: Ref<string>,
  error: Ref<string>,
) {
  const owner=Symbol(scope);
  function refreshScope() {
    const current=[...actionOwners.values()].filter(action=>action.scope===scope).at(-1);
    if(current)pendingActions.set(scope,current.value);
    else pendingActions.delete(scope);
  }
  watch(busy, (value) => {
    if (value) {actionOwners.delete(owner);actionOwners.set(owner,{scope,value});}
    else actionOwners.delete(owner);
    refreshScope();
  });
  onBeforeUnmount(()=>{actionOwners.delete(owner);refreshScope();});
  watch(notice, (value) => {
    if (value) toast(value);
  });
  watch(error, (value) => {
    if (value) toast(value, "error");
  });
}
