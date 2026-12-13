<script setup lang="ts">
import {computed,nextTick,onBeforeUnmount,onMounted,ref,useId,watch} from 'vue';
import CanvasControls from './CanvasControls.vue';
import CanvasInspector from './CanvasInspector.vue';
import {useCanvasFocus} from '../composables/useCanvasFocus';
import {componentConnectionsLayout,connectionEndpointKey,sanitizeConnectionPositions,sanitizeConnectionRoutes,sanitizeConnectionsViewState,valueConnectionError,type ComponentConnectionsViewState,type ConnectionArrow,type ConnectionCard,type ConnectionTargetOption,type ConnectionPositions,type ConnectionRoutes,type ConnectionPoint} from '../componentConnections';
import type {ComponentDefinitionDraft,DesignEndpoint,EndpointOption} from '../componentDesignTypes';

const props=defineProps<{owner:ComponentDefinitionDraft;definitions:ComponentDefinitionDraft[];options:EndpointOption[];positions?:ConnectionPositions;routes?:ConnectionRoutes;selectedChildId?:string;readOnly?:boolean;issue?:string;viewState?:ComponentConnectionsViewState}>();
const emit=defineEmits<{
 selectChild:[id:string];openChild:[id:string];selectAspect:[slot:string];
 connect:[source:DesignEndpoint,target:DesignEndpoint];bindOutput:[portName:string,source:DesignEndpoint];
 removeConnection:[id:string];removeBinding:[portName:string,direction?:'input'|'output'];
 addChild:[];reuseDefinition:[id:string];'update:viewState':[state:ComponentConnectionsViewState];
 'update:positions':[positions:ConnectionPositions];'update:routes':[routes:ConnectionRoutes];
}>();
const wrapper=ref<HTMLElement|null>(null),viewport=ref<HTMLElement|null>(null),svg=ref<SVGSVGElement|null>(null);
const restored=sanitizeConnectionsViewState(props.owner,props.viewState),zoom=ref(restored.zoom??.7);
const selectedChild=ref(restored.selectedChildId||props.selectedChildId||''),selectedWire=ref(restored.selectedWireId||'');
const panel=ref<'child'|'wire'|'connect'|'settings'|'reuse'|null>(selectedWire.value?'wire':selectedChild.value?'child':null);
const sourceKey=ref(''),targetKey=ref(''),reuseId=ref(''),error=ref('');
const preview=ref<{x:number;y:number}|null>(null),size=ref({width:900,height:540});
const dragPositions=ref<ConnectionPositions|null>(null),dragRoutes=ref<ConnectionRoutes|null>(null),draggedCard=ref('');
const hoveredWire=ref(''),hoveredPort=ref('');
const graphId='component-wiring-'+useId().replace(/[^A-Za-z0-9_-]/g,'');
const layout=computed(()=>componentConnectionsLayout(props.owner,props.options,{positions:dragPositions.value||props.positions,routes:dragRoutes.value||props.routes}));
const sources=computed(()=>props.options.filter(option=>option.direction==='output'));
const targets=computed<ConnectionTargetOption[]>(()=>[...props.options.filter(option=>option.direction==='input'),...layout.value.targets]);
const source=computed(()=>sources.value.find(option=>option.key===sourceKey.value));
const target=computed(()=>targets.value.find(option=>option.key===targetKey.value));
const child=computed(()=>props.owner.children.find(item=>item.id===selectedChild.value));
const wire=computed(()=>layout.value.arrows.find(item=>item.id===selectedWire.value));
const title=computed(()=>panel.value==='child'?'Owned component: '+(child.value?.name||'responsibility'):panel.value==='wire'?'Typed value connection':panel.value==='connect'?'Connect typed values':panel.value==='reuse'?'Reuse a component':'Component boundary and connections');
const unresolved=computed(()=>layout.value.arrows.filter(arrow=>!arrow.path));
const invalidWires=computed(()=>layout.value.arrows.filter(arrow=>arrow.invalid));
const bendControls=computed<ConnectionPoint[]>(()=>{
 const arrow=wire.value;if(!arrow?.path)return [];
 if(arrow.controls.length)return arrow.controls;
 return arrow.middle?[{...arrow.middle}]:[];
});
const previewPath=computed(()=>{const point=source.value&&layout.value.points.get(connectionEndpointKey(source.value.endpoint,'output'));return point&&preview.value?`M ${point.x} ${point.y} L ${preview.value.x} ${preview.value.y}`:'';});
const {expanded,toggleExpand}=useCanvasFocus(wrapper,()=>{});
let ready=false,disposed=false,frame=0,lastView='',observer:ResizeObserver|undefined;
interface GestureBase {pointerId:number;x:number;y:number;moved:boolean;owner:ComponentDefinitionDraft;ownerId:string;captor?:Element}
type Gesture=(GestureBase&{kind:'connect'})|(GestureBase&{kind:'pan';left:number;top:number})|(GestureBase&{kind:'card';cardId:string;start:ConnectionPoint;origin:ConnectionPoint;base:ConnectionPositions})|(GestureBase&{kind:'bend';wireId:string;index:number;start:ConnectionPoint;origin:ConnectionPoint;controls:ConnectionPoint[];base:ConnectionRoutes});
let gesture:Gesture|null=null,suppressCardClick='';

