import { computed, getCurrentScope, onScopeDispose, ref, watch, type Ref } from "vue";

// Large immutable runs live in History. Keep their ID in the editable draft so
// a result cannot consume the workspace's portable-document/recovery budget.
export function useEvidenceReference<T extends { id: string }>(record: Ref<T | null>, referenced: (value: T) => boolean) {
  const recordId = ref("");
  let disposed = false;
  if (getCurrentScope()) onScopeDispose(() => { disposed = true; });
  watch(record, value => { if (value) recordId.value = value.id; }, { flush: "sync" });
  const persistedRecord = computed({
    get: () => record.value && referenced(record.value) ? null : record.value,
    set: (value: T | null) => { record.value = value; },
  });
  async function restore(read: (id: string) => Promise<T>) {
    const id = recordId.value;
    if (disposed || !id || record.value) return false;
    const value = await read(id);
    if (disposed || recordId.value !== id || record.value) return false;
    record.value = value;
    return true;
  }
  return { recordId, persistedRecord, restore };
}
