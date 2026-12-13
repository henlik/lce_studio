import test from "node:test";
import assert from "node:assert/strict";
import {
  activityWindow, caseCategory, experimentMetadata, experimentModels, groupExperimentCases,
  isRunActive, matrixCaseCount, matrixInputCandidates, parseExperimentJSON,
  replaceExperimentModel, stageLinks,
  defaultExperimentLimits,experimentLimitDraft,readExperimentLimits,suiteActionCounts,experimentStatusLabel,
  type ExperimentDefinition, type ExperimentStep,
} from "../src/experimentTypes.ts";
import type { ComponentBundle } from "../src/behaviorTypes";

const text = (string: string) => ({ type: "string" as const, string });
const integer = (integer: number) => ({ type: "integer" as const, integer });
const bundle = (id: string, digest: string): ComponentBundle => ({
  schemaVersion: 1, root: { packageId: id, version: "1.0.0", digest },
  packages: [{ digest, package: { schemaVersion: 3, id, version: "1.0.0", name: id,
    behavior: { inputs: [{ name: "item", type: "integer" }], outputs: [{ name: "result", type: "integer" }], nodes: [], bindings: {} },
  } } as any],
});
const plan = (): ExperimentDefinition => ({ schemaVersion: 1, id: "test.experiment", version: "1.0.0", name: "Generic experiment", description: "", dataContracts: [], inputs: [], outputs: [], variables: [], entry: "validate", timeline: [], nodes: [
  { id: "validate", name: "Validate", kind: "call", call: { bundle: bundle("test.validate", "first"), inputs: { item: { input: "rows" } }, assign: { valid: "result" } }, branch: { variable: "valid", then: "analyse", else: "finish" } },
  { id: "analyse", name: "Analyse", kind: "forEach", forEach: { values: { input: "rows" }, itemInput: "item", call: { bundle: bundle("test.analyse", "second"), inputs: {}, assign: {} }, collect: { results: "result" } }, next: "owner" },
  { id: "owner", name: "Owner", kind: "owner", owner: { id: "counter", machine: { digest: "machine-pin", machine: { id: "test.counter", name: "Counter", commands: [], state: [] } as any }, initial: { now: { literal: integer(0) } } }, next: "finish" },
  { id: "finish", name: "Finish", kind: "end", outputs: { result: { variable: "valid" } } },
] });

test("matrix preview counts Cartesian cases and rejects duplicate/overlapping/malformed axes", () => {
  const axes = [{ name: "request.algorithm", values: [text("A"), text("B"), text("C")] }, { name: "request.cores", values: [integer(1), integer(2)] }];
  assert.equal(matrixCaseCount(60, axes), 360);
  assert.equal(matrixCaseCount(0, axes), 0);
  assert.equal(matrixCaseCount(256, []), 256);
  assert.throws(() => matrixCaseCount(257, []), /256/);
  assert.throws(() => matrixCaseCount(60, [{ name: "x", values: Array(140).fill(integer(1)) }]), /8,192/);
  assert.throws(() => matrixCaseCount(1, [{ name: "x", values: [] }]), /at least one/);
  assert.throws(() => matrixCaseCount(1, [axes[0], axes[0]]), /unique/);
  assert.throws(() => matrixCaseCount(1, [{ name: "request", values: [integer(1)] }, axes[0]]), /overlap/);
  assert.throws(() => matrixCaseCount(1, [{ name: "request.deep.field", values: [integer(1)] }]), /path/);
});

test("parameter candidates come from typed inputs and preserve scalar record fields", () => {
  const request = { type: "record" as const, record: { algorithm: text("A"), cores: integer(1) } };
  const before = structuredClone(request);
  assert.deepEqual(matrixInputCandidates({ request, seed: integer(9), rows: { type: "collection", collection: [] } }).map(item => item.path), ["request.algorithm", "request.cores", "seed"]);
  assert.deepEqual(request, before);
});

test("model inspector finds inline calls, foreach bodies and exact owned machines", () => {
  const definition = plan(), models = experimentModels(definition);
  assert.deepEqual(models.map(value => [value.nodeId, value.kind, value.digest]), [["validate", "component", "first"], ["analyse", "component", "second"], ["owner", "state", "machine-pin"]]);
  assert.deepEqual(models[0].inputs, [{ name: "item", type: "integer" }]);
  assert.deepEqual(stageLinks(definition.nodes), [
    { from: "validate", to: "analyse", label: "valid = true" }, { from: "validate", to: "finish", label: "valid = false" },
    { from: "analyse", to: "owner", label: "" }, { from: "owner", to: "finish", label: "" },
  ]);
});