function portKey(option:EndpointOption,direction:'input'|'output'){return connectionEndpointKey(option.endpoint,direction);}
function portState(option:EndpointOption,direction:'input'|'output'){return layout.value.portStates.get(portKey(option,direction))||{color:'#8199a5',connected:false,exactRecord:false,invalid:undefined};}
function arrowHovered(arrow:ConnectionArrow){return hoveredWire.value===arrow.id||!!hoveredPort.value&&(hoveredPort.value===connectionEndpointKey(arrow.source,'output')||hoveredPort.value===connectionEndpointKey(arrow.target,'input'));}
function portHovered(option:EndpointOption,direction:'input'|'output'){
 const key=portKey(option,direction);
 return layout.value.arrows.some(arrow=>arrowHovered(arrow)&&(direction==='output'?connectionEndpointKey(arrow.source,'output'):connectionEndpointKey(arrow.target,'input'))===key);
}
function portTooltip(option:EndpointOption,direction:'input'|'output'){
 const state=portState(option,direction);
 return option.label+'. '+(state.exactRecord?'Exact record identity declared. ':'')+(state.connected?'Connected by an authored wire or binding.':direction==='input'?'No value source connected.':'No receiving connection.')+(state.invalid?' Needs attention: '+state.invalid:'');
}
function portStyle(option:EndpointOption,direction:'input'|'output'){
 const state=portState(option,direction);return {'--port-color':state.color,'--port-fill':state.connected||state.exactRecord?state.color:'#fff'};
}
function wireColor(arrow:ConnectionArrow){return arrow.invalid?'#bb463f':arrow.color;}
function markerId(arrowId:string){return graphId+'-arrow-'+layout.value.arrows.findIndex(arrow=>arrow.id===arrowId);}

