import test from 'node:test';
import assert from 'node:assert/strict';
import { effectScope, ref } from 'vue';
import { useEvidenceReference } from '../src/composables/useEvidenceReference.ts';

test('collection evidence is referenced without copying a large run into a portable draft', async () => {
  const scope = effectScope();
  const record = ref<{id: string; large: boolean; payload: string} | null>(null);
  const reference = scope.run(() => useEvidenceReference(record, value => value.large))!;
  record.value = { id: 'saved-large-run', large: true, payload: 'x'.repeat(3 * 1024 * 1024) };
  const snapshot = JSON.stringify({ record: reference.persistedRecord.value, recordId: reference.recordId.value });
  assert.ok(snapshot.length < 100);
  assert.equal(record.value.payload.length, 3 * 1024 * 1024);
  assert.equal(reference.recordId.value, 'saved-large-run');
  record.value = null;
  assert.equal(await reference.restore(async id => ({ id, large: true, payload: 'restored from immutable history' })), true);
  assert.equal(record.value?.id, 'saved-large-run');
  scope.stop();
});

test('legacy evidence remains in the draft and a delayed restore cannot replace a newer run', async () => {
  const scope = effectScope();
  const record = ref<{id: string; large: boolean} | null>({ id: 'legacy', large: false });
  const reference = scope.run(() => useEvidenceReference(record, value => value.large))!;
  assert.deepEqual(reference.persistedRecord.value, { id: 'legacy', large: false });
  record.value = null;
  reference.recordId.value = 'old';
  let finish!: (value: {id: string; large: boolean}) => void;
  const restored = reference.restore(() => new Promise(resolve => { finish = resolve; }));
  record.value = { id: 'new', large: true };
  finish({ id: 'old', large: true });
  assert.equal(await restored, false);
  assert.equal(record.value.id, 'new');
  scope.stop();
});

test('a disposed owner never adopts late evidence and a failed history read retains its reference', async () => {
  const scope = effectScope();
  const record = ref<{id: string; large: boolean} | null>(null);
  const reference = scope.run(() => useEvidenceReference(record, value => value.large))!;
  reference.recordId.value = 'history-id';
  await assert.rejects(reference.restore(async () => { throw new Error('unavailable'); }), /unavailable/);
  assert.equal(reference.recordId.value, 'history-id');
  let finish!: (value: {id: string; large: boolean}) => void;
  const restored = reference.restore(() => new Promise(resolve => { finish = resolve; }));
  scope.stop();
  finish({ id: 'history-id', large: true });
  assert.equal(await restored, false);
  assert.equal(record.value, null);
});
