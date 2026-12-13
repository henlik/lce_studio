import test from 'node:test';
import assert from 'node:assert/strict';
import { aspectBodyFromEditor, aspectEditorSeed, hasPendingAspectJSON } from '../src/componentAspectState.ts';
import type { DesignAspect } from '../src/componentDesignTypes.ts';

const integer = (value:number) => ({type:'integer',integer:value});
const text = (value:string) => ({type:'string',string:value});
const identity = (id:string,name:string) => ({schemaVersion:1,id,version:'1.0.0',name,description:'Owned acceptance fixture',author:'Independent test author',license:'MIT'});

function closureFixtures() {
  const contract = {contract:{...identity('test.records','Owned records'),records:[{name:'Label',fields:[{name:'editor',type:'string'},{name:'stamp',type:'string'}]}],entities:[{name:'Labels',record:'Label',primaryKey:['editor'],uniqueKeys:[],position:{x:80,y:20}}],relationships:[]},digest:'1'.repeat(64)};
  const dependency = {package:{...identity('test.identity','Pinned identity'),schemaVersion:2,kernel:'composite',capabilities:['design','evaluate'],behavior:{inputs:[{name:'value',type:'integer'}],outputs:[{name:'result',type:'integer'}],nodes:[],bindings:{result:{input:'value'}}},tests:[{name:'Independent dependency case',inputs:{value:integer(4)},expected:{result:integer(4)}}]},digest:'2'.repeat(64)};
  const packageValue = {...identity('test.owner.behavior','Owned behavior'),schemaVersion:3,kernel:'composite',capabilities:['design','evaluate'],dataContracts:[contract],behavior:{inputs:[{name:'value',type:'integer'}],outputs:[{name:'result',type:'integer'}],nodes:[{id:'delegate',component:{packageId:dependency.package.id,version:dependency.package.version,digest:dependency.digest},inputs:{value:{input:'value'}},position:{x:30,y:70}}],bindings:{result:{node:'delegate',port:'result'}}},tests:[{name:'Independent owner case',inputs:{value:integer(7)},expected:{result:integer(7)}}]};
  const behaviorBundle = {schemaVersion:1,root:{packageId:packageValue.id,version:packageValue.version,digest:'3'.repeat(64)},packages:[{package:packageValue,digest:'3'.repeat(64)},dependency]};
  const machine = {machine:{...identity('test.owner.state','Owned state'),dataContracts:[contract],state:[{name:'count',type:'integer',durability:'durable',initial:integer(0)}],effects:[],commands:[{name:'copy',inputs:[{name:'value',type:'integer'}],outputs:[{name:'result',type:'integer'}],decision:behaviorBundle,bindings:{value:{input:'value'}},acceptedOutput:'',writes:{count:'result'},results:{result:'result'},effects:[]}]},digest:'4'.repeat(64)};
  const messages = {model:{...identity('test.owner.messages','Owned messages'),machines:[machine],instances:[{id:'counter',name:'Counter occurrence',machine:{machineId:machine.machine.id,version:machine.machine.version,digest:machine.digest},position:{x:120,y:60}}],routes:[]},digest:'5'.repeat(64)};
  const workflow = {workflow:{...identity('test.owner.workflow','Owned workflow'),dataContracts:[contract],decisions:[behaviorBundle],machines:[machine],owners:[{id:'counter',name:'Counter owner',machine:{machineId:machine.machine.id,version:machine.machine.version,digest:machine.digest},initial:{count:integer(0)}}],inputs:[],outputs:[],variables:[],entry:'finish',nodes:[{id:'finish',kind:'end',name:'Finish',outcome:'complete',position:{x:80,y:20}}],signals:[]},digest:'6'.repeat(64)};
  return {contract,dependency,packageValue,behaviorBundle,machine,messages,workflow};
}

test('imported behavior inputs seed the owned experiment and survive the first editor capture',()=>{
  const {behaviorBundle,packageValue,dependency}=closureFixtures();
  const aspect:DesignAspect={slot:'behavior',kind:'component',body:{bundle:behaviorBundle,inputs:{value:integer(42)}}};
  const original=JSON.stringify(aspect);
  const seed=aspectEditorSeed(aspect,{tab:'evaluate',selectedCase:2});
  assert.deepEqual(seed.inputValues,{value:integer(42)});
  assert.deepEqual(aspectBodyFromEditor(aspect,seed),{package:packageValue,dependencies:[dependency],inputs:{value:integer(42)}});
  assert.equal(seed.tab,'evaluate');
  seed.inputValues.value.integer=83;
  assert.deepEqual(aspect.body.inputs,{value:integer(42)},'editing a seed must not mutate the imported document');
  assert.deepEqual(aspectBodyFromEditor(aspect,seed).inputs,{value:integer(83)});
  assert.equal(JSON.stringify(aspect),original);
});

