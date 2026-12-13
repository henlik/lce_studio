import type {ComponentDefinitionDraft,DesignEndpoint,EndpointOption} from './componentDesignTypes';

export interface ConnectionTargetOption extends EndpointOption {publicOutput?:string}
export interface ComponentConnectionsViewState {zoom?:number;left?:number;top?:number;selectedChildId?:string;selectedWireId?:string}
export interface ConnectionCard {id:string;label:string;description:string;childId?:string;slot?:string;x:number;y:number;width:number;height:number;inputs:ConnectionTargetOption[];outputs:EndpointOption[]}
export interface ConnectionPoint {x:number;y:number}
export type ConnectionPositions=Record<string,ConnectionPoint>;
export type ConnectionRoutes=Record<string,ConnectionPoint[]>;
export interface ConnectionPortState {color:string;connected:boolean;exactRecord:boolean;invalid?:string}
export interface ConnectionPresentation {positions?:ConnectionPositions;routes?:ConnectionRoutes}
export interface ConnectionArrow {id:string;kind:'connection'|'input-binding'|'output-binding';connectionId?:string;portName?:string;direction?:'input'|'output';label:string;source:DesignEndpoint;target:DesignEndpoint;path?:string;sourceLabel:string;targetLabel:string;middle?:ConnectionPoint;color:string;invalid?:string;routePoints:ConnectionPoint[];controls:ConnectionPoint[]}
export const connectionEndpointKey=(endpoint:DesignEndpoint,direction:'input'|'output')=>JSON.stringify([endpoint.child||'',endpoint.slot||'',endpoint.interface||(!endpoint.child&&!endpoint.slot?'inputs':direction==='input'?'inputs':'outputs'),endpoint.port]);

export function publicOutputTargets(owner:ComponentDefinitionDraft):ConnectionTargetOption[] {
 return owner.ports.filter(port=>port.direction==='output').map(port=>({key:'public-output:'+port.name,label:'Public output / '+port.name+' · '+port.type,endpoint:{interface:'outputs',port:port.name},direction:'input',type:port.type,recordRef:port.recordRef,publicOutput:port.name}));
}
export function compatibleConnectionTypes(source:EndpointOption,target:EndpointOption):boolean {
 if(source.type!==target.type)return false;
 if(source.type!=='record'&&source.type!=='collection')return !source.recordRef&&!target.recordRef;
 const a=source.recordRef,b=target.recordRef;
 return !!a&&!!b&&!!a.contractId&&!!a.version&&!!a.digest&&!!a.record&&a.contractId===b.contractId&&a.version===b.version&&a.digest===b.digest&&a.record===b.record;
}
export function valueConnectionError(owner:ComponentDefinitionDraft,source:EndpointOption|undefined,target:ConnectionTargetOption|undefined):string|undefined {
 if(!source||!target)return 'Choose an existing source output and target input.';
 if(source.direction!=='output'||target.direction!=='input')return 'Connect a source output or public input to a target input or public output.';
 if(!compatibleConnectionTypes(source,target))return 'These ports need the same value type and exact record identity.';
 if(target.publicOutput){
  if(owner.ports.some(port=>port.direction==='output'&&port.name===target.publicOutput&&port.binding))return 'This public output is already bound. Remove its binding before choosing another source.';
 }else{
  const key=connectionEndpointKey(target.endpoint,'input');
  if(owner.connections.some(wire=>connectionEndpointKey(wire.target,'input')===key)||owner.ports.some(port=>port.direction==='input'&&port.binding&&connectionEndpointKey(port.binding,'input')===key))return 'This input already has a producer. Remove its existing connection or input binding first.';
 }
 return undefined;
}

