import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import { createRequire } from 'node:module';
import { parseComponentDocument } from '../src/componentDesignTypes.ts';

const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript');
const clone=value=>JSON.parse(JSON.stringify(value));

function documentWithLayout(){
 const document=parseComponentDocument(fs.readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
 document.definitions[0].flow={entry:'start',nodes:[{id:'start',kind:'start',label:'Start'},{id:'invoke',kind:'component',label:'First owned occurrence',childId:document.definitions[0].children[0].id},{id:'end',kind:'end',label:'Accepted'}],edges:[{id:'begin',source:'start',target:'invoke'},{id:'complete',source:'invoke',target:'end'}]};
 document.definitions[0].editor={flowPositions:{start:{x:120.5,y:80.25},invoke:{x:625.75,y:370.5},end:{x:720.5,y:800.75}}};
 document.definitions[1].editor={flowPositions:{start:{x:42.5,y:180.75}}};
 return document;
}

// Run the real autosave/recovery composable with only its storage and browser
// boundaries replaced. The entire project snapshot crosses these boundaries.
function persistenceHarness(){
 const project=documentWithLayout(),initial={project,selection:{definitionId:project.root,path:[project.root]},editorStates:{pending:{advancedJSON:'Retain this pending editor buffer'}}};
 const key='user:layout-test:component-design',makeRecord=(data,revision=1)=>({key,generation:'initial',revision,updated:'2026-11-17T00:00:00Z',data:JSON.stringify(data)});
 let saved=makeRecord(initial),blob;
 const backups=new Map(),commits=[];
 const storage={
  namespaceDraftKey:workspace=>`user:layout-test:${workspace}`,
  readDraftState:async()=>({generation:'initial',record:clone(saved)}),
  readDraft:async requested=>clone(backups.get(requested)||saved),
  draftBackups:async()=>[],
  commitDraft:async(requested,revision,data,archive,generation)=>{
   assert.equal(requested,key);assert.equal(generation,'initial');assert.equal(revision,saved.revision,'the active draft revision fences recovery writes');
   commits.push({revision,data,archive});saved={...saved,revision:revision+1,data};return clone(saved);
  },
  draftsPaused:false,pauseDrafts(){},resumeDrafts(){},drainDraftWrites:async()=>{},maintenanceReloading:false,
 };
 const source=ts.transpileModule(fs.readFileSync(new URL('../src/composables/useWorkspaceDraft.ts',import.meta.url),'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;
 const module={exports:{}};new Function('require','module','exports',source)(id=>id==='vue'?vue:storage,module,module.exports);
 const oldWindow=globalThis.window,oldDocument=globalThis.document,oldCreate=URL.createObjectURL,oldRevoke=URL.revokeObjectURL;
 Object.assign(globalThis,{window:{addEventListener(){},removeEventListener(){}},document:{addEventListener(){},removeEventListener(){},createElement:()=>({click(){}})}});
 URL.createObjectURL=value=>{blob=value;return 'blob:layout-test'};URL.revokeObjectURL=()=>{};
 const fields={project:vue.ref({}),selection:vue.ref({}),editorStates:vue.ref({})};
 let recovery;
 const renderer=vue.createRenderer({createComment:()=>({}),insert(){},remove(){},parentNode(){},nextSibling(){}});
 const app=renderer.createApp({setup(){recovery=module.exports.useWorkspaceDraft('component-design',fields);return()=>null}});app.mount({});
 const flush=async()=>{for(let i=0;i<12;i++){await Promise.resolve();await vue.nextTick()}};
 return {fields,recovery,commits,flush,backups,makeRecord,get saved(){return saved},set saved(value){saved=value},get blob(){return blob},unmount(){app.unmount();globalThis.window=oldWindow;globalThis.document=oldDocument;URL.createObjectURL=oldCreate;URL.revokeObjectURL=oldRevoke}};
}

test('dragging canvas nodes autosaves per-definition positions without rewriting authored flow or typed wires',async()=>{
 const h=persistenceHarness();try{
  await h.recovery.ready;
  const before=clone(h.fields.project.value),flow=clone(before.definitions[0].flow),connections=clone(before.definitions[0].connections);
  h.fields.project.value.definitions[0].editor.flowPositions.invoke={x:910.25,y:460.5};
  await h.flush();await h.recovery.flush();
  assert.equal(h.recovery.status.value,'saved');assert.equal(h.recovery.unsaved(),false);assert.equal(h.commits.length,1);
  const persisted=parseComponentDocument(JSON.stringify(JSON.parse(h.saved.data).project));
  assert.deepEqual(persisted.definitions[0].editor.flowPositions.invoke,{x:910.25,y:460.5});
  assert.deepEqual(persisted.definitions[1].editor.flowPositions,before.definitions[1].editor.flowPositions,'identical node IDs in other definitions retain their own layout');
  assert.deepEqual(persisted.definitions[0].flow,flow);assert.deepEqual(persisted.definitions[0].connections,connections);
 }finally{h.unmount()}
});

test('saved-draft reload and recovery export retain exact canvas positions and pending authoring buffers',async()=>{
 const h=persistenceHarness();try{
  await h.recovery.ready;
  const restored=JSON.parse(h.saved.data);restored.project.definitions[0].editor.flowPositions.invoke={x:300.5,y:940.25};h.saved=h.makeRecord(restored,7);
  await h.recovery.loadSaved();await h.flush();
  assert.deepEqual(h.fields.project.value.definitions[0].editor.flowPositions.invoke,{x:300.5,y:940.25});assert.equal(h.commits.length,0,'restoring a saved layout does not create a spurious edit');
  h.recovery.exportRecovery();
  const recovery=JSON.parse(await h.blob.text());
  assert.deepEqual(recovery.project,restored.project);assert.deepEqual(recovery.editorStates,restored.editorStates);
  h.fields.project.value.definitions[0].editor.flowPositions.invoke.x=400.75;await h.flush();
  assert.equal(h.commits[0].revision,7);assert.equal(JSON.parse(h.saved.data).project.definitions[0].editor.flowPositions.invoke.x,400.75);
 }finally{h.unmount()}
});

test('backup recovery restores layout with current revision fencing and preserves definition scopes',async()=>{
 const h=persistenceHarness();try{
  await h.recovery.ready;
  const snapshot=JSON.parse(h.saved.data);snapshot.project.definitions[0].editor.flowPositions.start={x:420.5,y:180.25};snapshot.project.definitions[1].editor.flowPositions.start={x:85.5,y:280.75};
  h.backups.set('old-layout',h.makeRecord(snapshot,42));
  await h.recovery.restoreBackup('old-layout');await h.flush();
  assert.equal(h.recovery.status.value,'saved');assert.equal(h.commits.length,1);assert.equal(h.commits[0].revision,1);assert.equal(h.commits[0].archive,true);
  assert.deepEqual(h.fields.project.value,snapshot.project);assert.deepEqual(JSON.parse(h.saved.data).project,snapshot.project);
 }finally{h.unmount()}
});
