import test from 'node:test';
import assert from 'node:assert/strict';
import { acknowledgeFlowWait, advanceFlowWalkthrough, componentFlowLayout, componentFlowNodeHeight, componentFlowNodeWidth, connectFlowNodes, flowLabelLines, flowWalkChoices, hasComponentImplementation, removeFlowNode, sanitizeComponentFlowViewState, sanitizeFlowPositions, startFlowWalkthrough, type FlowArrow, type ComponentFlowLayout } from '../src/componentFlow.ts';
import type { ComponentDesignFlow } from '../src/componentDesignTypes';

const example=():ComponentDesignFlow=>({entry:'start',nodes:[
  {id:'start',kind:'start',label:'Arrival'},
  {id:'screen',kind:'component',label:'Current assessment',childId:'screening'},
  {id:'decision',kind:'decision',label:'Assessment available?'},
  {id:'wait',kind:'wait',label:'Await assessment response'},
  {id:'routine',kind:'component',label:'Routine intake',childId:'intake'},
  {id:'emergency',kind:'component',label:'Emergency handoff',childId:'emergency'},
  {id:'end',kind:'end',label:'Receiving acceptance'},
],edges:[
  {id:'arrival',source:'start',target:'screen'},
  {id:'screened',source:'screen',target:'decision'},
  {id:'missing',source:'decision',target:'wait',kind:'branch',label:'Assessment not recorded'},
  {id:'routine',source:'decision',target:'routine',kind:'branch',label:'Routine route explicitly assessed'},
  {id:'emergency',source:'decision',target:'emergency',kind:'branch',label:'Emergency identified'},
  {id:'repeat',source:'wait',target:'screen',kind:'repeat',label:'Assessment response or reassessment'},
  {id:'interrupt',source:'wait',target:'emergency',kind:'interrupt',label:'Emergency now: bypass routine administration'},
  {id:'accepted',source:'emergency',target:'end'},
  {id:'complete',source:'routine',target:'end'},
]});

test('control-flow layout preserves explicit branches, joins and outside repeat/interrupt arrows without changing the design',()=>{
  const flow=example(),before=structuredClone(flow),layout=componentFlowLayout(flow);
  assert.deepEqual(flow,before);
  assert.equal(layout.arrows.length,flow.edges.length);
  const positions=Object.values(layout.positions);
  for(let i=0;i<positions.length;i++)for(let j=i+1;j<positions.length;j++){
    const a=positions[i],b=positions[j];
    assert.ok(Math.abs(a.x-b.x)>=componentFlowNodeWidth||Math.abs(a.y-b.y)>=componentFlowNodeHeight,'node cards do not overlap');
  }
  const start=layout.positions.start,screen=layout.positions.screen;
  assert.ok(screen.y>start.y);
  assert.match(layout.arrows.find(arrow=>arrow.edge.id==='arrival')!.path,new RegExp(`^M ${start.x+componentFlowNodeWidth/2} ${start.y+componentFlowNodeHeight} `),'arrow starts at the source boundary');
  const repeat=layout.arrows.find(arrow=>arrow.edge.id==='repeat')!;
  assert.equal(repeat.kind,'repeat');assert.match(repeat.path,new RegExp(`H ${screen.x+componentFlowNodeWidth}$`),'return arrow ends at the target boundary');
  assert.deepEqual(layout.arrows.find(arrow=>arrow.edge.id==='missing')!.labelLines,['Assessment not recorded']);
  for(const arrow of layout.arrows)assert.ok(arrow.labelX>=0&&arrow.labelX<=layout.width,'condition labels are within the view box');
  assert.deepEqual(componentFlowLayout(flow),layout,'layout is deterministic');
});

test('walkthrough never chooses a branch or advances a wait implicitly and records repeated visits separately',()=>{
  const flow=example(),before=structuredClone(flow);
  let walk=startFlowWalkthrough(flow);
  assert.deepEqual(walk.steps,[{nodeId:'start'}]);
  walk=advanceFlowWalkthrough(flow,walk,'arrival');walk=advanceFlowWalkthrough(flow,walk,'screened');
  assert.deepEqual(flowWalkChoices(flow,walk).map(edge=>edge.id),['missing','routine','emergency']);
  assert.throws(()=>advanceFlowWalkthrough(flow,walk,'repeat'),/outgoing arrow/);
  walk=advanceFlowWalkthrough(flow,walk,'missing');
  assert.throws(()=>advanceFlowWalkthrough(flow,walk,'repeat'),/Acknowledge this wait/);
  const waiting=structuredClone(walk);
  walk=acknowledgeFlowWait(flow,walk);walk=advanceFlowWalkthrough(flow,walk,'repeat');
  assert.deepEqual(walk.steps.map(step=>step.nodeId),['start','screen','decision','wait','screen']);
  assert.equal(walk.steps.at(-1)?.viaEdgeId,'repeat');assert.equal(walk.waitAcknowledged,false);
  assert.equal(waiting.waitAcknowledged,false,'acknowledgement is immutable');assert.deepEqual(flow,before);
});

