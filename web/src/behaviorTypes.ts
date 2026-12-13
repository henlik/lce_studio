import {
  dataRefKey,
  resolveRecord,
  type DataTypeRef,
  type DataContractLock,
} from "./dataTypes.ts";
import type {
  ComponentPackage,
  ComponentRef,
  InstalledComponent,
  PackageLock,
} from "./types";
import type { EvaluationProfile } from "./executionProfiles";

export type ScalarType = "boolean" | "integer" | "string";
export type ValueType = ScalarType | "record" | "collection";
export interface ValueShape {
  type: ValueType | "T";
  recordRef?: DataTypeRef;
}
export interface TypedValue {
  type: ValueType;
  boolean?: boolean;
  integer?: number;
  string?: string;
  recordRef?: DataTypeRef;
  record?: Record<string, TypedValue>;
  collection?: TypedValue[];
}
export interface BehaviorPort {
  name: string;
  type: ValueType;
  recordRef?: DataTypeRef;
}
export interface BehaviorBinding {
  input?: string;
  node?: string;
  port?: string;
  literal?: TypedValue;
}
export interface BehaviorNode {
  color?: string;
  id: string;
  op?: string;
  component?: ComponentRef;
  inputs: Record<string, BehaviorBinding>;
  position: { x: number; y: number };
  recordRef?: DataTypeRef;
  field?: string;
  iteration?: { mode?: "until" | "fold"; maxIterations: number; trace?: "summary" };
}
export interface Behavior {
  inputs: BehaviorPort[];
  outputs: BehaviorPort[];
  nodes: BehaviorNode[];
  bindings: Record<string, BehaviorBinding>;
}
export interface BehaviorCase {
  name: string;
  inputs: Record<string, TypedValue>;
  expected: Record<string, TypedValue>;
}
export interface CompositePackage {
  evaluationProfile?: EvaluationProfile;
  designLevel?: "component" | "system";
  schemaVersion: 2 | 3;
  id: string;
  version: string;
  name: string;
  description: string;
  author: string;
  license: string;
  kernel: "composite";
  capabilities: ["design", "evaluate"];
  config: ComponentPackage["config"];
  behavior: Behavior;
  tests?: BehaviorCase[];
  dataContracts?: DataContractLock[];
}
export interface CompositeLock {
  package: CompositePackage;
  digest: string;
}
export interface InstalledComposite extends CompositeLock {
  installedAt: string;
}
export type CatalogRecord = InstalledComponent | InstalledComposite;
export interface ComponentBundle {
  schemaVersion: 1;
  root: ComponentRef;
  packages: CompositeLock[];
}
export interface PrimitiveSpec {
  op: string;
  name: string;
  description: string;
  inputs: { name: string; type: ValueType | "T" }[];
  outputs: { name: string; type: ValueType | "T" }[];
}
export interface BehaviorEvent {
  sequence: number;
  path: string;
  kind: "component_enter" | "primitive" | "component_exit" | "iteration";
  op?: string;
  component?: ComponentRef;
  inputs?: Record<string, TypedValue>;
  outputs?: Record<string, TypedValue>;
}
export interface EvaluationResult {
  traceMode?: "calls";
  engineVersion: string;
  bundleHash: string;
  root: ComponentRef;
  outputs: Record<string, TypedValue>;
  operations: number;
  invocations: number;
  events: BehaviorEvent[];
}
export interface EvaluationRecord {
  id: string;
  createdAt: string;
  bundle: ComponentBundle;
  inputs: Record<string, TypedValue>;
  result: EvaluationResult;
}
export interface EvaluationSummary {
  id: string;
  createdAt: string;
  componentId: string;
  componentVersion: string;
  operations: number;
  invocations: number;
}
export interface BehaviorTestResult {
  passed: boolean;
  cases: {
    name: string;
    passed: boolean;
    expected: Record<string, TypedValue>;
    actual?: Record<string, TypedValue>;
    error?: string;
  }[];
}
export interface BindingSource {
  node: string;
  port: string;
  type: ValueType | "T";
  label: string;
  recordRef?: DataTypeRef;
}
export const scalarTypes: ScalarType[] = ["boolean", "integer", "string"];
export const cloneBehavior = <T>(v: T): T => JSON.parse(JSON.stringify(v));
export const typedDefault = (
  type: ValueType,
  ref?: DataTypeRef,
  contracts: DataContractLock[] = [],
): TypedValue => {
  if (type === "record")
    return {
      type,
      recordRef: ref ? { ...ref } : undefined,
      record: Object.fromEntries(
        (resolveRecord(ref, contracts)?.fields || []).map((f) => [
          f.name,
          typedDefault(f.type),
        ]),
      ),
    };
  if (type === "collection")
    return { type, recordRef: ref ? { ...ref } : undefined, collection: [] };
  return {
    type,
    [type]: type === "boolean" ? false : type === "integer" ? 0 : "",
  };
};
export const valueText = (value?: TypedValue): string =>
  !value
    ? "missing"
    : value.type === "record" || value.type === "collection"
      ? JSON.stringify(
          value.type === "record" ? value.record : value.collection,
        )
      : value.type === "string"
        ? JSON.stringify(value.string)
        : String(value[value.type]);