function saveView(){
 if(!ready||disposed)return;
 const state=sanitizeConnectionsViewState(props.owner,{zoom:zoom.value,left:viewport.value?.scrollLeft||0,top:viewport.value?.scrollTop||0,selectedChildId:selectedChild.value,selectedWireId:selectedWire.value});
 const value=JSON.stringify(state);if(value!==lastView){lastView=value;emit('update:viewState',state);}
}
function scheduleView(){cancelAnimationFrame(frame);frame=requestAnimationFrame(saveView);}
function close(){panel.value=null;error.value='';}
function showSettings(){panel.value='settings';error.value='';}
function selectCard(card:ConnectionCard){
 error.value='';selectedWire.value='';
 if(card.childId){selectedChild.value=card.childId;panel.value='child';emit('selectChild',card.childId);}
 else if(card.slot){selectedChild.value='';panel.value=null;emit('selectAspect',card.slot);}
 else{selectedChild.value='';showSettings();}
 scheduleView();
}
function clickCard(card:ConnectionCard){if(suppressCardClick===card.id){suppressCardClick='';return;}selectCard(card);}
function selectArrow(arrow:ConnectionArrow){selectedWire.value=arrow.id;selectedChild.value='';panel.value='wire';error.value='';scheduleView();}
function begin(option:EndpointOption){
 if(props.readOnly)return;
 sourceKey.value=option.key;error.value='';targetKey.value='';
}
function complete(option:ConnectionTargetOption){
 if(props.readOnly)return;
 targetKey.value=option.key;
 if(!source.value){panel.value='connect';return;}
 connectValues();
}
function connectValues(){
 if(props.readOnly)return;
 const from=source.value,to=target.value,problem=valueConnectionError(props.owner,from,to);
 if(problem){error.value=problem;panel.value='connect';return;}
 const endpoint=JSON.parse(JSON.stringify(from!.endpoint)) as DesignEndpoint;
 if(to!.publicOutput)emit('bindOutput',to!.publicOutput,endpoint);
 else emit('connect',endpoint,JSON.parse(JSON.stringify(to!.endpoint)));
 sourceKey.value='';targetKey.value='';preview.value=null;error.value='';gesture=null;
}
function removeArrow(){
 if(props.readOnly||!wire.value)return;
 if(wire.value.kind==='connection')emit('removeConnection',wire.value.connectionId!);
 else emit('removeBinding',wire.value.portName!,wire.value.direction);
 selectedWire.value='';panel.value=null;scheduleView();
}
function resetWireRoute(){
 if(props.readOnly||!wire.value)return;
 cancelGesture();sourceKey.value='';targetKey.value='';const routes=sanitizeConnectionRoutes(props.owner,props.routes);delete routes[wire.value.id];emit('update:routes',routes);
}
function arrangeAutomatically(){
 if(props.readOnly)return;cancelGesture();sourceKey.value='';targetKey.value='';emit('update:positions',{});emit('update:routes',{});
}
function gestureBase(event:PointerEvent):GestureBase{return {pointerId:event.pointerId,x:event.clientX,y:event.clientY,moved:false,owner:props.owner,ownerId:props.owner.id,captor:svg.value||undefined};}
function currentGesture(value:Gesture){return !disposed&&value.owner===props.owner&&value.ownerId===props.owner.id;}
function cancelGesture(){
 const active=gesture;gesture=null;dragPositions.value=null;dragRoutes.value=null;draggedCard.value='';preview.value=null;
 if(active?.kind==='connect'){sourceKey.value='';targetKey.value='';}
 if(active?.captor?.hasPointerCapture?.(active.pointerId))active.captor.releasePointerCapture(active.pointerId);
}
function sourcePointer(event:PointerEvent,option:EndpointOption){
 if(props.readOnly||event.button!==0)return;
 cancelGesture();event.preventDefault();begin(option);gesture={kind:'connect',...gestureBase(event)};
 svg.value?.setPointerCapture?.(event.pointerId);
}
function point(event:PointerEvent){const matrix=svg.value?.getScreenCTM();return matrix?new DOMPoint(event.clientX,event.clientY).matrixTransform(matrix.inverse()):null;}
function cardPointer(event:PointerEvent,card:ConnectionCard){
 suppressCardClick='';
 if(props.readOnly||event.button!==0||(event.target as Element).closest('[data-connection-port]'))return;
 const start=point(event);if(!start)return;
 cancelGesture();sourceKey.value='';targetKey.value='';event.preventDefault();
 gesture={kind:'card',...gestureBase(event),captor:event.currentTarget as Element,cardId:card.id,start:{x:start.x,y:start.y},origin:{x:card.x,y:card.y},base:sanitizeConnectionPositions(props.owner,props.positions)};
 gesture.captor?.setPointerCapture?.(event.pointerId);
}
function bendPointer(event:PointerEvent,index:number){
 if(props.readOnly||event.button!==0||!wire.value)return;
 const start=point(event),controls=bendControls.value.map(value=>({...value})),origin=controls[index];if(!start||!origin)return;
 cancelGesture();sourceKey.value='';targetKey.value='';event.preventDefault();
 gesture={kind:'bend',...gestureBase(event),wireId:wire.value.id,index,start:{x:start.x,y:start.y},origin:{...origin},controls,base:sanitizeConnectionRoutes(props.owner,props.routes)};
 svg.value?.setPointerCapture?.(event.pointerId);
}
function backgroundPointer(event:PointerEvent){
 if(event.button!==0||(event.target as Element).closest('[data-connection-card],[data-connection-arrow],[data-connection-port],[data-connection-bend]'))return;
 if(!viewport.value)return;
 cancelGesture();gesture={kind:'pan',...gestureBase(event),left:viewport.value.scrollLeft,top:viewport.value.scrollTop};
 svg.value?.setPointerCapture?.(event.pointerId);
}
function pointerMove(event:PointerEvent){
 const active=gesture;if(!active||active.pointerId!==event.pointerId)return;
 if(!currentGesture(active)||props.readOnly&&active.kind!=='pan'){cancelGesture();return;}
 active.moved||=Math.hypot(event.clientX-active.x,event.clientY-active.y)>4;
 if(active.kind==='pan'&&viewport.value){viewport.value.scrollLeft=active.left-(event.clientX-active.x);viewport.value.scrollTop=active.top-(event.clientY-active.y);return;}
 if(active.kind==='card'&&active.moved){
  const value=point(event);if(!value)return;
  const position={x:Math.max(16,Math.min(100000,Math.round(active.origin.x+value.x-active.start.x))),y:Math.max(16,Math.min(100000,Math.round(active.origin.y+value.y-active.start.y)))};
  dragPositions.value=sanitizeConnectionPositions(props.owner,{...active.base,[active.cardId]:position});draggedCard.value=active.cardId;
 }else if(active.kind==='bend'&&active.moved){
  const value=point(event);if(!value)return;
  const controls=active.controls.map(item=>({...item}));controls[active.index]={x:Math.max(8,Math.min(100000,Math.round(active.origin.x+value.x-active.start.x))),y:Math.max(8,Math.min(100000,Math.round(active.origin.y+value.y-active.start.y)))};
  dragRoutes.value=sanitizeConnectionRoutes(props.owner,{...active.base,[active.wireId]:controls});
 }else if(active.kind==='connect'){
  const position=point(event);if(position)preview.value={x:position.x,y:position.y};
 }
}
function pointerUp(event:PointerEvent){
 const current=gesture;if(!current||current.pointerId!==event.pointerId)return;
 gesture=null;preview.value=null;
 if(current.captor?.hasPointerCapture?.(event.pointerId))current.captor.releasePointerCapture(event.pointerId);
 if(!currentGesture(current)||props.readOnly&&current.kind!=='pan'){dragPositions.value=null;dragRoutes.value=null;draggedCard.value='';return;}
 if(current.kind==='card'){
  if(current.moved&&dragPositions.value){emit('update:positions',sanitizeConnectionPositions(props.owner,dragPositions.value));suppressCardClick=current.cardId;}
  dragPositions.value=null;draggedCard.value='';
 }else if(current.kind==='bend'){
  if(current.moved&&dragRoutes.value){const routed=layout.value.arrows.find(arrow=>arrow.id===current.wireId);emit('update:routes',sanitizeConnectionRoutes(props.owner,{...dragRoutes.value,...(routed?{[current.wireId]:routed.controls}:{})}));}dragRoutes.value=null;
 }else if(current.kind==='connect'&&current.moved){
  const element=document.elementFromPoint(event.clientX,event.clientY)?.closest('[data-connection-target]'),key=element?.getAttribute('data-connection-target');
  const option=targets.value.find(item=>item.key===key);if(option)complete(option);
 }
 scheduleView();
}
function pointerCancelled(event:PointerEvent){if(gesture?.pointerId===event.pointerId)cancelGesture();}
function changeZoom(value:number){
 const element=viewport.value,old=zoom.value,x=element?(element.scrollLeft+element.clientWidth/2)/old:0,y=element?(element.scrollTop+element.clientHeight/2)/old:0;
 zoom.value=Math.max(.12,Math.min(2,value));
 void nextTick(()=>{if(disposed||!element)return;element.scrollLeft=x*zoom.value-element.clientWidth/2;element.scrollTop=y*zoom.value-element.clientHeight/2;saveView();});
}
function fit(){
 zoom.value=Math.max(.12,Math.min(1,(size.value.width-24)/layout.value.width,(size.value.height-24)/layout.value.height));
 void nextTick(()=>{if(viewport.value){viewport.value.scrollLeft=0;viewport.value.scrollTop=0;}saveView();});
}
async function focus(target:{childId?:string;connectionId?:string;portIndex?:number}){
 let position:{x:number;y:number}|undefined;
 if(target.childId){const card=layout.value.cards.find(item=>item.childId===target.childId);if(card){selectCard(card);position={x:card.x+card.width/2,y:card.y+card.height/2};}}
 else if(target.connectionId){const arrow=layout.value.arrows.find(item=>item.id===target.connectionId||item.connectionId===target.connectionId);if(arrow){selectArrow(arrow);position=arrow.middle;}}
 else if(target.portIndex!==undefined){showSettings();const port=props.owner.ports[target.portIndex],card=layout.value.cards.find(item=>item.id===(port?.direction==='input'?'public-inputs':'public-outputs'));if(card)position={x:card.x+card.width/2,y:card.y+card.height/2};}
 await nextTick();if(position&&viewport.value){viewport.value.scrollLeft=Math.max(0,position.x*zoom.value-size.value.width/3);viewport.value.scrollTop=Math.max(0,position.y*zoom.value-size.value.height/2);}saveView();
}
function keydown(event:KeyboardEvent){
 if((event.target as Element).closest('input,select,textarea,[contenteditable=true]'))return;
 if(event.key==='Escape'){
  if(gesture||sourceKey.value){event.preventDefault();event.stopImmediatePropagation();cancelGesture();sourceKey.value='';targetKey.value='';return;}
  if(!panel.value)selectedWire.value='';close();
 }
 if((event.key==='Delete'||event.key==='Backspace')&&wire.value&&!props.readOnly){event.preventDefault();removeArrow();}
}
function reuse(){if(!props.readOnly&&props.definitions.some(definition=>definition.id===reuseId.value&&definition.id!==props.owner.id)){emit('reuseDefinition',reuseId.value);panel.value=null;reuseId.value='';}}
function shortPort(option:EndpointOption){const prefix=option.endpoint.interface?.replace(/\/(?:inputs|outputs)$/,'');return (prefix&&prefix!=='inputs'&&prefix!=='outputs'?prefix+' / ':'')+option.endpoint.port;}
defineExpose({focus,showSettings,captureView:saveView});
watch(()=>props.selectedChildId,id=>{if(id&&props.owner.children.some(item=>item.id===id)){selectedChild.value=id;selectedWire.value='';panel.value='child';}});
watch(()=>props.readOnly,value=>{if(value){cancelGesture();sourceKey.value='';targetKey.value='';preview.value=null;}},{flush:'sync'});
watch(()=>props.owner,()=>{cancelGesture();sourceKey.value='';targetKey.value='';selectedChild.value='';selectedWire.value='';hoveredWire.value='';hoveredPort.value='';panel.value=null;error.value='';},{flush:'sync'});
watch(()=>layout.value.arrows.map(item=>item.id).join('|'),()=>{if(selectedWire.value&&!wire.value){selectedWire.value='';if(panel.value==='wire')panel.value=null;}const active=gesture;if(active?.kind==='bend'&&!layout.value.arrows.some(item=>item.id===active.wireId))cancelGesture();});
watch(()=>props.owner.children.map(item=>item.id).join('|'),()=>{if(selectedChild.value&&!child.value){selectedChild.value='';if(panel.value==='child')panel.value=null;}const active=gesture;if(active?.kind==='card'&&!layout.value.cards.some(item=>item.id===active.cardId))cancelGesture();});
watch([zoom,selectedChild,selectedWire],scheduleView);
onMounted(async()=>{
 observer=new ResizeObserver(()=>{if(viewport.value)size.value={width:viewport.value.clientWidth,height:viewport.value.clientHeight};});if(viewport.value){observer.observe(viewport.value);size.value={width:viewport.value.clientWidth,height:viewport.value.clientHeight};}
 await nextTick();if(disposed)return;
 if(viewport.value){viewport.value.scrollLeft=restored.left||0;viewport.value.scrollTop=restored.top||0;}
 ready=true;if(restored.zoom===undefined)fit();
});
onBeforeUnmount(()=>{saveView();disposed=true;cancelGesture();observer?.disconnect();cancelAnimationFrame(frame);});
</script>

