import {behaviorPackage,type AspectKind,type ComponentDefinitionDraft,type ComponentDesignCheck,type ComponentDesignDocument,type ComponentDesignPreparation,type ComponentFacet,type DesignAspect,type DesignChild} from './componentDesignTypes.ts';

export type ComponentTask='design'|'implement'|'verify';
export const componentTasks:readonly {id:ComponentTask;label:string;description:string}[]=[
 {id:'design',label:'Design',description:'Describe responsibilities, plan their flow and connect owned parts.'},
 {id:'implement',label:'Implement',description:'Implement or reuse the parts this component needs.'},
 {id:'verify',label:'Verify',description:'Review the design and run the available independent experiments.'},
];
export const componentJourneyStages:readonly {id:string;label:string;description:string;task:ComponentTask;facet:ComponentFacet}[]=[
 {id:'define',label:'Define responsibility',description:'Name the responsibility, describe its outcome and declare the boundary you know.',task:'design',facet:'flow'},
 {id:'design',label:'Design or reuse',description:'Plan decisions, waits and handoffs, decompose a responsibility, or reuse an existing component.',task:'design',facet:'flow'},
 {id:'implement',label:'Implement a part',description:'Choose calculations, state, messages or workflow only where this part needs them.',task:'implement',facet:'interface'},
 {id:'connect',label:'Connect contracts',description:'Match public boundaries, owned data and typed value connections.',task:'design',facet:'children'},
 {id:'verify',label:'Verify, return and share',description:'Review paths, check definitions and run available experiments. Return to the parent or export the workspace.',task:'verify',facet:'tests'},
];

export function taskForFacet(facet:unknown):ComponentTask {
 if(facet==='tests')return 'verify';
 if(typeof facet==='string'&&['interface','data','state','messages','workflow'].includes(facet))return 'implement';
 return 'design';
}
export function defaultImplementationFacet(definition:ComponentDefinitionDraft|undefined):ComponentFacet {
 const kinds=new Set(definition?.aspects?.map(aspect=>aspect.kind)||[]);
 return kinds.has('component')?'interface':(['state','workflow','messages','data'] as const).find(kind=>kinds.has(kind))||'interface';
}

export interface ComponentJourneyTarget {
 definitionId?:string;
 facet:ComponentFacet;
 childId?:string;
 nodeId?:string;
 edgeId?:string;
 slot?:string;
 field?:string;
 path?:string[];
}
export interface ComponentCapabilities {
 execution:'unchecked'|'ready'|'incomplete'|'unsupported';
 canRunHierarchy:boolean;
 hasProcessPlan:boolean;
 unsupportedReasons:string[];
 unresolvedCount:number;
 draftValid?:boolean;
 readyToPublish?:boolean;
}
export interface ComponentResponsibilityStatus {
 status:'placeholder'|'declared'|'authored';
 label:string;
 description:string;
 definitionId?:string;
 facet:ComponentFacet;
 purpose:string;
}
export interface ComponentExperiment {
 id:string;
 label:string;
 kind:'calculation'|'state'|'messages'|'workflow'|'data';
 definitionId:string;
 facet:ComponentFacet;
 slot:string;
 path:string[];
 tab:'evaluate'|'scenario'|'fixture';
 description:string;
}
type ComponentCheckIssue=ComponentDesignCheck['issues'][number];
export interface ComponentJourneyIssue extends ComponentCheckIssue {
 label:string;
 fieldLabel:string;
 target:ComponentJourneyTarget;
}
export interface ComponentIssueGroup {
 definitionId?:string;
 label:string;
 issues:ComponentJourneyIssue[];
}
export interface ComponentJourneyAction {
 id:'define'|'resolve'|'implement'|'review'|'check'|'walkthrough'|'experiment'|'tests';
 label:string;
 description:string;
 target?:ComponentJourneyTarget;
}

const facets:Record<AspectKind,ComponentFacet>={component:'interface',data:'data',state:'state',messages:'messages',workflow:'workflow'};
const names:Record<AspectKind,string>={component:'Calculations',data:'Data',state:'State',messages:'Messages',workflow:'Workflow'};
const list=(value:unknown):any[]=>Array.isArray(value)?value:[];

function selectedPreparation(definitionId:string,preparation?:ComponentDesignPreparation|null):ComponentDesignPreparation|undefined {
 const root=preparation?.check.instances.find(instance=>!instance.placeholder&&instance.path.length===1);
 return root&&root.definitionId!==definitionId?undefined:preparation||undefined;
}

