import test from "node:test";
import assert from "node:assert/strict";
import {
  extractStateTimeline, suggestTimelineMapping, timelineSources,
  type TimelineMapping,
} from "../src/stateExecutionTimeline.ts";
import type { BehaviorEvent, TypedValue } from "../src/behaviorTypes.ts";
import type { StateRun, StateStepResult } from "../src/stateTypes.ts";

const integer = (integer: number): TypedValue => ({ type: "integer", integer });
const boolean = (boolean: boolean): TypedValue => ({ type: "boolean", boolean });
const string = (string: string): TypedValue => ({ type: "string", string });
const reference = { contractId: "test.work", version: "1.0.0", digest: "b".repeat(64), record: "Job" };
const component = { packageId: "test.consume-work", version: "1.0.0", digest: "a".repeat(64) };

function job(taskId: "A" | "B", at: number, remainingTime: number): TypedValue {
  const period = taskId === "A" ? 4 : 6, releaseTime = Math.floor(at / period) * period;
  return { type: "record", recordRef: { ...reference }, record: {
    taskId: string(taskId), jobNumber: integer(Math.floor(at / period) + 1),
    releaseTime: integer(releaseTime), absoluteDeadline: integer(releaseTime + period),
    remainingTime: integer(remainingTime), period: integer(period),
  } };
}

function fixture(): StateRun {
  // Independently supplied execution witness: A, BBB, A, idle, BB, A, B, idle, idle.
  const selected = ["A", "B", "B", "B", "A", "", "B", "B", "A", "B", "", ""];
  const remainingA = [1, 0, 0, 0, 1, 0, 0, 0, 1, 0, 0, 0, 1];
  const remainingB = [3, 3, 2, 1, 0, 0, 3, 2, 1, 1, 0, 0, 3];
  const state = (at: number) => ({ now: integer(at), jobA: job("A", at, remainingA[at]),
    jobB: job("B", at, remainingB[at]), nextReleaseA: integer((Math.floor(at / 4) + 1) * 4),
    nextReleaseB: integer((Math.floor(at / 6) + 1) * 6), deadlineMiss: boolean(false) });
  const steps = selected.map((active, index) => {
    const before = state(index), after = state(index + 1);
    const events: BehaviorEvent[] = [];
    for (const [task, value] of [["A", before.jobA], ["B", before.jobB]] as const) {
      const path = "$/consume" + task;
      events.push({ sequence: events.length + 1, kind: "component_enter", path, component: { ...component }, inputs: { job: value } });
      events.push({ sequence: events.length + 1, kind: "component_exit", path, component: { ...component }, outputs: { executed: boolean(active === task) } });
    }
    // A release candidate is eagerly constructed even when it is unused.
    const factory = { packageId: "test.create-candidate", version: "1.0.0", digest: "c".repeat(64) };
    events.push({ sequence: 5, kind: "component_enter", path: "$/candidate", component: factory, inputs: { previousJob: before.jobA } });
    events.push({ sequence: 6, kind: "component_exit", path: "$/candidate", component: factory, outputs: { newJob: job("A", 100, 1) } });
    return { index, kind: "command", instanceId: "instance1", commandId: "tick" + (index + 1),
      status: "committed", replyLost: false, faultApplied: false, message: "", beforeRevision: index, afterRevision: index + 1,
      before, after, receipt: { commandId: "tick" + (index + 1), requestHash: "request", command: "tick", accepted: true,
        revision: index + 1, outputs: {}, effectIds: [] },
      decision: { engineVersion: "test", bundleHash: "bundle", root: component, outputs: {}, operations: 1, invocations: 3, events },
    } satisfies StateStepResult;
  });
  return {
    id: "run-twelve", createdAt: "2026-11-22T12:00:00Z",
    machine: { digest: "machine", machine: { schemaVersion: 1, id: "test.owner", version: "1.0.0", name: "Work owner",
      description: "", author: "test", license: "MIT", state: [], effects: [],
      dataContracts: [{ digest: reference.digest, contract: { schemaVersion: 1, id: reference.contractId, version: reference.version,
        name: "Work records", description: "", author: "test", license: "MIT", records: [], relationships: [],
        entities: [{ name: "Work", record: "Job", primaryKey: ["taskId", "jobNumber"], uniqueKeys: [], position: { x: 0, y: 0 } }] } }],
      commands: [{ name: "tick", inputs: [], outputs: [], bindings: {}, acceptedOutput: "accepted", writes: {}, results: {}, effects: [],
        decision: { schemaVersion: 1, root: component, packages: [{ digest: component.digest, package: {
          schemaVersion: 3, id: component.packageId, version: component.version, name: "Consume work", description: "", author: "test", license: "MIT",
          kernel: "composite", capabilities: ["design", "evaluate"], config: {},
          behavior: { inputs: [], outputs: [], nodes: [], bindings: {} },
        } }] } }],
    } },
    scenario: { schemaVersion: 1, name: "Twelve units", instances: [{ id: "instance1", name: "CPU 1", initial: {} }], steps: [], expected: [] },
    result: { engineVersion: "test", machineHash: "machine", scenarioHash: "scenario", operations: 12, invocations: 36,
      instances: [], steps, verified: true, passed: true, expectations: [] },
  } as StateRun;
}

