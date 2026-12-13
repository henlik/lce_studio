import test from 'node:test';
import assert from 'node:assert/strict';
import {readFileSync} from 'node:fs';
import {endpointOptions,parseComponentDocument,type EndpointOption,type ComponentDefinitionDraft,type ComponentDesignDocument} from '../src/componentDesignTypes.ts';
import {componentDesignStamp} from '../src/componentFlowPositions.ts';
import {compatibleConnectionTypes,componentConnectionsLayout,connectionEndpointKey,publicOutputTargets,sanitizeConnectionPositions,sanitizeConnectionRoutes,sanitizeConnectionsViewState,valueConnectionError,type ConnectionPoint,type ConnectionCard,type ConnectionArrow} from '../src/componentConnections.ts';

const fixture=()=>parseComponentDocument(readFileSync(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
const record={contractId:'test.contract',version:'1.0.0',digest:'a'.repeat(64),record:'Patient'};
const option=(direction:'input'|'output',type:EndpointOption['type']='integer'):EndpointOption=>({key:direction,label:direction,endpoint:{child:direction,interface:direction==='input'?'inputs':'outputs',port:'value'},direction,type});

test('typed value connections require output-to-input direction and exact nominal record or collection identity',()=>{
 const source=option('output'),target=option('input'),owner=fixture().definitions[0]!;
 assert.equal(compatibleConnectionTypes(source,target),true);assert.equal(valueConnectionError(owner,source,target),undefined);
 assert.match(valueConnectionError(owner,target,source)!,/source output/);
 assert.match(valueConnectionError(owner,undefined,target)!,/existing source/);
 assert.equal(compatibleConnectionTypes(source,{...target,type:'string'}),false);
 assert.equal(compatibleConnectionTypes({...source,recordRef:record},target),false,'scalar ports cannot silently carry a record identity');
 for(const type of ['record','collection'] as const){
  const from={...source,type,recordRef:record},to={...target,type,recordRef:{...record}};
  assert.equal(compatibleConnectionTypes(from,to),true);
  for(const field of ['contractId','version','digest','record'] as const)assert.equal(compatibleConnectionTypes(from,{...to,recordRef:{...record,[field]:'different'}}),false,field);
  assert.equal(compatibleConnectionTypes(from,{...to,recordRef:undefined}),false);
  assert.equal(compatibleConnectionTypes({...from,recordRef:{...record,digest:''}},to),false);
 }
 assert.equal(compatibleConnectionTypes({...source,type:'record',recordRef:record},{...target,type:'collection',recordRef:record}),false);
});

test('public-input fanout uses normal typed connections while public outputs have explicit binding targets',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner);
 const source=options.find(port=>!port.endpoint.child&&!port.endpoint.slot&&port.endpoint.port==='left')!;
 const first=options.find(port=>port.endpoint.child==='first'&&port.direction==='input')!,second=options.find(port=>port.endpoint.child==='second'&&port.direction==='input')!;
 assert.match(valueConnectionError(owner,source,first)!,/already has a producer/);
 delete owner.ports.find(port=>port.name==='left'&&port.direction==='input')!.binding;
 delete owner.ports.find(port=>port.name==='right'&&port.direction==='input')!.binding;
 assert.equal(valueConnectionError(owner,source,first),undefined);
 owner.connections.push({id:'fanout-first',source:source.endpoint,target:first.endpoint});
 assert.equal(valueConnectionError(owner,source,second),undefined,'using a producer once does not prevent another receiver');
 assert.match(valueConnectionError(owner,source,{...first,endpoint:{child:'first',port:'value'}})!,/already has a producer/,'omitted default interfaces cannot bypass the existing producer');
 const output=publicOutputTargets(owner)[0]!;assert.equal(output.publicOutput,'leftResult');assert.equal(output.direction,'input');assert.deepEqual(output.endpoint,{interface:'outputs',port:'leftResult'});
 assert.match(valueConnectionError(owner,source,output)!,/already bound/);
 delete owner.ports.find(port=>port.name==='leftResult')!.binding;
 assert.equal(valueConnectionError(owner,source,output),undefined,'a public input can explicitly pass through to an output binding');
 assert.ok(!owner.connections.some(connection=>!connection.target.child&&!connection.target.slot&&connection.target.interface==='outputs'),'public output targets belong to ports[].binding, never value connections');
});