test('explicit emergency interrupts can leave a wait without pretending its response arrived',()=>{
  const flow=example();let walk=startFlowWalkthrough(flow);
  for(const edge of ['arrival','screened','missing','interrupt','accepted'])walk=advanceFlowWalkthrough(flow,walk,edge);
  assert.equal(walk.steps.at(-2)?.viaEdgeId,'interrupt');assert.equal(walk.waitAcknowledged,false);
  assert.deepEqual(flowWalkChoices(flow,walk),[]);assert.throws(()=>advanceFlowWalkthrough(flow,walk,'complete'),/outgoing/);
  assert.throws(()=>acknowledgeFlowWait(flow,walk),/not a wait/);
});

test('removing a flow node removes its arrows and entry without changing child occurrence or other model objects',()=>{
  const flow=example(),before=structuredClone(flow),removed=removeFlowNode(flow,'start');
  assert.equal(removed.entry,'');assert.equal(removed.nodes.length,flow.nodes.length-1);assert.ok(!removed.edges.some(edge=>edge.source==='start'||edge.target==='start'));
  assert.equal(removed.nodes.find(node=>node.id==='screen')?.childId,'screening');assert.deepEqual(flow,before);
  removed.nodes[0].label='Changed copy';assert.equal(flow.nodes[1].label,'Current assessment');
  assert.throws(()=>startFlowWalkthrough(removed),/entry step/);
});

test('cyclic and incomplete flow drafts still lay out without inventing valid endpoints',()=>{
  const flow:ComponentDesignFlow={entry:'missing',nodes:[{id:'a',kind:'wait',label:'Await response'},{id:'b',kind:'decision',label:'Retry?'}],edges:[{id:'a-b',source:'a',target:'b'},{id:'b-a',source:'b',target:'a'},{id:'missing',source:'b',target:'absent'}]};
  const layout=componentFlowLayout(flow);assert.equal(layout.arrows.length,2);assert.equal(Object.keys(layout.positions).length,2);
  assert.ok(layout.arrows.every(arrow=>!arrow.path.includes('NaN')));
  assert.deepEqual(flowLabelLines('Emergency now: bypass routine administration',20),['Emergency now:','bypass routine','administration']);
  assert.deepEqual(componentFlowLayout({entry:'',nodes:[],edges:[]}).positions,{});
});

test('saved canvas positions change only geometry and tolerate stale or malformed editor metadata',()=>{
  const flow=example(),before=structuredClone(flow),positions={screen:{x:910,y:420},wait:{x:NaN,y:40},missing:{x:1,y:2},routine:null};
  const clean=sanitizeFlowPositions(flow,positions);
  assert.deepEqual(clean,{screen:{x:910,y:420}});
  assert.deepEqual(sanitizeFlowPositions(flow,null),{});assert.deepEqual(sanitizeFlowPositions(flow,[]),{});
  const layout=componentFlowLayout(flow,clean);
  assert.equal(layout.positions.screen.x,910);assert.equal(layout.positions.screen.y,420);
  assert.ok(layout.width>1154&&layout.height>536);assert.ok(layout.arrows.every(arrow=>!arrow.path.includes('NaN')));
  assert.deepEqual(flow,before,'layout is independent of control semantics');
  assert.deepEqual(positions.screen,{x:910,y:420},'metadata is not mutated');
});

test('handle connections preserve explicit node identity and infer only structural arrow kinds',()=>{
  const flow=example(),before=structuredClone(flow);
  const connected=connectFlowNodes(flow,'decision','wait','new-branch');
  assert.deepEqual(connected.edges.at(-1),{id:'new-branch',source:'decision',target:'wait',kind:'branch'});
  assert.equal(connected.edges.at(-1)?.label,undefined,'a connector gesture does not invent its condition');
  assert.equal(connectFlowNodes(flow,'wait','wait','self').edges.at(-1)?.kind,'repeat');
  assert.equal(connectFlowNodes(flow,'screen','routine','normal').edges.at(-1)?.kind,'sequence');
  assert.throws(()=>connectFlowNodes(flow,'end','wait','invalid'),/end step/);
  assert.throws(()=>connectFlowNodes(flow,'wait','start','invalid'),/start step/);
  assert.throws(()=>connectFlowNodes(flow,'missing','wait','invalid'),/existing flow steps/);
  connected.nodes[0].label='Other copy';assert.deepEqual(flow,before);
});