test("twelve-unit witness draws nine executed intervals, three idle intervals and preemption without mutating evidence", () => {
  const record = fixture(), original = structuredClone(record), mapping = suggestTimelineMapping(record);
  assert.equal(mapping.clockPath, "now");
  assert.equal(mapping.activityOutput, "executed");
  assert.deepEqual(mapping.identityFields, ["taskId", "jobNumber"]);
  assert.deepEqual(mapping.stateItemSlots, ["jobA", "jobB"]);
  const result = extractStateTimeline(record, mapping);
  assert.deepEqual(result.errors, []); assert.deepEqual(result.warnings, []);
  assert.equal(result.start, 0); assert.equal(result.end, 12);
  assert.equal(result.spans.filter(span => !span.idle).length, 9);
  assert.deepEqual(result.spans.filter(span => span.idle).map(span => [span.start, span.end]), [[5, 6], [10, 11], [11, 12]]);
  const b2 = result.spans.filter(span => span.label === "B · 2");
  assert.deepEqual(b2.map(span => [span.start, span.end]), [[6, 7], [7, 8], [9, 10]]);
  assert.equal(new Set(b2.map(span => span.itemKey)).size, 1, "remaining work is not part of identity");
  assert.equal(result.spans.find(span => span.start === 8)?.label, "A · 3");
  assert.ok(result.markers.some(marker => marker.kind === "release" && marker.time === 12 && marker.label.startsWith("A · 4")));
  assert.ok(result.markers.some(marker => marker.kind === "release" && marker.time === 12 && marker.label.startsWith("B · 3")));
  assert.ok(result.markers.every(marker => marker.time <= 12), "future deadlines do not extend observed time");
  assert.ok(!result.spans.some(span => span.label.includes("26")), "eager release candidates are not execution");
  assert.deepEqual(record, original);
});

test("collection-based runtime state preserves final releases and exact job identities", () => {
  const record = fixture();
  for (const step of record.result.steps) {
    for (const values of [step.before, step.after]) {
      values.runtimeTasks = { type: 'collection', recordRef: { ...reference }, collection: [values.jobA, values.jobB] };
      delete values.jobA;
      delete values.jobB;
    }
    step.decision!.traceMode = 'calls';
    // A compact profile retains these execution calls without primitive events.
  }
  const original = structuredClone(record), mapping = suggestTimelineMapping(record);
  assert.deepEqual(mapping.stateItemSlots, ['runtimeTasks']);
  const result = extractStateTimeline(record, mapping);
  assert.deepEqual(result.errors, []);
  assert.deepEqual(result.warnings, []);
  assert.equal(result.spans.filter(span => !span.idle).length, 9);
  assert.ok(result.markers.some(marker => marker.kind === 'release' && marker.time === 12 && marker.label.startsWith('A · 4')));
  assert.ok(result.markers.some(marker => marker.kind === 'release' && marker.time === 12 && marker.label.startsWith('B · 3')));
  assert.deepEqual(record, original);
  record.result.steps[0].after.runtimeTasks.recordRef = { ...reference, digest: 'd'.repeat(64) };
  const incompatible = extractStateTimeline(record, mapping);
  assert.ok(incompatible.warnings.some(message => message.includes('incompatible type')));
});