test('a workflow expected object remains authored without inputs or events',()=>{
  const {workflow}=closureFixtures();
  const scenario={schemaVersion:1,name:'No external events',inputs:{},events:[],expected:{status:'completed',outcome:'complete',activeTaskNode:'',variables:{},owners:[],tasks:0,completedTasks:0,cancelledTasks:0,eventReceipts:0}};
  const aspect:DesignAspect={slot:'workflow',kind:'workflow',body:{workflow,scenario}};
  const seed=aspectEditorSeed(aspect);
  const saved=aspectBodyFromEditor(aspect,seed);
  assert.deepEqual(saved,{workflow:{workflow:workflow.workflow,digest:''},scenario});
  seed.scenario.expected.outcome='independent second verdict';
  assert.equal(scenario.expected.outcome,'complete','the restored verdict must be copied');
  assert.equal(saved.scenario.expected.outcome,'complete','captured body must be a snapshot');
});

test('pending JSON detection ignores missing or malformed optional editor metadata',()=>{
  for(const metadata of [null,undefined,false,true,0,'foreign metadata',[],{}, {jsonText:7,jsonBaseline:8}, {advancedJSON:null,advancedBaseline:'{}'}, {jsonText:'{}',jsonBaseline:'{}'}, {advancedJSON:'[]',advancedBaseline:'[]'}]) {
    assert.equal(hasPendingAspectJSON(metadata as any),false,JSON.stringify(metadata));
  }
  assert.equal(hasPendingAspectJSON({jsonText:'{ incomplete',jsonBaseline:'{}'}),true);
  assert.equal(hasPendingAspectJSON({advancedJSON:'{"value":2}',advancedBaseline:'{"value":1}'}),true);
  assert.equal(hasPendingAspectJSON({jsonText:'',jsonBaseline:'previous definition'}),true,'deleting source text is still an unapplied edit');
});

test('all five owned facet adapters preserve their authored artifact closure and experiment snapshots',async context=>{
  const {contract,dependency,packageValue,behaviorBundle,machine,messages,workflow}=closureFixtures();
  const fixture={name:'Independent label data',rows:{Labels:[{editor:text('author'),stamp:text('approved')}]}};
  const stateScenario={schemaVersion:1,name:'Independent state experiment',instances:[{id:'first',name:'First state occurrence',initial:{count:integer(2)}}],steps:[],expected:[{instanceId:'first',state:{count:integer(2)},revision:0,receipts:0,effects:0}]};
  const messageScenario={schemaVersion:1,name:'Independent message experiment',initial:[{instanceId:'counter',initial:{count:integer(9)}}],steps:[],expected:[{instanceId:'counter',state:{count:integer(9)},revision:0,receipts:0,effects:0}],expectedMessages:[]};
  const workflowScenario={schemaVersion:1,name:'Independent workflow experiment',inputs:{},events:[],expected:{status:'completed',outcome:'complete',activeTaskNode:'',variables:{},owners:[],tasks:0,completedTasks:0,cancelledTasks:0,eventReceipts:0}};
  const cases:{kind:DesignAspect['kind'];body:Record<string,any>;expected:Record<string,any>;editorField:string}[]=[
    {kind:'component',body:{bundle:behaviorBundle,inputs:{value:integer(31)}},expected:{package:packageValue,dependencies:[dependency],inputs:{value:integer(31)}},editorField:'draft'},
    {kind:'data',body:{contract,fixture},expected:{contract:{contract:contract.contract,digest:''},fixture},editorField:'draft'},
    {kind:'state',body:{machine,scenario:stateScenario},expected:{machine:{machine:machine.machine,digest:''},scenario:stateScenario},editorField:'machine'},
    {kind:'messages',body:{model:messages,scenario:messageScenario},expected:{model:{model:messages.model,digest:''},scenario:messageScenario},editorField:'model'},
    {kind:'workflow',body:{workflow,scenario:workflowScenario},expected:{workflow:{workflow:workflow.workflow,digest:''},scenario:workflowScenario},editorField:'workflow'},
  ];
  for(const tc of cases){
    await context.test(tc.kind,()=>{
    const aspect:DesignAspect={slot:'owned_'+tc.kind,kind:tc.kind,body:structuredClone(tc.body)};
    const recoveredState={tab:'history',jsonText:'{ pending source',jsonBaseline:'{}',[tc.editorField]:{name:'Stale editor artifact'}};
    const before=JSON.stringify({aspect,recoveredState});
    const expected=structuredClone(tc.expected);
    const seed=aspectEditorSeed(aspect,recoveredState);
    assert.equal(seed.tab,'history',tc.kind+' keeps its owner’s selected editor view');
    assert.equal(seed.jsonText,'{ pending source',tc.kind+' keeps unapplied JSON for explicit resolution');
    const saved=aspectBodyFromEditor(aspect,seed);
    assert.deepEqual(saved,expected,tc.kind+' must retain nested exact dependencies, tests and expected values');
    const reimported:DesignAspect={slot:aspect.slot,kind:aspect.kind,body:structuredClone(saved)};
    assert.deepEqual(aspectBodyFromEditor(reimported,aspectEditorSeed(reimported)),expected,tc.kind+' remains stable after export and reimport');
    seed[tc.editorField].name='Only the active editor changed';
    assert.deepEqual(saved,expected,tc.kind+' captures an independent body snapshot');
    assert.equal(JSON.stringify({aspect,recoveredState}),before,tc.kind+' must not mutate its source document or recovery state');
    });
  }
});