export const typeKey = (p: ValueShape) =>
  `${p.type}:${dataRefKey(p.recordRef)}`;
export const typeLabel = (p: ValueShape) =>
  p.recordRef
    ? `${p.type}<${p.recordRef.record}> · ${p.recordRef.contractId}@${p.recordRef.version} · ${p.recordRef.digest.slice(0, 8)}`
    : p.type;
export const compatibleType = (a: ValueShape, b: ValueShape) =>
  a.type === "T" ||
  b.type === "T" ||
  (a.type === b.type &&
    (!a.recordRef ||
      !b.recordRef ||
      dataRefKey(a.recordRef) === dataRefKey(b.recordRef)));
export function componentDataContracts(
  root: CompositePackage,
  dependencies: CompositeLock[],
) {
  const found = new Map<string, DataContractLock>();
  for (const p of [root, ...dependencies.map((d) => d.package)])
    for (const l of p.dataContracts || [])
      found.set(`${l.contract.id}@${l.contract.version}:${l.digest}`, l);
  return [...found.values()];
}
export const referenceKey = (r: {
  packageId: string;
  version: string;
  digest: string;
}) => `${r.packageId}@${r.version}:${r.digest}`;
export const lockKey = (p: CompositeLock | PackageLock) =>
  `${p.package.id}@${p.package.version}:${p.digest}`;
export const stableBehavior = (value: unknown) =>
  JSON.stringify(value, (_k, v) =>
    v && typeof v === "object" && !Array.isArray(v)
      ? Object.fromEntries(
          Object.entries(v).sort(([a], [b]) => a.localeCompare(b)),
        )
      : v,
  );

export function nestedPackage(
  node: BehaviorNode,
  dependencies: CompositeLock[],
) {
  return node.component
    ? dependencies.find((p) => lockKey(p) === referenceKey(node.component!))
        ?.package
    : undefined;
}
export type IterationMode = "until" | "fold";
export const maxComponentIterations = 64;

/** A step's declared boundary determines which bounded execution modes apply. */
export function iterationModes(step?: CompositePackage): IterationMode[] {
  if (!step) return [];
  const value = step.behavior.inputs.find((p) => p.name === "value");
  const result = step.behavior.outputs.find((p) => p.name === "value");
  if (!value || !result || typeKey(value) !== typeKey(result)) return [];
  const outputs = step.behavior.outputs;
  const modes: IterationMode[] = [];
  if (outputs.length === 2 && outputs.some((p) => p.name === "done" && p.type === "boolean" && !p.recordRef))
    modes.push("until");
  const item = step.behavior.inputs.find((p) => p.name === "item");
  if (outputs.length === 1 && item?.type === "record" && item.recordRef &&
      !step.behavior.inputs.some((p) => p.name === "values")) modes.push("fold");
  return modes;
}

