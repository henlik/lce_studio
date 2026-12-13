<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useId, watch } from 'vue';
import CanvasControls from './CanvasControls.vue';
import CanvasInspector from './CanvasInspector.vue';
import { useCanvasFocus } from '../composables/useCanvasFocus';
import type { ComponentDesignFlow, ComponentFlowEdge, ComponentFlowEdgeKind, ComponentFlowNode, ComponentFlowNodeKind, DesignChild } from '../componentDesignTypes';
import { acknowledgeFlowWait, advanceFlowWalkthrough, componentFlowLayout, componentFlowNodeHeight as nodeHeight, componentFlowNodeWidth as nodeWidth, connectFlowNodes, flowLabelLines, flowWalkChoices, hasComponentImplementation, removeFlowNode, sanitizeComponentFlowViewState, sanitizeFlowPositions, startFlowWalkthrough, type ComponentFlowDefinitionSummary, type ComponentFlowImplementationKind, type ComponentFlowTarget, type ComponentFlowViewState, type FlowPositions, type FlowWalkthrough } from '../componentFlow';

const props=defineProps<{flow:ComponentDesignFlow;children:DesignChild[];positions?:FlowPositions;definitions?:ComponentFlowDefinitionSummary[];viewState?:ComponentFlowViewState;readOnly?:boolean;issue?:string;showWalkthrough?:boolean}>();
const emit=defineEmits<{
  'update:flow':[flow:ComponentDesignFlow];
  'update:positions':[positions:FlowPositions];
  'update:viewState':[state:ComponentFlowViewState];
  openChild:[childId:string];
  createResponsibility:[nodeId:string,name:string];
  renameResponsibility:[childId:string,name:string];
  resolveResponsibility:[childId:string,definitionId:string];
  implementResponsibility:[childId:string,kind:ComponentFlowImplementationKind];
  reuseDefinition:[definitionId:string,position?:{x:number;y:number}];
}>();
const nodeKinds:ComponentFlowNodeKind[]=['start','component','decision','wait','end'];
const edgeKinds:ComponentFlowEdgeKind[]=['sequence','branch','repeat','interrupt'];
const kindLabels:Record<ComponentFlowNodeKind,string>={start:'Start',component:'Responsibility',decision:'Decision',wait:'Wait',end:'End'};
const kindSymbols:Record<ComponentFlowNodeKind,string>={start:'○',component:'▭',decision:'◇',wait:'Ⅱ',end:'◉'};
const graphId='component-flow-'+useId().replace(/[^a-zA-Z0-9_-]/g,'');
const wrapper=ref<HTMLElement|null>(null),stage=ref<HTMLElement|null>(null),viewport=ref<HTMLElement|null>(null),svg=ref<SVGSVGElement|null>(null);
const palette=ref<HTMLElement|null>(null),toolsHeight=ref(64);
const viewportSize=ref({width:800,height:560});
const restoredView=sanitizeComponentFlowViewState(props.flow,props.viewState);
const zoom=ref(restoredView.viewport?.zoom??.85),tool=ref<ComponentFlowNodeKind|null>(null),panel=ref<'node'|'edge'|'settings'|'reuse'|null>(restoredView.inspector??null);
const selectedNodeId=ref(restoredView.selection?.kind==='node'?restoredView.selection.id:''),selectedEdgeId=ref(restoredView.selection?.kind==='edge'?restoredView.selection.id:''),error=ref('');
const hoveredEdgeId=ref('');
const nodeLabel=ref(''),nodeKind=ref<ComponentFlowNodeKind>('component'),nodeChild=ref(''),responsibilityName=ref('');
const reusableDefinitionId=ref('');
const callChildId=ref(''),reuseLibraryId=ref('');
const implementations:{kind:ComponentFlowImplementationKind;label:string;help:string}[]=[
  {kind:'component',label:'Calculate',help:'Build a pure input/output calculation.'},
  {kind:'state',label:'Remember state',help:'Define owned state and the commands that change it.'},
  {kind:'workflow',label:'Coordinate tasks',help:'Author an executable task workflow separately from this plan.'},
  {kind:'messages',label:'Route messages',help:'Define typed delivery between state owners.'},
  {kind:'decompose',label:'Decompose',help:'Plan smaller responsibilities inside this component.'},
  {kind:'data',label:'Define data',help:'Define this component’s owned types and fixtures.'},
];
const edgeSource=ref(''),edgeTarget=ref(''),edgeLabel=ref(''),edgeKind=ref<ComponentFlowEdgeKind>('sequence');
const successorPalette=ref(false),connectionSource=ref(''),connectionPoint=ref<{x:number;y:number}|null>(null);
const dragPositions=ref<FlowPositions|null>(null),dragging=ref(false);
const walk=ref<FlowWalkthrough|null>(restoredView.walk||null);
const layout=computed(()=>componentFlowLayout(props.flow,dragPositions.value||props.positions||{}));
const canvasWidth=computed(()=>Math.max(layout.value.width,viewportSize.value.width/zoom.value));
const canvasHeight=computed(()=>Math.max(layout.value.height,viewportSize.value.height/zoom.value));
const selectedNode=computed(()=>props.flow.nodes.find(node=>node.id===selectedNodeId.value));
const selectedResponsibility=computed(()=>props.children.find(child=>child.id===selectedNode.value?.childId));
const responsibilityDefinition=computed(()=>props.definitions?.find(definition=>definition.id===selectedResponsibility.value?.definitionId));
const responsibilityLinked=computed(()=>!!selectedResponsibility.value?.definitionId&&(!props.definitions||!!responsibilityDefinition.value));
const responsibilityImplemented=computed(()=>responsibilityLinked.value&&hasComponentImplementation(responsibilityDefinition.value||{id:selectedResponsibility.value!.definitionId!}));
const selectedEdge=computed(()=>props.flow.edges.find(edge=>edge.id===selectedEdgeId.value));
const current=computed(()=>props.flow.nodes.find(node=>node.id===walk.value?.steps.at(-1)?.nodeId));
const choices=computed(()=>walk.value?flowWalkChoices(props.flow,walk.value):[]);
const visitedNodes=computed(()=>new Set(walk.value?.steps.map(step=>step.nodeId)||[]));
const visitedEdges=computed(()=>new Set(walk.value?.steps.flatMap(step=>step.viaEdgeId?[step.viaEdgeId]:[])||[]));
const fingerprint=computed(()=>JSON.stringify(props.flow));
const panelTitle=computed(()=>panel.value==='node'?'Configure flow step':panel.value==='edge'?'Configure flow arrow':panel.value==='reuse'?'Reuse a component':'Configure component flow');
const connectionPreview=computed(()=>{
  const from=layout.value.positions[connectionSource.value],to=connectionPoint.value;
  return from&&to?'M '+(from.x+nodeWidth/2)+' '+(from.y+nodeHeight)+' L '+to.x+' '+to.y:'';
});
const viewReady=ref(false);
let applyingView=false,disposed=false,viewFrame=0,lastEmittedView='';
let lastReceivedView=JSON.stringify(props.viewState||{});
const newlyOwnedNodes=new Set<string>();
let pendingReuse:{before:Set<string>;definitionId:string}|null=null;
const {expanded,toggleExpand}=useCanvasFocus(wrapper,()=>{if(viewReady.value&&expanded.value)focusStep(current.value?.id||selectedNodeId.value||props.flow.entry);});
let gesture:{kind:'node';id:string;pointerId:number;x:number;y:number;ox:number;oy:number;matrix:DOMMatrix;moved:boolean}
 | {kind:'connect';pointerId:number;x:number;y:number;moved:boolean}|null=null;
