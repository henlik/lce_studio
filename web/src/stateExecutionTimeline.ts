import type { BehaviorEvent, TypedValue } from "./behaviorTypes";
import type { DataTypeRef } from "./dataTypes";
import type { StateRun, StateStepResult } from "./stateTypes";

export interface TimelineMapping {
  clockPath: string;
  sourceKey: string;
  activityOutput: string;
  itemInput: string;
  identityFields: string[];
  laneSource: "instance" | "input";
  laneInput: string;
  markerPath: string;
  markerLabel: string;
  releaseField: string;
  deadlineField: string;
  stateItemSlots: string[];
  timeUnit: string;
  showIdle: boolean;
}

export interface TimelineSource {
  key: string;
  label: string;
  kind: "component" | "path";
  inputSamples: Record<string, TypedValue>;
  outputSamples: Record<string, TypedValue>;
}

export interface TimelineSpan {
  id: string;
  stepIndex: number;
  instanceId: string;
  lane: string;
  laneLabel: string;
  track: number;
  start: number;
  end: number;
  itemKey: string;
  label: string;
  idle: boolean;
  path?: string;
}

export interface TimelineMarker {
  id: string;
  kind: "release" | "deadline" | "flag";
  time: number;
  label: string;
  instanceId: string;
  stepIndex: number;
  lane?: string;
}

export interface TimelineResult {
  spans: TimelineSpan[];
  markers: TimelineMarker[];
  lanes: { key: string; label: string; tracks: number }[];
  start: number;
  end: number;
  errors: string[];
  warnings: string[];
  omittedSteps: number;
}

interface RecordedCall {
  enter: BehaviorEvent;
  exit: BehaviorEvent;
}

const componentKey = (event: BehaviorEvent) => event.component
  ? JSON.stringify(["component", event.component.packageId, event.component.version, event.component.digest])
  : "";
const pathKey = (path: string) => JSON.stringify(["path", path]);
const sameRef = (left?: DataTypeRef, right?: DataTypeRef) => !!left && !!right &&
  left.contractId === right.contractId && left.version === right.version &&
  left.digest === right.digest && left.record === right.record;
const validRef = (value?: DataTypeRef) => !!value && !!value.contractId && !!value.version &&
  !!value.record && /^[a-f0-9]{64}$/i.test(value.digest);

function calls(step: StateStepResult) {
  const open = new Map<string, BehaviorEvent>();
  const complete: RecordedCall[] = [];
  const incomplete: BehaviorEvent[] = [];
  for (const event of step.decision?.events || []) {
    if (event.kind === "component_enter") {
      const previous = open.get(event.path);
      if (previous) incomplete.push(previous);
      open.set(event.path, event);
    } else if (event.kind === "component_exit") {
      const enter = open.get(event.path);
      if (enter && componentKey(enter) === componentKey(event) && event.sequence > enter.sequence) {
        complete.push({ enter, exit: event });
        open.delete(event.path);
      } else incomplete.push(event);
    }
  }
  incomplete.push(...open.values());
  return { complete, incomplete };
}

function matches(event: BehaviorEvent, key: string) {
  return key === componentKey(event) || key === pathKey(event.path);
}

/** Read a selected path without coercing the nominal typed value. */
export function timelineValue(values: Record<string, TypedValue> | undefined, path: string): TypedValue | undefined {
  if (!path || !values) return undefined;
  const [head, ...tail] = path.split(".");
  let value: TypedValue | undefined = values[head];
  for (const field of tail) {
    if (value?.type !== "record") return undefined;
    value = value.record?.[field];
  }
  return value;
}

function scalar(value?: TypedValue): string | number | boolean | undefined {
  if (value?.type === "string" && typeof value.string === "string") return value.string;
  if (value?.type === "boolean" && typeof value.boolean === "boolean") return value.boolean;
  if (value?.type === "integer" && Number.isSafeInteger(value.integer)) return value.integer;
  return undefined;
}

