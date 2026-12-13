import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript'),sfc=require('@vue/compiler-sfc');
const copy=value=>JSON.parse(JSON.stringify(value));
const flow=()=>({entry:'start',nodes:[{id:'start',kind:'start',label:'Arrival'},{id:'decision',kind:'decision',label:'Route?'},{id:'waiting',kind:'wait',label:'Await response'}],edges:[{id:'begin',source:'start',target:'decision'},{id:'missing',source:'decision',target:'waiting',kind:'branch',label:'Assessment missing'}]});
const transpile=source=>ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;

// Mount the production setup with Vue's renderer. Replace only DOM/canvas-shell
// boundaries; restoration, prop feedback, exposed focus and emissions are real.
function harness(initialView,{showWalkthrough=true}={}){
 const descriptor=sfc.parse(fs.readFileSync(new URL('../src/components/ComponentFlowCanvas.vue',import.meta.url),'utf8')).descriptor;
 const source=sfc.compileScript(descriptor,{id:'flow-view-test'}).content;
 const helperModule={exports:{}};new Function('require','module','exports',transpile(fs.readFileSync(new URL('../src/componentFlow.ts',import.meta.url),'utf8')))(require,helperModule,helperModule.exports);
 const componentModule={exports:{}};new Function('require','module','exports',transpile(source))(id=>id==='vue'?vue:id.includes('componentFlow')?helperModule.exports:id.includes('useCanvasFocus')?{useCanvasFocus:()=>({expanded:vue.ref(false),toggleExpand(){}})}:{default:{render:()=>null}},componentModule,componentModule.exports);
 const Component=componentModule.exports.default;Component.render=()=>null;
 const previous={ResizeObserver:globalThis.ResizeObserver,requestAnimationFrame:globalThis.requestAnimationFrame,cancelAnimationFrame:globalThis.cancelAnimationFrame};
 let frame=0;const frames=new Map();
 globalThis.ResizeObserver=class{observe(){}disconnect(){}};
 globalThis.requestAnimationFrame=callback=>{frames.set(++frame,callback);return frame};globalThis.cancelAnimationFrame=id=>frames.delete(id);
 const currentFlow=vue.ref(flow()),children=vue.ref([]),readOnly=vue.ref(false),saved=vue.ref(copy(initialView||{})),events=[],operations=[],child=vue.ref();
 const renderer=vue.createRenderer({createComment:()=>({}),insert(){},remove(){},parentNode(){},nextSibling(){}});
 const app=renderer.createApp({setup:()=>()=>vue.h(Component,{ref:child,flow:currentFlow.value,children:children.value,readOnly:readOnly.value,viewState:saved.value,showWalkthrough,
  'onUpdate:viewState':state=>{events.push(copy(state));saved.value=copy(state)},
  'onUpdate:flow':value=>{operations.push({kind:'flow'});currentFlow.value=copy(value)},
  'onUpdate:positions':value=>operations.push({kind:'positions',value:copy(value)}),
  onCreateResponsibility:(nodeId,name)=>{operations.push({kind:'create',nodeId,name});const child={id:'owned-'+nodeId,name,ports:[]};children.value.push(child);currentFlow.value.nodes.find(node=>node.id===nodeId).childId=child.id},
  onRenameResponsibility:(childId,name)=>{operations.push({kind:'rename',childId,name});children.value.find(child=>child.id===childId).name=name},
  onImplementResponsibility:(childId,kind)=>operations.push({kind:'implement',childId,implementation:kind}),
 })});
 app.mount({});
 const host={clientWidth:640,clientHeight:450,scrollLeft:0,scrollTop:0,scrollTo({left,top}){this.scrollLeft=left;this.scrollTop=top}};
 const setup=child.value.$.setupState;setup.viewport=host;
 const flush=async()=>{for(let i=0;i<12;i++){await Promise.resolve();await vue.nextTick();const pending=[...frames.values()];frames.clear();pending.forEach(callback=>callback());}};
 return{setup,host,child:child.value,currentFlow,children,readOnly,saved,events,operations,flush,unmount(){app.unmount();Object.assign(globalThis,previous)}};
}