const connectionCardIds=(owner:ComponentDefinitionDraft)=>['public-inputs','public-outputs',...owner.children.map(child=>'child:'+child.id),...owner.aspects.map(aspect=>'aspect:'+aspect.slot)];
const connectionArrowIds=(owner:ComponentDefinitionDraft)=>[...owner.connections.map(wire=>'connection:'+wire.id),...owner.ports.filter(port=>port.binding).map(port=>'binding:'+port.direction+':'+port.name)];
function validPoint(value:unknown,min:number):ConnectionPoint|undefined {
 if(!value||typeof value!=='object'||Array.isArray(value))return;
 const {x,y}=value as ConnectionPoint;
 if(typeof x!=='number'||typeof y!=='number'||!Number.isFinite(x)||!Number.isFinite(y)||x<0||y<0||x>100000||y>100000)return;
 return {x:Math.max(min,x),y:Math.max(min,y)};
}
export function sanitizeConnectionPositions(owner:ComponentDefinitionDraft,value:unknown):ConnectionPositions {
 if(!value||typeof value!=='object'||Array.isArray(value))return {};
 const result:ConnectionPositions={};
 for(const id of connectionCardIds(owner)){const point=validPoint((value as Record<string,unknown>)[id],16);if(point)result[id]=point;}
 return result;
}
export function sanitizeConnectionRoutes(owner:ComponentDefinitionDraft,value:unknown):ConnectionRoutes {
 if(!value||typeof value!=='object'||Array.isArray(value))return {};
 const result:ConnectionRoutes={};
 for(const id of connectionArrowIds(owner)){
  const route=(value as Record<string,unknown>)[id];if(!Array.isArray(route)||route.length>8)continue;
  const points=route.map(point=>validPoint(point,8));if(points.every((point):point is ConnectionPoint=>!!point))result[id]=points;
 }
 return result;
}
const colors=['#2563eb','#b45309','#7c3aed','#0f766e','#be185d','#4d7c0f','#c2410c','#4338ca','#0369a1','#a21caf','#047857','#9f1239'];
function endpointColor(endpoint:DesignEndpoint):string {
 let hash=2166136261;for(const char of connectionEndpointKey(endpoint,'output')){hash^=char.charCodeAt(0);hash=Math.imul(hash,16777619);}
 return colors[(hash>>>0)%colors.length]!;
}
function exactRecord(option:EndpointOption):boolean {
 const ref=option.recordRef;return (option.type==='record'||option.type==='collection')&&!!ref&&[ref.contractId,ref.version,ref.digest,ref.record].every(value=>typeof value==='string'&&value.trim().length>0);
}
function portColor(option:EndpointOption):string {return exactRecord(option)?'#000000':endpointColor(option.endpoint);}
function simplify(points:ConnectionPoint[]):ConnectionPoint[] {
 const result:ConnectionPoint[]=[];
 for(const point of points){const last=result.at(-1);if(last?.x===point.x&&last.y===point.y)continue;const previous=result.at(-2);if(previous&&last&&(previous.x===last.x&&last.x===point.x||previous.y===last.y&&last.y===point.y))result.pop();result.push({x:point.x,y:point.y});}
 return result;
}
function crosses(a:ConnectionPoint,b:ConnectionPoint,card:ConnectionCard):boolean {
 if(a.x===b.x)return a.x>card.x&&a.x<card.x+card.width&&Math.max(a.y,b.y)>card.y&&Math.min(a.y,b.y)<card.y+card.height;
 if(a.y===b.y)return a.y>card.y&&a.y<card.y+card.height&&Math.max(a.x,b.x)>card.x&&Math.min(a.x,b.x)<card.x+card.width;
 // Clip against the open rectangle: a segment on a card border is clear.
 let low=0,high=1;
 const axes:[number,number,number,number][]=[[a.x,b.x-a.x,card.x+1e-7,card.x+card.width-1e-7],[a.y,b.y-a.y,card.y+1e-7,card.y+card.height-1e-7]];
 for(const [start,delta,min,max]of axes){
  if(!delta){if(start<min||start>max)return false;continue;}
  const first=(min-start)/delta,last=(max-start)/delta;low=Math.max(low,Math.min(first,last));high=Math.min(high,Math.max(first,last));if(low>high)return false;
 }
 return low<=high;
}
const length=(points:ConnectionPoint[])=>points.slice(1).reduce((sum,point,index)=>sum+Math.hypot(point.x-points[index]!.x,point.y-points[index]!.y),0);
const clearRoute=(points:ConnectionPoint[],cards:ConnectionCard[])=>points.every((point,index)=>!index||cards.every(card=>!crosses(points[index-1]!,point,card)));
function automaticRoute(source:ConnectionPoint,target:ConnectionPoint,cards:ConnectionCard[]):ConnectionPoint[] {
 const clear=(points:ConnectionPoint[])=>clearRoute(points,cards);
 // Leads leave a right-hand producer and enter a left-hand receiver. Shorten
 // them when a manually placed neighbouring card leaves a narrow corridor.
 let sourceX=source.x+24,targetX=Math.max(8,target.x-24);
 for(const card of cards){
  if(source.y>card.y&&source.y<card.y+card.height&&card.x>=source.x)sourceX=Math.min(sourceX,source.x+Math.max(1,(card.x-source.x)/2));
  if(target.y>card.y&&target.y<card.y+card.height&&card.x+card.width<=target.x)targetX=Math.max(targetX,target.x-Math.max(1,(target.x-card.x-card.width)/2));
 }
 const out={x:sourceX,y:source.y},into={x:targetX,y:target.y},candidates:ConnectionPoint[][]=[];
 if(source.x<target.x)for(const lane of [(source.x+target.x)/2,sourceX,targetX])if(lane>source.x&&lane<target.x)candidates.push(simplify([source,{x:lane,y:source.y},{x:lane,y:target.y},target]));
 const rows=[source.y,target.y,(source.y+target.y)/2,...cards.flatMap(card=>[Math.max(8,card.y-20),card.y+card.height+20])];
 for(const y of [...new Set(rows)])candidates.push(simplify([source,out,{x:out.x,y},{x:into.x,y},into,target]));
 const valid=candidates.filter(clear).sort((a,b)=>length(a)-length(b));if(valid[0])return valid[0];

 // A bounded detour search handles staggered cards without a full routing grid.
 // Every replacement adds two turns, keeping all editable routes within 8 bends.
 const pending=candidates.slice(0,3),seen=new Set<string>();let attempts=0;
 while(pending.length&&attempts++<48){
  pending.sort((a,b)=>length(a)-length(b));const points=pending.shift()!,key=JSON.stringify(points);if(seen.has(key))continue;seen.add(key);
  let obstruction:{index:number;card:ConnectionCard}|undefined;
  for(let i=1;i<points.length&&!obstruction;i++)for(const card of cards)if(crosses(points[i-1]!,points[i]!,card)){obstruction={index:i,card};break;}
  if(!obstruction)return points;
  const {index,card}=obstruction,a=points[index-1]!,b=points[index]!;
  const alternatives=a.y===b.y?[Math.max(8,card.y-16),card.y+card.height+16].map(y=>[{x:a.x,y},{x:b.x,y}]):[Math.max(8,card.x-16),card.x+card.width+16].map(x=>[{x,y:a.y},{x,y:b.y}]);
  for(const bends of alternatives){const next=simplify([...points.slice(0,index),...bends,...points.slice(index)]);if(next.length<=10)pending.push(next);}
 }
 // Overlapping cards can obstruct a port itself; keep the wire inspectable so
 // the user can move the cards or manually adjust its route.
 return simplify([source,out,{x:out.x,y:target.y},target]);
}
function projectControl(point:ConnectionPoint,cards:ConnectionCard[]):ConnectionPoint {
 const inside=(candidate:ConnectionPoint)=>cards.some(card=>candidate.x>card.x&&candidate.x<card.x+card.width&&candidate.y>card.y&&candidate.y<card.y+card.height);
 if(!inside(point))return {...point};
 const candidates=cards.filter(card=>point.x>card.x&&point.x<card.x+card.width&&point.y>card.y&&point.y<card.y+card.height).flatMap(card=>[
  {x:Math.max(8,card.x-16),y:point.y},{x:card.x+card.width+16,y:point.y},{x:point.x,y:Math.max(8,card.y-16)},{x:point.x,y:card.y+card.height+16},
 ]).filter(candidate=>!inside(candidate));
 candidates.sort((a,b)=>Math.hypot(a.x-point.x,a.y-point.y)-Math.hypot(b.x-point.x,b.y-point.y));
 return candidates[0]||{x:point.x,y:8};
}
function manualSegment(source:ConnectionPoint,target:ConnectionPoint,cards:ConnectionCard[]):ConnectionPoint[] {
 if(clearRoute([source,target],cards))return [source,target];
 const candidates=[ [source,{x:source.x,y:target.y},target], [source,{x:target.x,y:source.y},target] ];
 for(const card of cards){
  for(const y of [Math.max(8,card.y-16),card.y+card.height+16])candidates.push([source,{x:source.x,y},{x:target.x,y},target]);
  for(const x of [Math.max(8,card.x-16),card.x+card.width+16])candidates.push([source,{x,y:source.y},{x,y:target.y},target]);
 }
 const valid=candidates.filter(points=>clearRoute(points,cards)).sort((a,b)=>length(a)-length(b));
 return valid[0]||automaticRoute(source,target,cards);
}
function routeMiddle(points:ConnectionPoint[]):ConnectionPoint|undefined {
 let remaining=length(points)/2;
 for(let i=1;i<points.length;i++){const a=points[i-1]!,b=points[i]!,segment=Math.hypot(b.x-a.x,b.y-a.y);if(segment>=remaining)return segment?{x:a.x+(b.x-a.x)*remaining/segment,y:a.y+(b.y-a.y)*remaining/segment}:{...a};remaining-=segment;}
 return points[0]?{...points[0]}:undefined;
}

