<script setup lang="ts">
import { computed, ref, watch } from "vue";
import type { StateRun } from "../stateTypes";
import {
  extractStateTimeline, suggestTimelineMapping, timelineColor, timelineIdentityFields,
  timelinePaths, timelineSources, timelineStateItemSlots, timelineStatePaths, timelineValue,
  type TimelineMapping, type TimelineMarker,
} from "../stateExecutionTimeline";

const props = defineProps<{ record: StateRun; selected: number; disabled?: boolean }>();
const emit = defineEmits<{ select: [index: number] }>();
const draft = ref<TimelineMapping>(suggestTimelineMapping(props.record));
const applied = ref<TimelineMapping | null>(null);
const svg = ref<SVGSVGElement | null>(null);
let previousMachine = props.record.machine.machine.id;
watch(() => props.record.id, () => {
  if (previousMachine !== props.record.machine.machine.id || !applied.value) {
    draft.value = suggestTimelineMapping(props.record);
    applied.value = null;
  } else draft.value = JSON.parse(JSON.stringify(applied.value));
  previousMachine = props.record.machine.machine.id;
});
const sources = computed(() => timelineSources(props.record));
const source = computed(() => sources.value.find(source => source.key === draft.value.sourceKey));
const clockPaths = computed(() => timelineStatePaths(props.record, "integer"));
const flagPaths = computed(() => timelineStatePaths(props.record, "boolean"));
const itemInputs = computed(() => Object.entries(source.value?.inputSamples || {}).filter(([, value]) => value.type !== "collection"));
const item = computed(() => source.value?.inputSamples[draft.value.itemInput]);
const identityFields = computed(() => item.value?.type === "record" ? timelinePaths(item.value.record || {}).filter(path => {
  const value = timelineValue(item.value?.record, path);
  return value && value.type !== "record" && value.type !== "collection";
}) : []);
const itemTimeFields = computed(() => item.value?.type === "record" ? timelinePaths(item.value.record || {}, "integer") : []);
const activityOutputs = computed(() => timelinePaths(source.value?.outputSamples || {}, "boolean"));
const resourceInputs = computed(() => timelinePaths(source.value?.inputSamples || {}).filter(path => {
  const parts = path.split("."); let value = source.value?.inputSamples[parts[0]];
  for (const part of parts.slice(1)) value = value?.record?.[part];
  return value?.type === "integer" || value?.type === "string" || value?.type === "boolean";
}));
const stateItems = computed(() => timelineStateItemSlots(props.record, item.value));
const changed = computed(() => applied.value && JSON.stringify(applied.value) !== JSON.stringify(draft.value));
const result = computed(() => applied.value ? extractStateTimeline(props.record, applied.value) : null);

function chooseItem() {
  draft.value.identityFields = timelineIdentityFields(props.record, item.value);
  draft.value.stateItemSlots = timelineStateItemSlots(props.record, item.value);
  draft.value.releaseField = itemTimeFields.value.find(field => /release|availableAt/i.test(field)) || "";
  draft.value.deadlineField = itemTimeFields.value.find(field => /deadline|dueAt|dueTime/i.test(field)) || "";
}
function chooseSource() {
  draft.value.activityOutput = activityOutputs.value.find(output => /^(executed|active|performed|worked|ran|busy)$/i.test(output)) ||
    (activityOutputs.value.length === 1 ? activityOutputs.value[0] : "");
  draft.value.itemInput = itemInputs.value.find(([, value]) => value.type === "record")?.[0] || "";
  draft.value.laneInput = "";
  chooseItem();
}
function apply() { applied.value = JSON.parse(JSON.stringify(draft.value)); }