/** Preserve value wires when changing a call into a bounded calculation. */
export function configureNodeIteration(
  behavior: Behavior,
  node: BehaviorNode,
  dependencies: CompositeLock[],
  mode: "once" | IterationMode,
  limit = 16,
) {
  const step = nestedPackage(node, dependencies);
  if (!step) throw new Error("Choose an embedded calculation step first.");
  if (mode !== "once" && !iterationModes(step).includes(mode))
    throw new Error("The step's inputs and outputs do not support this execution mode.");
  if (mode !== "once" && (!Number.isInteger(limit) || limit < 1 || limit > maxComponentIterations))
    throw new Error(`Maximum iterations must be a whole number from 1 to ${maxComponentIterations}.`);
  const wasRepeated = !!node.iteration;
  const trace = node.iteration?.trace;
  if (mode === "once") delete node.iteration;
  else node.iteration = { mode, maxIterations: limit, ...(trace ? { trace } : {}) };
  const allowed = new Set(nodeInputs(node, dependencies, []).map((p) => p.name));
  node.inputs = Object.fromEntries(Object.entries(node.inputs).filter(([name]) => allowed.has(name)));
  if (wasRepeated === !!node.iteration) return;
  const renames: Record<string, string> = node.iteration
    ? { value: "result", done: "completed" }
    : { result: "value", ...(step.behavior.outputs.some((p) => p.name === "done") ? { completed: "done" } : {}) };
  for (const bindings of [behavior.bindings, ...behavior.nodes.map((n) => n.inputs)])
    for (const binding of Object.values(bindings))
      if (binding.node === node.id && binding.port && renames[binding.port])
        binding.port = renames[binding.port];
}
export function nodeInputs(
  node: BehaviorNode,
  dependencies: CompositeLock[],
  primitives: PrimitiveSpec[],
  contracts: DataContractLock[] = [],
  behavior?: Behavior,
): (
  | BehaviorPort
  | { name: string; type: ValueType | "T"; recordRef?: DataTypeRef }
)[] {
  if (node.component) {
    const ports = nestedPackage(node, dependencies)?.behavior.inputs || [];
    if (node.iteration?.mode === "fold") {
      const item = ports.find((p) => p.name === "item");
      return [
        ...ports.filter((p) => p.name === "value"),
        { name: "values", type: "collection", recordRef: item?.recordRef },
        ...ports.filter((p) => p.name !== "value" && p.name !== "item"),
      ];
    }
    return ports;
  }
  if (node.op === "record_make")
    return resolveRecord(node.recordRef, contracts)?.fields || [];
  if (node.op === "record_get") return [{ name: "value", type: "record" }];
  if (node.op === "collection_count")
    return [{ name: "values", type: "collection" }];
  if (node.op === "collection_at")
    return [
      { name: "values", type: "collection" },
      { name: "index", type: "integer" },
    ];
  if (node.op === "collection_append") {
    const shape = behavior
      ? bindingShape(
          node.inputs.values,
          behavior,
          dependencies,
          primitives,
          contracts,
        )
      : undefined;
    return [
      { name: "values", type: "collection", recordRef: shape?.recordRef },
      { name: "value", type: "record", recordRef: shape?.recordRef },
    ];
  }
  return primitives.find((p) => p.op === node.op)?.inputs || [];
}
export function nodeOutputs(
  node: BehaviorNode,
  behavior: Behavior,
  dependencies: CompositeLock[],
  primitives: PrimitiveSpec[],
  contracts: DataContractLock[] = [],
  seen = new Set<string>(),
): BindingSource[] {
  if (seen.has(node.id)) return [];
  const visited = new Set(seen).add(node.id);
  const input = (name: string) =>
    bindingShape(
      node.inputs[name],
      behavior,
      dependencies,
      primitives,
      contracts,
      visited,
    );
  let outputs: ValueShape[] = [];
  let names: string[] = ["result"];
  if (node.component) {
    const step = nestedPackage(node, dependencies);
    if (node.iteration) {
      outputs = [
        step?.behavior.inputs.find((p) => p.name === "value") || { type: "T" },
        { type: "boolean" },
        { type: "integer" },
      ];
      names = ["result", "completed", "iterations"];
    } else {
      const ports = step?.behavior.outputs || [];
      outputs = ports;
      names = ports.map((p) => p.name);
    }
  } else if (node.op === "record_make")
    outputs = [{ type: "record", recordRef: node.recordRef }];
  else if (node.op === "record_get") {
    const source = input("value");
    outputs = [
      {
        type:
          resolveRecord(source?.recordRef, contracts)?.fields.find(
            (f) => f.name === node.field,
          )?.type || "T",
      },
    ];
  } else if (node.op === "collection_count") outputs = [{ type: "integer" }];
  else if (node.op === "collection_at")
    outputs = [{ type: "record", recordRef: input("values")?.recordRef }];
  else if (node.op === "collection_append")
    outputs = [{ type: "collection", recordRef: input("values")?.recordRef }];
  else {
    const spec = primitives.find((p) => p.op === node.op);
    const generic = spec?.inputs.find((p) => p.type === "T");
    const inferred = generic ? input(generic.name) : undefined;
    outputs = (spec?.outputs || []).map((p) =>
      p.type === "T" ? inferred || { type: "T" } : p,
    );
    names = (spec?.outputs || []).map((p) => p.name);
  }
  return outputs.map((p, i) => ({
    ...p,
    node: node.id,
    port: names[i],
    label: `${node.id}.${names[i]}`,
  }));
}
export function bindingShape(
  binding: BehaviorBinding | undefined,
  behavior: Behavior,
  dependencies: CompositeLock[],
  primitives: PrimitiveSpec[],
  contracts: DataContractLock[] = [],
  seen = new Set<string>(),
): ValueShape | undefined {
  if (!binding) return;
  if (binding.literal)
    return { type: binding.literal.type, recordRef: binding.literal.recordRef };
  if (binding.input)
    return behavior.inputs.find((p) => p.name === binding.input);
  const source = behavior.nodes.find((n) => n.id === binding.node);
  return source
    ? nodeOutputs(
        source,
        behavior,
        dependencies,
        primitives,
        contracts,
        seen,
      ).find((p) => p.port === binding.port)
    : undefined;
}
export function bindingType(
  binding: BehaviorBinding | undefined,
  behavior: Behavior,
  dependencies: CompositeLock[],
  primitives: PrimitiveSpec[],
  contracts: DataContractLock[] = [],
  seen = new Set<string>(),
): ValueType | "T" | undefined {
  return bindingShape(
    binding,
    behavior,
    dependencies,
    primitives,
    contracts,
    seen,
  )?.type;
}
export function dependencyClosure(
  root: CompositePackage,
  dependencies: CompositeLock[],
): CompositeLock[] {
  const result: CompositeLock[] = [];
  const seen = new Set<string>();
  function visit(p: CompositePackage) {
    for (const node of p.behavior.nodes) {
      if (!node.component) continue;
      const key = referenceKey(node.component);
      if (seen.has(key)) continue;
      seen.add(key);
      const lock = dependencies.find((d) => lockKey(d) === key);
      if (lock) {
        result.push(lock);
        visit(lock.package);
      }
    }
  }
  visit(root);
  return result.sort((a, b) => lockKey(a).localeCompare(lockKey(b)));
}