test("native model replacement preserves bindings, other pins and the original plan", () => {
  const definition = plan(), before = structuredClone(definition), replacement = bundle("test.replacement", "new-pin");
  const changed = replaceExperimentModel(definition, "validate", replacement);
  assert.equal(changed.nodes[0].call?.bundle.root.digest, "new-pin");
  assert.deepEqual(changed.nodes[0].call?.inputs, definition.nodes[0].call?.inputs);
  assert.deepEqual(changed.nodes[0].branch, definition.nodes[0].branch);
  assert.equal(changed.nodes[1].forEach?.call.bundle.root.digest, "second");
  replacement.root.digest = "later mutation";
  assert.equal(changed.nodes[0].call?.bundle.root.digest, "new-pin");
  assert.deepEqual(definition, before);
  const machine = { digest: "next-machine", machine: { id: "test.next", name: "Next" } };
  const changedMachine = replaceExperimentModel(definition, "owner", machine);
  assert.equal(changedMachine.nodes[2].owner?.machine.digest, "next-machine");
  assert.equal(changedMachine.nodes[2].owner?.id, "counter");
  assert.deepEqual(changedMachine.nodes[2].owner?.initial, before.nodes[2].owner?.initial);
  assert.throws(() => replaceExperimentModel(definition, "validate", machine), /component bundle/);
  assert.throws(() => replaceExperimentModel(definition, "owner", bundle("test.x", "x")), /State machine/);
});

test("activity windows use exact leaf timestamps and retain evidence gaps", () => {
  const activity = (start: number, end: number, lane: string, kind = "execution") => ({ start, end, lane, kind, itemKey: "J1", label: "Job", sequence: 7, owner: "counter" });
  const steps = [{ sequence: 7, activities: [activity(1, 3, "core1"), activity(5, 6, "core1"), activity(2, 4, "core2"), activity(6, 6, "core1", "deadline"), activity(10, 9, "bad")] }] as ExperimentStep[];
  const window = activityWindow(steps);
  assert.equal(window.start, 1); assert.equal(window.end, 6);
  assert.deepEqual(window.lanes, ["core1", "core2"]);
  assert.equal(window.activities.length, 4);
  assert.deepEqual(window.activities.filter(value => value.lane === "core1" && value.end > value.start).map(value => [value.start, value.end]), [[1, 3], [5, 6]]);
});

test("saved navigation omits evidence and completion never invents passed expectations", () => {
  const unsafe = { suiteId: "suite", runId: "run", tab: "runs", evidence: Array(500).fill({}), datasets: [{}], definition: plan() };
  assert.deepEqual(experimentMetadata(unsafe), { suiteId: "suite", runId: "run", tab: "runs" });
  assert.equal(caseCategory({ status: "completed", verified: false, passed: true }), "Completed · unverified");
  assert.equal(caseCategory({ status: "completed", verified: true, passed: false }), "Expectations failed");
  assert.ok(isRunActive("running")); assert.ok(!isRunActive("paused"));
  assert.deepEqual(groupExperimentCases([{ id: "a", dataset: "path/a", status: "completed" }, { id: "b", dataset: "path/b", status: "paused" }, { id: "c", dataset: "path/a", status: "queued" }]).map(group => [group.name, group.cases.length]), [["path/a", 2], ["path/b", 1]]);
  assert.throws(() => parseExperimentJSON("[]", "Plan"), /object/);
  assert.throws(() => parseExperimentJSON("{", "Plan"), /invalid JSON/);
});

test("execution budgets round-trip exactly and reject invalid operational inputs",()=>{
  assert.deepEqual(readExperimentLimits(experimentLimitDraft()),defaultExperimentLimits());
  for(const bytes of [4096,8193,1048577,1073741824,8589934592]){
    const limits={...defaultExperimentLimits(),maxEvidenceBytes:bytes};
    assert.deepEqual(readExperimentLimits(experimentLimitDraft(limits)),limits);
  }
  const limits=readExperimentLimits({...experimentLimitDraft(),maxTransitions:"10000000",chunkTransitions:"64",maxOperations:"10000000000000",maxInvocations:"10000000000000",maxEvidenceMiB:"8192"});
  assert.equal(limits.chunkTransitions,64);assert.equal(limits.maxEvidenceBytes,8589934592);
  for(const [field,value] of [["maxTransitions","0"],["maxTransitions","10000001"],["chunkTransitions","65"],["maxOperations","1e12"],["maxInvocations","1.5"],["maxEvidenceMiB","0.003"],["maxEvidenceMiB","8193"],["maxEvidenceMiB","1.0000000000000001"],["maxEvidenceMiB","0.00390625000000000001"]]){
    assert.throws(()=>readExperimentLimits({...experimentLimitDraft(),[field]:value}),/must/);
  }
});

test("bulk controls target unfinished cases and display resource outcomes without claiming a model verdict",()=>{
  const cases=["queued","running","resuming","paused","pausing","completed","cancelled","failed","resource_limit","inconclusive"].map(status=>({status}));
  const before=structuredClone(cases);
  assert.deepEqual(suiteActionCounts(cases),{pause:3,resume:1,cancel:5});
  assert.deepEqual(cases,before);
  assert.deepEqual(suiteActionCounts([{status:"completed"},{status:"cancelled"}]),{pause:0,resume:0,cancel:0});
  assert.equal(experimentStatusLabel("resource_limit"),"Resource limit reached");
  assert.equal(caseCategory({status:"inconclusive",verified:true,passed:true}),"Inconclusive");
});