test('layout draws all existing input/output boundary bindings separately from internal wires and preserves source data',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner),before=structuredClone({owner,options});
 const layout=componentConnectionsLayout(owner,options);
 assert.equal(layout.arrows.length,4);assert.equal(layout.arrows.filter(arrow=>arrow.kind==='input-binding').length,2);assert.equal(layout.arrows.filter(arrow=>arrow.kind==='output-binding').length,2);
 assert.ok(layout.arrows.every(arrow=>arrow.path&&!arrow.path.includes('NaN')));
 assert.ok(layout.cards.some(card=>card.childId==='first'));assert.ok(layout.cards.some(card=>card.childId==='second'));
 assert.ok(layout.cards.some(card=>card.id==='public-inputs'));assert.ok(layout.cards.some(card=>card.id==='public-outputs'));
 for(let i=0;i<layout.cards.length;i++)for(let j=i+1;j<layout.cards.length;j++){
  const a=layout.cards[i]!,b=layout.cards[j]!;
  assert.ok(a.x+a.width<=b.x||b.x+b.width<=a.x||a.y+a.height<=b.y||b.y+b.height<=a.y,'auto-arranged cards must not overlap');
 }
 assert.deepEqual(componentConnectionsLayout(owner,options),layout,'layout is deterministic');assert.deepEqual({owner,options},before);
 delete owner.ports[0]!.binding;
 owner.connections.push({id:'explicit',source:{interface:'inputs',port:'left'},target:{child:'first',interface:'inputs',port:'value'}});
 const changed=componentConnectionsLayout(owner,options),wire=changed.arrows.find(arrow=>arrow.kind==='connection')!;
 assert.equal(wire.connectionId,'explicit');assert.ok(wire.path);assert.equal(wire.id,'connection:explicit');
});

test('unresolved endpoints remain inspectable instead of receiving invented coordinates or disappearing',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner);
 owner.connections.push({id:'unresolved',source:{child:'missing',port:'result'},target:{child:'first',port:'value'}});
 owner.ports[0]!.binding={child:'missing',port:'value'};
 const layout=componentConnectionsLayout(owner,options),unresolved=layout.arrows.filter(arrow=>!arrow.path);
 assert.equal(unresolved.length,2);assert.ok(unresolved.some(arrow=>arrow.connectionId==='unresolved'));assert.ok(unresolved.some(arrow=>arrow.kind==='input-binding'));
 assert.ok(unresolved.every(arrow=>arrow.sourceLabel&&arrow.targetLabel));
 assert.ok(!layout.cards.some(card=>card.childId==='missing'),'a dangling reference must not fabricate an owned part');
});

test('boundary binding selection disambiguates matching input/output names and viewport state stays presentation-only',()=>{
 const document=fixture(),owner=document.definitions[0]!;
 owner.ports.find(port=>port.name==='leftResult')!.name='left';
 const before=structuredClone(owner),layout=componentConnectionsLayout(owner,endpointOptions(document,owner));
 const input=layout.arrows.find(arrow=>arrow.id==='binding:input:left')!,output=layout.arrows.find(arrow=>arrow.id==='binding:output:left')!;
 assert.equal(input.direction,'input');assert.equal(output.direction,'output');assert.equal(input.portName,output.portName);assert.notEqual(input.id,output.id);
 assert.deepEqual(sanitizeConnectionsViewState(owner,{zoom:99,left:Infinity,top:-1,selectedChildId:'missing',selectedWireId:'missing'}),{zoom:2});
 assert.deepEqual(sanitizeConnectionsViewState(owner,{zoom:.01,left:200,top:300,selectedChildId:'first',selectedWireId:output.id}),{zoom:.12,left:200,top:300,selectedChildId:'first',selectedWireId:'binding:output:left'});
 for(const value of [null,undefined,[],true])assert.deepEqual(sanitizeConnectionsViewState(owner,value),{});
 assert.deepEqual(owner,before);
});

function avoidsInterior(points:ConnectionPoint[],card:ConnectionCard):boolean {
 for(let index=1;index<points.length;index++){
  const a=points[index-1]!,b=points[index]!;
  // Independent open-rectangle slab intersection, including diagonal controls.
  let enter=0,exit=1;
  for(const axis of ['x','y']as const){
   const delta=b[axis]-a[axis],lower=card[axis]+1e-6,upper=card[axis]+(axis==='x'?card.width:card.height)-1e-6;
   if(delta===0){if(a[axis]<lower||a[axis]>upper){enter=2;break;}}
   else{const first=(lower-a[axis])/delta,last=(upper-a[axis])/delta;enter=Math.max(enter,Math.min(first,last));exit=Math.min(exit,Math.max(first,last));}
  }
  if(enter<=exit)return false;
 }
 return true;
}
function attached(arrow:ConnectionArrow,layout:ReturnType<typeof componentConnectionsLayout>){
 const source=layout.points.get(connectionEndpointKey(arrow.source,'output'))!,target=layout.points.get(connectionEndpointKey(arrow.target,'input'))!;
 assert.ok(arrow.path,arrow.invalid);assert.deepEqual(arrow.routePoints[0],{x:source.x,y:source.y});assert.deepEqual(arrow.routePoints.at(-1),{x:target.x,y:target.y});
 assert.ok(arrow.controls.length>=1&&arrow.controls.length<=8,'every visible wire has a bounded draggable bend');
 for(const card of layout.cards)assert.ok(avoidsInterior(arrow.routePoints,card),arrow.id+' crosses '+card.id);
}

