#!/usr/bin/env node
// Run against a disposable authenticated studio: evaluations retain evidence.
import assert from 'node:assert/strict';
import {readFile} from 'node:fs/promises';
import {authenticatedFetch as fetch} from './auth-client.mjs';

const base=(process.env.STUDIO_URL||'http://127.0.0.1:8080').replace(/\/$/,'');
const document=JSON.parse(await readFile(new URL('../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
async function post(path,body,status=200){
 const response=await fetch(base+'/api'+path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body),signal:AbortSignal.timeout(30000)});
 const value=await response.json();assert.equal(response.status,status,`${path}: ${JSON.stringify(value).slice(0,1500)}`);return value;
}
const root=document.definitions.find(d=>d.id===document.root);
assert.ok(root?.children.length,'the independent fixture must contain child instances');
const prepared=await post('/component-designs/prepare',document);
assert.equal(prepared.check.draftValid,true);assert.equal(prepared.check.readyToRun,true,JSON.stringify(prepared.check.issues));assert.ok(prepared.bundle);
const identities=prepared.bundle.packages.map(lock=>lock.package.id+'@'+lock.package.version);
assert.equal(new Set(identities).size,identities.length,'reuse must retain one lock for each exact definition');

const draft=structuredClone(document),draftRoot=draft.definitions.find(d=>d.id===draft.root),child=draftRoot.children[0];
const target=draft.definitions.find(d=>d.id===child.definitionId),instanceID=child.id;
child.ports=target.ports.map(({binding,...port})=>port);delete child.definitionId;
const unresolved=await post('/component-designs/prepare',draft);
assert.equal(unresolved.check.draftValid,true);assert.equal(unresolved.check.readyToRun,false);assert.equal(unresolved.bundle,undefined);
assert.ok(unresolved.check.instances.some(instance=>instance.placeholder));
child.definitionId=target.id;assert.equal(child.id,instanceID);
assert.equal((await post('/component-designs/prepare',draft)).check.readyToRun,true,'fulfilling a compatible boundary must retain the instance and its wires');

// A reusable leaf remains testable while an unrelated parent is unfinished.
const leaf=draft.definitions.find(d=>!d.children.length&&d.tests?.length);assert.ok(leaf);
delete child.definitionId;
assert.equal((await post('/component-designs/prepare',{...draft,root:leaf.id})).check.readyToRun,true);

let cases=0;
for(const definition of document.definitions){
 if(!definition.tests?.length)continue;
 const result=await post('/component-designs/prepare',{...document,root:definition.id});assert.equal(result.check.readyToRun,true,JSON.stringify(result.check.issues));
 for(const test of definition.tests){
  const record=await post('/components/evaluate',{bundle:result.bundle,inputs:test.inputs},201);
  assert.deepEqual(record.result.outputs,test.expected,`${definition.name}: ${test.name}`);cases++;
 }
 const tested=await post('/components/test',{bundle:result.bundle});assert.equal(tested.passed,true,JSON.stringify(tested));
}
assert.ok(cases>=3,'independent expectations must exercise all three hierarchy levels');
const incompatible=structuredClone(document);incompatible.definitions.find(d=>d.id===incompatible.root).ports[0].type='boolean';
assert.equal((await post('/component-designs/prepare',incompatible)).check.readyToRun,false);
const metadata=structuredClone(document);metadata.editor={selected:'presentation only'};metadata.definitions[0].editor={position:{x:42,y:84}};
assert.equal((await post('/component-designs/check',metadata)).check.documentHash,prepared.check.documentHash);
await post('/component-designs/check',{...document,unexpected:true},400);
console.log(`Component design API acceptance passed: draft placeholders, compatible fulfillment, independent definition testing (${cases} cases), reuse, typed boundaries and semantic hashes.`);
