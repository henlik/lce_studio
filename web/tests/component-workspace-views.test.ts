import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {parseComponentDocument,type ComponentDefinitionDraft,type ComponentFacet} from '../src/componentDesignTypes.ts';
import {componentWorkspaceView,componentWorkspaceViews,normalizeComponentWorkspaceView} from '../src/componentWorkspaceViews.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
function definitions(){
 const document=fixture(),pure=document.definitions.find(definition=>definition.id==='test.leaf')!,parent=document.definitions[0]!;
 const planned=structuredClone(pure);planned.flow={entry:'start',nodes:[{id:'start',kind:'start',label:'Start'},{id:'end',kind:'end',label:'Complete'}],edges:[{id:'finish',source:'start',target:'end'}]};
 return {document,pure,parent,planned};
}

test('each workspace view has one distinct purpose and preserves stable facet IDs',()=>{
 assert.deepEqual(componentWorkspaceViews.map(({id,label})=>({id,label})),[
  {id:'flow',label:'Process flow'},{id:'interface',label:'Inputs & calculations'},{id:'data',label:'Data'},{id:'state',label:'State'},{id:'messages',label:'Messages'},{id:'workflow',label:'Workflow implementation'},{id:'children',label:'Components & wiring'},{id:'tests',label:'Tests & evaluation'},
 ]);
 assert.equal(new Set(componentWorkspaceViews.map(view=>view.id)).size,8);
 for(const view of componentWorkspaceViews){assert.ok(view.title.trim());assert.ok(view.description.trim());assert.equal(componentWorkspaceView(view.id),view);assert.doesNotMatch(JSON.stringify(view),/hospital|patient|reception/i);}
 for(const invalid of [undefined,null,'not-a-view',42,{},[]])assert.equal(componentWorkspaceView(invalid).id,'flow');
});

test('legacy saved view migration distinguishes process plans, calculations, wiring and executable workflows',()=>{
 const {pure,parent,planned}=definitions();
 const cases:{name:string;facet:unknown;mode:unknown;definition?:ComponentDefinitionDraft;expected:ComponentFacet}[]=[
  {name:'legacy child process canvas',facet:'children',mode:'flow',definition:parent,expected:'flow'},
  {name:'legacy child wiring canvas',facet:'children',mode:'structure',definition:parent,expected:'children'},
  {name:'legacy child missing mode',facet:'children',mode:undefined,definition:parent,expected:'children'},
  {name:'legacy interface with authored flow',facet:'interface',mode:'structure',definition:planned,expected:'flow'},
  {name:'legacy interface declaration',facet:'interface',mode:'structure',definition:parent,expected:'flow'},
  {name:'legacy interface calculation leaf',facet:'interface',mode:'flow',definition:pure,expected:'interface'},
  {name:'legacy interface missing selection',facet:'interface',mode:'flow',expected:'flow'},
  {name:'legacy executable workflow with process plan',facet:'workflow',mode:'flow',definition:planned,expected:'workflow'},
  {name:'legacy executable workflow without process plan',facet:'workflow',mode:'structure',definition:pure,expected:'workflow'},
  {name:'legacy data',facet:'data',mode:'flow',definition:planned,expected:'data'},
  {name:'legacy state',facet:'state',mode:'flow',definition:planned,expected:'state'},
  {name:'legacy messages',facet:'messages',mode:'flow',definition:planned,expected:'messages'},
  {name:'legacy tests',facet:'tests',mode:'flow',definition:planned,expected:'tests'},
  {name:'new process view',facet:'flow',mode:'structure',definition:pure,expected:'flow'},
  {name:'invalid facet',facet:'missing',mode:'flow',definition:planned,expected:'flow'},
 ];
 for(const {name,facet,mode,definition,expected} of cases)assert.equal(normalizeComponentWorkspaceView(facet,mode,definition,undefined),expected,name);
});

test('version 2 preserves every explicit valid selection and migration is idempotent',()=>{
 const {parent,planned}=definitions();
 for(const {id} of componentWorkspaceViews){
  for(const definition of [undefined,parent,planned]){
   assert.equal(normalizeComponentWorkspaceView(id,'flow',definition,2),id);
   const migrated=normalizeComponentWorkspaceView(id,'flow',definition,undefined);
   assert.equal(normalizeComponentWorkspaceView(migrated,'flow',definition,2),migrated);
  }
 }
 for(const invalid of [undefined,null,'unknown',0,{},[]])assert.equal(normalizeComponentWorkspaceView(invalid,'structure',planned,2),'flow');
 assert.equal(normalizeComponentWorkspaceView('interface','flow',planned,'2'),'flow','unrecognized version values do not bypass legacy migration');
});

test('navigation normalization never changes component definitions, layout, tests or pending editor buffers',()=>{
 const {document,pure,planned}=definitions();
 document.definitions.push(planned);planned.id='test.planned';planned.editor={flowPositions:{start:{x:200,y:100}}};
 document.editor={workspaces:{'test.leaf:rule':{advancedJSON:'pending',advancedBaseline:'original'},'test.planned:workflow':{jsonText:'pending workflow',jsonBaseline:'original workflow',live:{status:'waiting'}}}};
 const before=structuredClone(document);
 for(const definition of [undefined,pure,planned])for(const facet of ['interface','children','workflow','tests','unknown'])for(const version of [undefined,1,2])normalizeComponentWorkspaceView(facet,'flow',definition,version);
 assert.deepEqual(document,before);
});