test('automatic wires route around intervening cards instead of implying a connection to their ports',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner),layout=componentConnectionsLayout(owner,options);
 const crossing=layout.arrows.find(arrow=>arrow.id==='binding:output:leftResult')!,intervening=layout.cards.find(card=>card.childId==='second')!;
 assert.ok(crossing.routePoints.some(point=>point.y<intervening.y||point.y>intervening.y+intervening.height),'first-column producer must detour past second-column card');
 for(const arrow of layout.arrows){assert.equal(arrow.invalid,undefined,'existing producer is not a creation-time occupancy error');attached(arrow,layout);}
 const source=owner.ports.find(port=>port.name==='leftResult')!.binding!;
 delete owner.ports.find(port=>port.name==='left')!.binding;delete owner.ports.find(port=>port.name==='right')!.binding;
 owner.connections.push({id:'reverse',source,target:{child:'second',port:'value'}},{id:'loop',source,target:{child:'first',port:'value'}});
 const moved=componentConnectionsLayout(owner,options,{positions:{'child:first':{x:1100,y:300},'child:second':{x:500,y:300},'public-outputs':{x:1700,y:52}}});
 for(const id of ['connection:reverse','connection:loop'])attached(moved.arrows.find(arrow=>arrow.id===id)!,moved);
});

test('card and wire presentation sanitizers retain only real identities and bounded finite coordinates',()=>{
 const owner=fixture().definitions[0]!,before=structuredClone(owner);
 assert.deepEqual(sanitizeConnectionPositions(owner,{'public-inputs':{x:0,y:4},'child:first':{x:100000,y:20},'aspect:missing':{x:400,y:400},'child:second':{x:Infinity,y:50},'public-outputs':{x:-1,y:100}}),{'public-inputs':{x:16,y:16},'child:first':{x:100000,y:20}});
 assert.deepEqual(sanitizeConnectionRoutes(owner,{'binding:input:left':[{x:0,y:2},{x:100000,y:24}],'binding:input:right':[],'binding:output:leftResult':Array.from({length:9},()=>({x:20,y:30})),'binding:output:rightResult':[{x:NaN,y:3}],'connection:missing':[{x:20,y:30}]}),{'binding:input:left':[{x:8,y:8},{x:100000,y:24}],'binding:input:right':[]});
 for(const invalid of [undefined,null,false,[],17]){assert.deepEqual(sanitizeConnectionPositions(owner,invalid),{});assert.deepEqual(sanitizeConnectionRoutes(owner,invalid),{});}
 for(const invalid of [null,{},[null],[{x:20,y:Infinity}],[{x:100001,y:20}],[{x:-1,y:20}],['point']])assert.deepEqual(sanitizeConnectionRoutes(owner,{'binding:input:left':invalid}),{});
 assert.deepEqual(owner,before);
});

test('manual controls and dragged cards preserve endpoint attachment, model semantics and total canvas extents',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner),before=structuredClone(document),stamp=componentDesignStamp(document);
 const presentation={positions:{'child:first':{x:600,y:420},'child:second':{x:1020,y:420},'public-outputs':{x:1900,y:420}},routes:{'binding:output:leftResult':[{x:850,y:2500},{x:1800,y:2500}]}};
 const layout=componentConnectionsLayout(owner,options,presentation),arrow=layout.arrows.find(arrow=>arrow.id==='binding:output:leftResult')!;
 assert.deepEqual(arrow.controls,presentation.routes[arrow.id]);attached(arrow,layout);
 assert.equal(layout.cards.find(card=>card.id==='child:first')!.x,600);assert.ok(layout.width>=2248);assert.ok(layout.height>=2530);
 const moved=componentConnectionsLayout(owner,options,{...presentation,positions:{...presentation.positions,'child:first':{x:650,y:500}}}),updated=moved.arrows.find(item=>item.id===arrow.id)!;
 attached(updated,moved);assert.deepEqual(updated.controls,arrow.controls);assert.notDeepEqual(updated.routePoints[0],arrow.routePoints[0]);assert.deepEqual(updated.routePoints.at(-1),arrow.routePoints.at(-1));
 assert.deepEqual(document,before);owner.editor={connectionPositions:presentation.positions,connectionRoutes:presentation.routes};assert.equal(componentDesignStamp(document),stamp,'layout metadata cannot invalidate evidence or rewrite semantic endpoints');
 assert.deepEqual(componentConnectionsLayout(owner,options,presentation),layout,'the same layout is deterministic');
});