const width = 1100, left = 145, right = 35, top = 62;
const lanes = computed(() => {
  let y = top;
  return (result.value?.lanes || []).map(lane => {
    const value = { ...lane, y, height: lane.tracks * 40 + 18 };
    y += value.height;
    return value;
  });
});
const bottom = computed(() => lanes.value.length ? lanes.value[lanes.value.length - 1].y + lanes.value[lanes.value.length - 1].height : 120);
const legend = computed(() => {
  const items = new Map<string, { key: string; label: string; color: string }>();
  for (const span of result.value?.spans || []) if (!span.idle) items.set(span.itemKey, { key: span.itemKey, label: span.label, color: timelineColor(span.itemKey) });
  return [...items.values()];
});
const chartMarkers = computed(() => {
  const groups = new Map<string, TimelineMarker & { count: number }>();
  for (const marker of result.value?.markers || []) {
    const key = JSON.stringify([marker.kind, marker.time, marker.instanceId, marker.lane]);
    const previous = groups.get(key);
    if (previous) { previous.label += "; " + marker.label; previous.count++; }
    else groups.set(key, { ...marker, id: key, count: 1 });
  }
  return [...groups.values()];
});
const height = computed(() => bottom.value + 100 + Math.ceil(legend.value.length / 4) * 22);
const canDraw = computed(() => result.value && !result.value.errors.length && result.value.lanes.length > 0);
function x(time: number) {
  const start = result.value?.start || 0, duration = (result.value?.end || 0) - start;
  return left + (duration > 0 ? (time - start) / duration : 0) * (width - left - right);
}
function spanY(laneKey: string, track: number) { return (lanes.value.find(lane => lane.key === laneKey)?.y || top) + 10 + track * 40; }
function markerExtent(marker: TimelineMarker) {
  const lane = marker.lane && lanes.value.find(lane => lane.key === marker.lane);
  return lane ? { top: lane.y + 3, bottom: lane.y + lane.height - 4 } : { top: top - 8, bottom: bottom.value };
}
const ticks = computed(() => {
  if (!result.value) return [];
  const { start, end } = result.value, duration = end - start;
  if (duration <= 0) return [start];
  const rough = duration / 10, magnitude = 10 ** Math.floor(Math.log10(rough));
  const step = Math.max(1, Math.ceil(rough / magnitude) * magnitude), values = new Set([start, end]);
  for (let at = Math.ceil(start / step) * step, count = 0; at < end && count < 30; at += step, count++) values.add(at);
  return [...values].sort((a, b) => a - b);
});
function exportSVG() {
  if (!svg.value) return;
  const value = new XMLSerializer().serializeToString(svg.value);
  const url = URL.createObjectURL(new Blob([value], { type: "image/svg+xml;charset=utf-8" }));
  const anchor = document.createElement("a");
  anchor.href = url; anchor.download = `${props.record.scenario.name || props.record.id}-timeline.svg`.replace(/[^a-zA-Z0-9_.-]+/g, "-");
  anchor.click(); setTimeout(() => URL.revokeObjectURL(url), 1000);
}
</script>

