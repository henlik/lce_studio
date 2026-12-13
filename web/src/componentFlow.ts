import type { ComponentDesignFlow, ComponentFlowEdge } from './componentDesignTypes';

export const componentFlowNodeWidth = 244;
export const componentFlowNodeHeight = 116;
const columnGap = 112, rowGap = 112;
export interface FlowPosition { x:number; y:number; rank:number }
export type FlowPositions = Record<string,{x:number;y:number}>;
export type ComponentFlowImplementationKind='component'|'state'|'workflow'|'messages'|'data'|'decompose';
export interface ComponentFlowTarget {kind:'node'|'edge';id:string}
export interface ComponentFlowViewState {
  selection?:ComponentFlowTarget;
  inspector?:'node'|'edge'|'settings'|null;
  viewport?:{zoom:number;left:number;top:number};
  flowStamp?:string;
  walk?:FlowWalkthrough;
}
export interface ComponentFlowDefinitionSummary {
  id:string;name:string;version:string;hasImplementation?:boolean;
  flow?:{nodes?:unknown[]};children?:unknown[];aspects?:unknown[];
}
/** Started implementation is separate from validation or execution readiness. */
export function hasComponentImplementation(definition?:Partial<ComponentFlowDefinitionSummary>):boolean {
  if(!definition)return false;
  if(typeof definition.hasImplementation==='boolean')return definition.hasImplementation;
  if('flow' in definition||'children' in definition||'aspects' in definition)
    return !!(definition.flow?.nodes?.length||definition.children?.length||definition.aspects?.length);
  return true; // Legacy name/version summaries did not carry capability detail.
}
export function sanitizeComponentFlowViewState(flow:ComponentDesignFlow,value:unknown):ComponentFlowViewState {
  if(!value||typeof value!=='object'||Array.isArray(value))return {};
  const state=value as Record<string,any>,result:ComponentFlowViewState={};
  if(state.selection&&typeof state.selection==='object'&&typeof state.selection.id==='string'){
    const {kind,id}=state.selection;
    if(kind==='node'&&flow.nodes.some(node=>node.id===id)||kind==='edge'&&flow.edges.some(edge=>edge.id===id))result.selection={kind,id};
  }
  if(state.inspector===null||state.inspector==='settings'||(state.inspector==='node'||state.inspector==='edge')&&state.inspector===result.selection?.kind)result.inspector=state.inspector;
  if(state.viewport&&[state.viewport.zoom,state.viewport.left,state.viewport.top].every(value=>typeof value==='number'&&Number.isFinite(value)))
    result.viewport={zoom:Math.max(.12,Math.min(1.7,state.viewport.zoom)),left:Math.max(0,Math.min(100000,state.viewport.left)),top:Math.max(0,Math.min(100000,state.viewport.top))};
  if(state.flowStamp===JSON.stringify(flow)){
    result.flowStamp=state.flowStamp;
    const walk=state.walk,steps=walk?.steps;
    if(Array.isArray(steps)&&steps.length>0&&steps.length<=256&&steps.every((step:any,i:number)=>{
      if(!step||typeof step.nodeId!=='string'||!flow.nodes.some(node=>node.id===step.nodeId))return false;
      if(i===0)return step.nodeId===flow.entry&&!step.viaEdgeId;
      return flow.nodes.find(node=>node.id===steps[i-1]?.nodeId)?.kind!=='end'&&flow.edges.some(edge=>edge.id===step.viaEdgeId&&edge.source===steps[i-1]?.nodeId&&edge.target===step.nodeId);
    }))result.walk={steps:steps.map((step:any)=>({nodeId:step.nodeId,...(step.viaEdgeId?{viaEdgeId:step.viaEdgeId}:{})})),waitAcknowledged:walk.waitAcknowledged===true&&flow.nodes.find(node=>node.id===steps.at(-1)?.nodeId)?.kind==='wait'};
  }
  return result;
}
export interface FlowArrow {
  edge:ComponentFlowEdge; path:string; labelX:number; labelY:number; labelLines:string[];
  labelAnchorX:number;labelAnchorY:number;labelWidth:number;labelHeight:number;labelLeaderPath?:string;
  kind:'sequence'|'branch'|'repeat'|'interrupt';
}
export interface ComponentFlowLayout {
  positions:Record<string,FlowPosition>; arrows:FlowArrow[]; width:number; height:number;
}
interface RoutePoint {x:number;y:number}
interface RouteBox {left:number;right:number;top:number;bottom:number}
const nodeBox=(position:FlowPosition):RouteBox=>({left:position.x,right:position.x+componentFlowNodeWidth,top:position.y,bottom:position.y+componentFlowNodeHeight});
function crossesBox(a:RoutePoint,b:RoutePoint,box:RouteBox):boolean {
  if(a.x===b.x)return a.x>box.left&&a.x<box.right&&Math.max(a.y,b.y)>box.top&&Math.min(a.y,b.y)<box.bottom;
  return a.y>box.top&&a.y<box.bottom&&Math.max(a.x,b.x)>box.left&&Math.min(a.x,b.x)<box.right;
}
const routeLength=(points:RoutePoint[])=>points.slice(1).reduce((length,point,i)=>length+Math.abs(point.x-points[i].x)+Math.abs(point.y-points[i].y),0);