test('manual arrows enter visible handles and avoid card interiors for same-row, reversed, loop and obstructed paths',()=>{
  const scenarios=[
    {name:'same row',source:{x:80,y:200},target:{x:500,y:200},obstacle:{x:1100,y:600}},
    {name:'reversed',source:{x:600,y:500},target:{x:100,y:100},obstacle:{x:400,y:300}},
    {name:'intervening card',source:{x:100,y:100},target:{x:100,y:700},obstacle:{x:100,y:400}},
    {name:'same-row intervening card',source:{x:80,y:200},target:{x:800,y:200},obstacle:{x:450,y:200}},
    {name:'loop near canvas origin',source:{x:16,y:16},target:{x:16,y:16},obstacle:{x:500,y:400},self:true},
  ];
  for(const scenario of scenarios){
    const flow:ComponentDesignFlow={entry:'source',nodes:[{id:'source',kind:'component',label:'Source'},{id:'target',kind:'wait',label:'Target'},{id:'obstacle',kind:'component',label:'Intervening step'}],edges:[{id:'route',source:'source',target:scenario.self?'source':'target',kind:scenario.self?'repeat':'branch',label:'A deliberately long route condition that must remain inside the canvas bounds'}]};
    const metadata={source:scenario.source,target:scenario.self?{x:900,y:500}:scenario.target,obstacle:scenario.obstacle};
    const original=structuredClone({flow,metadata}),layout=componentFlowLayout(flow,metadata),arrow=layout.arrows[0];
    assert.match(arrow.path,/^M [-\d.]+ [-\d.]+ L /,scenario.name+' uses the manual orthogonal route');
    const values=arrow.path.match(/-?\d+(?:\.\d+)?/g)!.map(Number),points=Array.from({length:values.length/2},(_,i)=>({x:values[i*2],y:values[i*2+1]}));
    const from=layout.positions.source,to=layout.positions[scenario.self?'source':'target'];
    assert.deepEqual(points[0],{x:from.x+componentFlowNodeWidth/2,y:from.y+componentFlowNodeHeight},scenario.name+' starts at the bottom output');
    assert.deepEqual(points.at(-1),{x:to.x+componentFlowNodeWidth/2,y:to.y},scenario.name+' enters the top input');
    for(let i=1;i<points.length;i++){
      const a=points[i-1],b=points[i];assert.ok(a.x===b.x||a.y===b.y,'segments remain orthogonal');
      for(const position of Object.values(layout.positions)){
        const left=position.x,right=left+componentFlowNodeWidth,top=position.y,bottom=top+componentFlowNodeHeight;
        const crossing=a.x===b.x?a.x>left&&a.x<right&&Math.max(a.y,b.y)>top&&Math.min(a.y,b.y)<bottom
          :a.y>top&&a.y<bottom&&Math.max(a.x,b.x)>left&&Math.min(a.x,b.x)<right;
        assert.equal(crossing,false,scenario.name+' does not cut through a node rectangle');
      }
    }
    const badgeWidth=Math.max(56,...arrow.labelLines.map(line=>Array.from(line).length*6.5+18)),badgeHeight=arrow.labelLines.length*16+8;
    assert.ok(arrow.labelX-badgeWidth/2>=0&&arrow.labelY-14>=0,scenario.name+' badge is not clipped at the origin');
    assert.ok(arrow.labelX+badgeWidth/2<=layout.width&&arrow.labelY-14+badgeHeight<=layout.height,scenario.name+' canvas includes the badge extent');
    assert.ok(points.every(point=>point.x>=0&&point.y>=0&&point.x<=layout.width&&point.y<=layout.height),scenario.name+' canvas includes every route segment');
    assert.deepEqual(componentFlowLayout(flow,metadata),layout,'manual routing is deterministic');
    assert.deepEqual({flow,metadata},original,'routing changes neither model semantics nor saved coordinates');
  }
});

