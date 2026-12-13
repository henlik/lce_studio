import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {behaviorPackage,parseComponentDocument, type ComponentDesignFlow} from '../src/componentDesignTypes.ts';
import {componentDesignSemantics,componentDesignStamp,readFlowPositions,savedComponentDesignStamp,validFlowPositions} from '../src/componentFlowPositions.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
const flow=():ComponentDesignFlow=>({entry:'start',nodes:[{id:'start',kind:'start',label:'Arrival'},{id:'invoke',kind:'component',label:'First occurrence',childId:'first'},{id:'end',kind:'end',label:'Accepted'}],edges:[{id:'begin',source:'start',target:'invoke'},{id:'finish',source:'invoke',target:'end'}]});

test('canvas position filtering accepts finite bounded coordinates only for current flow nodes without mutating imported metadata',()=>{
 const diagram:ComponentDesignFlow={entry:'n0',nodes:Array.from({length:12},(_,i)=>({id:`n${i}`,kind:'wait',label:`Step ${i}`})),edges:[]};
 const positions={n0:{x:125.5,y:-80.25,extra:'presentation extension'},n1:{x:-100000,y:100000},n2:{x:100000.01,y:0},n3:{x:0,y:-100000.01},n4:{x:NaN,y:0},n5:{x:0,y:Infinity},n6:{x:'20',y:10},n7:{x:20},n8:null,n9:[20,30],n10:{x:0,y:0},n11:{x:-Infinity,y:0},deleted:{x:400,y:500}};
 const before=structuredClone(positions),result=validFlowPositions(diagram,positions);
 assert.deepEqual(result,{n0:{x:125.5,y:-80.25},n1:{x:-100000,y:100000},n10:{x:0,y:0}});
 assert.deepEqual(positions,before);assert.notEqual(result.n0,positions.n0,'returned coordinates do not alias imported metadata');
 result.n0!.x=999;assert.equal(positions.n0.x,125.5);
 for(const value of [undefined,null,[],42,'positions'])assert.deepEqual(validFlowPositions(diagram,value),{});
 assert.deepEqual(validFlowPositions(undefined,positions),{});
});

test('position lookup stays scoped to the selected definition and caps processing at 64 flow nodes',()=>{
 const document=fixture(),first=document.definitions[0]!,second=document.definitions[1]!;
 first.flow=flow();second.flow=flow();
 first.editor={flowPositions:{start:{x:100,y:200},deleted:{x:300,y:400}}};second.editor={flowPositions:{start:{x:500,y:600}}};
 assert.deepEqual(readFlowPositions(first),{start:{x:100,y:200}});assert.deepEqual(readFlowPositions(second),{start:{x:500,y:600}});
 delete first.flow;assert.deepEqual(readFlowPositions(first),{});
 const oversized:ComponentDesignFlow={entry:'node0',nodes:Array.from({length:65},(_,i)=>({id:`node${i}`,kind:'wait',label:`Step ${i}`})),edges:[]};
 const positions=Object.fromEntries(oversized.nodes.map(n=>[n.id,{x:1,y:2}]));
 const bounded=validFlowPositions(oversized,positions);assert.equal(Object.keys(bounded).length,64);assert.equal(bounded.node64,undefined);
});

test('semantic stamps ignore only designated canvas and facet metadata without mutating the source document',()=>{
 const document=fixture(),owner=document.definitions[0]!,leaf=document.definitions.find(d=>d.id==='test.leaf')!;
 owner.flow=flow();
 const before=structuredClone(document),stamp=componentDesignStamp(document);
 document.editor={selection:'first',workspaces:{pendingJSON:'Keep in recovery'}};
 owner.editor={flowPositions:{start:{x:700,y:300}},viewport:{zoom:.5}};
 owner.children[0]!.editor={position:{x:300,y:200}};
 leaf.aspects[0]!.body.editor={selectedNode:'increment'};leaf.aspects[0]!.body.stamp='Old editor capture stamp';
 const withMetadata=structuredClone(document),semantics=componentDesignSemantics(document);
 assert.deepEqual(semantics,before);assert.equal(componentDesignStamp(document),stamp);assert.deepEqual(document,withMetadata);
 assert.ok(document.editor?.workspaces);assert.ok(owner.editor?.flowPositions);assert.equal(leaf.aspects[0]!.body.stamp,'Old editor capture stamp');
});