test('manual bends inside cards project outside and derive clear detours without rewriting saved controls',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner),routes={'binding:output:leftResult':[{x:900,y:100}]},before=structuredClone(routes);
 const layout=componentConnectionsLayout(owner,options,{routes}),arrow=layout.arrows.find(item=>item.id==='binding:output:leftResult')!;
 assert.notDeepEqual(arrow.controls,routes[arrow.id]);assert.equal(arrow.controls.length,1);attached(arrow,layout);
 assert.ok(arrow.routePoints.length>arrow.controls.length+2,'extra obstacle detours are derived separately from editable manual controls');
 assert.deepEqual(routes,before,'presentation reads do not mutate caller metadata');
});

test('a diagonal manual route has its midpoint at half actual arc length and straight wires expose a draggable midpoint',()=>{
 const document=fixture(),owner=document.definitions[0]!,options=endpointOptions(document,owner),layout=componentConnectionsLayout(owner,options,{routes:{'binding:input:left':[{x:350,y:230}]}}),arrow=layout.arrows.find(item=>item.id==='binding:input:left')!;
 attached(arrow,layout);assert.equal(arrow.routePoints.length,3);
 const [a,b,c]=arrow.routePoints as [ConnectionPoint,ConnectionPoint,ConnectionPoint],first=Math.hypot(b.x-a.x,b.y-a.y),second=Math.hypot(c.x-b.x,c.y-b.y),remaining=(first+second)/2-first;
 assert.ok(Math.abs(arrow.middle!.x-(b.x+(c.x-b.x)*remaining/second))<1e-8);assert.ok(Math.abs(arrow.middle!.y-(b.y+(c.y-b.y)*remaining/second))<1e-8);
 const automatic=componentConnectionsLayout(owner,options).arrows.find(item=>item.id===arrow.id)!;
 assert.equal(automatic.routePoints.length,2);assert.deepEqual(automatic.controls,[{x:358,y:130}]);
 const empty=componentConnectionsLayout(owner,options,{routes:{[arrow.id]:[]}}).arrows.find(item=>item.id===arrow.id)!;assert.deepEqual(empty.controls,[{x:358,y:130}]);
});

test('scalar fanout wires and attached pins share the source colour without changing unconnected pins',()=>{
 const document=fixture(),owner=document.definitions[0]!;delete owner.ports.find(port=>port.name==='right')!.binding;
 owner.connections.push({id:'fanout',source:{interface:'inputs',port:'left'},target:{child:'second',port:'value'}});
 const options=endpointOptions(document,owner),layout=componentConnectionsLayout(owner,options),source=layout.portStates.get(connectionEndpointKey({port:'left'},'output'))!;
 assert.equal(source.connected,true);assert.equal(source.exactRecord,false);
 for(const endpoint of [{child:'first',port:'value'},{child:'second',port:'value'}]){const state=layout.portStates.get(connectionEndpointKey(endpoint,'input'))!;assert.equal(state.connected,true);assert.equal(state.color,source.color);assert.equal(state.invalid,undefined);}
 for(const id of ['binding:input:left','connection:fanout'])assert.equal(layout.arrows.find(arrow=>arrow.id===id)!.color,source.color);
 const spare=layout.portStates.get(connectionEndpointKey({port:'right'},'output'))!;assert.equal(spare.connected,false);
 const moved=componentConnectionsLayout(owner,options,{positions:{'child:first':{x:400,y:700}}});assert.equal(moved.portStates.get(connectionEndpointKey({port:'left'},'output'))!.color,source.color);
});