<template>
  <section class="state-panel execution-timeline" aria-label="Execution timeline">
    <div class="state-panel-heading timeline-heading">
      <div><h3>Execution timeline</h3><p class="state-help">Draw time and activity from this saved run. Click a bar or marker to inspect its recorded step.</p></div>
      <button type="button" data-readonly-action class="button secondary" :disabled="disabled || !canDraw" @click="exportSVG">Export SVG</button>
    </div>
    <details class="timeline-mapping" :open="!applied && !!draft.clockPath && !!draft.sourceKey && !!draft.itemInput">
      <summary>Timeline mapping</summary>
      <p class="state-help">Review the suggested fields, then draw. Exact component selection includes every occurrence; a call path selects one occurrence.</p>
      <fieldset :disabled="disabled" class="timeline-settings">
        <label>Clock state value<select v-model="draft.clockPath" data-readonly-action aria-label="Timeline clock"><option value="">Choose an integer state value</option><option v-for="path in clockPaths" :key="path">{{ path }}</option></select></label>
        <label>Execution source<select v-model="draft.sourceKey" data-readonly-action aria-label="Timeline execution source" @change="chooseSource"><option value="">Choose recorded execution</option><optgroup label="Exact component · all occurrences"><option v-for="choice in sources.filter(source => source.kind === 'component')" :key="choice.key" :value="choice.key">{{ choice.label }}</option></optgroup><optgroup label="Call path · one occurrence"><option v-for="choice in sources.filter(source => source.kind === 'path')" :key="choice.key" :value="choice.key">{{ choice.label }}</option></optgroup></select></label>
        <label>Activity output · true means active<select v-model="draft.activityOutput" data-readonly-action aria-label="Timeline activity output"><option value="">Choose a Boolean output</option><option v-for="path in activityOutputs" :key="path">{{ path }}</option></select></label>
        <label>Item input<select v-model="draft.itemInput" data-readonly-action aria-label="Timeline item input" @change="chooseItem"><option value="">Choose an execution input</option><option v-for="[name, value] in itemInputs" :key="name" :value="name">{{ name }} · {{ value.type }}</option></select></label>
        <div v-if="item?.type === 'record'" class="timeline-identity"><span>Item identity fields</span><label v-for="field in identityFields" :key="field" class="timeline-check"><input v-model="draft.identityFields" data-readonly-action type="checkbox" :value="field" :aria-label="'Timeline identity ' + field"/>{{ field }}</label></div>
        <label>Resource lanes<select v-model="draft.laneSource" data-readonly-action aria-label="Timeline resource lanes"><option value="instance">State instance</option><option value="input">Execution input value</option></select></label>
        <label v-if="draft.laneSource === 'input'">Resource input<select v-model="draft.laneInput" data-readonly-action aria-label="Timeline resource input"><option value="">Choose a scalar execution input</option><option v-for="path in resourceInputs" :key="path">{{ path }}</option></select></label>
        <label>Time unit label<input v-model="draft.timeUnit" data-readonly-action maxlength="40" aria-label="Timeline time unit"/></label>
        <label>Release field · optional<select v-model="draft.releaseField" data-readonly-action aria-label="Timeline release field"><option value="">None</option><option v-for="field in itemTimeFields" :key="field">{{ field }}</option></select></label>
        <label>Deadline field · optional<select v-model="draft.deadlineField" data-readonly-action aria-label="Timeline deadline field"><option value="">None</option><option v-for="field in itemTimeFields" :key="field">{{ field }}</option></select></label>
        <div v-if="stateItems.length && (draft.releaseField || draft.deadlineField)" class="timeline-identity"><span>Also read item markers from owned state</span><label v-for="slot in stateItems" :key="slot" class="timeline-check"><input v-model="draft.stateItemSlots" data-readonly-action type="checkbox" :value="slot" :aria-label="'Timeline marker slot ' + slot"/>{{ slot }}</label></div>
        <label>Flag marker · optional<select v-model="draft.markerPath" data-readonly-action aria-label="Timeline flag marker"><option value="">None</option><option v-for="path in flagPaths" :key="path">{{ path }}</option></select></label>
        <label v-if="draft.markerPath">Flag label<input v-model="draft.markerLabel" data-readonly-action :placeholder="draft.markerPath" maxlength="80" aria-label="Timeline flag label"/></label>
        <label class="timeline-check"><input v-model="draft.showIdle" data-readonly-action type="checkbox" aria-label="Timeline show idle"/>Show idle when all complete mapped calls are inactive</label>
      </fieldset>
      <button type="button" data-readonly-action class="button primary" :disabled="disabled" @click="apply">Draw timeline</button>
    </details>
    <p v-if="changed" class="state-warning">Mapping changes are pending. Click Draw timeline to update the chart.</p>
    <template v-if="result">
      <ul v-if="result.errors.length" class="timeline-problems" role="alert"><li v-for="error in result.errors" :key="error">{{ error }}</li></ul>
      <template v-else>
        <p class="state-help timeline-scope">{{ result.start }}–{{ result.end }} {{ applied?.timeUnit || 'model units' }} · {{ result.spans.filter(span => !span.idle).length }} recorded activity intervals. Idle means every complete mapped call on that lane reported false. Unclassified intervals remain blank.</p>
        <div v-if="canDraw" class="timeline-scroll">
          <svg ref="svg" xmlns="http://www.w3.org/2000/svg" :width="width" :height="height" :viewBox="`0 0 ${width} ${height}`" role="img" aria-label="Recorded execution Gantt chart" font-family="Arial, sans-serif">
            <title>Execution timeline · {{ record.scenario.name }}</title>
            <desc>Recorded run {{ record.id }}. {{ applied?.timeUnit || 'model units' }}. Bars use the explicitly selected activity output. Idle covers complete inactive mapped calls only.</desc>
            <metadata>{{ JSON.stringify({ run: record.id, machineHash: record.result.machineHash, scenarioHash: record.result.scenarioHash, mapping: applied }) }}</metadata>
            <rect x="0" y="0" :width="width" :height="height" fill="#ffffff"/>
            <text x="18" y="24" fill="#142349" font-size="16" font-weight="700">{{ record.scenario.name }}</text>
            <text x="18" y="43" fill="#52657b" font-size="11">Recorded execution · {{ record.id }}</text>
            <g v-for="lane in lanes" :key="lane.key"><rect :x="left" :y="lane.y" :width="width - left - right" :height="lane.height" fill="#f5f7fb" stroke="#dce3ed"/><text :x="left - 10" :y="lane.y + 28" text-anchor="end" fill="#223653" font-size="12"><title>{{ lane.label }}</title>{{ lane.label.length > 19 ? lane.label.slice(0, 18) + '…' : lane.label }}</text></g>
            <g v-for="tick in ticks" :key="tick"><line :x1="x(tick)" :x2="x(tick)" :y1="top" :y2="bottom + 7" stroke="#dce3ed"/><text :x="x(tick)" :y="bottom + 28" text-anchor="middle" fill="#354b65" font-size="11">{{ tick }}</text></g>
            <g v-for="span in result.spans" :key="span.id" class="timeline-span" :data-idle="span.idle" role="button" tabindex="0" :aria-label="`${span.label}, ${span.start} to ${span.end}, step ${span.stepIndex + 1}`" style="cursor:pointer" @click="emit('select', span.stepIndex)" @keydown.enter.prevent="emit('select', span.stepIndex)" @keydown.space.prevent="emit('select', span.stepIndex)">
              <title>{{ span.label }} · {{ span.start }}–{{ span.end }} · step {{ span.stepIndex + 1 }}{{ span.path ? ' · ' + span.path : '' }}</title>
              <rect :x="x(span.start)" :y="spanY(span.lane, span.track)" :width="Math.max(2, x(span.end) - x(span.start))" height="29" rx="3" :fill="span.idle ? '#e1e6ee' : timelineColor(span.itemKey)" :stroke="selected === span.stepIndex ? '#111827' : '#ffffff'" :stroke-width="selected === span.stepIndex ? 2.5 : 1" :stroke-dasharray="span.idle ? '4 2' : undefined"/>
              <text v-if="x(span.end) - x(span.start) > 38" :x="(x(span.start) + x(span.end)) / 2" :y="spanY(span.lane, span.track) + 19" text-anchor="middle" :fill="span.idle ? '#46576d' : '#ffffff'" font-size="11">{{ span.label.length > Math.floor((x(span.end) - x(span.start)) / 7) ? span.label.slice(0, Math.max(2, Math.floor((x(span.end) - x(span.start)) / 7) - 1)) + '…' : span.label }}</text>
            </g>
            <g v-for="marker in chartMarkers" :key="marker.id" class="timeline-marker" :data-marker-kind="marker.kind" role="button" tabindex="0" :aria-label="`${marker.label} at ${marker.time}, step ${marker.stepIndex + 1}`" style="cursor:pointer" @click="emit('select', marker.stepIndex)" @keydown.enter.prevent="emit('select', marker.stepIndex)" @keydown.space.prevent="emit('select', marker.stepIndex)">
              <title>{{ marker.label }} · {{ marker.time }} · {{ marker.instanceId }}</title>
              <line :x1="x(marker.time)" :x2="x(marker.time)" :y1="markerExtent(marker).top" :y2="markerExtent(marker).bottom" :stroke="marker.kind === 'flag' ? '#c42c39' : marker.kind === 'deadline' ? '#77539f' : '#16806b'" :stroke-width="marker.kind === 'flag' ? 2.5 : 1" :stroke-dasharray="marker.kind === 'flag' ? undefined : '3 3'"/>
              <path v-if="marker.kind === 'release'" :d="`M ${x(marker.time) - 4} ${markerExtent(marker).bottom} L ${x(marker.time) + 4} ${markerExtent(marker).bottom} L ${x(marker.time)} ${markerExtent(marker).bottom - 7} Z`" fill="#16806b"/>
              <path v-else-if="marker.kind === 'deadline'" :d="`M ${x(marker.time) - 4} ${markerExtent(marker).top} L ${x(marker.time) + 4} ${markerExtent(marker).top} L ${x(marker.time)} ${markerExtent(marker).top + 7} Z`" fill="#77539f"/>
              <path v-else :d="`M ${x(marker.time)} ${top - 17} l 5 5 l -5 5 l -5 -5 Z`" fill="#c42c39"/>
              <text v-if="marker.count > 1" :x="x(marker.time) + 6" :y="marker.kind === 'release' ? markerExtent(marker).bottom - 3 : markerExtent(marker).top + 11" fill="#354b65" font-size="10">{{ marker.count }}</text>
            </g>
            <line :x1="left" :x2="width - right" :y1="bottom + 7" :y2="bottom + 7" stroke="#354b65"/>
            <text :x="width - right" :y="bottom + 47" text-anchor="end" fill="#52657b" font-size="11">{{ applied?.timeUnit || 'model units' }}</text>
            <text v-if="applied?.releaseField" :x="left" :y="bottom + 52" fill="#16806b" font-size="11">▲ Release</text><text v-if="applied?.deadlineField" :x="left + 100" :y="bottom + 52" fill="#77539f" font-size="11">▼ Deadline</text><text v-if="applied?.markerPath" :x="left + 210" :y="bottom + 52" fill="#c42c39" font-size="11">◆ {{ applied?.markerLabel || applied?.markerPath }}</text><text v-if="applied?.showIdle" :x="left + 420" :y="bottom + 52" fill="#52657b" font-size="11">Gray: mapped idle</text>
            <g v-for="(entry, index) in legend" :key="entry.key"><rect :x="left + (index % 4) * 230" :y="bottom + 69 + Math.floor(index / 4) * 22" width="12" height="12" rx="2" :fill="entry.color"/><text :x="left + 18 + (index % 4) * 230" :y="bottom + 79 + Math.floor(index / 4) * 22" fill="#354b65" font-size="11"><title>{{ entry.label }}</title>{{ entry.label.length > 29 ? entry.label.slice(0, 28) + '…' : entry.label }}</text></g>
          </svg>
        </div>
        <p v-else class="state-help">No complete advancing activity intervals are available for this mapping.</p>
        <details v-if="result.warnings.length" class="timeline-warnings" open><summary>{{ result.warnings.length }} mapping or evidence notices</summary><ul><li v-for="warning in result.warnings" :key="warning">{{ warning }}</li></ul></details>
      </template>
    </template>
  </section>
