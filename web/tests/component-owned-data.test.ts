import test from 'node:test';
import assert from 'node:assert/strict';
import { attachOwnedData } from '../src/componentAspectState.ts';
import { blankAspect, cloneDesign, newComponentDefinition } from '../src/componentDesignTypes.ts';
import type { DataContractLock } from '../src/dataTypes';

const lock=(id:string,digest:string):DataContractLock=>({digest,contract:{schemaVersion:1,id,version:'1.0.0',name:id,description:'',author:'Test',license:'UNLICENSED',records:[{name:'Request',fields:[{name:'id',type:'string'}]}],entities:[],relationships:[]}});
test('owned data attaches to editable behavior without rewriting nominal references, tests or its source',()=>{
  const aspect=blankAspect(newComponentDefinition('Owner'),'component'),old=lock('owned.data','old'),next=lock('owned.data','new'),other=lock('other.data','other');
  aspect.body.package.dataContracts=[old,other];
  aspect.body.package.behavior.inputs=[{name:'request',type:'record',recordRef:{contractId:old.contract.id,version:old.contract.version,digest:old.digest,record:'Request'}}];
  aspect.body.package.tests=[{name:'Independent',inputs:{},expected:{}}];
  const before=cloneDesign(aspect),body=attachOwnedData(aspect,[next]);
  assert.equal(body.package.schemaVersion,3);
  assert.deepEqual(body.package.dataContracts,[next,other]);
  assert.deepEqual(body.package.behavior.inputs,before.body.package.behavior.inputs);
  assert.deepEqual(body.package.tests,before.body.package.tests);
  assert.deepEqual(aspect,before);
});
test('owned state and workflow facets retain their authored scenarios when exact data is attached',()=>{
  for(const kind of ['state','workflow'] as const){
    const aspect=blankAspect(newComponentDefinition('Owner'),kind),before=cloneDesign(aspect),contract=lock('owned.data','exact'),body=attachOwnedData(aspect,[contract]);
    const model=kind==='state'?body.machine.machine:body.workflow.workflow;
    assert.deepEqual(model.dataContracts,[contract]);assert.deepEqual(body.scenario,before.body.scenario);assert.deepEqual(aspect,before);
  }
});
test('portable behavior attachment changes only the editable root and preserves dependency pins',()=>{
  const aspect=blankAspect(newComponentDefinition('Root'),'component'),dependency=blankAspect(newComponentDefinition('Dependency'),'component');
  const root={package:aspect.body.package,digest:'root-exact'},dep={package:dependency.body.package,digest:'dependency-exact'};
  aspect.body={bundle:{schemaVersion:1,root:{packageId:root.package.id,version:root.package.version,digest:root.digest},packages:[root,dep]}};
  const before=cloneDesign(aspect),contract=lock('owned.data','new'),body=attachOwnedData(aspect,[contract]);
  assert.deepEqual(body.bundle.packages[0].package.dataContracts,[contract]);assert.deepEqual(body.bundle.packages[1],before.body.bundle.packages[1]);assert.deepEqual(aspect,before);
});
test('conflicting owned contract versions and unsupported target facets are rejected',()=>{
  const owner=newComponentDefinition('Owner');
  assert.throws(()=>attachOwnedData(blankAspect(owner,'component'),[lock('same.data','one'),lock('same.data','two')]),/different definitions/);
  assert.throws(()=>attachOwnedData(blankAspect(owner,'messages'),[lock('owned.data','exact')]),/behavior, state or workflow/);
});
