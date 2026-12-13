<script setup lang="ts">
import { computed } from "vue";
import { valueText, type TypedValue } from "../behaviorTypes";
const props = defineProps<{ value: TypedValue; label?: string }>();
const rows = computed(() => props.value.type === "collection" ? props.value.collection || [] : []);
const fields = computed(() => {
  const names = new Set(rows.value.flatMap(row => Object.keys(row.record || {})));
  return [...names].sort((a, b) => {
    const rank = (name: string) => /^(taskId|id)$/.test(name) ? 0 : name === "jobNumber" ? 1 : 2;
    return rank(a) - rank(b) || a.localeCompare(b);
  });
});
const text = (value?: TypedValue) => value?.type === "string" && value.string !== undefined
  ? value.string === "" ? '""' : value.string : valueText(value);
</script>
<template>
  <div class="record-collection-view">
    <p v-if="!rows.length" class="collection-empty">0 records</p>
    <div v-else class="record-collection-scroll" tabindex="0" :aria-label="(label || 'Record collection') + ' table'">
      <table :aria-label="label || 'Record collection'">
        <thead><tr><th scope="col">#</th><th v-for="field in fields" :key="field" scope="col">{{ field }}</th></tr></thead>
        <tbody><tr v-for="(row, index) in rows" :key="index"><th scope="row">{{ index + 1 }}</th><td v-for="field in fields" :key="field">{{ text(row.record?.[field]) }}</td></tr></tbody>
      </table>
    </div>
  </div>
</template>
<style scoped>
.record-collection-view{min-width:0;max-width:100%;font-family:inherit;font-size:12px;white-space:normal}.record-collection-scroll{max-width:100%;overflow:auto;border:1px solid #d9e1ed;border-radius:5px}.record-collection-scroll:focus-visible{outline:2px solid #101f64;outline-offset:2px}table{border-collapse:collapse;min-width:100%;text-align:left;background:white}th,td{padding:7px 10px;border-bottom:1px solid #e4e9f1;vertical-align:top;white-space:normal;overflow-wrap:anywhere;min-width:70px;max-width:220px}th{font-weight:600;color:#25385b;background:#f3f6fb}tbody th{min-width:25px}td{font-family:monospace;color:#30445f}.collection-empty{margin:4px 0;color:#64758b}
</style>
