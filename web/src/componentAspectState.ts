import { behaviorDependencies, behaviorPackage, cloneDesign, type DesignAspect } from './componentDesignTypes.ts';
import type { DataContractLock } from './dataTypes';
export function aspectEditorSeed(aspect:DesignAspect,state:Record<string,any>={}):Record<string,any> {
  const seed=state&&typeof state==='object'&&!Array.isArray(state)?cloneDesign(state):{},b=aspect.body;
  if(aspect.kind==='component'){const p=behaviorPackage(aspect);if(!p)throw Error('This behavior draft has no editable package. Import its complete bundle.');Object.assign(seed,{draft:cloneDesign(p),dependencies:cloneDesign(behaviorDependencies(aspect))});if(b.inputs!==undefined)seed.inputValues=cloneDesign(b.inputs);seed.tab??='compose';}
  if(aspect.kind==='data'){if(!b.contract?.contract)throw Error('This data draft has no contract.');Object.assign(seed,{draft:cloneDesign(b.contract.contract),fixture:cloneDesign(b.fixture||{name:'New fixture',rows:{}})});seed.tab??='model';}
  if(aspect.kind==='state'){if(!b.machine?.machine)throw Error('This state draft has no machine.');Object.assign(seed,{machine:cloneDesign(b.machine.machine),scenario:cloneDesign(b.scenario||seed.scenario||{schemaVersion:1,name:'New state experiment',instances:[],steps:[],expected:[]})});seed.tab??='definition';}
  if(aspect.kind==='messages'){if(!b.model?.model)throw Error('This messages draft has no model.');Object.assign(seed,{model:cloneDesign(b.model.model),scenario:cloneDesign(b.scenario||seed.scenario||{schemaVersion:1,name:'New message experiment',initial:[],steps:[],expected:[],expectedMessages:[]})});seed.tab??='model';}
  if(aspect.kind==='workflow'){if(!b.workflow?.workflow)throw Error('This workflow draft has no definition.');Object.assign(seed,{workflow:cloneDesign(b.workflow.workflow),scenario:cloneDesign(b.scenario||seed.scenario||{schemaVersion:1,name:'New workflow experiment',inputs:{},events:[]})});seed.tab??='definition';}
  const arrays=(value:any,names:string[])=>value&&typeof value==='object'&&!Array.isArray(value)&&names.every(name=>Array.isArray(value[name]));
  if(aspect.kind==='component'&&(!arrays(seed.draft?.behavior,['inputs','outputs','nodes'])||!seed.draft.behavior.bindings||typeof seed.draft.behavior.bindings!=='object'))throw Error('This behavior body is incomplete. Retain its recovery copy and correct its interface, nodes and bindings before opening the graphical editor.');
  if(aspect.kind==='data'&&!arrays(seed.draft,['records','entities','relationships']))throw Error('This data body is incomplete. Records, entities and relationships must be lists.');
  if(aspect.kind==='state'&&!arrays(seed.machine,['dataContracts','state','effects','commands']))throw Error('This state body is incomplete. Retain its recovery copy before correcting the machine.');
  if(aspect.kind==='messages'&&!arrays(seed.model,['machines','instances','routes']))throw Error('This messages body is incomplete. Retain its recovery copy before correcting the model.');
  if(aspect.kind==='workflow'&&!arrays(seed.workflow,['dataContracts','decisions','machines','owners','inputs','outputs','variables','nodes','signals']))throw Error('This workflow body is incomplete. Retain its recovery copy before correcting the definition.');
  return seed;
}
function authoredScenario(s:any):boolean {return !!s&&(['steps','instances','initial','events','expected','expectedMessages','expectedWorkflows'].some(key=>s[key]?.length)||Object.keys(s.inputs||{}).length>0||!!s.expected&&typeof s.expected==='object'&&Object.keys(s.expected).length>0);}
export function aspectBodyFromEditor(aspect:DesignAspect,s:Record<string,any>):Record<string,any> {
  if(aspect.kind==='component')return {package:cloneDesign(s.draft),dependencies:cloneDesign(s.dependencies||[]),...(Object.hasOwn(aspect.body,'inputs')?{inputs:cloneDesign(s.inputValues||{})}:{})};
  if(aspect.kind==='data')return {contract:{contract:cloneDesign(s.draft),digest:''},fixture:cloneDesign(s.fixture)};
  const scenario=authoredScenario(s.scenario)?{scenario:cloneDesign(s.scenario)}:{};
  if(aspect.kind==='state')return {machine:{machine:cloneDesign(s.machine),digest:''},...scenario};
  if(aspect.kind==='messages')return {model:{model:cloneDesign(s.model),digest:''},...scenario};
  return {workflow:{workflow:cloneDesign(s.workflow),digest:''},...scenario};
}
export function hasPendingAspectJSON(state:unknown):boolean {if(!state||typeof state!=='object'||Array.isArray(state))return false;const value=state as Record<string,any>;return (typeof value.jsonText==='string'&&value.jsonText!==value.jsonBaseline)||(typeof value.advancedJSON==='string'&&value.advancedJSON!==value.advancedBaseline);}

export function attachOwnedData(aspect:DesignAspect,locks:DataContractLock[]):Record<string,any> {
  const body=cloneDesign(aspect.body),incoming=new Map<string,DataContractLock>();
  for(const lock of locks){const key=lock.contract.id+'@'+lock.contract.version,prior=incoming.get(key);if(prior&&prior.digest!==lock.digest)throw Error('Owned data facets contain different definitions for '+key+'. Give the changed contract a distinct version.');incoming.set(key,cloneDesign(lock));}
  let target:any;
  if(aspect.kind==='component'){
    target=behaviorPackage({...aspect,body});
    if(!target)throw Error('The behavior facet has no editable package.');
    target.schemaVersion=3;
  }else if(aspect.kind==='state')target=body.machine?.machine;
  else if(aspect.kind==='workflow')target=body.workflow?.workflow;
  else throw Error('Owned data can be attached to behavior, state or workflow facets.');
  if(!target)throw Error('This facet body is incomplete. Retain a recovery copy and correct it first.');
  const retained=new Set<string>();
  target.dataContracts=(target.dataContracts||[]).map((lock:DataContractLock)=>{const key=lock.contract.id+'@'+lock.contract.version;retained.add(key);return incoming.get(key)||lock;});
  for(const [key,lock]of incoming)if(!retained.has(key))target.dataContracts.push(lock);
  return body;
}