test('business records and expectations named editor or stamp retain semantic identity',()=>{
 const document=fixture(),owner=document.definitions[0]!,leaf=document.definitions.find(d=>d.id==='test.leaf')!;
 behaviorPackage(leaf.aspects[0])!.behavior.nodes[0]!.inputs.payload={literal:{type:'record',record:{editor:{type:'string',string:'clinical source'},stamp:{type:'integer',integer:7}}}};
 owner.tests!.push({name:'Preserve business field names',inputs:{editor:{type:'string',string:'operator'},stamp:{type:'integer',integer:1}},expected:{editor:{type:'string',string:'accepted'},stamp:{type:'integer',integer:2}}});
 owner.aspects.push({slot:'facts',kind:'data',body:{contract:{contract:{records:[{name:'Audit',fields:[{name:'editor',type:'string'},{name:'stamp',type:'integer'}]}]}},fixture:{entities:{Audit:[{editor:'nurse',stamp:3}]}},stamp:'A non-component field must not be broadly removed'}});
 const before=structuredClone(document),semantics=componentDesignSemantics(document),stamp=componentDesignStamp(document);
 assert.deepEqual(semantics,before);assert.deepEqual(document,before);
 const edits=[
  (d:typeof document)=>{d.definitions[0]!.tests!.at(-1)!.inputs.editor!.string='different operator'},
  (d:typeof document)=>{d.definitions[0]!.tests!.at(-1)!.expected.stamp!.integer=99},
  (d:typeof document)=>{behaviorPackage(d.definitions.find(x=>x.id==='test.leaf')!.aspects[0])!.behavior.nodes[0]!.inputs.payload!.literal!.record!.editor!.string='different clinical source'},
  (d:typeof document)=>{d.definitions[0]!.aspects.at(-1)!.body.fixture.entities.Audit[0].stamp=99},
 ];
 for(const edit of edits){const changed=structuredClone(document);edit(changed);assert.notEqual(componentDesignStamp(changed),stamp,'business editor/stamp fields must not be erased as layout metadata');}
});

test('authored flow changes remain semantic while key order normalizes and array order stays intact',()=>{
 const document=fixture();document.definitions[0]!.flow=flow();
 const stamp=componentDesignStamp(document),before=structuredClone(document);
 function reorder(value:any):any {
  if(Array.isArray(value))return value.map(reorder);
  if(value&&typeof value==='object')return Object.fromEntries(Object.entries(value).reverse().map(([key,item])=>[key,reorder(item)]));
  return value;
 }
 assert.equal(componentDesignStamp(reorder(document)),stamp,'object insertion order must not stale saved evidence');
 const edits=[
  (d:typeof document)=>{d.definitions[0]!.flow!.nodes[1]!.childId='second'},
  (d:typeof document)=>{d.definitions[0]!.flow!.nodes[1]!.label='Different responsibility'},
  (d:typeof document)=>{d.definitions[0]!.flow!.edges[1]!.kind='interrupt'},
  (d:typeof document)=>{d.definitions[0]!.flow!.edges[1]!.target='start'},
  (d:typeof document)=>{d.definitions[0]!.flow!.edges[1]!.label='Different authored condition'},
  (d:typeof document)=>{d.definitions[0]!.flow!.nodes.reverse()},
 ];
 for(const edit of edits){const changed=structuredClone(document);edit(changed);assert.notEqual(componentDesignStamp(changed),stamp);}
 assert.deepEqual(document,before);
});

test('previous full-document evidence stamps normalize layout changes while retaining semantic staleness',()=>{
 const document=fixture();document.definitions[0]!.flow=flow();document.definitions[0]!.editor={flowPositions:{start:{x:10,y:20}}};
 const original=JSON.stringify(document),semantic=componentDesignStamp(document);
 document.definitions[0]!.editor={flowPositions:{start:{x:500,y:900}}};document.editor={workspaces:{selected:'first'}};
 assert.equal(savedComponentDesignStamp(original),componentDesignStamp(document));assert.equal(savedComponentDesignStamp(semantic),semantic,'canonical saved stamps normalize idempotently');
 document.definitions[0]!.flow!.nodes[1]!.childId='second';
 assert.notEqual(savedComponentDesignStamp(original),componentDesignStamp(document),'normalizing old evidence must not erase authored flow changes');
 for(const value of ['', 'opaque-legacy-hash','{"not":"component design"}','{"schemaVersion":1,"definitions":[{}]}','null'])assert.equal(savedComponentDesignStamp(value),value,'unrecognized or malformed legacy stamps remain unchanged');
});
