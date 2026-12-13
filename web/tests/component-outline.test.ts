import test from 'node:test';
import assert from 'node:assert/strict';
import { computed, ref } from 'vue';
import { componentOutline } from '../src/componentOutline.ts';
import type { ComponentDefinitionDraft, ComponentDesignDocument, DesignChild, DesignSelection } from '../src/componentDesignTypes.ts';

function definition(id: string, name = id, children: DesignChild[] = []): ComponentDefinitionDraft {
  return { id, name, version: '1.0.0', description: '', ports: [], aspects: [], children, connections: [] };
}
const child = (id: string, definitionId?: string, name = id): DesignChild => ({ id, name, ...(definitionId ? { definitionId } : {}), ports: [] });
function fixture(): ComponentDesignDocument {
  return { schemaVersion: 1, root: 'root', definitions: [
    definition('root', 'Top design', [child('left', 'middle', 'Left occurrence'), child('right', 'middle', 'Right occurrence'), child('pending', undefined, 'Unresolved work'), child('broken', 'absent', 'Missing implementation')]),
    definition('middle', 'Reusable middle', [child('leaf-call', 'leaf', 'Leaf occurrence')]),
    definition('leaf', 'Reusable leaf'),
    definition('other-root', 'Independent design', [child('nested', 'middle', 'Other middle')]),
  ] };
}
function freeze<T>(value: T): T {
  if (value && typeof value === 'object') { Object.freeze(value); for (const part of Object.values(value)) freeze(part); }
  return value;
}

test('a valid drilled occurrence retains its top design, ancestors, siblings and repeated reusable occurrences', () => {
  const document = fixture(), selection = { definitionId: 'leaf', path: ['root', 'right', 'leaf-call'] };
  const outline = componentOutline(document, selection);
  assert.equal(outline.rootId, 'root'); assert.deepEqual(outline.path, selection.path); assert.equal(outline.truncated, false);
  assert.deepEqual(outline.rows.map(row => [row.name, row.definitionId, row.depth, row.placeholder]), [
    ['Top design', 'root', 0, false], ['Left occurrence', 'middle', 1, false], ['Leaf occurrence', 'leaf', 2, false],
    ['Right occurrence', 'middle', 1, false], ['Leaf occurrence', 'leaf', 2, false],
    ['Unresolved work', 'root', 1, true], ['Missing implementation (missing definition)', 'root', 1, true],
  ]);
  assert.deepEqual(outline.rows.filter(row => row.definitionId === 'leaf').map(row => row.path), [['root', 'left', 'leaf-call'], ['root', 'right', 'leaf-call']]);
  assert.equal(new Set(outline.rows.map(row => row.key)).size, outline.rows.length);
});

test('direct library opens show the selected subtree and a valid independent design can supply its own context', () => {
  const document = fixture();
  const direct = componentOutline(document, { definitionId: 'middle', path: ['middle'] });
  assert.equal(direct.rootId, 'middle'); assert.deepEqual(direct.path, ['middle']);
  assert.deepEqual(direct.rows.map(row => row.name), ['Reusable middle', 'Leaf occurrence']);
  const another = componentOutline(document, { definitionId: 'leaf', path: ['other-root', 'nested', 'leaf-call'] });
  assert.equal(another.rootId, 'other-root'); assert.deepEqual(another.path, ['other-root', 'nested', 'leaf-call']);
  assert.deepEqual(another.rows.map(row => row.name), ['Independent design', 'Other middle', 'Leaf occurrence']);
  assert.equal(document.root, 'root', 'outline context never changes the canonical main design');
});

test('missing roots, stale links, extra segments and malformed restored paths fall back to the selected definition', () => {
  const document = fixture();
  const paths: unknown[] = [undefined, null, false, 7, {}, 'root/right/leaf-call', [], ['absent'], ['absent', 'right'],
    ['root'], ['root', 'right'], ['root', 'not-a-child', 'leaf-call'], ['root', 'broken'],
    ['root', 'right', 'leaf-call', 'extra'], ['root', 7], ['root', null], ['root', {}], ['root', undefined]];
  for (const path of paths) {
    const result = componentOutline(document, { definitionId: 'leaf', path } as DesignSelection);
    assert.equal(result.rootId, 'leaf', JSON.stringify(path)); assert.deepEqual(result.path, ['leaf']);
    assert.deepEqual(result.rows.map(row => row.name), ['Reusable leaf']);
  }
  document.root = 'nonexistent-main-design';
  assert.equal(componentOutline(document, { definitionId: 'leaf', path: ['root', 'right', 'leaf-call'] }).rootId, 'root', 'a valid occurrence context does not depend on document.root');
});

