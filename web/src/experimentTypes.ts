import type { BehaviorPort, ComponentBundle, TypedValue } from "./behaviorTypes";
import type { DataContractLock, DataTypeRef } from "./dataTypes";
import type { StateMachineLock, StateStepResult } from "./stateTypes";
import type { EvaluationResult } from "./behaviorTypes";
import type { ValidationIssue } from "./types";

export interface GeneratedField { field: string; kind: "row-number" | "row-id"; prefix?: string; start: number }
export interface DelimitedImportSpec {
  recordRef: DataTypeRef; dataContracts: DataContractLock[]; delimiter: string; columns: string[];
  hasHeader?: boolean; generatedFields?: GeneratedField[]; defaults?: Record<string, TypedValue>;
}
export interface ExperimentDataset { name: string; digest: string; sourceDigest: string; values: TypedValue; rowCount: number }
export interface MatrixAxis { name: string; values: TypedValue[] }
export interface ExperimentBinding { input?: string; variable?: string; literal?: TypedValue; field?: string }
export interface ExperimentCall { bundle: ComponentBundle; inputs: Record<string, ExperimentBinding>; assign: Record<string, string> }
export interface ExperimentCommand { owner: string; command: string; inputs: Record<string, ExperimentBinding>; assign: Record<string, string>; requireCompleteOutput?: string }
export interface ExperimentNode {
  id: string; name?: string; kind: string; position?: { x: number; y: number }; next?: string;
  branch?: { variable: string; then: string; else: string };
  call?: ExperimentCall;
  forEach?: { values: ExperimentBinding; itemInput: string; call: ExperimentCall; collect: Record<string, string> };
  owner?: { id: string; machine: StateMachineLock; initial: Record<string, ExperimentBinding> };
  command?: ExperimentCommand;
  repeat?: { command: ExperimentCommand; until: string; maxCommands: number };
  outputs?: Record<string, ExperimentBinding>;
}
export interface ExperimentTimelineMapping {
  owner: string; clockSlot: string; component: ComponentBundle["root"]; activityOutput: string;
  itemInput: string; identityFields: string[]; laneInput: string; startInput?: string;
  durationInput?: string; duration?: number; itemSlot?: string; releaseField?: string;
  deadlineField?: string; flagSlot?: string;
}
export interface ExperimentDefinition {
  schemaVersion: number; id: string; version: string; name: string; description: string;
  inputs: BehaviorPort[]; outputs: BehaviorPort[]; dataContracts: DataContractLock[];
  variables: (BehaviorPort & { initial: TypedValue })[]; entry: string; nodes: ExperimentNode[];
  timeline: ExperimentTimelineMapping[];
}
export interface ExperimentDefinitionLock { definition: ExperimentDefinition; digest: string }
export interface ExperimentExample {
  definition: ExperimentDefinitionLock; importSpec: DelimitedImportSpec;
  baseInputs: Record<string, TypedValue>; axes: MatrixAxis[]; description?: string;
  acceptance?: ExperimentAcceptance;
  presets?: ExperimentPreset[];
}
export interface ExperimentAcceptance { name: string; description: string; expectations: Record<string, ExperimentExpected> }
export interface ExperimentPreset { name: string; description: string; axes: MatrixAxis[] }
export interface ExperimentModelTests { models: {nodeId:string;name:string;kind:string;tests:number;passed:number;failed:number;verified:boolean;issues?:ValidationIssue[]}[]; passed:boolean;verified:boolean }
export interface ExperimentCase {
  id: string; name?: string; dataset: string; suiteId?: string; caseId?: string; definitionDigest?: string;
  datasetDigest?: string; sourceDigest?: string; inputDigest?: string;
  status: string; message?: string; verified?: boolean; passed?: boolean; sequence?: number;
  operations?: number; invocations?: number; outputs?: Record<string, TypedValue>; chunkCount?: number;
}
export interface ExperimentSuite {
  id: string; name: string; createdAt?: string; definition: ExperimentDefinitionLock;
  cases: ExperimentCase[]; caseCount?: number; counts?: Record<string, number>; datasets?: ExperimentDataset[]; datasetInput?: string;
  baseInputs?: Record<string, TypedValue>; axes?: MatrixAxis[]; status?: string;
  expectations?: Record<string, unknown>;
  inputs?: { datasets:ExperimentDataset[];datasetInput:string;baseInputs:Record<string,TypedValue>;axes:MatrixAxis[];expectations?:Record<string,ExperimentExpected>;limits?:ExperimentLimits;importSpec?:DelimitedImportSpec };
}
export interface ExperimentRun {
  id: string; name: string; suiteId?: string; caseId?: string; dataset?: string; createdAt?: string; updatedAt?: string;
  status: string; message?: string; definitionDigest: string; inputs: Record<string, TypedValue>;
  expected?: ExperimentExpected; limits: ExperimentLimits; checkpoint: ExperimentCheckpoint; chunkCount: number;
}
export interface ExperimentExpected { outputs?: Record<string, TypedValue>; anyOf?: Record<string, TypedValue[]> }
export interface ExperimentLimits { maxTransitions: number; chunkTransitions: number; maxOperations: number; maxInvocations: number; maxEvidenceBytes: number }
export interface ExperimentLimitDraft {maxTransitions:string;chunkTransitions:string;maxOperations:string;maxInvocations:string;maxEvidenceMiB:string}
export function defaultExperimentLimits():ExperimentLimits{return {maxTransitions:3000000,chunkTransitions:32,maxOperations:1000000000000,maxInvocations:100000000000,maxEvidenceBytes:1073741824};}
export function experimentLimitDraft(limits=defaultExperimentLimits()):ExperimentLimitDraft{return {maxTransitions:String(limits.maxTransitions),chunkTransitions:String(limits.chunkTransitions),maxOperations:String(limits.maxOperations),maxInvocations:String(limits.maxInvocations),maxEvidenceMiB:(limits.maxEvidenceBytes/1048576).toFixed(20).replace(/\.?0+$/,"")};}
/** Parse exact user-entered budgets; an invalid budget is not a model verdict. */
export function readExperimentLimits(draft:ExperimentLimitDraft):ExperimentLimits{
  const whole=(text:string,name:string,max:number)=>{if(typeof text!=="string"||!/^\d+$/.test(text)||!Number.isSafeInteger(Number(text))||Number(text)<1||Number(text)>max)throw new Error(`${name} must be a whole number from 1 to ${max.toLocaleString()}.`);return Number(text);};
  const mib=draft.maxEvidenceMiB,error="Evidence budget must be 0.00390625–8192 MiB and represent a whole number of bytes.";
  if(typeof mib!=="string"||mib.length>64||!/^\d+(\.\d+)?$/.test(mib))throw new Error(error);
  const [units,fraction=""]=mib.split("."),denominator=10n**BigInt(fraction.length),numerator=BigInt(units+fraction)*1048576n;
  if(numerator%denominator!==0n)throw new Error(error);
  const bytes=numerator/denominator;if(bytes<4096n||bytes>8589934592n)throw new Error(error);
  return {maxTransitions:whole(draft.maxTransitions,"Maximum transitions",10000000),chunkTransitions:whole(draft.chunkTransitions,"Transitions per chunk",64),maxOperations:whole(draft.maxOperations,"Operation budget",10000000000000),maxInvocations:whole(draft.maxInvocations,"Component-call budget",10000000000000),maxEvidenceBytes:Number(bytes)};
}
export interface ExperimentCheckpoint {
  definitionDigest: string; inputDigest: string; status: string; message: string; nodeId: string;
  sequence: number; variables: Record<string, TypedValue>; outputs: Record<string, TypedValue>;
  owners: Record<string, { nodeId: string; state: { machineHash: string; steps: number; instances: { id: string; name: string; initial: Record<string, TypedValue>; state: Record<string, TypedValue>; revision: number; receiptCount: number; effectCount: number }[] } }>;
  cursors: Record<string, number>; iterations: Record<string, number>; operations: number;
  invocations: number; evidenceBytes: number; verified: boolean; passed: boolean; issues: ValidationIssue[];
}
export interface ExperimentActivity { kind: string; start: number; end: number; lane: string; itemKey: string; label: string; sequence: number; owner: string; path?: string }
export interface ExperimentStep {
  sequence: number; nodeId: string; name: string; kind: string; status: string; message?: string;
  assignments: Record<string, TypedValue>; owner?: string; state?: StateStepResult;
  decision?: EvaluationResult; activities: ExperimentActivity[];
}
export interface ExperimentEvidencePage { steps: ExperimentStep[]; next: number; hasMore: boolean }
export const maxExperimentCases = 8192;
export const cloneExperiment = <T>(value: T): T => JSON.parse(JSON.stringify(value));