function time(value?: TypedValue): number | undefined {
  return value?.type === "integer" && Number.isSafeInteger(value.integer) && value.integer! >= 0
    ? value.integer : undefined;
}

export function timelinePaths(values: Record<string, TypedValue>, type?: TypedValue["type"]): string[] {
  const result: string[] = [];
  function visit(map: Record<string, TypedValue>, prefix = "") {
    for (const [name, value] of Object.entries(map)) {
      const path = prefix + name;
      if (!type || value.type === type) result.push(path);
      if (value.type === "record" && value.record) visit(value.record, path + ".");
    }
  }
  visit(values);
  return result.sort();
}

function stateSamples(record: StateRun) {
  const samples: Record<string, TypedValue> = Object.create(null);
  for (const step of record.result.steps) Object.assign(samples, step.before, step.after);
  return samples;
}

export function timelineSources(record: StateRun): TimelineSource[] {
  const names = new Map<string, string>();
  for (const command of record.machine.machine.commands) {
    for (const lock of command.decision.packages) {
      names.set(JSON.stringify(["component", lock.package.id, lock.package.version, lock.digest]), lock.package.name);
    }
  }
  const sources = new Map<string, TimelineSource>();
  for (const step of record.result.steps) {
    for (const call of calls(step).complete) {
      for (const kind of ["component", "path"] as const) {
        const key = kind === "component" ? componentKey(call.enter) : pathKey(call.enter.path);
        if (!key) continue;
        let source = sources.get(key);
        if (!source) {
          const ref = call.enter.component;
          source = {
            key, kind,
            label: kind === "path" ? call.enter.path :
              `${names.get(key) || ref?.packageId} · ${ref?.packageId} @ ${ref?.version} · ${ref?.digest.slice(0, 8)}`,
            inputSamples: Object.create(null), outputSamples: Object.create(null),
          };
          sources.set(key, source);
        }
        Object.assign(source.inputSamples, call.enter.inputs);
        Object.assign(source.outputSamples, call.exit.outputs);
      }
    }
  }
  return [...sources.values()].sort((a, b) => a.kind.localeCompare(b.kind) || a.label.localeCompare(b.label));
}

export function timelineStatePaths(record: StateRun, type: TypedValue["type"]) {
  return timelinePaths(stateSamples(record), type);
}

export function timelineIdentityFields(record: StateRun, sample?: TypedValue): string[] {
  if (sample?.type !== "record" || !sample.record) return [];
  const fields = Object.keys(sample.record).filter(field => scalar(sample.record?.[field]) !== undefined);
  const locks = [...record.machine.machine.dataContracts,
    ...record.machine.machine.commands.flatMap(command => command.decision.packages.flatMap(lock => lock.package.dataContracts || []))];
  const contract = locks.find(lock => sample.recordRef && lock.contract.id === sample.recordRef.contractId &&
    lock.contract.version === sample.recordRef.version && lock.digest === sample.recordRef.digest);
  const entity = contract?.contract.entities.find(entity => entity.record === sample.recordRef?.record &&
    entity.primaryKey.length && entity.primaryKey.every(field => fields.includes(field)));
  if (entity) return [...entity.primaryKey];
  const identifiers = fields.filter(field => /(^id$|id$|key$|number$)/i.test(field));
  return identifiers.length ? identifiers : fields.slice(0, 1);
}

export function timelineStateItemSlots(record: StateRun, sample?: TypedValue): string[] {
  if (sample?.type !== "record") return [];
  return Object.entries(stateSamples(record))
    .filter(([, value]) => (value.type === "record" || value.type === "collection") && sameRef(value.recordRef, sample.recordRef))
    .map(([name]) => name).sort();
}

