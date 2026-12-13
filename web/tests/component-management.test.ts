import test from 'node:test';
import assert from 'node:assert/strict';
import { componentDeleteReason, componentLock, componentReferences } from '../src/componentManagement.ts';
import { componentDesignStamp } from '../src/componentFlowPositions.ts';
import type { ComponentDefinitionDraft, ComponentDesignDocument, DesignChild } from '../src/componentDesignTypes.ts';

const child = (id: string, definitionId?: string, name = id): DesignChild => ({ id, name, ...(definitionId ? { definitionId } : {}), ports: [] });
function definition(id: string, children: DesignChild[] = [], editor?: Record<string, unknown>): ComponentDefinitionDraft {
  return { id, name: id.toUpperCase(), version: '1.0.0', description: '', ports: [], aspects: [], children, connections: [], ...(editor ? { editor } : {}) };
}
const document = (...definitions: ComponentDefinitionDraft[]): ComponentDesignDocument => ({ schemaVersion: 1, root: definitions[0]?.id || '', definitions });
function freeze<T>(value: T): T {
  if (value && typeof value === 'object') { Object.freeze(value); for (const part of Object.values(value)) freeze(part); }
  return value;
}

test('direct locks protect their component and the default subtree, regardless of the main document root', () => {
  const value = document(definition('unrelated'), definition('parent', [child('middle-call', 'middle')], { locked: true }), definition('middle', [child('leaf-call', 'leaf')]), definition('leaf'));
  assert.deepEqual(componentLock(value, 'parent'), { locked: true, direct: true, owners: [{ id: 'parent', name: 'PARENT' }], reason: 'Locked by PARENT. Unlock the protecting component before editing or deleting.' });
  for (const id of ['middle', 'leaf']) {
    const lock = componentLock(value, id);
    assert.equal(lock.locked, true); assert.equal(lock.direct, false); assert.deepEqual(lock.owners, [{ id: 'parent', name: 'PARENT' }]);
  }
  assert.deepEqual(componentLock(value, 'unrelated'), { locked: false, direct: false, owners: [], reason: '' });
});

test('a shared descendant reports every protecting lock once, preserving definition order', () => {
  const value = document(definition('left', [child('one', 'shared'), child('two', 'shared')], { locked: true }), definition('right', [child('call', 'middle')], { locked: true }), definition('middle', [child('call', 'shared')]), definition('shared', [], { locked: true }));
  const result = componentLock(value, 'shared');
  assert.equal(result.direct, true);
  assert.deepEqual(result.owners, [{ id: 'left', name: 'LEFT' }, { id: 'right', name: 'RIGHT' }, { id: 'shared', name: 'SHARED' }]);
  assert.match(result.reason, /LEFT, RIGHT, SHARED/);
});

test('component-only scope protects the owner without weakening an ancestor subtree lock', () => {
  const local = definition('local', [child('leaf-call', 'leaf')], { locked: true, lockScope: 'component' }), leaf = definition('leaf');
  const value = document(local, leaf);
  assert.equal(componentLock(value, 'local').locked, true); assert.equal(componentLock(value, 'leaf').locked, false);
  value.definitions.unshift(definition('outer', [child('local-call', 'local')], { locked: true }));
  assert.deepEqual(componentLock(value, 'leaf').owners, [{ id: 'outer', name: 'OUTER' }]);
  assert.deepEqual(componentLock(value, 'local').owners, [{ id: 'outer', name: 'OUTER' }, { id: 'local', name: 'LOCAL' }]);
  local.editor!.lockScope = 'unknown-future-scope';
  assert.deepEqual(componentLock(value, 'leaf').owners.map(owner => owner.id), ['outer', 'local'], 'only the explicit component scope narrows a lock');
});