/** The server owns expansion; this preview rejects empty/oversized matrices. */
export function matrixCaseCount(datasets: number, axes: MatrixAxis[]): number {
  if (!Number.isSafeInteger(datasets) || datasets < 0 || datasets > 256) throw new Error("Use at most 256 datasets.");
  let result = datasets;
  const names = new Set<string>();
  for (const axis of axes) {
    if (!/^[A-Za-z][A-Za-z0-9_]{0,63}(\.[A-Za-z][A-Za-z0-9_]{0,63})?$/.test(axis.name) || names.has(axis.name))
      throw new Error("Each matrix axis needs a unique input or scalar record-field path.");
    for (const name of names) if (name.startsWith(axis.name + ".") || axis.name.startsWith(name + "."))
      throw new Error("Matrix axes cannot overlap a record and one of its fields.");
    names.add(axis.name);
    if (!axis.values.length) throw new Error(`Axis ${axis.name} needs at least one value.`);
    result *= axis.values.length;
    if (!Number.isSafeInteger(result) || result > maxExperimentCases) throw new Error(`Use at most ${maxExperimentCases.toLocaleString()} cases per suite.`);
  }
  return result;
}

export function isRunActive(status: string): boolean { return ["queued", "running", "pausing", "resuming"].includes(status); }
export function caseCategory(item: Pick<ExperimentCase, "status" | "verified" | "passed">): string {
  if (item.status === "completed") return item.verified ? item.passed ? "Expectations passed" : "Expectations failed" : "Completed · unverified";
  return experimentStatusLabel(item.status);
}
export function experimentStatusLabel(status:string){return ({queued:"Queued",running:"Running",pausing:"Pausing",resuming:"Resuming",paused:"Paused",cancelled:"Cancelled",completed:"Completed",failed:"Failed",resource_exhausted:"Resource exhausted",resource_limit:"Resource limit reached",inconclusive:"Inconclusive",incomplete:"Incomplete"} as Record<string,string>)[status]||status.replaceAll("_"," ").replace(/^./,value=>value.toUpperCase())||"Pending";}
export function suiteActionCounts(cases:Pick<ExperimentCase,"status">[]){return {pause:cases.filter(value=>["queued","running","resuming"].includes(value.status)).length,resume:cases.filter(value=>value.status==="paused").length,cancel:cases.filter(value=>["queued","running","paused","pausing","resuming"].includes(value.status)).length};}
export function groupExperimentCases(cases: ExperimentCase[]): { name: string; cases: ExperimentCase[] }[] {
  const groups = new Map<string, ExperimentCase[]>();
  for (const item of cases) { const values = groups.get(item.dataset) || []; values.push(item); groups.set(item.dataset, values); }
  return [...groups.entries()].map(([name, values]) => ({ name, cases: values }));
}
export function parseExperimentJSON<T>(text: string, label: string): T {
  let value: unknown;
  try { value = JSON.parse(text); } catch { throw new Error(`${label} contains invalid JSON.`); }
  if (!value || typeof value !== "object" || Array.isArray(value)) throw new Error(`${label} must be a JSON object.`);
  return value as T;
}
export function stageLinks(nodes: ExperimentNode[]): { from: string; to: string; label: string }[] {
  return nodes.flatMap(node => node.branch
    ? [{ from: node.id, to: node.branch.then, label: node.branch.variable + " = true" }, { from: node.id, to: node.branch.else, label: node.branch.variable + " = false" }]
    : node.next ? [{ from: node.id, to: node.next, label: "" }] : []);
}
/** Deliberately small checkpoint: evidence, datasets and pinned plans stay server-side. */
export function experimentMetadata(value: { suiteId?: string; runId?: string; tab?: string }) {
  return { suiteId: value.suiteId || "", runId: value.runId || "", tab: ["plan", "inputs", "runs"].includes(value.tab || "") ? value.tab : "inputs" };
}