/** Suggestions are presentation settings only; the view requires explicit Apply. */
export function suggestTimelineMapping(record: StateRun): TimelineMapping {
  const clocks = timelineStatePaths(record, "integer").map(path => {
    let advances = 0, invalid = false;
    for (const step of record.result.steps) {
      const before = time(timelineValue(step.before, path)), after = time(timelineValue(step.after, path));
      if (before === undefined || after === undefined || after < before) invalid = true;
      else if (after > before) advances++;
    }
    return { path, advances: invalid ? 0 : advances };
  }).sort((a, b) => b.advances - a.advances);
  const clockPath = clocks[0]?.advances && clocks[0].advances > (clocks[1]?.advances || 0) ? clocks[0].path : "";
  const candidates = timelineSources(record).filter(source => source.kind === "component").flatMap(source =>
    timelinePaths(source.outputSamples, "boolean").map(output => ({
      source, output, rank: /^(executed|active|performed|worked|ran|busy)$/i.test(output) ? 2 : 1,
    }))).sort((a, b) => b.rank - a.rank);
  const candidate = candidates[0]?.rank === 2 &&
    (candidates.length === 1 || candidates[0].rank > candidates[1].rank) ? candidates[0] : undefined;
  const itemInput = candidate ? Object.entries(candidate.source.inputSamples).find(([, value]) => value.type === "record")?.[0] || "" : "";
  const item = candidate?.source.inputSamples[itemInput];
  const integerFields = item?.type === "record" ? timelinePaths(item.record || {}, "integer") : [];
  const booleanPaths = timelineStatePaths(record, "boolean");
  return {
    clockPath, sourceKey: candidate?.source.key || "", activityOutput: candidate?.output || "", itemInput,
    identityFields: timelineIdentityFields(record, item), laneSource: "instance", laneInput: "",
    markerPath: booleanPaths.length === 1 ? booleanPaths[0] : "", markerLabel: "",
    releaseField: integerFields.find(field => /release|availableAt/i.test(field)) || "",
    deadlineField: integerFields.find(field => /deadline|dueAt|dueTime/i.test(field)) || "",
    stateItemSlots: timelineStateItemSlots(record, item), timeUnit: "model units", showIdle: true,
  };
}

function itemIdentity(value: TypedValue | undefined, fields: string[]) {
  if (!value) return undefined;
  if (value.type !== "record") {
    const simple = scalar(value);
    return simple === undefined ? undefined : { key: JSON.stringify([value.type, simple]), label: simple === "" ? '""' : String(simple) };
  }
  if (!validRef(value.recordRef) || !fields.length) return undefined;
  const values = fields.map(field => timelineValue(value.record, field));
  const scalars = values.map(scalar);
  if (scalars.some(value => value === undefined)) return undefined;
  return {
    key: JSON.stringify([value.recordRef!.contractId, value.recordRef!.version,
      value.recordRef!.digest, value.recordRef!.record,
      ...values.map((value, index) => [fields[index], value!.type, scalars[index]])]),
    label: scalars.map(value => value === "" ? '""' : String(value)).join(" · "),
  };
}