/** Bounded orthogonal routing for manually arranged cards. The source always
 * leaves its bottom handle and the target is entered through its top handle.
 * Rectangle tests include both endpoints, so a return cannot cut through them. */
function manualFlowRoute(source:FlowPosition,target:FlowPosition,all:FlowPosition[]) {
  const start={x:source.x+componentFlowNodeWidth/2,y:source.y+componentFlowNodeHeight};
  const end={x:target.x+componentFlowNodeWidth/2,y:target.y},boxes=all.map(nodeBox);
  const clear=(points:RoutePoint[])=>points.slice(1).every((point,i)=>!boxes.some(box=>crossesBox(points[i],point,box)));
  let points:RoutePoint[]|undefined;
  if(end.y>start.y){
    const middle=(start.y+end.y)/2,direct=[start,{x:start.x,y:middle},{x:end.x,y:middle},end];
    if(clear(direct))points=direct;
  }
  if(!points){
    // Reduce the 24px lead only when another card is immediately adjacent.
    const below=boxes.filter(box=>start.x>box.left&&start.x<box.right&&box.top>=start.y).map(box=>box.top-start.y);
    const above=boxes.filter(box=>end.x>box.left&&end.x<box.right&&box.bottom<=end.y).map(box=>end.y-box.bottom);
    const sourceY=start.y+Math.min(24,...below.map(gap=>gap/2));
    const targetY=Math.max(8,end.y-Math.min(24,...above.map(gap=>gap/2)));
    const lanes=[...new Set([8,...boxes.flatMap(box=>[Math.max(8,box.left-24),box.right+24])])];
    const candidates=lanes.map(lane=>[start,{x:start.x,y:sourceY},{x:lane,y:sourceY},{x:lane,y:targetY},{x:end.x,y:targetY},end]);
    points=candidates.filter(clear).sort((a,b)=>routeLength(a)-routeLength(b)||a[2].x-b[2].x)[0];
  }
  if(!points)return;
  return points.map((point,i)=>(i?'L ':'M ')+point.x+' '+point.y).join(' ');
}

/** All flow routes use these absolute, linear SVG commands. Keeping label
 * attachment derived from the completed path also covers automatic reroutes. */