test('automatic arrows retain their original geometry when no endpoint has saved coordinates',()=>{
  const flow:ComponentDesignFlow={entry:'a',nodes:[{id:'a',kind:'component',label:'First'},{id:'b',kind:'wait',label:'Second'}],edges:[{id:'next',source:'a',target:'b'},{id:'again',source:'b',target:'a',kind:'repeat'}]};
  const layout=componentFlowLayout(flow);
  assert.equal(layout.arrows[0].path,'M 232 170 V 226 H 232 V 282');
  assert.equal(layout.arrows[1].path,'M 354 340 H 408 V 112 H 354');
  assert.deepEqual(componentFlowLayout(flow,{a:{x:NaN,y:1},missing:{x:100,y:100}}),layout);
});

test('manual route conditions sharing a segment remain separate without changing their paths',()=>{
  const flow:ComponentDesignFlow={entry:'decision',nodes:[{id:'decision',kind:'decision',label:'Review outcome'},{id:'waiting',kind:'wait',label:'Await more information'}],edges:[
    {id:'needs',source:'decision',target:'waiting',kind:'branch',label:'Needs more information'},
    {id:'response',source:'decision',target:'waiting',kind:'repeat',label:'Response supplied'},
  ]};
  const positions={decision:{x:80,y:200},waiting:{x:700,y:200}},before=structuredClone({flow,positions}),layout=componentFlowLayout(flow,positions);
  const [first,second]=layout.arrows;
  assert.equal(first.path,second.path,'the shared route is not altered to separate its badges');
  const rect=(arrow:typeof first)=>{const width=Math.max(56,...arrow.labelLines.map(line=>Array.from(line).length*6.5+18));return{left:arrow.labelX-width/2,right:arrow.labelX+width/2,top:arrow.labelY-14,bottom:arrow.labelY-14+arrow.labelLines.length*16+8};};
  const a=rect(first),b=rect(second);
  assert.ok(a.right<=b.left||b.right<=a.left||a.bottom<=b.top||b.bottom<=a.top,'both condition badges remain visible');
  for(const badge of [a,b])assert.ok(badge.left>=0&&badge.top>=0&&badge.right<=layout.width&&badge.bottom<=layout.height);
  assert.equal(first.path,componentFlowLayout({...flow,edges:[flow.edges[0]]},positions).arrows[0].path);
  assert.equal(second.path,componentFlowLayout({...flow,edges:[flow.edges[1]]},positions).arrows[0].path);
  assert.deepEqual({flow,positions},before);
});

test('canvas view recovery keeps valid selection and viewport independently of semantic content',()=>{
  const flow=example(),before=structuredClone(flow),value={selection:{kind:'edge',id:'missing'},inspector:'edge',viewport:{zoom:.7,left:340.5,top:910.25}};
  const state=sanitizeComponentFlowViewState(flow,value);
  assert.deepEqual(state,value);assert.notEqual(state.selection,value.selection);assert.notEqual(state.viewport,value.viewport);
  assert.deepEqual(sanitizeComponentFlowViewState(flow,{selection:{kind:'node',id:'deleted'},inspector:'node',viewport:{zoom:9,left:-10,top:Infinity}}),{});
  assert.deepEqual(sanitizeComponentFlowViewState(flow,{selection:{kind:'node',id:'screen'},inspector:'edge',viewport:{zoom:9,left:-10,top:200000}}),{selection:{kind:'node',id:'screen'},viewport:{zoom:1.7,left:0,top:100000}});
  for(const malformed of [null,[],true,'view state'])assert.deepEqual(sanitizeComponentFlowViewState(flow,malformed),{});
  assert.deepEqual(flow,before);
});

