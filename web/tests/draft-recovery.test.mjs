import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript');

function draftHarness() {
 let pending,commits=[];
 const record=(name,revision=1)=>({key:'system',generation:'initial',revision,updated:'2026-11-17T00:00:00Z',data:JSON.stringify({draft:{name}})});
 const storage={namespaceDraftKey:key=>key,readDraftState:async()=>({generation:'initial',record:record('Original')}),readDraft:()=>pending.promise,draftBackups:async()=>[],commitDraft:async(key,revision,data)=>{commits.push({revision,data});return {...record('',revision+1),data}},draftsPaused:false,pauseDrafts(){},resumeDrafts(){},drainDraftWrites:async()=>{},maintenanceReloading:false};
 const source=ts.transpileModule(fs.readFileSync(new URL('../src/composables/useWorkspaceDraft.ts',import.meta.url),'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;
 const module={exports:{}};new Function('require','module','exports',source)(id=>id==='vue'?vue:storage,module,module.exports);
 Object.assign(globalThis,{window:{addEventListener(){},removeEventListener(){}},document:{addEventListener(){},removeEventListener(){}}});
 let recovery;const draft=vue.ref({name:'Empty'}),host=vue.createRenderer({createComment:()=>({}),insert(){},remove(){},parentNode(){},nextSibling(){}});
 const app=host.createApp({setup(){recovery=module.exports.useWorkspaceDraft('system',{draft});return()=>null}});app.mount({});
 const flush=async()=>{for(let i=0;i<10;i++){await Promise.resolve();await vue.nextTick()}};
 return {draft,recovery,commits,flush,record,deferRead(){let resolve,reject;const promise=new Promise((a,b)=>{resolve=a;reject=b});pending={promise};return {resolve,reject}},unmount:()=>app.unmount()};
}

test('loading a saved draft blocks autosave and overlapping recovery until its identity is restored',async()=>{
 const h=draftHarness();try{
  await h.recovery.ready;
  const pending=h.deferRead(),loading=h.recovery.loadSaved();await h.flush();
  assert.equal(h.recovery.status.value,'loading');
  h.draft.value={name:'Edit while recovery is loading'};await h.flush();
  assert.equal(h.commits.length,0,'a loading workspace cannot write against its previous revision');
  await h.recovery.loadSaved();
  pending.resolve(h.record('Restored',7));await loading;await h.flush();
  assert.equal(h.recovery.status.value,'saved');assert.equal(h.draft.value.name,'Restored');assert.equal(h.commits.length,0);
  h.draft.value.name='After recovery';await h.flush();
  assert.equal(h.commits[0].revision,7,'subsequent edits use the restored identity');
 }finally{h.unmount()}
});

test('backup recovery blocks editing while loading and commits against the current draft revision',async()=>{
 const h=draftHarness();try{
  await h.recovery.ready;
  const pending=h.deferRead(),loading=h.recovery.restoreBackup('backup');await h.flush();
  assert.equal(h.recovery.status.value,'loading');
  pending.resolve(h.record('Backup',42));await loading;await h.flush();
  assert.equal(h.draft.value.name,'Backup');assert.equal(h.recovery.status.value,'saved');
  assert.equal(h.commits.length,1);assert.equal(h.commits[0].revision,1,'a checkpoint revision is not the active draft revision');
 }finally{h.unmount()}
});

test('failed saved-draft reads keep the current values and expose a recoverable error',async()=>{
 const h=draftHarness();try{
  await h.recovery.ready;
  const pending=h.deferRead(),loading=h.recovery.loadSaved();await h.flush();
  pending.reject(new Error('unavailable'));await loading;await h.flush();
  assert.equal(h.recovery.status.value,'error');assert.equal(h.draft.value.name,'Original');assert.equal(h.commits.length,0);
 }finally{h.unmount()}
});