export interface ExperimentModelEntry { nodeId: string; label: string; kind: "component" | "state"; digest: string; body: ComponentBundle | StateMachineLock; inputs: BehaviorPort[]; outputs: BehaviorPort[] }
export function experimentModels(definition: ExperimentDefinition): ExperimentModelEntry[] {
  return definition.nodes.flatMap<ExperimentModelEntry>(node => {
    const call = node.call || node.forEach?.call;
    if (call) {
      const root = call.bundle.packages.find(value => value.digest === call.bundle.root.digest && value.package.id === call.bundle.root.packageId && value.package.version === call.bundle.root.version);
      return [{ nodeId: node.id, label: root?.package.name || node.name || node.id, kind: "component" as const, digest: call.bundle.root.digest, body: call.bundle, inputs: root?.package.behavior.inputs || [], outputs: root?.package.behavior.outputs || [] }];
    }
    return node.owner ? [{ nodeId: node.id, label: node.owner.machine.machine.name, kind: "state" as const, digest: node.owner.machine.digest, body: node.owner.machine, inputs: [], outputs: [] }] : [];
  });
}
export function replaceExperimentModel(definition: ExperimentDefinition, nodeId: string, body: unknown): ExperimentDefinition {
  const copy = cloneExperiment(definition), node = copy.nodes.find(value => value.id === nodeId);
  if (!node) throw new Error("Select a model stage first.");
  if (!body || typeof body !== "object") throw new Error("Import a native model JSON object.");
  if (node.owner) {
    const machine = body as StateMachineLock;
    if (!machine.machine || !machine.digest) throw new Error("This stage needs an exact State machine lock.");
    node.owner.machine = cloneExperiment(machine);
  } else {
    const call = node.call || node.forEach?.call, bundle = body as ComponentBundle;
    if (!call || !bundle.root || !Array.isArray(bundle.packages)) throw new Error("This stage needs a native component bundle.");
    call.bundle = cloneExperiment(bundle);
  }
  return copy;
}
export function matrixInputCandidates(base: Record<string, TypedValue>): { path: string; value: TypedValue }[] {
  return Object.entries(base).flatMap(([name, value]) => value.type === "record"
    ? Object.entries(value.record || {}).map(([field, item]) => ({ path: name + "." + field, value: item }))
    : value.type !== "collection" ? [{ path: name, value }] : []);
}

export function experimentContracts(definition: ExperimentDefinition): DataContractLock[] {
  const values=new Map<string,DataContractLock>();
  const add=(locks:DataContractLock[])=>{for(const lock of locks)values.set(`${lock.contract.id}@${lock.contract.version}:${lock.digest}`,lock);};
  add(definition.dataContracts);
  for(const model of experimentModels(definition)){
    if(model.kind==="component")for(const lock of (model.body as ComponentBundle).packages)add(lock.package.dataContracts||[]);
    else {const machine=(model.body as StateMachineLock).machine;add(machine.dataContracts);for(const command of machine.commands)for(const lock of command.decision.packages)add(lock.package.dataContracts||[]);}
  }
  return [...values.values()];
}

export function activityWindow(steps: ExperimentStep[]) {
  const activities = steps.flatMap(step => step.activities || []).filter(value => Number.isSafeInteger(value.start) && Number.isSafeInteger(value.end) && value.start >= 0 && value.end >= value.start);
  const lanes = [...new Set(activities.map(value => value.lane))];
  return { activities, lanes, start: activities.length ? activities.reduce((value, activity) => Math.min(value, activity.start), Infinity) : 0, end: activities.reduce((value, activity) => Math.max(value, activity.end), 0) };
}