function aspectAuthored(aspect:DesignAspect):boolean {
 const body=aspect.body||{};
 if(aspect.kind==='component'){
  const behavior=behaviorPackage(aspect)?.behavior;
  return !!behavior&&(list(behavior.nodes).length>0||Object.keys(behavior.bindings||{}).length>0);
 }
 if(aspect.kind==='data')return list(body.contract?.contract?.records).length>0||list(body.contract?.contract?.entities).length>0;
 if(aspect.kind==='state')return list(body.machine?.machine?.state).length>0||list(body.machine?.machine?.commands).length>0||list(body.machine?.machine?.effects).length>0;
 if(aspect.kind==='messages')return list(body.model?.model?.instances).length>0||list(body.model?.model?.routes).length>0;
 return list(body.workflow?.workflow?.nodes).length>0;
}

// Inspect each reusable definition once. This is authoring guidance, so shared
// definitions have one experiment link rather than exponential occurrence walks.
function closure(document:ComponentDesignDocument,definitionId:string) {
 const definitions=new Map(document.definitions.slice(0,32).map(definition=>[definition.id,definition]));
 const pending=[{id:definitionId,path:[definitionId]}],seen=new Set<string>();
 const entries:{definition:ComponentDefinitionDraft;path:string[]}[]=[];
 const unresolved:{owner:ComponentDefinitionDraft;child:DesignChild;path:string[]}[]=[];
 while(pending.length&&entries.length<32){
  const entry=pending.shift()!;
  if(seen.has(entry.id))continue;
  seen.add(entry.id);const definition=definitions.get(entry.id);if(!definition)continue;
  entries.push({definition,path:entry.path});
  for(const child of definition.children.slice(0,32)){
   if(!child.definitionId||!definitions.has(child.definitionId))unresolved.push({owner:definition,child,path:[...entry.path,child.id]});
   else pending.push({id:child.definitionId,path:[...entry.path,child.id]});
  }
 }
 return {entries,unresolved};
}

export function componentCapabilities(document:ComponentDesignDocument,definitionId:string,preparation?:ComponentDesignPreparation|null):ComponentCapabilities {
 const {entries,unresolved}=closure(document,definitionId),reasons=new Set<string>();
 const hasProcessPlan=entries.some(({definition})=>!!definition.flow);
 if(hasProcessPlan)reasons.add('Process plans can be reviewed with a design walkthrough; the pure hierarchy adapter does not execute them.');
 for(const {definition} of entries){
  for(const aspect of definition.aspects)if(['state','messages','workflow'].includes(aspect.kind))reasons.add(`${names[aspect.kind]} facets retain independent experiments; combined execution through the pure hierarchy adapter is unavailable.`);
  const dataOnly=definition.aspects.length>0&&definition.aspects.every(aspect=>aspect.kind==='data')&&definition.children.length===0;
  const passthrough=definition.ports.some(port=>port.direction==='output'&&port.binding&&!port.binding.child&&!port.binding.slot&&(!port.binding.interface||port.binding.interface==='inputs'));
  if(dataOnly&&!passthrough)reasons.add('Data-only components support data inspection and reuse rather than pure behavior execution.');
 }
 const check=selectedPreparation(definitionId,preparation)?.check;
 const execution=reasons.size?'unsupported':entries.length===0||unresolved.length>0?'incomplete':check?(check.draftValid&&check.readyToRun?'ready':'incomplete'):'unchecked';
 return {execution,canRunHierarchy:execution==='ready',hasProcessPlan,unsupportedReasons:[...reasons],unresolvedCount:unresolved.length,...(check?{draftValid:check.draftValid,readyToPublish:check.readyToPublish}:{})};
}

export function componentResponsibilityStatus(document:ComponentDesignDocument,child:DesignChild):ComponentResponsibilityStatus {
 const definition=document.definitions.find(item=>item.id===child.definitionId);
 if(!definition)return {status:'placeholder',label:'Unresolved responsibility',description:'Declare a new definition or resolve this occurrence with a reusable component.',facet:'children',purpose:child.name};
 const authored=definition.aspects.some(aspectAuthored)||definition.children.length>0||!!definition.flow?.nodes.length;
 return {status:authored?'authored':'declared',label:authored?'Authored draft':'Declared definition',description:authored?'A design or implementation has been authored. Check it and run its available experiments.':'The definition is linked, but its implementation is still to be authored.',definitionId:definition.id,facet:defaultImplementationFacet(definition),purpose:definition.description.trim()||child.name};
}