test('an invalid selected definition produces no outline even when its occurrence path reaches a valid one', () => {
  for (const definitionId of ['', 'absent']) assert.deepEqual(componentOutline(fixture(), { definitionId, path: ['root', 'right', 'leaf-call'] }), { rootId: '', path: [], rows: [], truncated: false });
  assert.deepEqual(componentOutline({ schemaVersion: 1, root: '', definitions: [] }, { definitionId: '', path: [] }), { rootId: '', path: [], rows: [], truncated: false });
});

test('placeholder rows retain their owner occurrence and child identity without changing declared boundaries', () => {
  const document = fixture(), pending = document.definitions[0]!.children.find(item => item.id === 'pending')!;
  pending.ports = [{ name: 'observation', direction: 'input', type: 'record', recordRef: { contractId: 'test.observation', version: '1.0.0', digest: 'a'.repeat(64), record: 'Observation' } }];
  const selection = { definitionId: 'root', path: ['root'], childId: 'pending' }, before = structuredClone({ document, selection });
  const result = componentOutline(freeze(document), freeze(selection));
  assert.deepEqual(result.rows.find(row => row.childId === 'pending'), { key: JSON.stringify(['root', 'pending']), name: 'Unresolved work', definitionId: 'root', path: ['root'], depth: 1, placeholder: true, childId: 'pending' });
  assert.deepEqual(result.rows.find(row => row.childId === 'broken'), { key: JSON.stringify(['root', 'broken']), name: 'Missing implementation (missing definition)', definitionId: 'root', path: ['root'], depth: 1, placeholder: true, childId: 'broken' });
  result.path.push('caller-only'); result.rows[0]!.path.push('row-only');
  assert.deepEqual({ document, selection }, before, 'reading or changing returned paths cannot alter the authored document or selection');
});

test('branch-local cycle detection includes one repeated occurrence and still expands siblings', () => {
  const document: ComponentDesignDocument = { schemaVersion: 1, root: 'a', definitions: [definition('a', 'A', [child('to-b', 'b', 'B call'), child('sibling', 'leaf', 'Sibling')]), definition('b', 'B', [child('back-to-a', 'a', 'Repeated A')]), definition('leaf', 'Leaf')] };
  const result = componentOutline(document, { definitionId: 'a', path: ['a', 'to-b', 'back-to-a'] });
  assert.deepEqual(result.path, ['a', 'to-b', 'back-to-a']);
  assert.deepEqual(result.rows.map(row => [row.name, row.depth]), [['A', 0], ['B call', 1], ['Repeated A', 2], ['Sibling', 1]]);
  assert.equal(result.truncated, false, 'cycle termination is distinct from a size/depth limit');
});

test('row keys distinguish paths whose slash-joined strings would collide', () => {
  const document: ComponentDesignDocument = { schemaVersion: 1, root: 'root', definitions: [definition('root', 'Root', [child('a/b', 'leaf', 'Direct'), child('a', 'middle', 'Nested')]), definition('middle', 'Middle', [child('b', 'leaf', 'Nested leaf')]), definition('leaf', 'Leaf')] };
  const rows = componentOutline(document, { definitionId: 'root', path: ['root'] }).rows;
  const leaves = rows.filter(row => row.definitionId === 'leaf');
  assert.equal(leaves[0]!.path.join('/'), leaves[1]!.path.join('/')); assert.notEqual(leaves[0]!.key, leaves[1]!.key);
  for (const row of rows) assert.equal(row.key, JSON.stringify(row.path));
});

test('a saved occurrence can close a cycle but cannot continue beyond the visible closing row', () => {
  const document: ComponentDesignDocument = { schemaVersion: 1, root: 'a', definitions: [definition('a', 'A', [child('self', 'a'), child('to-b', 'b')]), definition('b', 'B', [child('back', 'a')])] };
  assert.deepEqual(componentOutline(document, { definitionId: 'a', path: ['a', 'self'] }).path, ['a', 'self']);
  assert.deepEqual(componentOutline(document, { definitionId: 'a', path: ['a', 'to-b', 'back'] }).path, ['a', 'to-b', 'back']);
  assert.deepEqual(componentOutline(document, { definitionId: 'a', path: ['a', 'self', 'self'] }).path, ['a']);
  const hidden = componentOutline(document, { definitionId: 'b', path: ['a', 'self', 'to-b'] });
  assert.equal(hidden.rootId, 'b'); assert.deepEqual(hidden.path, ['b']);
});