let suppressClick=false;
watch(fingerprint,()=>{
  walk.value=null;error.value='';cancelGesture();
  if(!props.flow.nodes.some(node=>node.id===selectedNodeId.value)){selectedNodeId.value='';if(panel.value==='node')panel.value=null;}
  if(!props.flow.edges.some(edge=>edge.id===selectedEdgeId.value)){selectedEdgeId.value='';if(panel.value==='edge')panel.value=null;}
  if(connectionSource.value&&!props.flow.nodes.some(node=>node.id===connectionSource.value))cancelConnection();
  if(pendingReuse){const request=pendingReuse,node=props.flow.nodes.find(node=>!request.before.has(node.id)&&props.children.some(child=>child.id===node.childId&&child.definitionId===request.definitionId));if(node){pendingReuse=null;void focus({kind:'node',id:node.id});}}
  queueViewState();
});
watch(selectedNode,node=>{
  nodeLabel.value=node?.label||'';nodeKind.value=node?.kind||'component';nodeChild.value=node?.childId||'';responsibilityName.value=node?.label||'';
},{immediate:true,deep:true});
watch(selectedEdge,edge=>{if(edge){edgeSource.value=edge.source;edgeTarget.value=edge.target;edgeLabel.value=edge.label||'';edgeKind.value=edge.kind||'sequence';}},{immediate:true});
watch(selectedResponsibility,child=>{responsibilityName.value=child?.name||selectedNode.value?.label||'';reusableDefinitionId.value='';},{deep:true,immediate:true});
watch(()=>props.readOnly,value=>{if(value){tool.value=null;cancelGesture();cancelConnection();successorPalette.value=false;}});
watch([selectedNodeId,selectedEdgeId,panel,zoom,walk],queueViewState,{deep:true,flush:'post'});
watch(()=>props.viewState,value=>{
  const received=JSON.stringify(value||{});if(received===lastReceivedView)return;lastReceivedView=received;
  const clean=sanitizeComponentFlowViewState(props.flow,value);if(JSON.stringify(clean)!==lastEmittedView)void applyViewState(clean);
},{deep:true});
let viewportObserver:ResizeObserver|undefined;
onMounted(()=>{
  const measure=()=>{if(palette.value)toolsHeight.value=palette.value.offsetTop+palette.value.offsetHeight+10;if(viewport.value)viewportSize.value={width:viewport.value.clientWidth,height:viewport.value.clientHeight};};
  viewportObserver=new ResizeObserver(measure);if(viewport.value)viewportObserver.observe(viewport.value);if(palette.value)viewportObserver.observe(palette.value);measure();void applyViewState(restoredView,true);
});
onBeforeUnmount(()=>{emitViewState();disposed=true;cancelAnimationFrame(viewFrame);cancelGesture();viewportObserver?.disconnect();});
watch(()=>props.flow.entry,id=>{if(viewReady.value&&!applyingView)focusStep(id);});
watch(zoom,()=>{if(viewReady.value&&!applyingView)focusStep(current.value?.id||selectedNodeId.value||props.flow.entry);});

let viewGeneration=0;
async function applyViewState(state:ComponentFlowViewState,initial=false){
  const generation=++viewGeneration;applyingView=true;
  selectedNodeId.value=state.selection?.kind==='node'?state.selection.id:'';selectedEdgeId.value=state.selection?.kind==='edge'?state.selection.id:'';panel.value=state.inspector??null;
  if(state.viewport)zoom.value=state.viewport.zoom;
  walk.value=state.walk||null;
  await nextTick();if(disposed||generation!==viewGeneration)return;
  if(state.viewport)viewport.value?.scrollTo({left:state.viewport.left,top:state.viewport.top,behavior:'instant'});
  else if(initial)focusStep(current.value?.id||selectedNodeId.value||props.flow.entry);
  await nextTick();if(disposed||generation!==viewGeneration)return;
  applyingView=false;viewReady.value=true;queueViewState();
}
function emitViewState(){
  if(!viewReady.value||applyingView||!viewport.value)return;
  const state=sanitizeComponentFlowViewState(props.flow,{
    ...(selectedNodeId.value?{selection:{kind:'node',id:selectedNodeId.value}}:selectedEdgeId.value?{selection:{kind:'edge',id:selectedEdgeId.value}}:{}),
    inspector:panel.value==='reuse'?null:panel.value,
    viewport:{zoom:zoom.value,left:viewport.value.scrollLeft,top:viewport.value.scrollTop},flowStamp:fingerprint.value,...(walk.value?{walk:walk.value}:{}),
  });
  const stamp=JSON.stringify(state);if(stamp!==lastEmittedView){lastEmittedView=stamp;emit('update:viewState',state);}
}
function queueViewState(){if(!viewReady.value||applyingView||disposed)return;cancelAnimationFrame(viewFrame);viewFrame=requestAnimationFrame(emitViewState);}

