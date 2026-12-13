import type { BehaviorCase, ComponentBundle, CompositePackage, ValueType } from './behaviorTypes';
import type { DataTypeRef } from './dataTypes';

export type ComponentFacet = 'flow'|'interface'|'data'|'state'|'messages'|'workflow'|'children'|'tests';
export type AspectKind = 'component'|'data'|'state'|'messages'|'workflow';
export interface DesignEndpoint { child?:string; slot?:string; interface?:string; port:string }
export interface DesignPort { name:string; direction:'input'|'output'; type:ValueType; recordRef?:DataTypeRef; binding?:DesignEndpoint }
export interface DesignChild { id:string; name:string; definitionId?:string; ports:DesignPort[]; editor?:Record<string,unknown> }
export interface DesignAspect { slot:string; kind:AspectKind; body:Record<string,any> }
export interface DesignConnection { id:string; source:DesignEndpoint; target:DesignEndpoint }
export type ComponentFlowNodeKind = 'start'|'component'|'decision'|'wait'|'end';
export type ComponentFlowEdgeKind = 'sequence'|'branch'|'repeat'|'interrupt';
export interface ComponentFlowNode { id:string; kind:ComponentFlowNodeKind; label:string; childId?:string }
export interface ComponentFlowEdge { id:string; source:string; target:string; label?:string; kind?:ComponentFlowEdgeKind }
export interface ComponentDesignFlow { entry:string; nodes:ComponentFlowNode[]; edges:ComponentFlowEdge[] }
export interface ComponentFlowPosition { x:number; y:number }
export type ComponentFlowPositions = Record<string,ComponentFlowPosition>;
export interface ComponentDefinitionDraft { id:string; version:string; name:string; description:string; ports:DesignPort[]; aspects:DesignAspect[]; children:DesignChild[]; connections:DesignConnection[]; flow?:ComponentDesignFlow; tests?:BehaviorCase[]; editor?:Record<string,unknown> }
export interface ComponentDesignDocument { schemaVersion:1; root:string; definitions:ComponentDefinitionDraft[]; editor?:Record<string,any> }
export interface ComponentDesignCheck { draftValid:boolean; readyToPublish:boolean; readyToRun:boolean; valid:boolean; ready:boolean; issues:{path:string;message:string;phase:'draft'|'publish'|'run'}[]; instances:{path:string[];definitionId:string;placeholder:boolean}[]; documentHash:string }
export interface ComponentDesignPreparation { check:ComponentDesignCheck; bundle?:ComponentBundle }
export interface DesignSelection { definitionId:string; path:string[]; childId?:string }
export const cloneDesign = <T>(value:T):T => JSON.parse(JSON.stringify(value));
export const designID = (prefix:string) => `${prefix}_${crypto.randomUUID().slice(0,8)}`;
export const emptyComponentDocument = ():ComponentDesignDocument => ({schemaVersion:1,root:'',definitions:[]});
export function newComponentDefinition(name='Untitled component'):ComponentDefinitionDraft {
  return {id:designID('local.component'),version:'1.0.0',name,description:'',ports:[],aspects:[],children:[],connections:[],tests:[]};
}
export function behaviorPackage(aspect?:DesignAspect):CompositePackage|undefined {
  if(!aspect||aspect.kind!=='component')return;
  const body=aspect.body;
  if(body.package&&typeof body.package==='object'&&!Array.isArray(body.package))return body.package;
  if(!body.bundle?.root||!Array.isArray(body.bundle.packages))return;
  return body.bundle.packages.find((p:any)=>p?.package?.id===body.bundle.root.packageId&&p.package.version===body.bundle.root.version)?.package;
}
export function behaviorDependencies(aspect:DesignAspect):any[] {
  if(Array.isArray(aspect.body.dependencies))return aspect.body.dependencies;
  const bundle=aspect.body.bundle;
  return Array.isArray(bundle?.packages)&&bundle.root?bundle.packages.filter((p:any)=>p?.package&&(p.package.id!==bundle.root.packageId||p.package.version!==bundle.root.version)):[];
}
export function blankAspect(owner:ComponentDefinitionDraft,kind:AspectKind):DesignAspect {
  const slot=kind==='component'?'behavior':kind,identity={id:owner.id+'.'+slot,version:owner.version,name:owner.name+' · '+slot,description:'',author:'Local author',license:'UNLICENSED'};
  let body:Record<string,any>;
  if(kind==='component')body={package:{...identity,schemaVersion:2,kernel:'composite',capabilities:['design','evaluate'],config:{processingMs:{default:0,min:0,max:0},capacity:{default:0,min:0,max:0},memoryMb:{default:0,min:0,max:0},deduplicate:false},behavior:{inputs:[],outputs:[],nodes:[],bindings:{}},tests:[]},dependencies:[]};
  else if(kind==='data')body={contract:{contract:{...identity,schemaVersion:1,records:[],entities:[],relationships:[]},digest:''},fixture:{name:'New fixture',rows:{}}};
  else if(kind==='state')body={machine:{machine:{...identity,schemaVersion:1,dataContracts:[],state:[],effects:[],commands:[]},digest:''},scenario:{schemaVersion:1,name:'New state experiment',instances:[],steps:[],expected:[]}};
  else if(kind==='messages')body={model:{model:{...identity,schemaVersion:1,machines:[],instances:[],routes:[]},digest:''},scenario:{schemaVersion:1,name:'New message experiment',initial:[],steps:[],expected:[],expectedMessages:[]}};
  else body={workflow:{workflow:{...identity,schemaVersion:1,dataContracts:[],decisions:[],machines:[],owners:[],inputs:[],outputs:[],variables:[],entry:'',nodes:[],signals:[]},digest:''},scenario:{schemaVersion:1,name:'New workflow experiment',inputs:{},events:[]}};
  return {slot,kind,body};
}
export function publicPortsFromBehavior(aspect:DesignAspect):DesignPort[] {
  const behavior=behaviorPackage(aspect)?.behavior;
  return (['input','output'] as const).flatMap(direction=>{const ports=behavior?.[direction==='input'?'inputs':'outputs'];return Array.isArray(ports)?ports.map(port=>({...cloneDesign(port),direction,binding:{slot:aspect.slot,interface:direction==='input'?'inputs':'outputs',port:port.name}})):[];});
}
export function sameBoundary(a:DesignPort[],b:DesignPort[]):boolean {
  const shape=(ports:DesignPort[])=>ports.map(p=>({name:p.name,direction:p.direction,type:p.type,...(p.recordRef?{recordRef:{contractId:p.recordRef.contractId,version:p.recordRef.version,digest:p.recordRef.digest,record:p.recordRef.record}}:{})})).sort((x,y)=>(x.direction+':'+x.name).localeCompare(y.direction+':'+y.name));
  return JSON.stringify(shape(a))===JSON.stringify(shape(b));
}
export function boundaryCopy(ports:DesignPort[]):DesignPort[]{return ports.map(({binding,...port})=>cloneDesign(port));}
export function definitionUsage(document:ComponentDesignDocument,id:string):number {return document.definitions.reduce((n,d)=>n+d.children.filter(c=>c.definitionId===id).length,0);}
export function parseComponentDocument(text:string):ComponentDesignDocument {
  const invalid=()=>{throw Error('Invalid component workspace JSON. The current workspace was retained.');};
  if(new TextEncoder().encode(text).length>2*1024*1024)throw Error('Component workspace files must be at most 2 MiB.');
  const object=(v:any):v is Record<string,any>=>v!==null&&typeof v==='object'&&!Array.isArray(v);
  const strings=(v:any,keys:string[])=>object(v)&&keys.every(k=>typeof v[k]==='string');
  const endpoint=(v:any)=>strings(v,['port'])&&['child','slot','interface'].every(k=>v[k]===undefined||typeof v[k]==='string');
  const ports=(v:any)=>Array.isArray(v)&&v.length<=32&&v.every(p=>strings(p,['name','direction','type'])&&['input','output'].includes(p.direction)&&['boolean','integer','string','record','collection'].includes(p.type)&&(p.binding===undefined||endpoint(p.binding))&&(p.recordRef===undefined||strings(p.recordRef,['contractId','version','digest','record'])));
  const metadata=(v:any)=>v===undefined||object(v);
  const flow=(v:any)=>object(v)&&typeof v.entry==='string'&&Array.isArray(v.nodes)&&v.nodes.length<=64&&v.nodes.every((n:any)=>strings(n,['id','kind','label'])&&['start','component','decision','wait','end'].includes(n.kind)&&(n.childId===undefined||typeof n.childId==='string'))&&Array.isArray(v.edges)&&v.edges.length<=128&&v.edges.every((e:any)=>strings(e,['id','source','target'])&&(e.label===undefined||typeof e.label==='string')&&(e.kind===undefined||['sequence','branch','repeat','interrupt'].includes(e.kind)));
  const d=JSON.parse(text);
  if(!strings(d,['root'])||d.schemaVersion!==1||!Array.isArray(d.definitions)||d.definitions.length>32||!metadata(d.editor))return invalid();
  for(const definition of d.definitions){
    if(!strings(definition,['id','version','name','description'])||!ports(definition.ports)||!metadata(definition.editor)||!['aspects','children','connections'].every(k=>Array.isArray(definition[k])&&definition[k].length<=128))return invalid();
    if(definition.flow!==undefined&&!flow(definition.flow))return invalid();
    for(const aspect of definition.aspects)if(!strings(aspect,['kind','slot'])||!['component','data','state','messages','workflow'].includes(aspect.kind)||!object(aspect.body))return invalid();
    for(const child of definition.children){
      if(!strings(child,['id','name'])||(child.definitionId!==undefined&&typeof child.definitionId!=='string')||!metadata(child.editor))return invalid();
      child.ports??=[];if(!ports(child.ports))return invalid();
    }
    for(const connection of definition.connections)if(!strings(connection,['id'])||!endpoint(connection.source)||!endpoint(connection.target))return invalid();
    if(definition.tests!==undefined&&(!Array.isArray(definition.tests)||!definition.tests.every((t:any)=>strings(t,['name'])&&object(t.inputs)&&object(t.expected))))return invalid();
  }
  return d;
}
export function extractBehavior(document:ComponentDesignDocument,owner:ComponentDefinitionDraft,aspect:DesignAspect,name:string):{definition:ComponentDefinitionDraft;child:DesignChild} {
  const packageValue=behaviorPackage(aspect);if(!packageValue)throw Error('Choose a local behavior aspect to extract.');
  const definition=newComponentDefinition(name),copy=cloneDesign(aspect);copy.slot='behavior';
  copy.body={package:{...cloneDesign(packageValue),id:definition.id+'.behavior',name:name+' behavior',version:definition.version},dependencies:cloneDesign(behaviorDependencies(aspect))};
  definition.aspects=[copy];definition.ports=publicPortsFromBehavior(copy);definition.tests=cloneDesign(packageValue.tests||[]);
  const child:DesignChild={id:designID('child'),name,definitionId:definition.id,ports:boundaryCopy(definition.ports)};
  const rewrite=(endpoint:DesignEndpoint)=>endpoint.slot===aspect.slot?{child:child.id,interface:endpoint.interface,port:endpoint.port}:endpoint;
  for(const port of owner.ports)if(port.binding)port.binding=rewrite(port.binding);
  for(const edge of owner.connections){edge.source=rewrite(edge.source);edge.target=rewrite(edge.target);}
  owner.aspects=owner.aspects.filter(a=>a!==aspect);owner.children.push(child);document.definitions.push(definition);
  return {definition,child};
}
export interface EndpointOption {key:string;label:string;endpoint:DesignEndpoint;type:ValueType;recordRef?:DataTypeRef;direction:'input'|'output'}
export function endpointOptions(document:ComponentDesignDocument,owner:ComponentDefinitionDraft):EndpointOption[] {
  const out:EndpointOption[]=[];
  const add=(endpoint:DesignEndpoint,label:string,port:{name:string;type:ValueType;recordRef?:DataTypeRef},direction:'input'|'output')=>out.push({key:JSON.stringify(endpoint),label:`${label} / ${port.name} · ${port.type}`,endpoint,type:port.type,recordRef:port.recordRef,direction});
  for(const port of owner.ports.filter(p=>p.direction==='input'))add({interface:'inputs',port:port.name},'Public input',port,'output');
  for(const child of owner.children){const ports=document.definitions.find(d=>d.id===child.definitionId)?.ports||child.ports;for(const port of ports)add({child:child.id,interface:port.direction==='input'?'inputs':'outputs',port:port.name},child.name,port,port.direction);}
  for(const aspect of owner.aspects){
    const ports=(iface:string,direction:'input'|'output',values:any[])=>{for(const port of Array.isArray(values)?values:[])if(port&&typeof port.name==='string')add({slot:aspect.slot,interface:iface,port:port.name},aspect.slot+' / '+iface,port,direction)};
    const machine=(value:any,prefix='')=>{for(const command of Array.isArray(value?.commands)?value.commands:[]){if(!command)continue;ports(prefix+'command/'+command.name+'/inputs','input',command.inputs);ports(prefix+'command/'+command.name+'/outputs','output',command.outputs)}for(const effect of Array.isArray(value?.effects)?value.effects:[])if(effect)ports(prefix+'effect/'+effect.name,'output',effect.payload)};
    if(aspect.kind==='component'){const b=behaviorPackage(aspect)?.behavior;ports('inputs','input',b?.inputs||[]);ports('outputs','output',b?.outputs||[]);}
    if(aspect.kind==='state')machine(aspect.body.machine?.machine);
    if(aspect.kind==='workflow'){const w=aspect.body.workflow?.workflow;ports('inputs','input',w?.inputs);ports('outputs','output',w?.outputs);}
    if(aspect.kind==='messages'){const m=aspect.body.model?.model;for(const i of Array.isArray(m?.instances)?m.instances:[]){const state=(Array.isArray(m.machines)?m.machines:[]).find((s:any)=>s?.machine?.id===i?.machine?.machineId&&s.machine.version===i.machine.version);if(state)machine(state.machine,'instance/'+i.id+'/')}}
  }
  return out;
}