<template><section ref="wrapper" class="component-connections-canvas" :class="{'canvas-focus--expanded':expanded,'read-only':readOnly}" tabindex="-1" @keydown="keydown">
 <header class="connections-heading"><div><h3>Components &amp; typed values</h3><p>Connect output values to inputs. Public inputs may feed several owned parts.</p></div><CanvasControls label="component wiring" :zoom="zoom" :expanded="expanded" :min-zoom=".12" :max-zoom="2" @zoom-in="changeZoom(zoom+.15)" @zoom-out="changeZoom(zoom-.15)" @fit="fit" @expand="toggleExpand"/></header>
 <div class="connections-stage">
  <nav class="connections-tools" aria-label="Component wiring actions"><button v-if="!readOnly" type="button" @click="emit('addChild')">Add owned component</button><button v-if="!readOnly" type="button" @click="panel='reuse'">Reuse component</button><button type="button" data-readonly-action @click="showSettings">Component boundary</button><button v-if="!readOnly" type="button" @click="panel='connect'">Connect values</button><button type="button" data-readonly-action @click="panel='settings'">Connections · {{layout.arrows.length}}</button><button v-if="!readOnly" type="button" @click="arrangeAutomatically">Arrange automatically</button></nav>
  <p class="connections-prompt" role="status"><template v-if="source">From {{source.label}} — select a target input.<button type="button" @click="sourceKey='';preview=null">Cancel</button></template><template v-else>{{readOnly?'Select a part or arrow to inspect its boundary.':'Select an output and its receiving input, or drag between their handles.'}}</template></p>
  <div ref="viewport" class="connections-viewport" @scroll="scheduleView">
   <svg ref="svg" :width="Math.max(layout.width*zoom,size.width)" :height="Math.max(layout.height*zoom,size.height)" :viewBox="'0 0 '+Math.max(layout.width,size.width/zoom)+' '+Math.max(layout.height,size.height/zoom)" aria-label="Owned components and typed value connections" @pointerdown="backgroundPointer" @pointermove="pointerMove" @pointerup="pointerUp" @pointercancel="pointerCancelled" @lostpointercapture="pointerCancelled">
    <defs><marker v-for="arrow in layout.arrows" :key="arrow.id" :id="markerId(arrow.id)" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M0 0 L10 5 L0 10z" :fill="wireColor(arrow)"/></marker></defs>
    <g v-for="arrow in layout.arrows.filter(item=>item.path)" :key="arrow.id" :data-connection-arrow="arrow.id" :data-connection-invalid="!!arrow.invalid" :data-connection-color="wireColor(arrow)" :data-connection-hovered="arrowHovered(arrow)" class="value-arrow" :class="[arrow.kind,{selected:selectedWire===arrow.id,hovered:arrowHovered(arrow),invalid:!!arrow.invalid}]" :style="{'--wire-color':wireColor(arrow)}" role="button" tabindex="0" :aria-label="arrow.label+' from '+arrow.sourceLabel+' to '+arrow.targetLabel+(arrow.invalid?'; needs attention: '+arrow.invalid:'')" @click.stop="selectArrow(arrow)" @keydown.enter.prevent.stop="selectArrow(arrow)" @keydown.space.prevent.stop="selectArrow(arrow)" @pointerenter="hoveredWire=arrow.id" @pointerleave="hoveredWire=''" @focus="hoveredWire=arrow.id" @blur="hoveredWire=''"><title>{{arrow.label}}: {{arrow.sourceLabel}} → {{arrow.targetLabel}}{{arrow.invalid?' · '+arrow.invalid:''}}</title><path :d="arrow.path" class="wire-hit"/><path :d="arrow.path" class="wire-visible" :marker-end="'url(#'+markerId(arrow.id)+')'"/></g>
    <path v-if="previewPath" :d="previewPath" class="wire-preview"/>
    <g v-for="card in layout.cards" :key="card.id" :data-connection-card="card.id" :transform="'translate('+card.x+' '+card.y+')'" class="connection-card" :class="{selected:selectedChild===card.childId&&!!card.childId,boundary:!card.childId&&!card.slot,dragging:draggedCard===card.id}" role="button" tabindex="0" :aria-label="'Inspect '+card.label" @pointerdown.stop="cardPointer($event,card)" @click.stop="clickCard(card)" @dblclick.stop="card.childId&&!draggedCard&&emit('openChild',card.childId)" @keydown.enter.prevent.stop="selectCard(card)" @keydown.space.prevent.stop="selectCard(card)">
     <rect :width="card.width" :height="card.height" rx="10"/><rect :data-connection-drag="card.id" class="card-drag-surface" :width="card.width" height="58" rx="10"/><title>{{card.label}} · {{card.description}}</title><text x="15" y="26" class="card-name">{{card.label.slice(0,30)}}</text><text x="15" y="47" class="card-description">{{card.description}}</text><text v-if="!card.inputs.length&&!card.outputs.length" x="15" y="84" class="port-empty">Declare this part’s boundary to connect it</text>
     <g v-for="(port,index) in card.inputs" :key="port.key" class="connection-port target-port" :data-connection-port="port.key" :data-connection-target="port.key" :data-connection-connected="portState(port,'input').connected" :data-connection-color="portState(port,'input').color" :data-connection-exact-record="portState(port,'input').exactRecord" :data-connection-invalid="!!portState(port,'input').invalid" :data-connection-hovered="portHovered(port,'input')" :transform="'translate(0 '+(78+index*30)+')'" :class="{armed:!!source,'endpoint-hover':portHovered(port,'input'),invalid:!!portState(port,'input').invalid}" :style="portStyle(port,'input')" role="button" tabindex="0" :aria-label="'Connect to '+port.label" @pointerenter="hoveredPort=portKey(port,'input')" @pointerleave="hoveredPort=''" @pointerdown.stop @click.stop="complete(port)" @keydown.enter.prevent.stop="complete(port)" @keydown.space.prevent.stop="complete(port)"><title>{{portTooltip(port,'input')}}</title><circle r="8"/><circle v-if="portState(port,'input').invalid" class="port-invalid-ring" r="12"/><text x="14" y="4">{{shortPort(port).slice(0,18)}}</text></g>
     <g v-for="(port,index) in card.outputs" :key="port.key" class="connection-port source-port" :data-connection-port="port.key" :data-connection-connected="portState(port,'output').connected" :data-connection-color="portState(port,'output').color" :data-connection-exact-record="portState(port,'output').exactRecord" :data-connection-invalid="!!portState(port,'output').invalid" :data-connection-hovered="portHovered(port,'output')" :transform="'translate('+card.width+' '+(78+index*30)+')'" :class="{armed:sourceKey===port.key,'endpoint-hover':portHovered(port,'output'),invalid:!!portState(port,'output').invalid}" :style="portStyle(port,'output')" role="button" tabindex="0" :aria-label="'Connect from '+port.label" @pointerenter="hoveredPort=portKey(port,'output')" @pointerleave="hoveredPort=''" @pointerdown.stop="sourcePointer($event,port)" @click.stop="begin(port)" @keydown.enter.prevent.stop="begin(port)" @keydown.space.prevent.stop="begin(port)"><title>{{portTooltip(port,'output')}}</title><circle r="8"/><circle v-if="portState(port,'output').invalid" class="port-invalid-ring" r="12"/><text x="-14" y="4" text-anchor="end">{{shortPort(port).slice(0,18)}}</text></g>
    </g>
    <g v-if="wire&&(!panel||panel==='wire')&&!readOnly" class="wire-bends"><g v-for="(control,index) in bendControls" :key="index" :data-connection-bend="index" :data-connection-bend-wire="wire.id" :transform="'translate('+control.x+' '+control.y+')'" class="wire-bend" :style="{'--wire-color':wireColor(wire)}" role="button" tabindex="0" :aria-label="'Move wire bend '+(index+1)" @pointerdown.stop="bendPointer($event,index)" @click.stop @keydown.enter.prevent.stop><title>Drag to move this wire bend. Escape cancels.</title><circle r="8"/><path d="M-3 -3 L3 3 M-3 3 L3 -3"/></g></g>
   </svg>
  </div>
  <CanvasInspector v-if="panel" :title="title" @close="close">
   <template v-if="panel==='child'&&child"><slot name="child" :child="child"><p>{{child.name}} · {{child.definitionId?'linked definition':'unresolved responsibility'}}</p><button type="button" data-readonly-action :disabled="!child.definitionId" @click="emit('openChild',child.id)">Open component</button></slot></template>
   <template v-else-if="panel==='wire'&&wire"><p>{{wire.label}}</p><dl><dt>Source</dt><dd>{{wire.sourceLabel}}</dd><dt>Target</dt><dd>{{wire.targetLabel}}</dd></dl><p v-if="wire.invalid" role="alert" class="connection-error">{{wire.invalid}}</p><p v-else-if="!wire.path">An endpoint is unresolved. Correct the owned boundary or remove this connection.</p><p v-if="!readOnly&&wire.path" class="routing-help">Drag the bend handles to route this wire. Its source and target stay attached. Layout changes do not create value connections.</p><button v-if="!readOnly" type="button" :disabled="!routes||!Object.hasOwn(routes,wire.id)" @click="resetWireRoute">Reset wire route</button><button v-if="!readOnly" type="button" @click="removeArrow">{{wire.kind==='connection'?'Remove value connection':'Remove public binding'}}</button></template>
   <template v-else-if="panel==='connect'"><p>Use the handles or choose the same source and target here. Record and collection identities must match exactly.</p><fieldset :disabled="readOnly"><label>Source output or public input<select v-model="sourceKey" aria-label="Wiring source"><option value="">Choose a producer</option><option v-for="option in sources" :key="option.key" :value="option.key">{{option.label}}</option></select></label><label>Target input or public output<select v-model="targetKey" aria-label="Wiring target"><option value="">Choose a receiver</option><option v-for="option in targets" :key="option.key" :value="option.key">{{option.label}}</option></select></label><button type="button" :disabled="!source||!target" @click="connectValues">Connect selected values</button></fieldset></template>
   <template v-else-if="panel==='reuse'"><p>Add a distinct owned occurrence of a reusable definition.</p><label>Reusable component<select v-model="reuseId" aria-label="Wiring reusable component"><option value="">Choose a definition</option><option v-for="definition in definitions.filter(item=>item.id!==owner.id)" :key="definition.id" :value="definition.id">{{definition.name}} · {{definition.version}}</option></select></label><button v-if="!readOnly" type="button" :disabled="!reuseId" @click="reuse">Add reusable component</button></template>
   <template v-else-if="panel==='settings'"><slot name="component-settings"/><h4>Typed connections and public bindings</h4><p v-if="invalidWires.length" class="connection-error">{{invalidWires.length}} connection(s) need attention. Select one to inspect its current types and endpoints.</p><p v-else-if="unresolved.length">{{unresolved.length}} connection(s) have unresolved endpoints.</p><p v-if="!layout.arrows.length">No typed value connections yet. Select a producer handle, then its receiving input.</p><button v-for="arrow in layout.arrows" :key="arrow.id" type="button" class="connection-list-item" :class="{invalid:!!arrow.invalid}" data-readonly-action @click="selectArrow(arrow)">{{arrow.label}}<small>{{arrow.sourceLabel}} → {{arrow.targetLabel}}</small><small v-if="arrow.invalid">{{arrow.invalid}}</small></button></template>
   <p v-if="error||issue" role="alert" class="connection-error">{{error||issue}}</p>
  </CanvasInspector>
  <p v-if="(error||issue)&&!panel" role="alert" class="connection-error canvas-error">{{error||issue}}</p>
 </div><footer><span>Colour follows the scalar source; connected scalar pins are filled.</span><span>Black pins: exact record identity declared; value source still required.</span><span>Dashed arrows: public boundary bindings · red: needs attention.</span><span>{{readOnly?'Select a card or arrow to inspect it.':'Drag cards to arrange them; select a wire to edit its bends.'}} Drag the background to pan.</span></footer>