test('cycle traversal terminates, includes reachable siblings and ignores unresolved or absent targets', () => {
  const value = document(definition('a', [child('self', 'a'), child('b-call', 'b'), child('placeholder'), child('missing', 'absent')], { locked: true }), definition('b', [child('back', 'a'), child('leaf', 'leaf')]), definition('leaf'));
  assert.deepEqual(componentLock(value, 'a').owners.map(owner => owner.id), ['a']);
  assert.deepEqual(componentLock(value, 'b').owners.map(owner => owner.id), ['a']);
  assert.deepEqual(componentLock(value, 'leaf').owners.map(owner => owner.id), ['a']);
  assert.deepEqual(componentLock(value, 'absent'), { locked: false, direct: false, owners: [], reason: '' });
  value.definitions[0]!.editor!.locked = 'true';
  assert.equal(componentLock(value, 'leaf').locked, false, 'untrusted metadata must explicitly use the boolean true');
});

test('references include each external occurrence, excluding self references even when the target is the root', () => {
  const value = document(definition('target', [child('self', 'target')]), definition('parent', [child('first', 'target', 'First call'), child('second', 'target', 'Second call'), child('unrelated', 'other')]), definition('other', [child('last', 'target', 'Last call')]));
  assert.deepEqual(componentReferences(value, 'target'), [
    { definitionId: 'parent', name: 'PARENT', childId: 'first', childName: 'First call' },
    { definitionId: 'parent', name: 'PARENT', childId: 'second', childName: 'Second call' },
    { definitionId: 'other', name: 'OTHER', childId: 'last', childName: 'Last call' },
  ]);
  assert.equal(componentDeleteReason(value, 'target'), 'Used by PARENT, OTHER. Remove its owned references before deleting this component.');
});

test('deletion allows isolated roots and self-only cycles but blocks external cycles and prioritizes locks', () => {
  const value = document(definition('a', [child('self', 'a')]), definition('b'));
  assert.equal(componentDeleteReason(value, 'a'), ''); assert.equal(componentDeleteReason(value, 'b'), '');
  assert.equal(componentDeleteReason(value, 'absent'), 'This component no longer exists.');
  value.definitions[0]!.children.push(child('b-call', 'b'));
  value.definitions[1]!.children.push(child('back', 'a'));
  assert.match(componentDeleteReason(value, 'a'), /^Used by B\./); assert.match(componentDeleteReason(value, 'b'), /^Used by A\./);
  value.definitions[0]!.editor = { locked: true };
  assert.equal(componentDeleteReason(value, 'a'), componentLock(value, 'a').reason);
  assert.equal(componentDeleteReason(value, 'b'), componentLock(value, 'b').reason, 'inherited locks take precedence over reference diagnostics');
});

test('lock metadata remains hash-neutral and helpers neither mutate frozen inputs nor expose their metadata', () => {
  const value = document(definition('parent', [child('leaf-call', 'leaf')]), definition('leaf'));
  const beforeStamp = componentDesignStamp(value);
  value.definitions[0]!.editor = { locked: true, lockScope: 'subtree', flowPositions: { start: { x: 20, y: 40 } } };
  value.definitions[1]!.editor = { locked: true, lockScope: 'component' };
  assert.equal(componentDesignStamp(value), beforeStamp);
  const before = structuredClone(value); freeze(value);
  const lock = componentLock(value, 'leaf'), references = componentReferences(value, 'leaf');
  assert.match(componentDeleteReason(value, 'leaf'), /^Locked by/);
  lock.owners[0]!.name = 'changed by caller'; references[0]!.childName = 'changed by caller';
  assert.deepEqual(value, before);
  assert.deepEqual(componentLock(value, 'leaf').owners.map(owner => owner.name), ['PARENT', 'LEAF']);
});

test('a 32-definition cyclic workspace checks every reachable definition within its visited bound', () => {
  const definitions = Array.from({ length: 32 }, (_, index) => definition('part-' + index, [child('next', 'part-' + ((index + 1) % 32))]));
  definitions[0]!.editor = { locked: true }; definitions[31]!.editor = { locked: true, lockScope: 'component' };
  const value = document(...definitions);
  assert.deepEqual(componentLock(value, 'part-31').owners.map(owner => owner.id), ['part-0', 'part-31']);
  assert.deepEqual(componentLock(value, 'part-30').owners.map(owner => owner.id), ['part-0']);
  assert.equal(componentReferences(value, 'part-0').length, 1);
});