function clone():ComponentDesignFlow{return JSON.parse(JSON.stringify(props.flow));}
function id(prefix:string){return prefix+'_'+crypto.randomUUID().slice(0,8);}
function update(flow:ComponentDesignFlow){if(!props.readOnly)emit('update:flow',flow);}
function inspectNode(nodeId:string){
  if(suppressClick){suppressClick=false;return;}
  if(connectionSource.value&&!props.readOnly){completeConnection(nodeId);return;}
  selectedNodeId.value=nodeId;selectedEdgeId.value='';panel.value='node';tool.value=null;successorPalette.value=false;error.value='';
}
function inspectEdge(edgeId:string){selectedEdgeId.value=edgeId;selectedNodeId.value='';panel.value='edge';tool.value=null;successorPalette.value=false;error.value='';}
function closePanel(){
  panel.value=null;successorPalette.value=false;
  // CanvasInspector restores its trigger on the first tick. Finish by returning
  // to the currently selected diagram item, including after selection changes.
  nextTick(async()=>{await nextTick();
    const attribute=selectedEdgeId.value?'data-flow-edge':'data-flow-node',value=selectedEdgeId.value||selectedNodeId.value;
    (svg.value?.querySelector<SVGElement>('['+attribute+'="'+CSS.escape(value)+'"]')||svg.value)?.focus({preventScroll:true});
  });
}
function entry(event:Event){const flow=clone();flow.entry=(event.target as HTMLSelectElement).value;update(flow);}
function saveNode(){
  if(props.readOnly||!selectedNode.value||!nodeLabel.value.trim())return;
  const flow=clone(),node=flow.nodes.find(node=>node.id===selectedNodeId.value)!;
  node.label=nodeLabel.value.trim();node.kind=nodeKind.value;
  if(node.kind==='component'&&nodeChild.value)node.childId=nodeChild.value;else delete node.childId;
  const child=selectedResponsibility.value;
  update(flow);
  if(newlyOwnedNodes.has(node.id)&&child&&node.childId===child.id&&child.name==='New responsibility'&&node.label!==child.name){emit('renameResponsibility',child.id,node.label);newlyOwnedNodes.delete(node.id);}
}
function setEntry(){if(selectedNode.value){const flow=clone();flow.entry=selectedNode.value.id;update(flow);}}
function createResponsibility(){
  if(!props.readOnly&&selectedNode.value?.kind==='component'&&responsibilityName.value.trim())
    emit('createResponsibility',selectedNode.value.id,responsibilityName.value.trim());
}
function renameResponsibility(){if(!props.readOnly&&selectedResponsibility.value&&responsibilityName.value.trim())emit('renameResponsibility',selectedResponsibility.value.id,responsibilityName.value.trim());}
function resolveResponsibility(){if(!props.readOnly&&selectedResponsibility.value&&reusableDefinitionId.value)emit('resolveResponsibility',selectedResponsibility.value.id,reusableDefinitionId.value);}
function implementResponsibility(kind:ComponentFlowImplementationKind){if(!props.readOnly&&selectedResponsibility.value)emit('implementResponsibility',selectedResponsibility.value.id,kind);}
function showReuse(){if(props.readOnly)return;panel.value='reuse';tool.value=null;cancelConnection();reuseLibraryId.value='';callChildId.value='';}
function reuseDefinition(){
  if(props.readOnly||!reuseLibraryId.value||props.children.length>=32||props.flow.nodes.length>=64)return;
  pendingReuse={before:new Set(props.flow.nodes.map(node=>node.id)),definitionId:reuseLibraryId.value};
  emit('reuseDefinition',reuseLibraryId.value,viewCenter());
}
function callResponsibility(){if(callChildId.value)addAt('component',viewCenter(),undefined,callChildId.value);}
function arm(kind:ComponentFlowNodeKind){if(props.readOnly)return;tool.value=kind;panel.value=null;cancelConnection();error.value='';}
function point(clientX:number,clientY:number,matrix?:DOMMatrix){
  const transform=matrix||svg.value?.getScreenCTM()?.inverse();if(!svg.value||!transform)return {x:40,y:40};
  const value=svg.value.createSVGPoint();value.x=clientX;value.y=clientY;const result=value.matrixTransform(transform);
  return {x:Math.max(16,Math.min(10000,result.x)),y:Math.max(16,Math.min(10000,result.y))};
}
function viewCenter(){
  const host=viewport.value;return host?{x:(host.scrollLeft+host.clientWidth/2)/zoom.value-nodeWidth/2,y:(host.scrollTop+host.clientHeight/2)/zoom.value-nodeHeight/2}:{x:80,y:80};
}
function addAt(kind:ComponentFlowNodeKind,position:{x:number;y:number},after?:string,childId?:string){
  if(props.readOnly||props.flow.nodes.length>=64)return;
  if(kind==='component'&&!childId&&props.children.length>=32){error.value='This component already owns 32 responsibilities. Call an existing responsibility or decompose one further.';return;}
  try{
    const node:ComponentFlowNode={id:id('step'),kind,label:kind==='component'?'New responsibility':kind==='decision'?'Choose a condition':kind==='wait'?'Wait for a response':kind==='start'?'Start':'End'};
    if(kind==='component'&&childId){node.childId=childId;node.label=props.children.find(child=>child.id===childId)?.name||node.label;}
    let flow=clone();flow.nodes.push(node);if(!flow.entry)flow.entry=node.id;
    if(after)flow=connectFlowNodes(flow,after,node.id,id('arrow'));
    const positions=sanitizeFlowPositions(flow,{...props.positions,[node.id]:{x:Math.round(position.x/10)*10,y:Math.round(position.y/10)*10}});
    update(flow);if(kind==='component'&&!childId){newlyOwnedNodes.add(node.id);emit('createResponsibility',node.id,node.label);}emit('update:positions',positions);selectedNodeId.value=node.id;selectedEdgeId.value='';panel.value='node';tool.value=null;successorPalette.value=false;cancelConnection();
    nextTick(()=>focusStep(node.id));
  }catch(failure){error.value=(failure as Error).message;}
}
function background(event:MouseEvent){
  if(suppressClick){suppressClick=false;return;}
  if(tool.value&&!props.readOnly)addAt(tool.value,point(event.clientX,event.clientY));
  else if(connectionSource.value)cancelConnection();
  else panel.value=null;
}
function quickSuccessor(kind:ComponentFlowNodeKind){
  if(!selectedNode.value)return;
  const position=layout.value.positions[selectedNode.value.id];
  addAt(kind,{x:position.x,y:position.y+nodeHeight+120},selectedNode.value.id);
}
function deleteNode(){
  if(props.readOnly||!selectedNode.value)return;
  const next=removeFlowNode(props.flow,selectedNode.value.id);update(next);emit('update:positions',sanitizeFlowPositions(next,props.positions));
}
function newEdge(){
  if(props.readOnly)return;
  edgeSource.value=selectedNodeId.value||'';edgeTarget.value='';edgeLabel.value='';edgeKind.value=selectedNode.value?.kind==='decision'?'branch':'sequence';selectedEdgeId.value='';panel.value='edge';tool.value=null;
}
function saveEdge(){
  if(props.readOnly||!edgeSource.value||!edgeTarget.value)return;
  try{
    let flow=clone();
    const value:ComponentFlowEdge={id:selectedEdge.value?.id||id('arrow'),source:edgeSource.value,target:edgeTarget.value,kind:edgeKind.value};
    if(edgeLabel.value.trim())value.label=edgeLabel.value.trim();
    if(flow.nodes.find(node=>node.id===value.source)?.kind==='end')throw Error('An end step has no outgoing connector.');
    if(flow.nodes.find(node=>node.id===value.target)?.kind==='start')throw Error('A start step has no incoming connector.');
    if(selectedEdge.value)flow.edges=flow.edges.map(edge=>edge.id===value.id?value:edge);
    else{if(flow.edges.length>=128)return;flow.edges.push(value);}
    update(flow);selectedEdgeId.value=value.id;selectedNodeId.value='';panel.value='edge';
  }catch(failure){error.value=(failure as Error).message;}
}
function deleteEdge(){if(props.readOnly)return;const flow=clone();flow.edges=flow.edges.filter(edge=>edge.id!==selectedEdgeId.value);update(flow);}
function beginConnection(nodeId:string){
  if(props.readOnly||props.flow.nodes.find(node=>node.id===nodeId)?.kind==='end')return;
  connectionSource.value=nodeId;panel.value=null;tool.value=null;error.value='';
  const from=layout.value.positions[nodeId];connectionPoint.value={x:from.x+nodeWidth/2,y:from.y+nodeHeight+50};
}
function cancelConnection(){connectionSource.value='';connectionPoint.value=null;}
function completeConnection(target:string){
  if(props.readOnly||!connectionSource.value)return;
  try{
    const edgeId=id('arrow'),flow=connectFlowNodes(props.flow,connectionSource.value,target,edgeId);
    cancelConnection();update(flow);selectedNodeId.value='';selectedEdgeId.value=edgeId;panel.value='edge';
  }catch(failure){error.value=(failure as Error).message;}
}
function outputPointer(event:PointerEvent,nodeId:string){
  if(props.readOnly||event.button!==0)return;event.stopPropagation();event.preventDefault();beginConnection(nodeId);
  gesture={kind:'connect',pointerId:event.pointerId,x:event.clientX,y:event.clientY,moved:false};svg.value?.setPointerCapture(event.pointerId);
}
function nodePointer(event:PointerEvent,nodeId:string){
  if(props.readOnly||event.button!==0||tool.value||connectionSource.value)return;
  const matrix=svg.value?.getScreenCTM()?.inverse(),position=layout.value.positions[nodeId];if(!matrix||!position)return;
  const start=point(event.clientX,event.clientY,matrix);
  gesture={kind:'node',id:nodeId,pointerId:event.pointerId,x:start.x,y:start.y,ox:position.x,oy:position.y,matrix,moved:false};suppressClick=false;
  svg.value?.setPointerCapture(event.pointerId);event.preventDefault();
}
function move(event:PointerEvent){
  if(props.readOnly)return;
  if(gesture?.kind==='node'){
    const value=point(event.clientX,event.clientY,gesture.matrix);
    if(Math.hypot(value.x-gesture.x,value.y-gesture.y)>4)gesture.moved=true;
    if(gesture.moved){
      dragging.value=true;
      dragPositions.value=sanitizeFlowPositions(props.flow,{...props.positions,[gesture.id]:{x:Math.round((gesture.ox+value.x-gesture.x)/10)*10,y:Math.round((gesture.oy+value.y-gesture.y)/10)*10}});
    }
  }else if(connectionSource.value){
    connectionPoint.value=point(event.clientX,event.clientY);
    if(gesture?.kind==='connect'&&Math.hypot(event.clientX-gesture.x,event.clientY-gesture.y)>4)gesture.moved=true;
  }
}
function end(event:PointerEvent){
  const finished=gesture;if(!finished)return;gesture=null;
  if(event.type!=='pointerup'||props.readOnly){dragPositions.value=null;dragging.value=false;return;}
  if(finished.kind==='node'){
    if(finished.moved&&dragPositions.value){emit('update:positions',sanitizeFlowPositions(props.flow,dragPositions.value));suppressClick=true;}
    else{suppressClick=false;inspectNode(finished.id);}
    dragPositions.value=null;dragging.value=false;
  }else{
    const target=document.elementFromPoint(event.clientX,event.clientY)?.closest('[data-flow-input],[data-flow-node]');
    const nodeId=target?.getAttribute('data-flow-input')||target?.getAttribute('data-flow-node');
    if(nodeId&&(finished.moved||nodeId!==connectionSource.value))completeConnection(nodeId);
  }
  if(svg.value?.hasPointerCapture(event.pointerId))svg.value.releasePointerCapture(event.pointerId);
}
function cancelGesture(){
  const active=gesture;gesture=null;dragPositions.value=null;dragging.value=false;
  if(active&&svg.value?.hasPointerCapture(active.pointerId))svg.value.releasePointerCapture(active.pointerId);
}
function paletteDrag(event:DragEvent,kind:ComponentFlowNodeKind){
  if(props.readOnly){event.preventDefault();return;}
  event.dataTransfer?.setData('application/x-lce-flow-kind',kind);if(event.dataTransfer)event.dataTransfer.effectAllowed='copy';
}
function drop(event:DragEvent){
  const kind=event.dataTransfer?.getData('application/x-lce-flow-kind') as ComponentFlowNodeKind;
  if(props.readOnly||!nodeKinds.includes(kind))return;event.preventDefault();addAt(kind,point(event.clientX,event.clientY));
}
function keyboard(event:KeyboardEvent){
  if(event.defaultPrevented||event.target instanceof Element&&event.target.closest('input,textarea,select,[contenteditable]'))return;
  if(event.key==='Escape'){
    if(connectionSource.value||tool.value){event.preventDefault();event.stopPropagation();cancelConnection();tool.value=null;}
    else if(panel.value){event.preventDefault();event.stopPropagation();closePanel();}
  }else if((event.key==='Delete'||event.key==='Backspace')&&!props.readOnly&&(selectedNode.value||selectedEdge.value)&&panel.value){
    event.preventDefault();if(panel.value==='node')deleteNode();else if(panel.value==='edge')deleteEdge();
  }else if(event.key==='Enter'&&tool.value&&!props.readOnly){event.preventDefault();addAt(tool.value,viewCenter());}
}
function openChild(node:ComponentFlowNode){
  const child=props.children.find(child=>child.id===node.childId);if(!child)return;
  if(child.definitionId&&(!props.definitions||props.definitions.some(definition=>definition.id===child.definitionId)))emit('openChild',child.id);
  else{cancelConnection();inspectNode(node.id);}
}
function childName(node:ComponentFlowNode){return props.children.find(child=>child.id===node.childId)?.name||'Choose a responsibility';}
function fit(){if(viewport.value)zoom.value=Math.max(.12,Math.min(1,(viewport.value.clientWidth-24)/layout.value.width,(viewport.value.clientHeight-24)/layout.value.height));}
function start(){try{walk.value=startFlowWalkthrough(props.flow);error.value='';focusCurrent();}catch(failure){error.value=(failure as Error).message;}}
function acknowledge(){if(walk.value)walk.value=acknowledgeFlowWait(props.flow,walk.value);}
function advance(edgeId:string){if(!walk.value)return;try{walk.value=advanceFlowWalkthrough(props.flow,walk.value,edgeId);error.value='';focusCurrent();}catch(failure){error.value=(failure as Error).message;}}
function back(){if(!walk.value||walk.value.steps.length<2)return;walk.value={steps:walk.value.steps.slice(0,-1),waitAcknowledged:false};focusCurrent();}
function focusStep(nodeId:string){nextTick(()=>{
  const host=viewport.value,position=layout.value.positions[nodeId];if(!host||!position)return;
  host.scrollTo({left:Math.max(0,(position.x+nodeWidth/2)*zoom.value-host.clientWidth/2),top:Math.max(0,(position.y+nodeHeight/2)*zoom.value-host.clientHeight/2),behavior:'instant'});
});}
function focusCurrent(){focusStep(current.value?.id||props.flow.entry);}
async function focus(target:ComponentFlowTarget):Promise<boolean>{
  const exists=target.kind==='node'?props.flow.nodes.some(node=>node.id===target.id):props.flow.edges.some(edge=>edge.id===target.id);if(!exists)return false;
  viewGeneration++;applyingView=false;suppressClick=false;cancelConnection();tool.value=null;
  if(target.kind==='node')inspectNode(target.id);else inspectEdge(target.id);
  await nextTick();if(disposed)return false;
  if(target.kind==='node')focusStep(target.id);
  else{
    const arrow=layout.value.arrows.find(arrow=>arrow.edge.id===target.id),host=viewport.value;
    if(arrow&&host){const from=layout.value.positions[arrow.edge.source],to=layout.value.positions[arrow.edge.target];
      const x=arrow.labelLines.length?arrow.labelX:(from.x+to.x+nodeWidth)/2,y=arrow.labelLines.length?arrow.labelY:(from.y+to.y+nodeHeight)/2;
      host.scrollTo({left:Math.max(0,x*zoom.value-host.clientWidth/2),top:Math.max(0,y*zoom.value-host.clientHeight/2),behavior:'instant'});
    }
  }
  viewReady.value=true;queueViewState();return true;
}
function showSettings(){panel.value='settings';tool.value=null;cancelConnection();}
function beginAdd(kind:ComponentFlowNodeKind):boolean{
  if(props.readOnly||!nodeKinds.includes(kind))return false;
  if(props.flow.nodes.length>=64){error.value='This flow already contains 64 steps. Refine an owned responsibility instead.';return false;}
  if(kind==='component'&&props.children.length>=32){error.value='This component already owns 32 responsibilities. Call an existing responsibility or decompose one further.';return false;}
  arm(kind);return true;
}
defineExpose({focus,showSettings,showReuse,beginAdd,captureView:emitViewState});
function choiceText(edge:ComponentFlowEdge){const target=props.flow.nodes.find(node=>node.id===edge.target)?.label||edge.target;return (edge.kind==='interrupt'?'Interrupt':edge.kind==='repeat'?'Repeat':edge.kind==='branch'?'Choose':'Continue')+' · '+(edge.label?edge.label+' → ':'')+target;}
</script>