test("missing or malformed activity evidence leaves a gap rather than claiming idle", () => {
  for (const mutate of [
    (step: StateStepResult) => { step.decision!.events = step.decision!.events.filter(event => !(event.path === "$/consumeA" && event.kind === "component_exit")); },
    (step: StateStepResult) => { step.decision!.events.find(event => event.path === "$/consumeA" && event.kind === "component_exit")!.outputs = { executed: string("false") }; },
    (step: StateStepResult) => { delete step.decision!.events.find(event => event.path === "$/consumeA" && event.kind === "component_exit")!.outputs!.executed; },
  ]) {
    const record = fixture(), mapping = suggestTimelineMapping(record);
    mutate(record.result.steps[5]);
    const result = extractStateTimeline(record, mapping);
    assert.ok(result.warnings.some(warning => warning.startsWith("Step 6:")));
    assert.ok(!result.spans.some(span => span.stepIndex === 5), "unclassified idle interval must remain blank");
  }
});

test("denials, replays and nonadvancing steps do not invent work; flag changes remain marked", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  record.result.steps = record.result.steps.slice(0, 6);
  const sixth = record.result.steps[5];
  sixth.after.deadlineMiss = boolean(true);
  const denied = structuredClone(sixth);
  Object.assign(denied, { index: 6, status: "denied", beforeRevision: 6, afterRevision: 6,
    before: structuredClone(sixth.after), after: structuredClone(sixth.after) });
  denied.receipt!.accepted = false;
  const replay = structuredClone(denied); replay.index = 7; replay.status = "replayed"; replay.receipt!.accepted = true;
  record.result.steps.push(denied, replay);
  const result = extractStateTimeline(record, mapping);
  assert.equal(result.end, 6);
  assert.ok(result.spans.every(span => span.stepIndex < 6));
  assert.deepEqual(result.markers.filter(marker => marker.kind === "flag").map(marker => marker.time), [6]);
  assert.equal(result.omittedSteps, 2);
});

test("a status claiming denial or replay while time advances remains unclassified", () => {
  for (const status of ["denied", "replayed", "rolled_back", "revision_conflict"]) {
    const record = fixture(), mapping = suggestTimelineMapping(record);
    record.result.steps[0].status = status;
    const result = extractStateTimeline(record, mapping);
    assert.ok(!result.spans.some(span => span.stepIndex === 0));
    assert.ok(result.warnings.some(warning => warning.includes("without a committed accepted command")));
  }
});

test("invalid clock mappings, identity fields, resource paths and marker fields are explicit errors", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  for (const change of [
    { clockPath: "deadlineMiss" }, { sourceKey: "missing" }, { activityOutput: "unknown" },
    { identityFields: [] }, { identityFields: ["unknown"] }, { itemInput: "missing" },
    { laneSource: "input", laneInput: "unknown" }, { markerPath: "now" },
    { releaseField: "taskId" }, { deadlineField: "unknown" }, { stateItemSlots: ["missing"] },
  ]) {
    const result = extractStateTimeline(record, { ...mapping, ...change } as TimelineMapping);
    assert.ok(result.errors.length, JSON.stringify(change)); assert.deepEqual(result.spans, []);
  }
});

test("fractional, negative, unsafe and backwards clocks are not plotted as intervals", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  record.result.steps = record.result.steps.slice(0, 4);
  for (const [index, before, after] of [[0, -1, 0], [1, 0, 0.5], [2, 1, 0], [3, 0, Number.MAX_SAFE_INTEGER + 1]]) {
    record.result.steps[index].before.now = integer(before);
    record.result.steps[index].after.now = integer(after);
  }
  const result = extractStateTimeline(record, mapping);
  assert.equal(result.spans.length, 0); assert.equal(result.warnings.length, 4);
  assert.equal(result.omittedSteps, 4);
});

test("resource inputs make explicit lanes and overlapping activity is shown on separate tracks", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  for (const step of record.result.steps) for (const event of step.decision!.events) {
    if (event.kind === "component_enter" && event.component?.packageId === component.packageId) event.inputs!.resource = string("Machine 7");
  }
  mapping.laneSource = "input"; mapping.laneInput = "resource";
  const firstB = record.result.steps[0].decision!.events.find(event => event.path === "$/consumeB" && event.kind === "component_exit")!;
  firstB.outputs!.executed = boolean(true);
  const result = extractStateTimeline(record, mapping);
  assert.equal(result.lanes.length, 1); assert.equal(result.lanes[0].label, "Machine 7");
  assert.equal(result.lanes[0].tracks, 2);
  assert.deepEqual(result.spans.filter(span => span.stepIndex === 0).map(span => span.track).sort(), [0, 1]);
  assert.ok(result.warnings.some(warning => warning.includes("overlapping activities")));
});