</section></template>

<style scoped>
.component-connections-canvas{min-width:0;border:1px solid #bfd5de;border-radius:10px;overflow:hidden;background:#fff;color:#294e5c;font-size:12px}.connections-heading{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap;padding:12px 14px;border-bottom:1px solid #d9e6ea}.connections-heading h3{font-size:16px;margin:0 0 5px}.connections-heading p{margin:0;color:#66808b;line-height:1.6}.connections-stage{position:relative;min-width:0}.connections-tools{display:flex;flex-wrap:wrap;gap:6px;padding:10px;background:#f4f9f7;border-bottom:1px solid #d2e3df}.component-connections-canvas button{font:inherit;color:#285c50;border:1px solid #adcac0;background:#f1f8f4;border-radius:6px;padding:8px 10px;cursor:pointer;white-space:normal;text-align:left}.component-connections-canvas button:disabled{opacity:.5;cursor:default}.component-connections-canvas button:focus-visible,.connection-card:focus-visible,.connection-port:focus-visible,.value-arrow:focus-visible{outline:2px solid #168c75;outline-offset:3px}.connections-viewport{height:540px;overflow:auto;max-width:100%;overscroll-behavior:contain;background:radial-gradient(#cbdce3 1px,transparent 1px) 0 0/20px 20px,#f5fafb;touch-action:none}.connections-viewport svg{display:block;max-width:none;user-select:none;touch-action:none}.connection-card{cursor:pointer}.connection-card>rect{fill:#fff;stroke:#92b6c1;stroke-width:1.5}.connection-card.boundary>rect{fill:#edf7f3;stroke:#6caa94}.connection-card.selected>rect{stroke:#129477;stroke-width:3}.card-name{font:600 14px system-ui,sans-serif;fill:#254e5e}.card-description,.port-empty{font:11px system-ui,sans-serif;fill:#63808d}.connection-port{cursor:crosshair}.connection-port circle{fill:#fff;stroke:#3c8b78;stroke-width:2}.connection-port text{font:10px system-ui,sans-serif;fill:#3d6573}.connection-port.armed circle{fill:#8bd2ba;stroke:#0b7d5e;stroke-width:3}.wire-visible{fill:none;stroke:#45847a;stroke-width:2}.input-binding .wire-visible,.output-binding .wire-visible{stroke-dasharray:6 4;stroke:#637fab}.wire-hit{fill:none;stroke:transparent;stroke-width:16;pointer-events:stroke}.value-arrow{cursor:pointer}.value-arrow.selected .wire-visible{stroke:#0b9e75;stroke-width:4}.wire-preview{stroke:#208c73;stroke-width:2;stroke-dasharray:5 4;fill:none;pointer-events:none}.connections-prompt{margin:0;padding:8px 12px;box-sizing:border-box;height:56px;overflow:auto;background:#e8f5ed;line-height:1.6}.connections-prompt button{margin-left:8px;padding:4px 8px}.component-connections-canvas label{display:grid;gap:6px;margin:10px 0;min-width:0}.component-connections-canvas select{max-width:100%;min-width:0;padding:8px;background:#fff;border:1px solid #b7ced7;border-radius:5px;color:#2b4d5c}.component-connections-canvas fieldset{border:0;padding:0;margin:0;min-width:0}.component-connections-canvas dd{margin:4px 0 12px;overflow-wrap:anywhere;line-height:1.6}.component-connections-canvas dt{font-weight:600}.connection-list-item{display:block;width:100%;margin:8px 0;overflow-wrap:anywhere}.connection-list-item small{display:block;font-size:11px;margin-top:5px;line-height:1.5}.connection-error{padding:10px;background:#fff1ec;color:#98452e;line-height:1.6;border-radius:6px;overflow-wrap:anywhere}.canvas-error{position:absolute;bottom:12px;left:12px;right:12px;max-width:600px}.component-connections-canvas footer{display:flex;gap:15px;flex-wrap:wrap;padding:10px 12px;font-size:11px;color:#64808b;line-height:1.5}.component-connections-canvas.canvas-focus--expanded{display:flex;flex-direction:column}.canvas-focus--expanded .connections-stage{flex:1;min-height:0;display:flex;flex-direction:column}.canvas-focus--expanded .connections-viewport{flex:1;min-height:0;height:auto}@media(max-width:640px){.connections-viewport{height:580px}.connections-heading{padding:10px}.connections-tools{gap:4px}.connections-tools button{padding:7px;font-size:11px}}
.connection-card{cursor:grab}.read-only .connection-card{cursor:pointer}.connection-card.dragging{cursor:grabbing}.connection-card.dragging>rect:first-child{stroke:#148b70;stroke-width:3}
.connection-card>rect.card-drag-surface{fill:transparent;stroke:none;pointer-events:all}
.card-name,.card-description,.port-empty{pointer-events:none}
.connection-port circle{stroke:var(--port-color,#3c8b78);fill:var(--port-fill,#fff)}
.connection-port.armed circle,.connection-port.endpoint-hover circle{stroke:var(--port-color,#3c8b78);fill:var(--port-fill,#fff);stroke-width:3.5}
.connection-port.endpoint-hover circle{filter:drop-shadow(0 0 2px var(--port-color,#3c8b78))}
.connection-port circle.port-invalid-ring{stroke:#bb463f;stroke-width:1.5;stroke-dasharray:3 2;fill:none;pointer-events:none}
.value-arrow .wire-visible{stroke:var(--wire-color,#45847a)}
.value-arrow.selected .wire-visible,.value-arrow.hovered .wire-visible,.value-arrow:focus-visible .wire-visible{stroke:var(--wire-color,#45847a);stroke-width:4}
.value-arrow.invalid .wire-visible{stroke-dasharray:7 5}
.wire-bend{cursor:move;outline:none}.wire-bend circle{fill:#fff;stroke:var(--wire-color,#45847a);stroke-width:2.2}.wire-bend path{fill:none;stroke:var(--wire-color,#45847a);stroke-width:1.4;pointer-events:none}.wire-bend:hover circle,.wire-bend:focus-visible circle{stroke-width:4;filter:drop-shadow(0 0 3px #285e5033)}
.connection-list-item.invalid{border-color:#daaaa4;background:#fff6f3;color:#98463f}
.routing-help{font-size:11px;line-height:1.6;color:#617e8a}
</style>
