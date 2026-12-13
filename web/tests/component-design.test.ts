import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {boundaryCopy,cloneDesign,extractBehavior,parseComponentDocument,sameBoundary,definitionUsage} from '../src/componentDesignTypes.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));

test('portable component document preserves complete closures and distinct instances of one definition',()=>{
 const document=fixture(),root=document.definitions.find(d=>d.id===document.root)!;
 assert.equal(root.children.length,2);assert.notEqual(root.children[0]!.id,root.children[1]!.id);
 assert.equal(root.children[0]!.definitionId,root.children[1]!.definitionId);
 assert.equal(definitionUsage(document,root.children[0]!.definitionId!),2);
 assert.deepEqual(parseComponentDocument(JSON.stringify(document)),document);
 const leaf=document.definitions.find(d=>d.id==='test.leaf')!;
 assert.equal(leaf.aspects[0]!.kind,'component');assert.ok(leaf.tests?.length);
});

test('placeholder fulfillment compares nominal contracts while retaining occurrence identity and wires',()=>{
 const document=fixture(),root=document.definitions.find(d=>d.id===document.root)!;
 const child=root.children[0]!,definition=document.definitions.find(d=>d.id===child.definitionId)!;
 const before=cloneDesign(root.connections),id=child.id;
 child.ports=boundaryCopy(definition.ports);delete child.definitionId;
 assert.equal(child.ports.every(p=>!p.binding),true);
 assert.equal(sameBoundary(child.ports,[...definition.ports].reverse()),true);
 const incompatible=cloneDesign(definition.ports);incompatible[0]!.type='boolean';
 assert.equal(sameBoundary(child.ports,incompatible),false);
 child.definitionId=definition.id;assert.equal(child.id,id);assert.deepEqual(root.connections,before);
 const record={name:'patient',direction:'input' as const,type:'record' as const,recordRef:{contractId:'test.contract',version:'1.0.0',digest:'a'.repeat(64),record:'Patient'}};
 assert.equal(sameBoundary([record],[{...record,recordRef:{...record.recordRef,digest:'b'.repeat(64)}}]),false);
});

test('extracting local behavior rewires the existing public boundary and retains independent parent expectations',()=>{
 const document=fixture(),owner=document.definitions.find(d=>d.id==='test.leaf')!;
 const aspect=owner.aspects[0]!,expectations=cloneDesign(owner.tests),oldPorts=cloneDesign(owner.ports);
 const {definition,child}=extractBehavior(document,owner,aspect,'Reusable increment');
 assert.equal(owner.aspects.length,0);assert.equal(owner.children.at(-1)?.id,child.id);
 assert.equal(child.definitionId,definition.id);assert.equal(sameBoundary(oldPorts,definition.ports),true);
 assert.equal(owner.ports.every(p=>p.binding?.child===child.id),true);
 assert.deepEqual(owner.tests,expectations);assert.ok(document.definitions.includes(definition));
 assert.equal(definition.aspects[0]!.body.package.id,definition.id+'.behavior');
});

test('import rejects malformed nested structures before a workbench adopts them',()=>{
 for(const mutate of [
  (d:any)=>d.definitions[0].ports.push(null),
  (d:any)=>d.definitions[0].ports[0].direction='sideways',
  (d:any)=>d.definitions[0].children.push(null),
  (d:any)=>d.definitions[0].connections.push({id:'broken',source:{port:7},target:null}),
  (d:any)=>d.definitions[0].aspects.push({slot:'bad',kind:'state',body:[]}),
  (d:any)=>d.definitions[0].tests=[{name:'bad',inputs:null,expected:{}}],
  (d:any)=>d.definitions[0].flow={entry:'start',nodes:[null],edges:[]},
  (d:any)=>d.definitions[0].flow={entry:'start',nodes:[{id:'start',kind:'script',label:'Execute'}],edges:[]},
  (d:any)=>d.definitions[0].flow={entry:'start',nodes:[],edges:[{id:'edge',source:3,target:null}]},
  (d:any)=>d.definitions[0].flow={entry:'start',nodes:[],edges:[{id:'edge',source:'a',target:'b',kind:'hidden'}]},
 ]){const document=fixture();mutate(document);assert.throws(()=>parseComponentDocument(JSON.stringify(document)),/Invalid component workspace/);}
 assert.throws(()=>parseComponentDocument(' '.repeat(2*1024*1024+1)),/2 MiB/);
});

test('control flow survives import and export as component semantics separately from typed value wires',()=>{
 const document=fixture(),root=document.definitions[0]!;
 root.flow={entry:'start',nodes:[{id:'start',kind:'start',label:'Arrival'},{id:'invoke',kind:'component',label:'First occurrence',childId:root.children[0]!.id},{id:'end',kind:'end',label:'Complete'}],edges:[{id:'begin',source:'start',target:'invoke',kind:'sequence'},{id:'finish',source:'invoke',target:'end',label:'Accepted'}]};
 const restored=parseComponentDocument(JSON.stringify(document));assert.deepEqual(restored.definitions[0]!.flow,root.flow);assert.deepEqual(restored.definitions[0]!.connections,root.connections);
});