test('walkthrough recovery resumes only exact unchanged flows with a complete bounded chain of existing arrows',()=>{
  const flow=example();let walk=startFlowWalkthrough(flow);
  for(const id of ['arrival','screened','missing'])walk=advanceFlowWalkthrough(flow,walk,id);
  walk=acknowledgeFlowWait(flow,walk);
  const state={selection:{kind:'node',id:'wait'},inspector:'node',viewport:{zoom:.5,left:100,top:200},flowStamp:JSON.stringify(flow),walk};
  const restored=sanitizeComponentFlowViewState(flow,state);assert.deepEqual(restored.walk,walk);assert.notEqual(restored.walk,walk);assert.notEqual(restored.walk!.steps,walk.steps);
  const changed=structuredClone(flow);changed.edges.find(edge=>edge.id==='missing')!.label='Changed condition';
  assert.equal(sanitizeComponentFlowViewState(changed,state).walk,undefined);assert.deepEqual(sanitizeComponentFlowViewState(changed,state).selection,state.selection,'a stale walk does not erase navigation');
  const invalidWalks=[
    {steps:[],waitAcknowledged:false},
    {steps:[{nodeId:'deleted'}],waitAcknowledged:false},
    {steps:[{nodeId:'screen'}],waitAcknowledged:false},
    {steps:[{nodeId:'start'},{nodeId:'wait',viaEdgeId:'missing'}],waitAcknowledged:false},
    {steps:[{nodeId:'start'},{nodeId:'screen',viaEdgeId:'absent'}],waitAcknowledged:false},
    {steps:Array.from({length:257},()=>({nodeId:'start'})),waitAcknowledged:false},
  ];
  for(const invalid of invalidWalks)assert.equal(sanitizeComponentFlowViewState(flow,{flowStamp:JSON.stringify(flow),walk:invalid}).walk,undefined);
  assert.equal(sanitizeComponentFlowViewState(flow,{flowStamp:JSON.stringify(flow),walk:{steps:[{nodeId:'start'}],waitAcknowledged:true}}).walk!.waitAcknowledged,false,'only a current wait can be acknowledged');
});

test('linked empty definitions remain distinguishable from implementations that have been started',()=>{
  assert.equal(hasComponentImplementation({id:'empty',flow:{nodes:[]},children:[],aspects:[]}),false);
  assert.equal(hasComponentImplementation({id:'planned',flow:{nodes:[{id:'start'}]},children:[],aspects:[]}),true);
  assert.equal(hasComponentImplementation({id:'owner',children:[{id:'child'}],aspects:[]}),true);
  assert.equal(hasComponentImplementation({id:'calculation',children:[],aspects:[{kind:'component'}]}),true);
  assert.equal(hasComponentImplementation({id:'known-empty',hasImplementation:false}),false);
  assert.equal(hasComponentImplementation(undefined),false);
});

function vertices(path:string){
  let x=0,y=0;return [...path.matchAll(/([MLHV])\s*([^MLHV]+)/g)].map(([,command,values])=>{
    const numbers=values.trim().split(/\s+/).map(Number);
    if(command==='M'||command==='L'){x=numbers[0];y=numbers[1];}else if(command==='H')x=numbers[0];else y=numbers[0];return{x,y};
  });
}
const near=(a:number,b:number)=>Math.abs(a-b)<1e-6;
function assertAttached(layout:ComponentFlowLayout,arrow:FlowArrow){
  const route=vertices(arrow.path),anchor={x:arrow.labelAnchorX,y:arrow.labelAnchorY};
  const total=route.slice(1).reduce((length,p,i)=>length+Math.hypot(p.x-route[i].x,p.y-route[i].y),0);
  let before=0,atMidpoint=false;
  for(let i=1;i<route.length;i++){
    const a=route[i-1],b=route[i],length=Math.hypot(b.x-a.x,b.y-a.y),distance=Math.hypot(anchor.x-a.x,anchor.y-a.y);
    if(near(distance+Math.hypot(anchor.x-b.x,anchor.y-b.y),length)&&near(before+distance,total/2))atMidpoint=true;
    before+=length;
  }
  assert.ok(atMidpoint,'the attachment is the actual arc-length midpoint of its own connector');
  const box={left:arrow.labelX-arrow.labelWidth/2,right:arrow.labelX+arrow.labelWidth/2,top:arrow.labelY-14,bottom:arrow.labelY-14+arrow.labelHeight};
  assert.ok(box.left>=0&&box.top>=0&&box.right<=layout.width&&box.bottom<=layout.height,'the complete badge stays inside SVG bounds');
  if(arrow.labelLeaderPath){
    const leader=vertices(arrow.labelLeaderPath),end=leader.at(-1)!;
    assert.deepEqual(leader[0],anchor,'the leader begins on the labelled connector');
    assert.ok(end.x>=box.left-1e-6&&end.x<=box.right+1e-6&&end.y>=box.top-1e-6&&end.y<=box.bottom+1e-6,'leader reaches its own badge');
    assert.ok(near(end.x,box.left)||near(end.x,box.right)||near(end.y,box.top)||near(end.y,box.bottom),'leader terminates on the badge border');
    for(const point of leader)assert.ok(point.x>=0&&point.y>=0&&point.x<=layout.width&&point.y<=layout.height,'leader is not clipped');
  }else assert.ok(anchor.x>=box.left&&anchor.x<=box.right&&anchor.y>=box.top&&anchor.y<=box.bottom,'an offset badge needs an explicit connecting leader');
  return box;
}