export function availableComponentExperiments(document:ComponentDesignDocument,definitionId:string):ComponentExperiment[] {
 const experiments:ComponentExperiment[]=[];
 for(const {definition,path} of closure(document,definitionId).entries){
  for(const aspect of definition.aspects){
   if(!aspectAuthored(aspect))continue;
   const kind=aspect.kind==='component'?'calculation':aspect.kind;
   const label=aspect.kind==='component'?'Calculation tests and evaluation':aspect.kind==='data'?'Data fixture inspection':`${names[aspect.kind]} experiment`;
   const ownerLabel=definition.name+(definition.aspects.filter(item=>item.kind===aspect.kind).length>1?' / '+aspect.slot:'');
   experiments.push({id:definition.id+':'+aspect.slot,definitionId:definition.id,facet:facets[aspect.kind],slot:aspect.slot,path:[...path],kind,tab:aspect.kind==='component'?'evaluate':aspect.kind==='data'?'fixture':'scenario',label:ownerLabel+' · '+label,description:'Open this owned model’s independent inputs, scenario or fixture. Validate it before running; this link does not claim a passing result.'});
  }
 }
 return experiments;
}

function readable(value:string):string {
 return value.replace(/\[([0-9]+)\]/g,' $1').replace(/([a-z0-9])([A-Z])/g,'$1 $2').replace(/[._]+/g,' ').trim();
}
export function groupComponentIssues(document:ComponentDesignDocument,issues:ComponentDesignCheck['issues']):ComponentIssueGroup[] {
 const groups=new Map<string,ComponentIssueGroup>();
 for(const issue of issues){
  const index=/^definitions\[(\d+)\]/.exec(issue.path),definition=index?document.definitions[Number(index[1])]:undefined;
  const target:ComponentJourneyTarget={definitionId:definition?.id,facet:'flow',field:issue.path};
  let label=readable(issue.path)||'Component document';
  const node=/\.flow\.nodes\[(\d+)\]/.exec(issue.path),edge=/\.flow\.edges\[(\d+)\]/.exec(issue.path),child=/\.children\[(\d+)\]/.exec(issue.path),aspect=/\.aspects\[(\d+)\]/.exec(issue.path),port=/\.ports\[(\d+)\]/.exec(issue.path),connection=/\.connections\[(\d+)\]/.exec(issue.path),test=/\.tests\[(\d+)\]/.exec(issue.path);
  if(definition){
   const n=node?definition.flow?.nodes[Number(node[1])]:undefined,e=edge?definition.flow?.edges[Number(edge[1])]:undefined,c=child?definition.children[Number(child[1])]:undefined,a=aspect?definition.aspects[Number(aspect[1])]:undefined,p=port?definition.ports[Number(port[1])]:undefined,w=connection?definition.connections[Number(connection[1])]:undefined,t=test?definition.tests?.[Number(test[1])]:undefined;
   if(n){target.nodeId=n.id;label='Process step: '+n.label;}
   else if(e){target.edgeId=e.id;label='Process route: '+(e.label||e.id);}
   else if(c){target.facet='children';target.childId=c.id;label='Responsibility: '+c.name;}
   else if(a){target.facet=facets[a.kind];target.slot=a.slot;label=names[a.kind]+': '+a.slot;}
   else if(w){target.facet='children';label='Value connection: '+w.id;}
   else if(t){target.facet='tests';label='Test: '+t.name;}
   else if(p){target.facet='interface';label=(p.direction==='input'?'Input: ':'Output: ')+p.name;}
   else if(issue.path.includes('.connections')||issue.path.includes('.children')){target.facet='children';label='Owned components and connections';}
   else if(issue.path.includes('.ports')){target.facet='interface';label='Public boundary';}
   else if(issue.path.includes('.tests')){target.facet='tests';label='Independent tests';}
   else if(issue.path.includes('.flow'))label='Process flow';
   else label=definition.name;
  }
  const key=definition?.id||'document';
  if(!groups.has(key))groups.set(key,{definitionId:definition?.id,label:definition?.name||'Component document',issues:[]});
  const tail=issue.path.replace(/^definitions\[\d+\]/,'').replace(/^\.(?:flow\.(?:nodes|edges)|children|aspects|ports|connections|tests)\[\d+\]/,'').replace(/^\./,'');
  const fieldLabel=readable(tail);
  groups.get(key)!.issues.push({...issue,label:label+(fieldLabel?' · '+fieldLabel:''),fieldLabel,target});
 }
 return [...groups.values()];
}