export function extractStateTimeline(record: StateRun, mapping: TimelineMapping): TimelineResult {
  const result: TimelineResult = { spans: [], markers: [], lanes: [], start: 0, end: 0, errors: [], warnings: [], omittedSteps: 0 };
  const source = timelineSources(record).find(source => source.key === mapping.sourceKey);
  if (!mapping.clockPath || timelineValue(stateSamples(record), mapping.clockPath)?.type !== "integer")
    result.errors.push("Choose an integer state value for the clock.");
  if (!source) result.errors.push("Choose an execution source present in this recorded run.");
  if (!mapping.activityOutput || !source || timelineValue(source.outputSamples, mapping.activityOutput)?.type !== "boolean")
    result.errors.push("Choose a Boolean activity output from the execution source.");
  const sample = source?.inputSamples[mapping.itemInput];
  if (!sample || !itemIdentity(sample, mapping.identityFields)) result.errors.push("Choose an item input and valid identity fields.");
  if (mapping.laneSource === "input" && scalar(timelineValue(source?.inputSamples, mapping.laneInput)) === undefined)
    result.errors.push("Choose a scalar execution input for resource lanes.");
  if (mapping.markerPath && timelineValue(stateSamples(record), mapping.markerPath)?.type !== "boolean")
    result.errors.push("The flag marker must reference a Boolean state value.");
  for (const [label, field] of [["Release", mapping.releaseField], ["Deadline", mapping.deadlineField]]) {
    if (field && (sample?.type !== "record" || timelineValue(sample.record, field)?.type !== "integer"))
      result.errors.push(`${label} markers require an integer field of the item record.`);
  }
  for (const slot of mapping.stateItemSlots) {
    if (!timelineStateItemSlots(record, sample).includes(slot)) result.errors.push(`Item marker slot ${slot} has a different or unavailable record identity.`);
  }
  if (result.errors.length) return result;
  const markerIDs = new Set<string>();
  const observedLanes = new Map<string, string>();
  const warn = (step: StateStepResult, message: string) => result.warnings.push(`Step ${step.index + 1}: ${message}`);
  let first: number | undefined, last: number | undefined;
  function itemMarkers(value: TypedValue, step: StateStepResult, lane?: string) {
    if (value.type !== "record" || !sameRef(value.recordRef, sample?.recordRef)) return;
    const identity = itemIdentity(value, mapping.identityFields);
    if (!identity) return;
    for (const [kind, field] of [["release", mapping.releaseField], ["deadline", mapping.deadlineField]] as const) {
      if (!field) continue;
      const at = time(timelineValue(value.record, field));
      if (at === undefined) { warn(step, `${kind} field ${field} is not a nonnegative safe integer.`); continue; }
      const id = JSON.stringify([kind, step.instanceId, identity.key, at]);
      if (markerIDs.has(id)) continue;
      markerIDs.add(id);
      result.markers.push({ id, kind, time: at, label: `${identity.label} ${kind}`, instanceId: step.instanceId, stepIndex: step.index, lane });
    }
  }
  for (const step of record.result.steps) {
    const before = time(timelineValue(step.before, mapping.clockPath)), after = time(timelineValue(step.after, mapping.clockPath));
    if (before === undefined || after === undefined || after < before) {
      warn(step, "clock values must be nonnegative safe integers and must not move backwards."); result.omittedSteps++; continue;
    }
    if (first === undefined || before < first) first = before;
    if (last === undefined || after > last) last = after;
    if (mapping.markerPath) {
      const oldFlag = timelineValue(step.before, mapping.markerPath), newFlag = timelineValue(step.after, mapping.markerPath);
      if (oldFlag?.type !== "boolean" || typeof oldFlag.boolean !== "boolean" || newFlag?.type !== "boolean" || typeof newFlag.boolean !== "boolean") {
        warn(step, "flag marker value is missing or is not Boolean.");
      } else if (newFlag.boolean && (!oldFlag.boolean || before === first)) {
        const id = JSON.stringify(["flag", step.instanceId, mapping.markerPath, after]);
        if (!markerIDs.has(id)) {
          markerIDs.add(id);
          result.markers.push({ id, kind: "flag", time: oldFlag.boolean ? before : after,
            label: mapping.markerLabel.trim() || mapping.markerPath, instanceId: step.instanceId, stepIndex: step.index });
        }
      }
    }
    for (const slot of mapping.stateItemSlots) {
      const initial = step.before[slot], final = step.after[slot];
      for (const value of [initial, final]) {
        const lane = mapping.laneSource === "instance" ? "instance:" + step.instanceId : undefined;
        if (value?.type === "collection") {
          if (!sameRef(value.recordRef, sample?.recordRef) || !Array.isArray(value.collection)) {
            warn(step, `item marker collection ${slot} has an incompatible type.`);
            continue;
          }
          for (const entry of value.collection) itemMarkers(entry, step, lane);
        } else if (value) itemMarkers(value, step, lane);
      }
    }
    if (after === before) { result.omittedSteps++; continue; }
    if (step.kind !== "command" || step.status !== "committed" || step.receipt?.accepted !== true) {
      warn(step, "time advanced without a committed accepted command; interval left unclassified."); result.omittedSteps++; continue;
    }
    const recorded = calls(step);
    const selected = recorded.complete.filter(call => matches(call.enter, mapping.sourceKey));
    const unmatched = recorded.incomplete.some(event => matches(event, mapping.sourceKey));
    if (!selected.length || unmatched) {
      warn(step, "complete execution evidence is unavailable; interval left unclassified."); result.omittedSteps++; continue;
    }
    const byLane = new Map<string, { label: string; valid: boolean; active: number }>();
    let invalid = false;
    for (const call of selected) {
      const flag = timelineValue(call.exit.outputs, mapping.activityOutput);
      const item = call.enter.inputs?.[mapping.itemInput], identity = itemIdentity(item, mapping.identityFields);
      const resource = mapping.laneSource === "input" ? timelineValue(call.enter.inputs, mapping.laneInput) : undefined;
      const resourceValue = scalar(resource);
      if (flag?.type !== "boolean" || typeof flag.boolean !== "boolean" || !identity ||
        (sample?.type === "record" && !sameRef(item?.recordRef, sample.recordRef)) ||
        (mapping.laneSource === "input" && resourceValue === undefined)) {
        invalid = true; warn(step, `execution ${call.enter.path} has missing or incompatible mapped values; idle cannot be inferred.`); continue;
      }
      const lane = mapping.laneSource === "instance" ? "instance:" + step.instanceId : JSON.stringify(["resource", resource?.type, resourceValue]);
      const laneLabel = mapping.laneSource === "instance" ?
        record.scenario.instances.find(instance => instance.id === step.instanceId)?.name || step.instanceId : resourceValue === "" ? '""' : String(resourceValue);
      const status = byLane.get(lane) || { label: laneLabel, valid: true, active: 0 };
      byLane.set(lane, status);
      observedLanes.set(lane, laneLabel);
      if (item) itemMarkers(item, step, lane);
      if (!flag.boolean) continue;
      status.active++;
      result.spans.push({ id: `${step.index}:${call.enter.path}`, stepIndex: step.index, instanceId: step.instanceId,
        lane, laneLabel, track: 0, start: before, end: after, itemKey: identity.key, label: identity.label, idle: false, path: call.enter.path });
    }
    if (invalid) result.omittedSteps++;
    if (mapping.showIdle && !invalid) {
      for (const [lane, status] of byLane) if (!status.active) {
        result.spans.push({ id: `${step.index}:idle:${lane}`, stepIndex: step.index, instanceId: step.instanceId,
          lane, laneLabel: status.label, track: 0, start: before, end: after, itemKey: "idle", label: "Idle", idle: true });
      }
    }
  }
  result.start = first ?? 0; result.end = last ?? 0;
  result.markers = result.markers.filter(marker => marker.time >= result.start && marker.time <= result.end);
  const lanes = new Map<string, { key: string; label: string; ends: number[] }>(
    [...observedLanes].map(([key, label]) => [key, { key, label, ends: [] }]),
  );
  for (const span of [...result.spans].sort((a, b) => a.start - b.start || a.end - b.end || a.id.localeCompare(b.id))) {
    const lane = lanes.get(span.lane) || { key: span.lane, label: span.laneLabel, ends: [] };
    lanes.set(span.lane, lane);
    let track = lane.ends.findIndex(end => end <= span.start);
    if (track < 0) track = lane.ends.length;
    lane.ends[track] = span.end; span.track = track;
  }
  for (const lane of lanes.values()) {
    result.lanes.push({ key: lane.key, label: lane.label, tracks: Math.max(1, lane.ends.length) });
    if (lane.ends.length > 1) result.warnings.push(`Lane ${lane.label} contains overlapping activities; separate tracks show the overlap.`);
  }
  result.warnings = [...new Set(result.warnings)];
  return result;
}

export function timelineColor(identity: string) {
  const palette = ["#235ea5", "#b56a00", "#6252a5", "#137c75", "#a14468", "#4f7334", "#5c627e", "#8c572e"];
  let hash = 2166136261;
  for (const character of identity) hash = Math.imul(hash ^ character.charCodeAt(0), 16777619);
  return palette[(hash >>> 0) % palette.length];
}