function recordFixture():ComponentDesignDocument {
 const owner:ComponentDefinitionDraft={id:'owner',name:'Owner',version:'1.0.0',description:'',aspects:[],connections:[{id:'record-wire',source:{child:'producer',port:'value'},target:{child:'consumer',port:'value'}}],ports:[{name:'unbound',direction:'input',type:'record',recordRef:{...record}},{name:'result',direction:'output',type:'record',recordRef:{...record},binding:{child:'producer',port:'value'}}],children:[{id:'producer',name:'Producer',ports:[{name:'value',direction:'output',type:'record',recordRef:{...record}}]},{id:'consumer',name:'Consumer',ports:[{name:'value',direction:'input',type:'record',recordRef:{...record}}]},{id:'spare',name:'Spare',ports:[{name:'value',direction:'input',type:'record',recordRef:{...record}}]}]};
 return {schemaVersion:1,root:owner.id,definitions:[owner]};
}

test('exact record identity is black independently of a value producer or validation result',()=>{
 const document=recordFixture(),owner=document.definitions[0]!,layout=componentConnectionsLayout(owner,endpointOptions(document,owner));
 assert.ok(layout.arrows.every(arrow=>arrow.color==='#000000'&&!arrow.invalid));
 for(const endpoint of [{port:'unbound'},{child:'spare',port:'value'}]){const state=layout.portStates.get(connectionEndpointKey(endpoint,endpoint.child?'input':'output'))!;assert.deepEqual(state,{color:'#000000',connected:false,exactRecord:true});}
 const connected=layout.portStates.get(connectionEndpointKey({child:'consumer',port:'value'},'input'))!;assert.equal(connected.connected,true);assert.equal(connected.color,'#000000');
 owner.children[2]!.ports[0]!.recordRef!.digest='';
 const incomplete=componentConnectionsLayout(owner,endpointOptions(document,owner)).portStates.get(connectionEndpointKey({child:'spare',port:'value'},'input'))!;
 assert.equal(incomplete.exactRecord,false);assert.equal(incomplete.connected,false);assert.match(incomplete.invalid!,/incomplete/);assert.notEqual(incomplete.color,'#000000');
});

test('existing invalid wires stay inspectable and physically connected, with errors independent of creation occupancy',()=>{
 const document=recordFixture(),owner=document.definitions[0]!,producer=owner.children[0]!.ports[0]!;producer.type='string';delete producer.recordRef;
 const layout=componentConnectionsLayout(owner,endpointOptions(document,owner)),arrow=layout.arrows.find(item=>item.id==='connection:record-wire')!;
 assert.ok(arrow.path);assert.match(arrow.invalid!,/same value type and exact record identity/);assert.notEqual(arrow.color,'#000000');
 const target=layout.portStates.get(connectionEndpointKey(arrow.target,'input'))!;assert.equal(target.connected,true);assert.equal(target.exactRecord,true);assert.equal(target.color,'#000000');assert.match(target.invalid!,/same value type/);
 const inverse=recordFixture(),inverseOwner=inverse.definitions[0]!,receiver=inverseOwner.children[1]!.ports[0]!;receiver.type='string';delete receiver.recordRef;
 const inverseLayout=componentConnectionsLayout(inverseOwner,endpointOptions(inverse,inverseOwner)),inverseArrow=inverseLayout.arrows.find(item=>item.id==='connection:record-wire')!,scalarReceiver=inverseLayout.portStates.get(connectionEndpointKey(inverseArrow.target,'input'))!,recordSource=inverseLayout.portStates.get(connectionEndpointKey(inverseArrow.source,'output'))!;
 assert.ok(inverseArrow.path);assert.match(inverseArrow.invalid!,/same value type/);assert.equal(recordSource.color,'#000000');assert.equal(recordSource.exactRecord,true);
 assert.equal(scalarReceiver.connected,true);assert.equal(scalarReceiver.exactRecord,false);assert.notEqual(scalarReceiver.color,'#000000','an incompatible scalar receiver cannot inherit the exact-record identity colour');assert.match(scalarReceiver.invalid!,/same value type/);
 const valid=fixture(),validOwner=valid.definitions[0]!,validLayout=componentConnectionsLayout(validOwner,endpointOptions(valid,validOwner));assert.ok(validLayout.arrows.every(item=>!item.invalid),'an existing valid binding must not conflict with itself');
});

test('overlapping cards do not invent a route behind another card or silently remove the authored arrow',()=>{
 const document=fixture(),owner=document.definitions[0]!,layout=componentConnectionsLayout(owner,endpointOptions(document,owner),{positions:{'child:first':{x:200,y:52}}}),arrow=layout.arrows.find(item=>item.id==='binding:input:left')!;
 assert.equal(arrow.path,undefined);assert.match(arrow.invalid!,/Overlapping cards/);assert.ok(layout.arrows.some(item=>item.id===arrow.id));assert.equal(owner.ports[0]!.binding?.child,'first');
});