test("a changed nominal item identity is not silently treated as the configured record", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  const event = record.result.steps[5].decision!.events.find(event => event.path === "$/consumeA" && event.kind === "component_enter")!;
  event.inputs!.job = structuredClone(event.inputs!.job);
  event.inputs!.job.recordRef!.digest = "d".repeat(64);
  const result = extractStateTimeline(record, mapping);
  assert.ok(!result.spans.some(span => span.stepIndex === 5));
  assert.ok(result.warnings.some(warning => warning.includes("incompatible mapped values")));
});

test("identity keys are stable across object property order and value changes outside the declared primary key", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  const event = record.result.steps[7].decision!.events.find(event => event.path === "$/consumeB" && event.kind === "component_enter")!;
  event.inputs!.job.recordRef = { record: reference.record, digest: reference.digest, version: reference.version, contractId: reference.contractId };
  const result = extractStateTimeline(record, mapping);
  assert.equal(new Set(result.spans.filter(span => span.label === "B · 2").map(span => span.itemKey)).size, 1);
});

test("selection can target one call path without confusing it with all occurrences of a component", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  mapping.sourceKey = timelineSources(record).find(source => source.kind === "path" && source.label === "$/consumeB")!.key;
  const result = extractStateTimeline(record, mapping);
  assert.ok(result.spans.filter(span => !span.idle).every(span => span.label.startsWith("B")));
  assert.equal(result.spans.filter(span => !span.idle).length, 6);
});

test("generic work records, names and nested clocks use configured semantics rather than scheduler field names", () => {
  const record = fixture();
  for (const step of record.result.steps) {
    for (const state of [step.before, step.after]) {
      state.phase = { type: "record", recordRef: { ...reference, record: "Phase" }, record: { elapsed: state.now } };
      delete state.now;
    }
    for (const event of step.decision!.events) {
      if (event.component?.packageId !== component.packageId) continue;
      if (event.inputs) { event.inputs.work = event.inputs.job; delete event.inputs.job; }
      if (event.outputs) { event.outputs.performed = event.outputs.executed; delete event.outputs.executed; }
    }
  }
  const mapping = suggestTimelineMapping(record);
  assert.equal(mapping.clockPath, "phase.elapsed");
  assert.equal(mapping.itemInput, "work"); assert.equal(mapping.activityOutput, "performed");
  const result = extractStateTimeline(record, mapping);
  assert.deepEqual(result.errors, []); assert.equal(result.spans.filter(span => !span.idle).length, 9);
});

test("ambiguous clocks and a generic acceptance flag require explicit mapping instead of an activity guess", () => {
  const record = fixture();
  for (const step of record.result.steps) {
    step.before.otherClock = structuredClone(step.before.now);
    step.after.otherClock = structuredClone(step.after.now);
    for (const event of step.decision!.events) if (event.outputs?.executed) {
      event.outputs.accepted = event.outputs.executed;
      delete event.outputs.executed;
    }
  }
  const mapping = suggestTimelineMapping(record);
  assert.equal(mapping.clockPath, "");
  assert.equal(mapping.sourceKey, "");
  assert.equal(mapping.activityOutput, "");
});

test("hiding idle retains known resource lanes and timing markers for an entirely inactive run", () => {
  const record = fixture(), mapping = suggestTimelineMapping(record);
  for (const step of record.result.steps) for (const event of step.decision!.events) {
    if (event.outputs?.executed) event.outputs.executed = boolean(false);
  }
  mapping.showIdle = false;
  const result = extractStateTimeline(record, mapping);
  assert.deepEqual(result.errors, []); assert.deepEqual(result.warnings, []);
  assert.equal(result.spans.length, 0);
  assert.deepEqual(result.lanes.map(lane => [lane.label, lane.tracks]), [["CPU 1", 1]]);
  assert.ok(result.markers.some(marker => marker.kind === "deadline"));
});