</template>

<style scoped>
.execution-timeline{min-width:0}.timeline-heading{align-items:flex-start}.timeline-heading h3{margin:0}.timeline-heading p{margin-bottom:0}.timeline-mapping{margin:14px 0;padding:12px;border:1px solid #d6dfeb;border-radius:7px;background:#f8fafc}.timeline-mapping summary{font-weight:600;cursor:pointer}.timeline-settings{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:12px;border:0;padding:12px 0;margin:0;min-width:0}.timeline-settings>label{display:grid;gap:6px;min-width:0;font-size:12px;color:#30435f}.timeline-settings select,.timeline-settings input:not([type=checkbox]){box-sizing:border-box;min-width:0;width:100%;padding:8px;border:1px solid #bdcbdc;border-radius:5px;background:white;color:#233953;font:inherit}.timeline-identity{grid-column:1/-1;display:flex;align-items:center;flex-wrap:wrap;gap:10px;font-size:12px}.timeline-identity>span{font-weight:600}.timeline-settings .timeline-check,.timeline-check{display:flex;align-items:center;gap:6px;font-size:12px}.timeline-check input{margin:0}.timeline-scroll{max-width:100%;overflow:auto;border:1px solid #dce3ed;border-radius:7px;background:white}.timeline-scroll svg{display:block;max-width:none}.timeline-scope{line-height:1.6}.timeline-warnings{padding:12px;margin-top:12px;background:#fff7e8;border:1px solid #e7c584;border-radius:6px;font-size:12px;color:#725024}.timeline-warnings ul,.timeline-problems{padding-left:22px;line-height:1.7}.timeline-problems{color:#a42d37;font-size:12px}.timeline-scroll g[role=button]:focus{outline:none}.timeline-scroll g[role=button]:focus rect{stroke:#111827;stroke-width:3}@media(max-width:650px){.timeline-settings{grid-template-columns:1fr}.timeline-heading{flex-wrap:wrap}.timeline-identity{align-items:flex-start}}
</style>