test('saved paths respect the same sixteen-hop depth boundary as visible rows', () => {
  const definitions = Array.from({ length: 19 }, (_, index) => definition('level-' + index));
  for (let index = 0; index < definitions.length - 1; index++) definitions[index]!.children.push(child('next', definitions[index + 1]!.id));
  const document: ComponentDesignDocument = { schemaVersion: 1, root: 'level-0', definitions };
  const visiblePath = ['level-0', ...Array(16).fill('next')];
  const visible = componentOutline(document, { definitionId: 'level-16', path: visiblePath });
  assert.equal(visible.rootId, 'level-0'); assert.deepEqual(visible.path, visiblePath);
  assert.ok(visible.rows.some(row => JSON.stringify(row.path) === JSON.stringify(visible.path)));
  const hidden = componentOutline(document, { definitionId: 'level-17', path: [...visiblePath, 'next'] });
  assert.equal(hidden.rootId, 'level-17'); assert.deepEqual(hidden.path, ['level-17']);
});

test('the 200-row cap includes placeholders and does not flag an exactly complete outline', () => {
  const groups = Array.from({ length: 10 }, (_, index) => definition('group-' + index, 'Group ' + index, Array.from({ length: 20 }, (_, slot) => child('pending-' + slot))));
  const root = definition('root', 'Root', groups.map(group => child('call-' + group.id, group.id))), document: ComponentDesignDocument = { schemaVersion: 1, root: root.id, definitions: [root, ...groups] };
  const limited = componentOutline(document, { definitionId: root.id, path: [root.id] });
  assert.equal(limited.rows.length, 200); assert.equal(limited.truncated, true); assert.equal(limited.rows.filter(row => row.placeholder).length, 189);
  assert.ok(limited.rows.every(row => row.depth >= 0 && row.depth <= 16));
  const exactGroups = Array.from({ length: 9 }, (_, index) => definition('exact-' + index, 'Exact ' + index, Array.from({ length: 21 }, (_, slot) => child('pending-' + slot))));
  const exactRoot = definition('exact-root', 'Exact root', [...exactGroups.map(group => child('call-' + group.id, group.id)), child('last-placeholder')]);
  const exact = componentOutline({ schemaVersion: 1, root: exactRoot.id, definitions: [exactRoot, ...exactGroups] }, { definitionId: exactRoot.id, path: [exactRoot.id] });
  assert.equal(exact.rows.length, 200); assert.equal(exact.truncated, false);
});

test('depths stop at 16 and report only descendants actually omitted by that limit', () => {
  const definitions = Array.from({ length: 18 }, (_, index) => definition('level-' + index));
  for (let index = 0; index < definitions.length - 1; index++) definitions[index]!.children.push(child('next', definitions[index + 1]!.id));
  const document: ComponentDesignDocument = { schemaVersion: 1, root: 'level-0', definitions };
  const result = componentOutline(document, { definitionId: 'level-0', path: ['level-0'] });
  assert.equal(result.rows.length, 17); assert.equal(result.rows.at(-1)!.depth, 16); assert.equal(result.truncated, true);
  definitions[16]!.children = [];
  const complete = componentOutline(document, { definitionId: 'level-0', path: ['level-0'] });
  assert.equal(complete.rows.length, 17); assert.equal(complete.truncated, false);
});

test('a computed outline follows live names, resolution and stale ancestry without caching canonical objects', () => {
  const document = ref(fixture()), selection = ref<DesignSelection>({ definitionId: 'leaf', path: ['root', 'right', 'leaf-call'] });
  const outline = computed(() => componentOutline(document.value, selection.value));
  assert.equal(outline.value.rows[3]!.name, 'Right occurrence');
  document.value.definitions[0]!.children[1]!.name = 'Renamed occurrence'; assert.equal(outline.value.rows[3]!.name, 'Renamed occurrence');
  document.value.definitions[0]!.name = 'Renamed design'; assert.equal(outline.value.rows[0]!.name, 'Renamed design');
  const unresolved = document.value.definitions[0]!.children.find(item => item.id === 'pending')!;
  unresolved.definitionId = 'leaf'; assert.equal(outline.value.rows.find(row => row.key === JSON.stringify(['root', 'pending']))!.placeholder, false);
  document.value.definitions[0]!.children = document.value.definitions[0]!.children.filter(item => item.id !== 'right');
  assert.equal(outline.value.rootId, 'leaf'); assert.deepEqual(outline.value.path, ['leaf']);
  document.value.definitions[2]!.name = 'Renamed reusable leaf'; assert.equal(outline.value.rows[0]!.name, 'Renamed reusable leaf');
  selection.value = { definitionId: 'middle', path: ['middle'] }; assert.equal(outline.value.rootId, 'middle'); assert.equal(outline.value.rows.length, 2);
});