function routePoints(path:string):RoutePoint[]{
  const tokens=path.match(/[MLHV]|-?\d+(?:\.\d+)?(?:e[+-]?\d+)?/gi)||[],points:RoutePoint[]=[];
  let x=0,y=0;
  for(let i=0;i<tokens.length;){const command=tokens[i++];if(command==='M'||command==='L'){x=Number(tokens[i++]);y=Number(tokens[i++]);}else if(command==='H')x=Number(tokens[i++]);else if(command==='V')y=Number(tokens[i++]);else break;points.push({x,y});}
  return points;
}
function routeMidpoint(points:RoutePoint[]):RoutePoint{
  let remaining=routeLength(points)/2;
  for(let i=1;i<points.length;i++){const a=points[i-1],b=points[i],length=Math.abs(b.x-a.x)+Math.abs(b.y-a.y);if(length&&remaining<=length)return{x:a.x+(b.x-a.x)*remaining/length,y:a.y+(b.y-a.y)*remaining/length};remaining-=length;}
  return {...(points[0]||{x:8,y:8})};
}
function boxesOverlap(a:RouteBox,b:RouteBox,gap=0):boolean{return a.right+gap>b.left&&a.left-gap<b.right&&a.bottom+gap>b.top&&a.top-gap<b.bottom;}
/** Slab clipping handles diagonal leader lines as well as orthogonal routes. */
function segmentCrossesInterior(a:RoutePoint,b:RoutePoint,box:RouteBox):boolean{
  let enter=0,leave=1;
  for(const [origin,delta,min,max] of [[a.x,b.x-a.x,box.left+1e-6,box.right-1e-6],[a.y,b.y-a.y,box.top+1e-6,box.bottom-1e-6]]){
    if(!delta){if(origin<min||origin>max)return false;continue;}
    const first=(min-origin)/delta,last=(max-origin)/delta;enter=Math.max(enter,Math.min(first,last));leave=Math.min(leave,Math.max(first,last));if(enter>leave)return false;
  }
  return leave>enter&&leave>0&&enter<1;
}
function routeLabel(path:string,lines:string[],nodes:RouteBox[],placed:RouteBox[]){
  const points=routePoints(path),anchor=routeMidpoint(points);
  const width=lines.length?Math.max(56,...lines.map(line=>Array.from(line).reduce((size,char)=>size+(/[MW@#%&]/u.test(char)?11:/[^\u0000-\u00ff]/u.test(char)?13:6.5),18))):0,height=lines.length?lines.length*16+8:0;
  if(!lines.length)return {labelX:anchor.x,labelY:anchor.y,labelAnchorX:anchor.x,labelAnchorY:anchor.y,labelWidth:0,labelHeight:0,badgeBox:undefined,maxX:Math.max(...points.map(point=>point.x),0),maxY:Math.max(...points.map(point=>point.y),0)};
  const boxAt=(center:RoutePoint):RouteBox=>({left:center.x-width/2,right:center.x+width/2,top:center.y-height/2,bottom:center.y+height/2});
  const border=(box:RouteBox):RoutePoint=>({x:Math.max(box.left,Math.min(box.right,anchor.x)),y:Math.max(box.top,Math.min(box.bottom,anchor.y))});
  const candidates:RoutePoint[]=[];
  // Fixed directions around the arc-length anchor avoid jumping to whichever
  // connector segment happens to become longest during a drag.
  for(const gap of [8,24,48,80,128,192]){
    const dx=width/2+gap,dy=height/2+gap;
    for(const [x,y] of [[0,-dy],[0,dy],[dx,0],[-dx,0],[dx,-dy],[-dx,-dy],[dx,dy],[-dx,dy]])candidates.push({x:Math.max(width/2+8,anchor.x+x),y:Math.max(height/2+8,anchor.y+y)});
  }
  const available=candidates.map((center,index)=>{const box=boxAt(center),end=border(box);return{center,box,end,index,distance:Math.hypot(end.x-anchor.x,end.y-anchor.y)};})
    .filter(candidate=>![...nodes,...placed].some(box=>boxesOverlap(candidate.box,box,4))&&!nodes.some(box=>segmentCrossesInterior(anchor,candidate.end,box)))
    .sort((a,b)=>a.distance-b.distance||a.index-b.index);
  let chosen=available[0];
  if(!chosen){
    // A crowded anchor still has an explicit attachment. The bounded fallback
    // sits beyond the cards and moves below prior badges instead of covering them.
    const center={x:Math.max(...nodes.map(box=>box.right),anchor.x)+width/2+24,y:Math.max(height/2+8,anchor.y)};
    for(let attempt=0;attempt<128;attempt++){const collisions=placed.filter(box=>boxesOverlap(boxAt(center),box,4));if(!collisions.length)break;center.y=Math.max(...collisions.map(box=>box.bottom))+height/2+12;}
    const box=boxAt(center);chosen={center,box,end:border(box),index:candidates.length,distance:0};
  }
  const {center,box,end}=chosen;
  let leader=[anchor,end];
  if(nodes.some(box=>segmentCrossesInterior(anchor,end,box))){
    const alternatives=[[anchor,{x:end.x,y:anchor.y},end],[anchor,{x:anchor.x,y:end.y},end]];
    const clear=alternatives.find(points=>points.slice(1).every((point,i)=>!nodes.some(box=>segmentCrossesInterior(points[i],point,box))));if(clear)leader=clear;
  }
  return {labelX:center.x,labelY:center.y-height/2+14,labelAnchorX:anchor.x,labelAnchorY:anchor.y,labelWidth:width,labelHeight:height,
    ...(Math.hypot(end.x-anchor.x,end.y-anchor.y)>1e-6?{labelLeaderPath:leader.map((point,i)=>(i?'L ':'M ')+point.x+' '+point.y).join(' ')}:{}),badgeBox:box,
    maxX:Math.max(...points.map(point=>point.x),box.right,...leader.map(point=>point.x)),maxY:Math.max(...points.map(point=>point.y),box.bottom,...leader.map(point=>point.y))};
}

/** Labels are wrapped rather than truncated so conditions remain inspectable. */
export function flowLabelLines(label:string, max=28):string[] {
  const words=label.trim().split(/\s+/).filter(Boolean), lines:string[]=[];
  let line='';
  for(const word of words){
    for(const part of word.match(new RegExp(`.{1,${max}}`,'gu'))||[]){
      if(line && Array.from(line+' '+part).length>max){lines.push(line);line=part;}
      else line+=(line?' ':'')+part;
    }
  }
  if(line)lines.push(line);
  return lines;
}

/** Longest-path layers preserve branches and joins. Return/interrupt arrows use
 * outside lanes, with arrowheads at node boundaries rather than behind cards.
 * Coordinates are presentation only; the authored document is never changed. */
export function componentFlowLayout(flow:ComponentDesignFlow, savedPositions:FlowPositions={}):ComponentFlowLayout {
  const nodes=new Map(flow.nodes.map(node=>[node.id,node]));
  const edges=flow.edges.filter(edge=>nodes.has(edge.source)&&nodes.has(edge.target));
  const ordinary=edges.filter(edge=>edge.kind!=='repeat'&&edge.kind!=='interrupt');
  const outgoing=new Map<string,ComponentFlowEdge[]>();
  for(const edge of ordinary)outgoing.set(edge.source,[...(outgoing.get(edge.source)||[]),edge]);
  const state=new Map<string,number>(),returns=new Set<string>(),order:string[]=[];
  function visit(id:string){
    if(!nodes.has(id)||state.has(id))return;
    state.set(id,1);order.push(id);
    for(const edge of outgoing.get(id)||[]){
      if(state.get(edge.target)===1)returns.add(edge.id);
      else visit(edge.target);
    }
    state.set(id,2);
  }
  visit(flow.entry);for(const node of flow.nodes)visit(node.id);
  const forward=ordinary.filter(edge=>!returns.has(edge.id));
  const rank=new Map(order.map(id=>[id,0])),degree=new Map(order.map(id=>[id,0]));
  for(const edge of forward)degree.set(edge.target,degree.get(edge.target)!+1);
  const ready=order.filter(id=>!degree.get(id));
  while(ready.length){
    const id=ready.shift()!;
    for(const edge of outgoing.get(id)||[]){
      if(returns.has(edge.id))continue;
      rank.set(edge.target,Math.max(rank.get(edge.target)!,rank.get(id)!+1));
      degree.set(edge.target,degree.get(edge.target)!-1);
      if(!degree.get(edge.target))ready.push(edge.target);
    }
  }
  const layers=new Map<number,string[]>();
  for(const id of order)layers.set(rank.get(id)!,[...(layers.get(rank.get(id)!)||[]),id]);
  const columns=Math.max(1,...[...layers.values()].map(row=>row.length));
  const interrupts=edges.filter(edge=>edge.kind==='interrupt').length;
  // Keep room for full condition badges beside the outside interrupt lanes.
  const outsideLeft=interrupts?300+Math.min(interrupts,8)*18:70;
  const positions:Record<string,FlowPosition>={};
  for(const [level,row] of [...layers.entries()].sort((a,b)=>a[0]-b[0])){
    const parentX=(id:string)=>{
      const parents=forward.filter(edge=>edge.target===id).flatMap(edge=>positions[edge.source]?[positions[edge.source].x]:[]);
      return parents.length?parents.reduce((a,b)=>a+b,0)/parents.length:order.indexOf(id)*(componentFlowNodeWidth+columnGap);
    };
    row.sort((a,b)=>parentX(a)-parentX(b)||order.indexOf(a)-order.indexOf(b));
    row.forEach((id,column)=>positions[id]={
      x:outsideLeft+40+((columns-row.length)/2+column)*(componentFlowNodeWidth+columnGap),
      y:54+level*(componentFlowNodeHeight+rowGap),rank:level,
    });
  }
  const manualPositions=sanitizeFlowPositions(flow,savedPositions);
  for(const [id,position] of Object.entries(manualPositions))
    positions[id]={...positions[id],...position};
  const maxX=Math.max(outsideLeft+componentFlowNodeWidth,...Object.values(positions).map(p=>p.x+componentFlowNodeWidth));
  const minX=Math.min(outsideLeft+40,...Object.values(positions).map(p=>p.x));
  let leftLane=0,rightLane=0,manualMaxX=0,manualMaxY=0;
  const placedBadges:RouteBox[]=[],nodeBoxes=Object.values(positions).map(nodeBox);
  function decorate(edge:ComponentFlowEdge,path:string,labelLines:string[],kind:FlowArrow['kind']):FlowArrow{
    const {badgeBox,maxX,maxY,...label}=routeLabel(path,labelLines,nodeBoxes,placedBadges);
    if(badgeBox)placedBadges.push(badgeBox);manualMaxX=Math.max(manualMaxX,maxX);manualMaxY=Math.max(manualMaxY,maxY);
    return {edge,path,labelLines,kind,...label};
  }
  const arrows:FlowArrow[]=edges.map(edge=>{
    const source=positions[edge.source],target=positions[edge.target],kind=edge.kind||'sequence';
    const fullLabel=flowLabelLines(edge.label||({sequence:'',branch:'Choose branch',repeat:'Repeat',interrupt:'Interrupt'}[kind]),32);
    const labelLines=fullLabel.slice(0,4);
    if(fullLabel.length>4)labelLines[3]+='…';
    let path='';
    if(manualPositions[edge.source]||manualPositions[edge.target]){
      const route=manualFlowRoute(source,target,Object.values(positions));
      if(route)return decorate(edge,route,labelLines,kind);
    }
    const outside=kind==='repeat'||kind==='interrupt'||target.y<source.y+componentFlowNodeHeight+45||target.y>source.y+componentFlowNodeHeight+rowGap+2;
    if(outside){
      const left=kind==='interrupt',lane=left?Math.max(8,minX-50-(leftLane++%8)*18):maxX+54+(rightLane++%8)*22;
      const sx=source.x+(left?0:componentFlowNodeWidth),tx=target.x+(left?0:componentFlowNodeWidth);
      const sy=source.y+componentFlowNodeHeight/2,ty=target.y+componentFlowNodeHeight/2;
      if(edge.source===edge.target){
        path=`M ${sx} ${sy-19} H ${lane} V ${sy+32} H ${tx}`;
      }else{path=`M ${sx} ${sy} H ${lane} V ${ty} H ${tx}`;}
    }else{
      const sx=source.x+componentFlowNodeWidth/2,sy=source.y+componentFlowNodeHeight;
      const tx=target.x+componentFlowNodeWidth/2,ty=target.y,middle=sy+(ty-sy)/2;
      path=`M ${sx} ${sy} V ${middle} H ${tx} V ${ty}`;
    }
    return decorate(edge,path,labelLines,kind);
  });
  return {positions,arrows,width:Math.max(manualMaxX+12,maxX+(rightLane?320:70)+Math.min(rightLane,8)*22),
    height:Math.max(260,manualMaxY+12,...Object.values(positions).map(p=>p.y+componentFlowNodeHeight+70))};
}

/** Positions belong in Definition.editor, never in the semantic flow. Ignore
 * stale IDs and malformed imported metadata instead of feeding NaN into SVG. */
export function sanitizeFlowPositions(flow:ComponentDesignFlow,value:unknown):FlowPositions {
  if(!value||typeof value!=='object'||Array.isArray(value))return {};
  const output:FlowPositions={};
  for(const node of flow.nodes){
    const position=(value as Record<string,any>)[node.id];
    if(position&&typeof position==='object'&&Number.isFinite(position.x)&&Number.isFinite(position.y))
      output[node.id]={x:Math.max(16,Math.min(10000,Math.round(position.x))),y:Math.max(16,Math.min(10000,Math.round(position.y)))};
  }
  return output;
}

export function connectFlowNodes(flow:ComponentDesignFlow,source:string,target:string,edgeId:string):ComponentDesignFlow {
  const from=flow.nodes.find(node=>node.id===source),to=flow.nodes.find(node=>node.id===target);
  if(!from||!to)throw Error('Choose two existing flow steps to connect.');
  if(from.kind==='end')throw Error('An end step has no outgoing connector.');
  if(to.kind==='start')throw Error('A start step has no incoming connector.');
  if(flow.edges.length>=128)throw Error('A component flow can contain at most 128 arrows.');
  return {...flow,nodes:flow.nodes.map(node=>({...node})),edges:[...flow.edges.map(edge=>({...edge})),
    {id:edgeId,source,target,kind:source===target?'repeat':from.kind==='decision'?'branch':'sequence'}]};
}

export interface FlowWalkStep { nodeId:string; viaEdgeId?:string }
export interface FlowWalkthrough { steps:FlowWalkStep[]; waitAcknowledged:boolean }
export function startFlowWalkthrough(flow:ComponentDesignFlow):FlowWalkthrough {
  if(!flow.nodes.some(node=>node.id===flow.entry))throw Error('Choose an existing entry step before starting the design walkthrough.');
  return {steps:[{nodeId:flow.entry}],waitAcknowledged:false};
}
export function flowWalkChoices(flow:ComponentDesignFlow,walk:FlowWalkthrough):ComponentFlowEdge[] {
  const current=flow.nodes.find(node=>node.id===walk.steps.at(-1)?.nodeId);
  if(!current||current.kind==='end')return [];
  return flow.edges.filter(edge=>edge.source===current.id&&flow.nodes.some(node=>node.id===edge.target));
}
export function acknowledgeFlowWait(flow:ComponentDesignFlow,walk:FlowWalkthrough):FlowWalkthrough {
  if(flow.nodes.find(node=>node.id===walk.steps.at(-1)?.nodeId)?.kind!=='wait')throw Error('The current step is not a wait.');
  return {...walk,steps:walk.steps.map(step=>({...step})),waitAcknowledged:true};
}
/** No conditions, time or model engines are evaluated. Every transition is an
 * explicit reader choice, including repeat and interrupt arrows. */
export function advanceFlowWalkthrough(flow:ComponentDesignFlow,walk:FlowWalkthrough,edgeId:string):FlowWalkthrough {
  const edge=flowWalkChoices(flow,walk).find(edge=>edge.id===edgeId);
  if(!edge)throw Error('Choose an outgoing arrow from the current design step.');
  const node=flow.nodes.find(node=>node.id===edge.source);
  if(node?.kind==='wait'&&!walk.waitAcknowledged&&edge.kind!=='interrupt')throw Error('Acknowledge this wait before choosing its next step. An explicit interrupt can leave the wait immediately.');
  if(walk.steps.length>=256)throw Error('This walkthrough reached 256 steps. Restart it to explore another path.');
  return {steps:[...walk.steps.map(step=>({...step})),{nodeId:edge.target,viaEdgeId:edge.id}],waitAcknowledged:false};
}
export function removeFlowNode(flow:ComponentDesignFlow,nodeId:string):ComponentDesignFlow {
  return {...flow,entry:flow.entry===nodeId?'':flow.entry,nodes:flow.nodes.filter(node=>node.id!==nodeId).map(node=>({...node})),
    edges:flow.edges.filter(edge=>edge.source!==nodeId&&edge.target!==nodeId).map(edge=>({...edge}))};
}