<template>
<section class="component-flow" aria-label="Component process flow">
  <section ref="wrapper" class="flow-canvas-shell" :class="{'canvas-focus--expanded':expanded}" @keydown="keyboard">
    <div class="flow-heading"><div><h3>Process flow</h3><p>Arrange steps, connect their handles and configure them directly on the canvas.</p></div><CanvasControls label="control flow" :zoom="zoom" :expanded="expanded" :min-zoom=".12" :max-zoom="1.7" @zoom-in="zoom=Math.min(1.7,zoom+.15)" @zoom-out="zoom=Math.max(.12,zoom-.15)" @fit="fit" @expand="toggleExpand"/></div>
    <div ref="stage" class="flow-canvas-stage" :style="{'--flow-tools-height':toolsHeight+'px'}" :class="{placing:tool,connecting:connectionSource,dragging}" @dragover.prevent @drop="drop">
      <div v-if="!readOnly" ref="palette" class="flow-palette" role="toolbar" aria-label="Create flow elements">
        <button v-for="kind in nodeKinds" :key="kind" type="button" :class="{active:tool===kind}" :aria-label="'Add '+(kind==='component'?'responsibility':kind)+' step'" :aria-pressed="tool===kind" :disabled="flow.nodes.length>=64||kind==='component'&&children.length>=32" draggable="true" @dragstart="paletteDrag($event,kind)" @click="arm(kind)"><span aria-hidden="true">{{kindSymbols[kind]}}</span>{{kindLabels[kind]}}</button>
        <button type="button" :disabled="flow.nodes.length>=64" @click="showReuse">Reuse component</button>
        <button type="button" :disabled="!flow.nodes.length" aria-label="Add flow connector" @click="newEdge">↗ Connect</button>
        <button type="button" aria-label="Flow settings" @click="showSettings">⚙ Settings</button>
      </div>
      <div v-else ref="palette" class="readonly-canvas-label">Read-only flow · select a step or arrow to inspect</div>
      <div v-if="tool||connectionSource" class="flow-tool-prompt" role="status">
        <template v-if="tool">Click the canvas to place a {{kindLabels[tool].toLowerCase()}} step.<button type="button" @click="addAt(tool!,viewCenter())">Place step in view</button></template>
        <template v-else>Connect from <strong>{{flow.nodes.find(node=>node.id===connectionSource)?.label}}</strong>: click a target step or drag to its input handle.</template>
        <button type="button" data-readonly-action @click="tool=null;cancelConnection()">Cancel</button>
      </div>
      <div ref="viewport" class="flow-viewport canvas-viewport" @scroll.passive="queueViewState">
        <svg ref="svg" :width="canvasWidth*zoom" :height="canvasHeight*zoom" :viewBox="'0 0 '+canvasWidth+' '+canvasHeight" role="group" tabindex="0" aria-label="Control flow diagram with conditions, waits and directed arrows" @pointermove="move" @pointerup="end" @pointercancel="end" @lostpointercapture="end">
          <defs><marker v-for="kind in edgeKinds" :id="graphId+'-'+kind" :key="kind" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="8" markerHeight="8" orient="auto-start-reverse" markerUnits="userSpaceOnUse"><path d="M0 0 10 5 0 10z" :fill="kind==='interrupt'?'#bb423e':kind==='repeat'?'#8052ad':kind==='branch'?'#b27b23':'#4b777f'"/></marker></defs>
          <rect class="flow-background" data-flow-background x="0" y="0" :width="canvasWidth" :height="canvasHeight" fill="transparent" @click="background" @dblclick="!readOnly&&!tool&&addAt('component',point($event.clientX,$event.clientY))"/>
          <g v-for="arrow in layout.arrows" :key="arrow.edge.id" :data-flow-edge="arrow.edge.id" class="flow-arrow" :class="[arrow.kind,{selected:selectedEdgeId===arrow.edge.id&&panel==='edge',visited:visitedEdges.has(arrow.edge.id),hovered:hoveredEdgeId===arrow.edge.id}]" @pointerenter="hoveredEdgeId=arrow.edge.id" @pointerleave="hoveredEdgeId=''" @focus="hoveredEdgeId=arrow.edge.id" @blur="hoveredEdgeId=''" role="button" tabindex="0" :aria-label="'Inspect '+arrow.kind+' arrow '+(arrow.edge.label||arrow.edge.id)" @click.stop="inspectEdge(arrow.edge.id)" @keydown.enter.prevent="inspectEdge(arrow.edge.id)" @keydown.space.prevent="inspectEdge(arrow.edge.id)">
            <title>{{arrow.kind}}: {{flow.nodes.find(node=>node.id===arrow.edge.source)?.label}} → {{flow.nodes.find(node=>node.id===arrow.edge.target)?.label}}{{arrow.edge.label?' · '+arrow.edge.label:''}}</title>
            <path :d="arrow.path" class="arrow-hit"/><path :d="arrow.path" class="arrow-line" :marker-end="'url(#'+graphId+'-'+arrow.kind+')'"/>
          </g>
          <g class="flow-labels" aria-hidden="true">
            <template v-for="arrow in layout.arrows" :key="arrow.edge.id">
              <g v-if="arrow.labelLines.length" class="arrow-label" :data-flow-label="arrow.edge.id" :data-label-anchor-x="arrow.labelAnchorX" :data-label-anchor-y="arrow.labelAnchorY" :class="[arrow.kind,{selected:selectedEdgeId===arrow.edge.id&&panel==='edge',hovered:hoveredEdgeId===arrow.edge.id,visited:visitedEdges.has(arrow.edge.id)}]" @click.stop="inspectEdge(arrow.edge.id)" @pointerenter="hoveredEdgeId=arrow.edge.id" @pointerleave="hoveredEdgeId=''">
                <path v-if="arrow.labelLeaderPath" :d="arrow.labelLeaderPath" :data-flow-label-leader="arrow.edge.id" class="arrow-label-leader"/>
                <circle v-if="arrow.labelLeaderPath" class="arrow-label-anchor" :cx="arrow.labelAnchorX" :cy="arrow.labelAnchorY" r="2.5"/>
                <rect :x="arrow.labelX-arrow.labelWidth/2" :y="arrow.labelY-14" :width="arrow.labelWidth" :height="arrow.labelHeight" rx="4"/>
                <text :x="arrow.labelX" :y="arrow.labelY"><tspan v-for="(line,i) in arrow.labelLines" :key="i" :x="arrow.labelX" :dy="i?16:0">{{line}}</tspan></text>
              </g>
            </template>
          </g>
          <path v-if="connectionPreview" class="connection-preview" :d="connectionPreview" :marker-end="'url(#'+graphId+'-sequence)'"/>
          <g v-for="node in flow.nodes" :key="node.id" :data-flow-node="node.id" class="flow-node" :class="[node.kind,{selected:selectedNodeId===node.id&&panel==='node',current:current?.id===node.id,visited:visitedNodes.has(node.id),connectionSource:connectionSource===node.id}]" :transform="'translate('+layout.positions[node.id].x+','+layout.positions[node.id].y+')'" role="button" tabindex="0" :aria-label="'Inspect '+node.kind+' step '+node.label" @pointerdown="nodePointer($event,node.id)" @click.stop="inspectNode(node.id)" @keydown.enter.prevent.stop="inspectNode(node.id)" @keydown.space.prevent.stop="inspectNode(node.id)">
            <title>{{node.label}}{{node.kind==='component'?' · '+childName(node):''}}</title>
            <polygon v-if="node.kind==='decision'" :points="nodeWidth/2+',0 '+nodeWidth+','+nodeHeight/2+' '+nodeWidth/2+','+nodeHeight+' 0,'+nodeHeight/2"/>
            <rect v-else x="0" y="0" :width="nodeWidth" :height="nodeHeight" :rx="node.kind==='start'||node.kind==='end'?nodeHeight/2:12"/>
            <path v-if="node.kind==='wait'" class="wait-symbol" d="M20 35 V79 M28 35 V79"/>
            <text class="node-kind" :x="nodeWidth/2" y="25">{{node.kind==='component'?'RESPONSIBILITY':node.kind.toUpperCase()}}</text>
            <text class="node-label" :x="nodeWidth/2" :y="node.kind==='decision'?53:51"><tspan v-for="(line,i) in flowLabelLines(node.label,node.kind==='decision'?22:29).slice(0,node.kind==='component'?2:3)" :key="i" :x="nodeWidth/2" :dy="i?17:0">{{line}}</tspan></text>
            <text v-if="node.kind==='component'" class="node-child" :x="nodeWidth/2" y="97">{{childName(node).slice(0,35)}}{{children.find(child=>child.id===node.childId)?.definitionId?'':' · unresolved'}}</text>
            <circle v-if="flow.entry===node.id" cx="12" cy="12" r="6" class="entry-dot"><title>Flow entry</title></circle>
            <g v-if="!readOnly&&node.kind!=='start'" :data-flow-input="node.id" class="flow-handle input-handle" role="button" tabindex="0" :aria-label="'Connect to '+node.label" @pointerdown.stop @click.stop="completeConnection(node.id)" @keydown.enter.prevent.stop="completeConnection(node.id)" @keydown.space.prevent.stop="completeConnection(node.id)"><circle :cx="nodeWidth/2" cy="0" r="11"/><path :d="'M '+(nodeWidth/2-4)+' -2 L '+nodeWidth/2+' 3 L '+(nodeWidth/2+4)+' -2'"/></g>
            <g v-if="!readOnly&&node.kind!=='end'" :data-flow-output="node.id" class="flow-handle output-handle" role="button" tabindex="0" :aria-label="'Connect from '+node.label" @pointerdown.stop="outputPointer($event,node.id)" @click.stop @keydown.enter.prevent.stop="beginConnection(node.id)" @keydown.space.prevent.stop="beginConnection(node.id)"><circle :cx="nodeWidth/2" :cy="nodeHeight" r="11"/><path :d="'M '+(nodeWidth/2-4)+' '+(nodeHeight-2)+' L '+nodeWidth/2+' '+(nodeHeight+3)+' L '+(nodeWidth/2+4)+' '+(nodeHeight-2)"/></g>
          </g>
        </svg>
      </div>
      <div v-if="!flow.nodes.length&&!tool" class="flow-empty"><strong>Build this component’s flow here</strong><span>Choose a step from the palette, then click or drop it on the canvas. Connect the small handles to add arrows.</span></div>
      <CanvasInspector v-if="panel" :title="panelTitle" @close="closePanel">
        <template v-if="panel==='node'&&selectedNode">
          <p class="inspector-kind">{{selectedNode.kind.toUpperCase()}} · <code>{{selectedNode.id}}</code></p>
          <fieldset :disabled="readOnly" class="flow-fields">
            <label>Step label<textarea v-model="nodeLabel" maxlength="200" aria-label="Selected flow node label" @change="saveNode"/></label>
            <label>Kind<select v-model="nodeKind" aria-label="Selected flow node kind" @change="saveNode"><option v-for="kind in nodeKinds" :key="kind">{{kind}}</option></select></label>
            <label v-if="nodeKind==='component'">Owned responsibility<select v-model="nodeChild" aria-label="Selected flow node responsibility" @change="saveNode"><option value="">Choose later</option><option v-for="child in children" :key="child.id" :value="child.id">{{child.name}}</option></select></label>
            <div v-if="!readOnly" class="flow-actions"><button type="button" :disabled="flow.entry===selectedNode.id" @click="setEntry">Set as entry</button></div>
          </fieldset>
          <div v-if="selectedNode.kind==='component'&&!selectedNode.childId&&!readOnly" class="new-responsibility">
            <label>New responsibility name<input v-model="responsibilityName" aria-label="New responsibility name" maxlength="200"/></label><button type="button" :disabled="!responsibilityName.trim()||children.length>=32" @click="createResponsibility">Create responsibility</button><p>{{children.length>=32?'This component already owns the maximum of 32 responsibilities. Link an existing responsibility or decompose a child further.':'Creates an owned child placeholder and links this step to it.'}}</p>
          </div>
          <section v-if="selectedNode.kind==='component'&&selectedResponsibility" class="owned-responsibility" aria-label="Owned responsibility">
            <h4>Owned responsibility</h4><p><code>{{selectedResponsibility.id}}</code> · {{responsibilityImplemented?'implementation started':responsibilityLinked?'linked · implementation not started':'unresolved placeholder'}}</p>
            <label>Responsibility name<input v-model="responsibilityName" :readonly="readOnly" aria-label="Canvas responsibility name" maxlength="200" @change="renameResponsibility"/></label>
            <template v-if="!readOnly">
              <section class="implementation-launcher" aria-label="Implement selected responsibility"><h4>{{responsibilityImplemented?'Continue this responsibility':'Choose how this responsibility works'}}</h4><button v-for="implementation in implementations" :key="implementation.kind" type="button" :title="implementation.help" @click="implementResponsibility(implementation.kind)"><strong>{{implementation.label}}</strong><small>{{implementation.help}}</small></button></section>
              <template v-if="!responsibilityImplemented">
                <label>Reusable implementation<select v-model="reusableDefinitionId" aria-label="Canvas reusable definition"><option value="">Choose a component</option><option v-for="definition in definitions||[]" :key="definition.id" :value="definition.id">{{definition.name}} · {{definition.version}}</option></select></label>
                <button type="button" :disabled="!reusableDefinitionId" @click="resolveResponsibility">Resolve responsibility</button>
                <p>Resolving retains this occurrence and its declared boundary. Port names, directions and exact types must match.</p>
              </template>
            </template>
            <button v-if="responsibilityImplemented" type="button" data-readonly-action @click="openChild(selectedNode)">Open responsibility</button>
          </section>
          <div v-if="!readOnly" class="flow-actions context-actions"><button type="button" :disabled="selectedNode.kind==='end'||flow.nodes.length>=64" @click="successorPalette=!successorPalette">+ Successor</button><button type="button" :disabled="selectedNode.kind==='end'" @click="beginConnection(selectedNode.id)">Connect to step</button><button type="button" @click="deleteNode">Remove flow step</button></div>
          <div v-if="successorPalette&&!readOnly" class="successor-palette" role="toolbar" aria-label="Add successor step"><button v-for="kind in nodeKinds.filter(kind=>kind!=='start')" :key="kind" type="button" :disabled="kind==='component'&&children.length>=32" @click="quickSuccessor(kind)">{{kindSymbols[kind]}} {{kindLabels[kind]}}</button></div>
        </template>
        <template v-else-if="panel==='edge'">
          <p>Configure the route and its visible condition or handoff label.</p>
          <fieldset :disabled="readOnly" class="flow-fields">
            <label>From<select v-model="edgeSource" aria-label="Flow edge source" @change="selectedEdge&&saveEdge()"><option value="">Choose source</option><option v-for="node in flow.nodes" :key="node.id" :value="node.id">{{node.label}}</option></select></label>
            <label>To<select v-model="edgeTarget" aria-label="Flow edge target" @change="selectedEdge&&saveEdge()"><option value="">Choose target</option><option v-for="node in flow.nodes" :key="node.id" :value="node.id">{{node.label}}</option></select></label>
            <label>Condition / handoff label<input v-model="edgeLabel" maxlength="200" aria-label="Flow edge label" placeholder="Assessment not yet available" @change="selectedEdge&&saveEdge()"/></label>
            <label>Kind<select v-model="edgeKind" aria-label="Flow edge kind" @change="selectedEdge&&saveEdge()"><option v-for="kind in edgeKinds" :key="kind">{{kind}}</option></select></label>
            <div v-if="!readOnly" class="flow-actions"><button v-if="!selectedEdge" type="button" :disabled="!edgeSource||!edgeTarget" @click="saveEdge">Add flow arrow</button><button v-if="selectedEdge" type="button" @click="deleteEdge">Remove flow arrow</button></div>
          </fieldset>
        </template>
        <template v-else-if="panel==='settings'">
          <fieldset :disabled="readOnly" class="flow-fields"><slot name="component-settings"/></fieldset>
          <label>Entry step<select :disabled="readOnly" :value="flow.entry" aria-label="Flow entry" @change="entry"><option value="">Choose entry</option><option v-for="node in flow.nodes" :key="node.id" :value="node.id">{{node.label}}</option></select></label>
          <p>Drag cards to arrange the view. Layout belongs to this component’s editor metadata and does not change its model.</p>
          <button v-if="!readOnly" type="button" @click="emit('update:positions',{})">Arrange automatically</button>
        </template>
        <template v-else-if="panel==='reuse'">
          <section v-if="children.length" class="reuse-picker"><h4>Call an owned responsibility</h4><p>Another step can call the same owned occurrence without creating another instance.</p><label>Owned responsibility<select v-model="callChildId" aria-label="Call owned responsibility"><option value="">Choose a responsibility</option><option v-for="child in children" :key="child.id" :value="child.id">{{child.name}}</option></select></label><button v-if="!readOnly" type="button" :disabled="!callChildId||flow.nodes.length>=64" @click="callResponsibility">Add responsibility call</button></section>
          <section class="reuse-picker"><h4>Reuse a component definition</h4><p>Create a new owned occurrence and its process step from a definition in this workspace.</p><label>Reusable component<select v-model="reuseLibraryId" aria-label="Reuse component definition"><option value="">Choose a component</option><option v-for="definition in definitions||[]" :key="definition.id" :value="definition.id">{{definition.name}} · {{definition.version}}{{hasComponentImplementation(definition)?'':' · not implemented'}}</option></select></label><button v-if="!readOnly" type="button" :disabled="!reuseLibraryId||children.length>=32||flow.nodes.length>=64" @click="reuseDefinition">Add reusable component</button></section>
        </template>
        <p v-if="error||issue" role="alert" class="flow-error">{{error||issue}}</p>
        <p class="inspector-help">{{readOnly?'Read-only inspection.':'Changes save to this draft. Escape closes settings; Delete removes a selected item when you are not typing.'}}</p>
      </CanvasInspector>
      <p v-if="(error||issue)&&!panel" role="alert" class="flow-canvas-error">{{error||issue}}</p>
    </div>
    <footer class="flow-canvas-footer"><span>→ Sequence</span><span class="branch">◇ Branch</span><span class="repeat">↻ Repeat</span><span class="interrupt">⇢ Interrupt</span><span>Click to configure · drag to arrange · handles connect</span></footer>
  </section>
    <section v-if="showWalkthrough!==false" class="design-walkthrough" aria-label="Design walkthrough">
      <div class="flow-heading"><div><h4>Design walkthrough</h4><p>Choose a path through the design. This does not execute models, evaluate conditions, advance time or record clinical events.</p></div><button data-readonly-action :disabled="!flow.nodes.some(node=>node.id===flow.entry)" @click="start">{{walk?'Restart design walkthrough':'Start design walkthrough'}}</button></div>
      <template v-if="walk&&current"><div class="walk-current" aria-live="polite"><span>Step {{walk.steps.length}} · {{current.kind}}</span><strong>{{current.label}}</strong><p v-if="current.kind==='decision'">Choose the condition to explore. Conditions are labels; none is inferred from patient data.</p><p v-if="current.kind==='wait'">This design pauses here until the described response or observation is available.</p><p v-if="current.kind==='end'">This path reached its designed handoff or end.</p><button v-if="current.kind==='component'&&children.some(child=>child.id===current?.childId)" data-readonly-action @click="openChild(current)">Open current responsibility</button></div>
        <button v-if="current.kind==='wait'&&!walk.waitAcknowledged" data-readonly-action @click="acknowledge">Acknowledge wait</button><p v-if="current.kind==='wait'&&walk.waitAcknowledged" class="wait-confirmation">Wait acknowledged for this walkthrough. No external response was recorded.</p>
        <div class="walk-choices"><button v-for="edge in choices" :key="edge.id" :data-flow-choice="edge.id" data-readonly-action :class="edge.kind||'sequence'" :disabled="current.kind==='wait'&&!walk.waitAcknowledged&&edge.kind!=='interrupt'" @click="advance(edge.id)">{{choiceText(edge)}}</button><p v-if="!choices.length&&current.kind!=='end'">This step has no outgoing arrow yet. Continue designing its next handoff.</p><button data-readonly-action :disabled="walk.steps.length<2" @click="back">Previous walkthrough step</button></div>
        <details class="walk-trace" open><summary>Chosen design path · {{walk.steps.length}} steps</summary><ol><li v-for="(step,i) in walk.steps" :key="i"><span v-if="step.viaEdgeId" :class="flow.edges.find(edge=>edge.id===step.viaEdgeId)?.kind">{{flow.edges.find(edge=>edge.id===step.viaEdgeId)?.kind||'sequence'}}<template v-if="flow.edges.find(edge=>edge.id===step.viaEdgeId)?.label"> · {{flow.edges.find(edge=>edge.id===step.viaEdgeId)?.label}}</template> → </span>{{flow.nodes.find(node=>node.id===step.nodeId)?.label||step.nodeId}}</li></ol></details>
      </template>
    </section>