test('canvas remount restores selected edge, inspector and exact viewport without prop-feedback resets',async()=>{
 const initial={selection:{kind:'edge',id:'missing'},inspector:'edge',viewport:{zoom:.65,left:275,top:480}};
 const h=harness(initial);let saved;
 try{
  await h.flush();assert.equal(h.setup.selectedEdgeId,'missing');assert.equal(h.setup.panel,'edge');assert.equal(h.setup.edgeLabel,'Assessment missing');
  assert.equal(h.setup.zoom,.65);assert.equal(h.host.scrollLeft,275);assert.equal(h.host.scrollTop,480);
  const count=h.events.length;await h.flush();assert.equal(h.events.length,count,'parent echoes do not cause an emission loop');
  h.host.scrollLeft=321;h.host.scrollTop=654;h.unmount();saved=copy(h.saved.value);
 }catch(error){h.unmount();throw error;}
 const reopened=harness(saved);try{await reopened.flush();assert.equal(reopened.setup.selectedEdgeId,'missing');assert.equal(reopened.setup.panel,'edge');assert.equal(reopened.host.scrollLeft,321);assert.equal(reopened.host.scrollTop,654);}finally{reopened.unmount()}
});

test('exact diagnostic focus selects an existing item and walkthrough recovery is invalidated by flow edits',async()=>{
 const diagram=flow(),walk={steps:[{nodeId:'start'},{nodeId:'decision',viaEdgeId:'begin'},{nodeId:'waiting',viaEdgeId:'missing'}],waitAcknowledged:true};
 const h=harness({selection:{kind:'node',id:'waiting'},inspector:'node',viewport:{zoom:.5,left:80,top:200},flowStamp:JSON.stringify(diagram),walk},{showWalkthrough:false});
 try{
  await h.flush();assert.equal(h.setup.walk.steps.length,3);assert.equal(h.setup.walk.waitAcknowledged,true);
  assert.equal(await h.child.focus({kind:'edge',id:'missing'}),true);await h.flush();assert.equal(h.setup.selectedEdgeId,'missing');assert.equal(h.setup.panel,'edge');
  assert.equal(await h.child.focus({kind:'node',id:'absent'}),false);assert.equal(h.setup.selectedEdgeId,'missing');
  h.currentFlow.value.edges[1].label='A newly authored condition';await h.flush();assert.equal(h.setup.walk,null);assert.equal(h.saved.value.walk,undefined);assert.equal(h.setup.selectedEdgeId,'missing');
 }finally{h.unmount()}
});

test('a placed responsibility creates its owned boundary immediately and implementation choices carry their task kind',async()=>{
 const h=harness();try{
  await h.flush();h.setup.addAt('component',{x:450,y:500});await h.flush();
  const node=h.currentFlow.value.nodes.at(-1),child=h.children.value.find(child=>child.id===node.childId);
  assert.ok(child,'one placement already owns a responsibility; no second Create click is needed');
  assert.deepEqual(h.operations.slice(0,3).map(operation=>operation.kind),['flow','create','positions']);
  h.setup.nodeLabel='Process results';h.setup.saveNode();await h.flush();
  assert.equal(h.currentFlow.value.nodes.at(-1).label,'Process results');assert.equal(child.name,'Process results','the first name edit also names the newly created placeholder');
  h.setup.implementResponsibility('state');assert.deepEqual(h.operations.at(-1),{kind:'implement',childId:child.id,implementation:'state'});
  const count=h.operations.length;h.readOnly.value=true;await h.flush();h.setup.addAt('component',{x:600,y:500});h.setup.implementResponsibility('workflow');assert.equal(h.operations.length,count,'Viewer or review mode cannot place or implement responsibilities');
 }finally{h.unmount()}
});

test('a full owner rejects fresh responsibility placement before any semantic emission but permits calls to an owned occurrence',async()=>{
 const h=harness();try{
  await h.flush();h.children.value=Array.from({length:32},(_,i)=>({id:'existing-'+i,name:'Owned '+i,ports:[]}));await h.flush();
  const before=copy(h.currentFlow.value),count=h.operations.length;
  assert.equal(h.child.beginAdd('component'),false,'guided placement obeys the same owned-responsibility capacity');
  assert.equal(h.child.beginAdd('decision'),true);assert.equal(h.setup.tool,'decision','guided action arms an allowed placement without a DOM click');
  h.setup.addAt('component',{x:450,y:500});await h.flush();
  assert.deepEqual(h.currentFlow.value,before);assert.equal(h.operations.length,count,'no orphan node or partial owned child is emitted');assert.match(h.setup.error,/already owns 32 responsibilities/);
  h.setup.addAt('component',{x:450,y:500},undefined,'existing-0');await h.flush();
  assert.equal(h.currentFlow.value.nodes.at(-1).childId,'existing-0');assert.equal(h.children.value.length,32);assert.equal(h.operations.slice(count).some(operation=>operation.kind==='create'),false,'calling an owned occurrence does not allocate another child');
  h.readOnly.value=true;await h.flush();assert.equal(h.child.beginAdd('wait'),false);assert.equal(h.setup.tool,null,'read-only navigation cannot arm authoring');
 }finally{h.unmount()}
});