test('condition labels follow source and target motion and remain attached after an obstacle reroutes the connector',()=>{
  const flow:ComponentDesignFlow={entry:'a',nodes:[{id:'a',kind:'decision',label:'Route?'},{id:'b',kind:'wait',label:'Await response'},{id:'obstacle',kind:'component',label:'Other responsibility'}],edges:[{id:'choice',source:'a',target:'b',kind:'branch',label:'Assessment is pending'}]};
  const base={a:{x:100,y:100},b:{x:600,y:500},obstacle:{x:1200,y:800}},original=structuredClone({flow,base});
  const first=componentFlowLayout(flow,base),initial=first.arrows[0];assertAttached(first,initial);
  const source=componentFlowLayout(flow,{...base,a:{x:140,y:130}}),sourceArrow=source.arrows[0];assertAttached(source,sourceArrow);
  assert.ok(near(sourceArrow.labelAnchorX-initial.labelAnchorX,20)&&near(sourceArrow.labelAnchorY-initial.labelAnchorY,15));
  assert.ok(near(sourceArrow.labelX-initial.labelX,20)&&near(sourceArrow.labelY-initial.labelY,15),'a small source drag carries its nearby label with the route');
  const target=componentFlowLayout(flow,{...base,b:{x:660,y:540}}),targetArrow=target.arrows[0];assertAttached(target,targetArrow);
  assert.ok(near(targetArrow.labelAnchorX-initial.labelAnchorX,30)&&near(targetArrow.labelAnchorY-initial.labelAnchorY,20));
  const obstructed=componentFlowLayout(flow,{...base,obstacle:{x:400,y:260}});assert.notEqual(obstructed.arrows[0].path,initial.path);assertAttached(obstructed,obstructed.arrows[0]);
  const unrelated=componentFlowLayout(flow,{...base,obstacle:{x:2400,y:1800}});assert.equal(unrelated.arrows[0].path,initial.path);assert.equal(unrelated.arrows[0].labelX,initial.labelX);assert.equal(unrelated.arrows[0].labelY,initial.labelY,'a remote card does not drag a clear nearby badge away');
  assert.deepEqual({flow,base},original,'presentation never rewrites flow semantics or saved positions');
});

test('labels do not jump to a different longest segment during a small drag',()=>{
  const flow:ComponentDesignFlow={entry:'a',nodes:[{id:'a',kind:'decision',label:'Route?'},{id:'b',kind:'wait',label:'Respond'}],edges:[{id:'choice',source:'a',target:'b',kind:'branch',label:'A response is required'}]};
  const before=componentFlowLayout(flow,{a:{x:100,y:100},b:{x:600,y:1214}}),after=componentFlowLayout(flow,{a:{x:100,y:100},b:{x:600,y:1218}});
  assertAttached(before,before.arrows[0]);assertAttached(after,after.arrows[0]);
  assert.equal(after.arrows[0].labelX,before.arrows[0].labelX);assert.equal(after.arrows[0].labelY-before.arrows[0].labelY,2,'crossing a longest-segment tie moves the label continuously with the midpoint');
});

test('long and shared-route conditions stay bounded, separate and explicitly attached in manual and automatic layouts',()=>{
  const flow:ComponentDesignFlow={entry:'a',nodes:[{id:'a',kind:'decision',label:'Choose'},{id:'b',kind:'wait',label:'Respond'}],edges:Array.from({length:32},(_,i)=>({id:'route'+i,source:'a',target:'b',kind:i%2?'repeat':'branch',label:(i+': '+(i%2?'W'.repeat(180):'A long clinical assessment condition with an explicit governed response '.repeat(3))).slice(0,200)}))};
  for(const saved of [{a:{x:16,y:16},b:{x:16,y:200}},undefined]){
    const layout=componentFlowLayout(flow,saved),boxes=layout.arrows.map(arrow=>assertAttached(layout,arrow));
    for(let i=0;i<boxes.length;i++)for(let j=i+1;j<boxes.length;j++){const a=boxes[i],b=boxes[j];assert.ok(a.right<=b.left||b.right<=a.left||a.bottom<=b.top||b.bottom<=a.top,'dense labels do not hide one another');}
    assert.deepEqual(componentFlowLayout(flow,saved),layout,'crowded placement remains deterministic');
  }
});