export function componentConnectionsLayout(owner:ComponentDefinitionDraft,options:EndpointOption[],presentation:ConnectionPresentation={}) {
 const positions=sanitizeConnectionPositions(owner,presentation.positions),routes=sanitizeConnectionRoutes(owner,presentation.routes);
 const cards:ConnectionCard[]=[],targets=publicOutputTargets(owner),width=278,row=30;
 const add=(id:string,label:string,description:string,x:number,y:number,inputs:ConnectionTargetOption[],outputs:EndpointOption[],extra:Partial<ConnectionCard>={})=>{
  const card={id,label,description,x:positions[id]?.x??x,y:positions[id]?.y??y,width,height:76+Math.max(inputs.length,outputs.length,1)*row,inputs,outputs,...extra};cards.push(card);return card;
 };
 add('public-inputs','Public inputs','Values supplied to this component',30,52,[],options.filter(option=>!option.endpoint.child&&!option.endpoint.slot&&option.direction==='output'));
 const parts=[...owner.children.map(child=>({id:'child:'+child.id,label:child.name,description:child.definitionId?'Reusable child occurrence':'Unresolved responsibility',childId:child.id,slot:undefined as string|undefined})),...owner.aspects.map(aspect=>({id:'aspect:'+aspect.slot,label:aspect.slot,description:aspect.kind+' facet',childId:undefined as string|undefined,slot:aspect.slot}))];
 let top=52;
 for(let i=0;i<parts.length;i+=2){
  let height=0;
  for(let offset=0;offset<2&&i+offset<parts.length;offset++){
   const part=parts[i+offset]!,ports=options.filter(option=>part.childId?option.endpoint.child===part.childId:option.endpoint.slot===part.slot);
   const card=add(part.id,part.label,part.description,408+offset*418,top,ports.filter(option=>option.direction==='input'),ports.filter(option=>option.direction==='output'),{childId:part.childId,slot:part.slot});height=Math.max(height,card.height);
  }
  top+=height+74;
 }
 add('public-outputs','Public outputs','Values provided by this component',1244,52,targets,[]);
 const points=new Map<string,{x:number;y:number;label:string}>();
 for(const card of cards)for(const direction of ['input','output'] as const){
  const ports=direction==='input'?card.inputs:card.outputs;
  ports.forEach((port,index)=>points.set(connectionEndpointKey(port.endpoint,direction),{x:card.x+(direction==='output'?card.width:0),y:card.y+78+index*row,label:port.label}));
 }
 const portStates=new Map<string,ConnectionPortState>(),ports=new Map<string,EndpointOption>();
 for(const option of [...options,...targets]){
  const key=connectionEndpointKey(option.endpoint,option.direction);ports.set(key,option);
  const invalid=(option.type==='record'||option.type==='collection')&&!exactRecord(option)?'Record type identity is incomplete.':undefined;
  portStates.set(key,{color:portColor(option),connected:false,exactRecord:exactRecord(option),...(invalid?{invalid}:{})});
 }
 const arrows:ConnectionArrow[]=[],producers=new Map<string,number>();
 for(const wire of owner.connections){const key=connectionEndpointKey(wire.target,'input');producers.set(key,(producers.get(key)||0)+1);}
 for(const port of owner.ports)if(port.binding){const key=connectionEndpointKey(port.direction==='input'?port.binding:{interface:'outputs',port:port.name},'input');producers.set(key,(producers.get(key)||0)+1);}
 const arrow=(value:Omit<ConnectionArrow,'sourceLabel'|'targetLabel'|'color'|'invalid'|'routePoints'|'controls'>)=>{
  const source=points.get(connectionEndpointKey(value.source,'output')),target=points.get(connectionEndpointKey(value.target,'input'));
  const sourceKey=connectionEndpointKey(value.source,'output'),targetKey=connectionEndpointKey(value.target,'input'),from=ports.get(sourceKey),to=ports.get(targetKey),color=from?portColor(from):endpointColor(value.source);
  let invalid=!source||!from?'Unresolved source endpoint.':!target||!to?'Unresolved target endpoint.':!compatibleConnectionTypes(from,to)?'These ports need the same value type and exact record identity.':(producers.get(targetKey)||0)>1?'This input has more than one producer.':undefined;
  let routePoints:ConnectionPoint[]=[],controls:ConnectionPoint[]=[];
  if(source&&target){
   if(Object.hasOwn(routes,value.id)){
    controls=routes[value.id]!.map(point=>projectControl(point,cards));
    const anchors=[{x:source.x,y:source.y},...controls,{x:target.x,y:target.y}];
    routePoints=anchors.slice(1).reduce<ConnectionPoint[]>((points,point,index)=>[...points,...manualSegment(anchors[index]!,point,cards).slice(index?1:0)],[]);
   }else{routePoints=automaticRoute(source,target,cards);controls=routePoints.slice(1,-1).map(point=>({...point}));}
   if(!clearRoute(routePoints,cards)){invalid=(invalid?invalid+' ':'')+'Overlapping cards block this route. Move the cards to reveal its port handles.';routePoints=[];}
  }
  const middle=routeMiddle(routePoints);
  if(middle&&!controls.length)controls=[{...middle}];
  const path=routePoints.length?routePoints.map((point,index)=>(index?'L ':'M ')+point.x+' '+point.y).join(' '):undefined;
  for(const key of [sourceKey,targetKey]){const state=portStates.get(key);if(state){state.connected=true;if(!state.exactRecord&&color!=='#000000')state.color=color;if(invalid)state.invalid=state.invalid?state.invalid+' '+invalid:invalid;}}
  arrows.push({...value,path,middle,color,...(invalid?{invalid}:{}),routePoints,controls,sourceLabel:source?.label||'Unresolved source: '+value.source.port,targetLabel:target?.label||'Unresolved target: '+value.target.port});
 };
 for(const wire of owner.connections)arrow({id:'connection:'+wire.id,kind:'connection',connectionId:wire.id,label:'Value connection '+wire.id,source:wire.source,target:wire.target});
 for(const port of owner.ports){
  if(!port.binding)continue;
  const input=port.direction==='input';
  arrow({id:'binding:'+port.direction+':'+port.name,kind:input?'input-binding':'output-binding',portName:port.name,direction:port.direction,label:(input?'Public input binding: ':'Public output binding: ')+port.name,source:input?{interface:'inputs',port:port.name}:port.binding,target:input?port.binding:{interface:'outputs',port:port.name}});
 }
 return {cards,arrows,points,portStates,width:Math.max(1582,...cards.map(card=>card.x+card.width+70),...arrows.flatMap(arrow=>arrow.routePoints.map(point=>point.x+30))),height:Math.max(360,...cards.map(card=>card.y+card.height+70),...arrows.flatMap(arrow=>arrow.routePoints.map(point=>point.y+30))),targets};
}

export function sanitizeConnectionsViewState(owner:ComponentDefinitionDraft,value:unknown):ComponentConnectionsViewState {
 if(!value||typeof value!=='object'||Array.isArray(value))return {};
 const source=value as ComponentConnectionsViewState,result:ComponentConnectionsViewState={};
 if(typeof source.zoom==='number'&&Number.isFinite(source.zoom))result.zoom=Math.max(.12,Math.min(2,source.zoom));
 for(const key of ['left','top'] as const)if(typeof source[key]==='number'&&Number.isFinite(source[key])&&source[key]!>=0)result[key]=Math.min(100000,source[key]!);
 if(owner.children.some(child=>child.id===source.selectedChildId))result.selectedChildId=source.selectedChildId;
 const wires=new Set([...owner.connections.map(wire=>'connection:'+wire.id),...owner.ports.filter(port=>port.binding).map(port=>'binding:'+port.direction+':'+port.name)]);
 if(source.selectedWireId&&wires.has(source.selectedWireId))result.selectedWireId=source.selectedWireId;
 return result;
}