export function nextComponentAction(document:ComponentDesignDocument,definitionId:string,preparation?:ComponentDesignPreparation|null):ComponentJourneyAction {
 const definition=document.definitions.find(item=>item.id===definitionId);
 if(!definition)return {id:'define',label:'Define a responsibility',description:'Create a named component or open a reusable definition.',target:{facet:'flow'}};
 const selected=selectedPreparation(definitionId,preparation),reachable=closure(document,definitionId);
 const capabilities=componentCapabilities(document,definitionId,selected),groups=groupComponentIssues(document,selected?.check.issues||[]);
 const structural=groups.flatMap(group=>group.issues).find(issue=>issue.phase==='draft');
 if(structural)return {id:'review',label:'Review '+structural.label,description:structural.message,target:structural.target};
 const missing=reachable.unresolved[0];
 if(missing){
  const node=missing.owner.flow?.nodes.find(item=>item.kind==='component'&&item.childId===missing.child.id);
  return {id:'resolve',label:'Resolve '+missing.child.name,description:'Create an implementation or reuse a compatible definition. Other facets remain optional.',target:{definitionId:missing.owner.id,facet:node?'flow':'children',childId:missing.child.id,nodeId:node?.id,path:missing.path.slice(0,-1)}};
 }
 for(const {definition:owner,path} of reachable.entries){
  const declared=owner.children.find(child=>componentResponsibilityStatus(document,child).status==='declared');
  if(declared)return {id:'implement',label:'Implement '+declared.name,description:'Choose the behavior this part needs, or decompose it further.',target:{definitionId:declared.definitionId,facet:defaultImplementationFacet(document.definitions.find(item=>item.id===declared.definitionId)),path:[...path,declared.id]}};
 }
 const incomplete=groups.flatMap(group=>group.issues).find(issue=>issue.phase==='publish');
 if(incomplete)return {id:'review',label:'Complete '+incomplete.label,description:incomplete.message,target:incomplete.target};
 if(!definition.children.length&&!definition.aspects.some(aspectAuthored)&&!definition.flow?.nodes.length)return {id:'implement',label:'Choose an implementation',description:'Start with calculations, state, messages or workflow, reuse a part, or plan a decomposition. You do not need every facet.',target:{definitionId,facet:defaultImplementationFacet(definition)}};
 const planned=reachable.entries.find(entry=>entry.definition.flow);
 if(planned)return {id:'walkthrough',label:'Review the process path',description:'Walk through decisions, waits and handoffs. Independent implementation experiments are available separately.',target:{definitionId:planned.definition.id,facet:'flow',path:planned.path}};
 const experiments=availableComponentExperiments(document,definitionId);
 const experiment=experiments.find(item=>item.kind!=='data')||experiments[0];
 if(capabilities.execution==='unsupported'&&experiment)return {id:'experiment',label:'Open '+experiment.label,description:'Use the owned model’s independent experiment; combined pure hierarchy execution is unavailable.',target:{definitionId:experiment.definitionId,facet:experiment.facet,slot:experiment.slot,path:experiment.path}};
 if(capabilities.canRunHierarchy)return {id:'tests',label:definition.tests?.length?'Run independent hierarchy tests':'Add independent expected results',description:'Verify this component’s public boundary with expected results supplied independently.',target:{definitionId,facet:'tests'}};
 return {id:'check',label:'Check this component',description:'Check its authored boundary and supported implementation before choosing an experiment.',target:{definitionId,facet:'tests'}};
}

export function componentJourney(document:ComponentDesignDocument,definitionId:string,preparation?:ComponentDesignPreparation|null) {
 const definition=document.definitions.find(item=>item.id===definitionId);
 const selected=selectedPreparation(definitionId,preparation);
 return {stages:componentJourneyStages,capabilities:componentCapabilities(document,definitionId,selected),responsibilities:(definition?.children||[]).map(child=>({child,status:componentResponsibilityStatus(document,child)})),experiments:availableComponentExperiments(document,definitionId),issueGroups:groupComponentIssues(document,selected?.check.issues||[]),nextAction:nextComponentAction(document,definitionId,selected)};
}
