import test from 'node:test';
import assert from 'node:assert/strict';
import { configureNodeIteration, iterationModes, nodeInputs, nodeOutputs, bindingShape, type BehaviorNode, type CompositePackage, type CompositeLock, type Behavior } from '../src/behaviorTypes.ts';

const patient = { contractId: 'clinic.patient', version: '1.0.0', digest: 'a'.repeat(64), record: 'Patient' };
function fixture(mode: 'until' | 'fold') {
  const step: CompositePackage = {
    schemaVersion: 3, id: 'example.step', version: '1.0.0', name: 'Step', description: '', author: 'Test', license: 'MIT', kernel: 'composite', capabilities: ['design', 'evaluate'],
    config: { processingMs: { default: 0, min: 0, max: 0 }, capacity: { default: 0, min: 0, max: 0 }, memoryMb: { default: 0, min: 0, max: 0 }, deduplicate: false },
    behavior: { inputs: [{ name: 'value', type: 'integer' }, ...(mode === 'fold' ? [{ name: 'item', type: 'record' as const, recordRef: patient }] : []), { name: 'limit', type: 'integer' }], outputs: [{ name: 'value', type: 'integer' }, ...(mode === 'until' ? [{ name: 'done', type: 'boolean' as const }] : [])], nodes: [], bindings: {} },
  };
  const dependency: CompositeLock = { package: step, digest: 'b'.repeat(64) };
  const node: BehaviorNode = { id: 'repeat', component: { packageId: step.id, version: step.version, digest: dependency.digest }, position: { x: 0, y: 0 }, inputs: { value: { input: 'initial' }, limit: { literal: { type: 'integer', integer: 5 } }, ...(mode === 'fold' ? { item: { input: 'person' } } : {}) } };
  const behavior: Behavior = { inputs: [{ name: 'initial', type: 'integer' }, { name: 'person', type: 'record', recordRef: patient }], outputs: [{ name: 'result', type: 'integer' }], nodes: [node], bindings: { result: { node: 'repeat', port: 'value' } } };
  return { step, dependency, node, behavior };
}

test('repeat node exposes bounded-result ports and preserves existing accumulator wires', () => {
  const { step, dependency, node, behavior } = fixture('until');
  behavior.outputs.push({ name: 'finished', type: 'boolean' });
  behavior.bindings.finished = { node: 'repeat', port: 'done' };
  assert.deepEqual(iterationModes(step), ['until']);
  configureNodeIteration(behavior, node, [dependency], 'until', 12);
  assert.deepEqual(node.iteration, { mode: 'until', maxIterations: 12 });
  assert.deepEqual(behavior.bindings, { result: { node: 'repeat', port: 'result' }, finished: { node: 'repeat', port: 'completed' } });
  assert.deepEqual(nodeOutputs(node, behavior, [dependency], []).map(p => [p.port, p.type]), [['result', 'integer'], ['completed', 'boolean'], ['iterations', 'integer']]);
  assert.equal(bindingShape(behavior.bindings.finished, behavior, [dependency], [])?.type, 'boolean');
  configureNodeIteration(behavior, node, [dependency], 'once');
  assert.equal(node.iteration, undefined);
  assert.equal(behavior.bindings.result.port, 'value');
  assert.equal(behavior.bindings.finished.port, 'done');
});

test('fold replaces a single item with an exact nominal collection and retains fixed inputs', () => {
  const { step, dependency, node, behavior } = fixture('fold');
  assert.deepEqual(iterationModes(step), ['fold']);
  configureNodeIteration(behavior, node, [dependency], 'fold', 8);
  assert.deepEqual(nodeInputs(node, [dependency], []), [{ name: 'value', type: 'integer' }, { name: 'values', type: 'collection', recordRef: patient }, { name: 'limit', type: 'integer' }]);
  assert.equal(node.inputs.item, undefined);
  assert.deepEqual(node.inputs.value, { input: 'initial' });
  assert.equal(behavior.bindings.result.port, 'result');
  configureNodeIteration(behavior, node, [dependency], 'once');
  assert.ok(nodeInputs(node, [dependency], []).some(p => p.name === 'item' && p.recordRef?.digest === patient.digest));
});

test('invalid limits and incompatible step boundaries do not modify the graph', () => {
  const { step, dependency, node, behavior } = fixture('until');
  for (const limit of [0, -1, 1.5, 65, NaN, Infinity]) {
    const before = structuredClone(behavior);
    assert.throws(() => configureNodeIteration(behavior, node, [dependency], 'until', limit), /whole number/);
    assert.deepEqual(behavior, before);
  }
  const before = structuredClone(behavior);
  assert.throws(() => configureNodeIteration(behavior, node, [dependency], 'fold', 3), /do not support/);
  assert.deepEqual(behavior, before);
  step.behavior.outputs[0]!.type = 'string';
  assert.deepEqual(iterationModes(step), []);
});

test('iteration requires the same exact accumulator identity and an unambiguous fold collection', () => {
  const { step } = fixture('fold');
  step.behavior.inputs[0] = { name: 'value', type: 'record', recordRef: patient };
  step.behavior.outputs[0] = { name: 'value', type: 'record', recordRef: { ...patient, digest: 'c'.repeat(64) } };
  assert.deepEqual(iterationModes(step), []);
  step.behavior.outputs[0]!.recordRef = { ...patient };
  assert.deepEqual(iterationModes(step), ['fold']);
  step.behavior.inputs.push({ name: 'values', type: 'integer' });
  assert.deepEqual(iterationModes(step), []);
});

test('changing an iteration limit preserves its explicit evidence summary setting', () => {
  const { dependency, node, behavior } = fixture('until');
  configureNodeIteration(behavior, node, [dependency], 'until', 8);
  node.iteration!.trace = 'summary';
  configureNodeIteration(behavior, node, [dependency], 'until', 16);
  assert.deepEqual(node.iteration, { mode: 'until', maxIterations: 16, trace: 'summary' });
  assert.equal(behavior.bindings.result.port, 'result');
  configureNodeIteration(behavior, node, [dependency], 'once');
  assert.equal(node.iteration, undefined);
});
