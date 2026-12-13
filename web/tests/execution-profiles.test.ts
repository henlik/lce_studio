import test from 'node:test';
import assert from 'node:assert/strict';
import { setEvaluationProfile } from '../src/executionProfiles.ts';

test('standard roundtrip preserves the exact legacy serialized artifact', () => {
  const original = { id: 'existing.model', nested: { evaluationProfile: 'collections' as const }, state: [] };
  const model = structuredClone(original) as typeof original & { evaluationProfile?: 'collections' };
  setEvaluationProfile(model, 'collections');
  assert.equal(model.evaluationProfile, 'collections');
  assert.equal(model.nested.evaluationProfile, 'collections');
  setEvaluationProfile(model, '');
  assert.equal(JSON.stringify(model), JSON.stringify(original));
  assert.ok(!Object.hasOwn(model, 'evaluationProfile'));
});

test('unknown execution profiles cannot silently enlarge a calculation budget', () => {
  const model = { evaluationProfile: 'collections' as const };
  const before = structuredClone(model);
  for (const profile of ['unlimited', 'Collections', 'standard']) {
    assert.throws(() => setEvaluationProfile(model, profile), /Choose Standard/);
    assert.deepEqual(model, before);
  }
});