</section>
</template>

<style scoped>
.component-flow{min-width:0;margin:18px 0;color:#294e5c;font-size:12px}
.flow-canvas-shell{border:1px solid #bfd5de;border-radius:10px;background:#fff;overflow:hidden;min-width:0}
.flow-canvas-shell.canvas-focus--expanded{display:flex;flex-direction:column}
.flow-heading{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;padding:12px 14px;border-bottom:1px solid #d9e6ea}
.flow-heading h3,.flow-heading h4{margin:0 0 6px;font-size:16px}
.flow-heading p{font-size:12px;line-height:1.6;color:#64808b;margin:0;max-width:670px}
.component-flow button{font:inherit;font-size:12px;color:#285c50;border:1px solid #adcac0;background:#f1f8f4;border-radius:6px;padding:8px 11px;cursor:pointer;max-width:100%;white-space:normal;text-align:left}
.component-flow button:disabled{opacity:.5;cursor:default}
.component-flow button:focus-visible,.component-flow input:focus-visible,.component-flow select:focus-visible,.component-flow textarea:focus-visible{outline:2px solid #258775;outline-offset:3px}
.flow-canvas-stage{height:clamp(540px,69vh,790px);position:relative;min-width:0;min-height:0;isolation:isolate}
.canvas-focus--expanded .flow-canvas-stage{flex:1;height:auto}
.flow-viewport{position:absolute;inset:var(--flow-tools-height,64px) 0 0;height:auto;max-height:none;overflow:auto;max-width:100%;background:radial-gradient(#cbdce3 1px,transparent 1px) 0 0/20px 20px,#f4f9fb;overscroll-behavior:contain}
.flow-viewport svg{display:block;max-width:none;touch-action:none;user-select:none;margin:0}
.flow-palette{position:absolute;z-index:4;top:10px;left:10px;right:10px;display:flex;gap:5px;align-items:center;flex-wrap:wrap;padding:7px;border:1px solid #b6d0d9;border-radius:9px;background:#fffffff5;box-shadow:0 3px 14px #274d5f16;width:max-content;max-width:calc(100% - 20px);box-sizing:border-box}
.flow-palette button{display:inline-flex;align-items:center;gap:5px;background:#fff;padding:7px 9px;font-size:11px}
.flow-palette button>span{font-size:17px;line-height:1;color:#458475}
.flow-palette button[draggable=true]{cursor:grab}
.flow-palette button.active{background:#e0f3e9;border-color:#338b70;box-shadow:0 0 0 1px #338b70}
.flow-tool-prompt{position:absolute;z-index:5;top:calc(var(--flow-tools-height,64px) + 4px);left:12px;right:12px;display:flex;gap:8px;align-items:center;flex-wrap:wrap;padding:10px;border:1px solid #c7dcbb;background:#f3faed;border-radius:7px;font-size:11px;box-shadow:0 3px 14px #274d5f12}
.flow-tool-prompt button{padding:5px 8px;font-size:11px}
.readonly-canvas-label{position:absolute;z-index:4;top:10px;left:10px;background:#fffffff0;padding:8px 12px;border:1px solid #cfdee5;border-radius:6px;font-size:11px;color:#67828e}
.flow-canvas-stage.placing .flow-background{cursor:crosshair}
.flow-canvas-stage.connecting .flow-node{cursor:crosshair}
.flow-canvas-stage.dragging .flow-node{cursor:grabbing}
.flow-arrow{cursor:pointer;outline:none}.flow-arrow,.arrow-label{--route-color:#4b777f}.flow-arrow.branch,.arrow-label.branch{--route-color:#b27b23}.flow-arrow.repeat,.arrow-label.repeat{--route-color:#8052ad}.flow-arrow.interrupt,.arrow-label.interrupt{--route-color:#bb423e}
.arrow-hit{fill:none;stroke:transparent;stroke-width:18}
.arrow-line{fill:none;stroke:#4b777f;stroke-width:2.1}
.flow-arrow.branch .arrow-line{stroke:#b27b23}
.flow-arrow.repeat .arrow-line{stroke:#8052ad;stroke-width:2.5}
.flow-arrow.interrupt .arrow-line{stroke:#bb423e;stroke-dasharray:7 5}
.flow-arrow.selected .arrow-line,.flow-arrow:focus-visible .arrow-line,.flow-arrow.visited .arrow-line,.flow-arrow.hovered .arrow-line{stroke-width:4}
.arrow-label{cursor:pointer}.arrow-label rect{fill:#fff;stroke:#d6e2e7;opacity:.97}.arrow-label-leader{fill:none;stroke:var(--route-color);stroke-width:1.3;stroke-dasharray:3 3;pointer-events:none}.arrow-label-anchor{fill:#fff;stroke:var(--route-color);stroke-width:1.5;pointer-events:none}.arrow-label.selected rect,.arrow-label.hovered rect{stroke:var(--route-color);stroke-width:1.5}.arrow-label.selected .arrow-label-leader,.arrow-label.hovered .arrow-label-leader{stroke-width:2.2}
.arrow-label text{text-anchor:middle;fill:#466672;font:12px system-ui,sans-serif}
.arrow-label.interrupt text{fill:#b13f39}
.arrow-label.repeat text{fill:#774b9e}
.flow-node{cursor:grab;outline:none}
.flow-node>rect,.flow-node>polygon{fill:#fff;stroke:#92b4c1;stroke-width:2}
.flow-node.start>rect,.flow-node.end>rect{fill:#e8f3ee;stroke:#6a9c88}
.flow-node.decision>polygon{fill:#fff6df;stroke:#c39a49}
.flow-node.wait>rect{fill:#edf2fc;stroke:#8c9dbf}
.flow-node.visited>rect,.flow-node.visited>polygon{stroke:#468775;stroke-width:3}
.flow-node.current>rect,.flow-node.current>polygon{fill:#fff0b0;stroke:#ad7c1b;stroke-width:4}
.flow-node.selected>rect,.flow-node.selected>polygon,.flow-node:focus-visible>rect,.flow-node:focus-visible>polygon,.flow-node.connectionSource>rect,.flow-node.connectionSource>polygon{stroke:#168b78;stroke-width:4}
.flow-node text{text-anchor:middle;pointer-events:none;font-family:system-ui,sans-serif}
.node-kind{fill:#6c858e;font-size:10px;letter-spacing:.08em}
.node-label{fill:#294f5c;font-size:14px;font-weight:600}
.node-child{fill:#6b818a;font-size:10px}
.wait-symbol{fill:none;stroke:#8c9dbf;stroke-width:3}
.entry-dot{fill:#288b70;stroke:#fff;stroke-width:2}
.flow-handle{cursor:crosshair;outline:none}
.flow-handle circle{fill:#fff;stroke:#468b7d;stroke-width:2}
.flow-handle path{fill:none;stroke:#468b7d;stroke-width:2;pointer-events:none}
.flow-handle:hover circle,.flow-handle:focus-visible circle{fill:#cbefe1;stroke:#147760;stroke-width:3}
.connection-preview{fill:none;stroke:#238b78;stroke-width:2;stroke-dasharray:6 4;pointer-events:none}
.flow-empty{position:absolute;top:43%;left:18%;right:18%;text-align:center;pointer-events:none;display:grid;gap:12px;color:#688591;line-height:1.8}
.flow-empty strong{font-size:17px;font-weight:500;color:#466a79}
.flow-canvas-stage :deep(.canvas-context-inspector){top:var(--flow-tools-height,64px);bottom:12px;right:12px;width:min(350px,calc(100% - 24px));max-width:calc(100% - 24px)}
.flow-canvas-stage :deep(.canvas-context-inspector header button){border:0;background:transparent;font-size:24px;padding:0 6px}
.flow-fields{display:grid;gap:11px;min-width:0;padding:0;margin:0 0 12px;border:0}
.flow-fields label,.new-responsibility label,.owned-responsibility label,.flow-canvas-stage :deep(.context-inspector-body)>label{display:grid;gap:6px;font-size:12px;min-width:0}
.flow-canvas-stage input,.flow-canvas-stage select,.flow-canvas-stage textarea{font:inherit;font-size:12px;color:#305261;min-width:0;width:100%;max-width:100%;box-sizing:border-box;border:1px solid #b4ccd6;border-radius:5px;background:#fff;padding:8px}
.flow-canvas-stage textarea{min-height:70px;resize:vertical}
.flow-actions,.successor-palette{display:flex;flex-wrap:wrap;gap:7px;align-items:center}
.context-actions{margin-top:12px;border-top:1px solid #d6e5e9;padding-top:12px}
.successor-palette{padding:10px 0}
.inspector-kind{font-size:10px;color:#6c8792;line-height:1.7;overflow-wrap:anywhere}
.inspector-kind code{font-size:10px}
.inspector-help,.new-responsibility p,.owned-responsibility p,.flow-canvas-stage :deep(.context-inspector-body)>p{font-size:11px;color:#6c8792;line-height:1.7}
.new-responsibility{padding:12px;border:1px dashed #b8d4c7;border-radius:7px;margin:10px 0}
.new-responsibility button{margin-top:8px}
.owned-responsibility{display:grid;gap:9px;padding:12px;border:1px solid #c4ddd2;border-radius:7px;margin:10px 0}.owned-responsibility h4,.owned-responsibility p{margin:0}.owned-responsibility h4{font-size:12px}.owned-responsibility code{font-size:10px;overflow-wrap:anywhere}.owned-responsibility button{justify-self:start}
.implementation-launcher,.reuse-picker{display:grid;gap:9px;margin:10px 0;padding:10px 0;border-top:1px solid #d6e5e9}.implementation-launcher>button{width:100%;display:grid;gap:4px;background:#fff}.implementation-launcher strong{font-size:12px}.implementation-launcher small,.reuse-picker p{font-size:10px;line-height:1.6;color:#6c8792}.reuse-picker h4,.reuse-picker p{margin:0}.reuse-picker label{display:grid;gap:6px}.reuse-picker button{justify-self:start}
.flow-canvas-footer{display:flex;flex-wrap:wrap;gap:12px;padding:9px 14px;font-size:10px;background:#f7fafb;border-top:1px solid #d9e6ea;color:#688490}
.flow-canvas-footer>span:last-child{margin-left:auto}
.branch{color:#956315}.repeat{color:#8052ad}.interrupt{color:#b73c39}
.flow-error,.flow-canvas-error{padding:10px;background:#fff0ed;color:#a33932;border-radius:6px;font-size:12px;line-height:1.6}
.flow-canvas-error{position:absolute;bottom:10px;left:12px;right:12px;z-index:6}
.design-walkthrough{border:1px solid #d3e3e7;border-radius:9px;background:#fff;margin-top:12px;padding-bottom:12px;overflow:hidden}
.design-walkthrough>.flow-heading{background:#f9fbfa}
.walk-current{display:grid;gap:7px;margin:12px 16px;padding:12px;border-left:3px solid #c49630;background:#fff9e8;font-size:12px}
.walk-current>span{font-size:10px;text-transform:uppercase;letter-spacing:.08em;color:#947330}
.walk-current strong{font-size:14px}.walk-current p{margin:0;line-height:1.6}.walk-current button{justify-self:start}
.design-walkthrough>button,.wait-confirmation{margin:0 16px 10px}.wait-confirmation{font-size:12px;color:#4b7f70}
.walk-choices{display:flex;gap:8px;flex-wrap:wrap;margin:0 16px 12px}
.walk-choices .interrupt{color:#a63835;border-color:#deb5b2;background:#fff2ef}.walk-choices .repeat{color:#79509e;border-color:#d2c0e2;background:#f7f0fc}.walk-choices .branch{color:#886118;border-color:#dbc791;background:#fff9e8}.walk-choices p{width:100%;font-size:12px}
.walk-trace{font-size:12px;margin:0 16px;color:#51707e}.walk-trace summary{cursor:pointer}.walk-trace ol{padding-left:24px;max-height:220px;overflow:auto}.walk-trace li{padding:4px 0;line-height:1.6;overflow-wrap:anywhere}
@media(max-width:650px){
 .flow-heading{padding:10px}.flow-canvas-stage{height:650px}
 .flow-palette{gap:4px;padding:5px;top:8px;left:8px;right:8px;max-width:calc(100% - 16px)}
 .flow-palette button{padding:6px 7px;font-size:10px}.flow-tool-prompt{top:calc(var(--flow-tools-height,105px) + 4px);left:8px;right:8px}
 .flow-canvas-stage :deep(.canvas-context-inspector){top:var(--flow-tools-height,105px);bottom:8px;right:8px;width:calc(100% - 16px);max-width:calc(100% - 16px)}
 .flow-empty{left:12%;right:12%}.flow-canvas-footer>span:last-child{width:100%;margin-left:0}
}
</style>
