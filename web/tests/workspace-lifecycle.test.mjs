import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript'),sfc=require('@vue/compiler-sfc');

// Mount the real App and both entry workbenches. Only browser/graph surfaces and
// storage/network boundaries are replaced; navigation and component lifetimes
// execute through Vue rather than source-text assertions.
function harness({deferSystemRecovery=false}={}) {
 const drafts=new Map(),calls=[];let configurationMounts=0,pendingSystems;
 const noop=vue.defineComponent({setup:()=>()=>null});
 const ribbon=vue.defineComponent({setup:(_, {slots})=>()=>vue.h('div',{},[slots.status?.(),slots.file?.(),slots.default?.()])});
 const navigation=vue.defineComponent({emits:['select'],setup:(_, {emit})=>()=>vue.h('nav',{},[['System','system-model'],['Definitions','component-context'],['Timing','application-flow']].map(([label,id])=>vue.h('button',{onClick:()=>emit('select',id)},label)))});
 const project={language:'1.0',entry:'main.lce',files:{'main.lce':'-- persisted source'}};
 const api=async(url,method,body)=>{
  calls.push({url,method,body});
  if(url==='/systems'&&pendingSystems)return pendingSystems.promise;
  if(url==='/configuration/compile')return {valid:true,sourceHash:'hash',artifacts:[],experiments:[],diagnostics:[],documents:[]};
  if(url==='/configuration/example')return structuredClone(project);
  if(url==='/runs'&&method==='POST')return {id:'run',modelHash:'test-model-hash',engineVersion:'test',seed:42,createdAt:'2026-11-17T00:00:00Z',project:body.project,metrics:{requests:1,completed:1,failed:0},verdicts:[],events:Array.from({length:50},(_,i)=>({sequence:i+1,timeMs:i,kind:'step',nodeId:'',requestId:'',attempt:1,message:''}))};
  if(url==='/health')return {status:'ok'};
  return [];
 };
 const make=(tag,text='')=>({tag,tagName:tag?.toUpperCase(),text,children:[],parent:null,props:{},style:{},value:'',listeners:{},addEventListener(name,fn){this.listeners[name]=fn},removeEventListener(){},getRootNode(){return {activeElement:null}},focus(){},get options(){return this.children.filter(n=>n.tag==='option')}});
 const document={addEventListener(){},removeEventListener(){},querySelector(){return null},querySelectorAll(){return []},documentElement:{}};
 Object.assign(globalThis,{window:{matchMedia:()=>({matches:false}),addEventListener(){},removeEventListener(){}},document,Document:class{},ShadowRoot:class{},localStorage:{getItem:()=>null,setItem(){}},requestAnimationFrame:()=>1,cancelAnimationFrame(){},confirm:()=>true});
 const cache=new Map();
 function load(file) {
  if(cache.has(file))return cache.get(file);
  let source=fs.readFileSync(file,'utf8');
  if(file.endsWith('.vue'))source=sfc.compileScript(sfc.parse(source,{filename:file}).descriptor,{id:'lifecycle',inlineTemplate:true}).content;
  const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;
  const module={exports:{}};cache.set(file,module.exports);
  const localRequire=id=>{
   if(id==='vue')return vue;
   if(id==='lucide-vue-next')return new Proxy({}, {get:()=>noop});
   if(id==='@vue-flow/core')return {VueFlow:noop,MarkerType:{ArrowClosed:'arrow'},useVueFlow:()=>({fitView:async()=>true,setViewport(){},zoomIn(){},zoomOut(){},viewport:vue.ref({x:0,y:0,zoom:1}),minZoom:vue.ref(.1),maxZoom:vue.ref(2),dimensions:vue.ref({width:100,height:100}),getNodes:vue.ref([])})};
   if(id.startsWith('@vue-flow/'))return {Background:noop,Controls:noop};
   if(id.endsWith('/api'))return {api,APIError:class extends Error{issues=[]}};
   if(id.endsWith('/draftStorage'))return {maintenanceReloading:false,namespaceDraftKey:key=>key};
   if(id.includes('useCanvasFocus'))return {useCanvasFocus:()=>({expanded:vue.ref(false),toggleExpand(){},restore(){},scheduleLayout(){}})};
   if(id.includes('useNotifications'))return {useActionFeedback(){}};
   if(id.includes('useWorkspaceDraft'))return {useWorkspaceDraft:(key,fields)=>{
    const status=vue.ref(key==='system'&&deferSystemRecovery?'loading':'saved');
    let resolve;const ready=status.value==='loading'?new Promise(r=>resolve=r):Promise.resolve();
    const record={fields,status,ready,message:vue.ref('ready'),updated:vue.ref(''),backups:vue.ref([]),unsaved:()=>false,flush:async()=>{},resolve(){status.value='saved';resolve?.()}};
    drafts.set(key,record);if(key==='configuration-project-v1')configurationMounts++;
    return record;
   }};
   if(id.endsWith('StudioNavigation.vue'))return {default:navigation};
   if(id.endsWith('StudioRibbon.vue'))return {default:ribbon};
   if(id.endsWith('ConfigurationCodeEditor.vue'))return {default:vue.defineComponent({props:['project','file'],emits:['change'],setup:(props,{emit,expose})=>{expose({reveal(){},definition(){},suggest(){}});return()=>vue.h('textarea',{'aria-label':'Configuration source',value:props.project.files[props.file],onInput:e=>emit('change',props.file,e.target.value)})}})};
   if(id.endsWith('.vue')&&!/(App|SystemWorkbench|ComponentDefinitionWorkbench|ConfigurationProjectEditor)\.vue$/.test(id))return {default:noop};
   if(id.startsWith('.')){let resolved=path.resolve(path.dirname(file),id);if(!path.extname(resolved))resolved+='.ts';return load(resolved)}
   return require(id);
  };
  new Function('require','module','exports',code)(localRequire,module,module.exports);cache.set(file,module.exports);return module.exports;
 }
 const renderer=vue.createRenderer({insertStaticContent:(content,parent,anchor)=>{const n=make('#static',content);n.parent=parent;const i=anchor?parent.children.indexOf(anchor):-1;if(i<0)parent.children.push(n);else parent.children.splice(i,0,n);return [n,n]},createElement:tag=>make(tag),createText:text=>make('#text',text),createComment:text=>make('#comment',text),setText:(n,text)=>n.text=text,setElementText:(n,text)=>{n.text=text;n.children=[]},patchProp:(n,k,o,v)=>{n.props[k]=v;if(k==='value')n.value=v},insert:(n,p,a)=>{if(n.parent){const i=n.parent.children.indexOf(n);if(i>=0)n.parent.children.splice(i,1)}n.parent=p;const i=a?p.children.indexOf(a):-1;if(i<0)p.children.push(n);else p.children.splice(i,0,n)},remove:n=>{if(n.parent)n.parent.children.splice(n.parent.children.indexOf(n),1)},parentNode:n=>n.parent,nextSibling:n=>n.parent?.children[n.parent.children.indexOf(n)+1]||null});
 const root=make('root'),app=renderer.createApp(load(path.resolve(import.meta.dirname,'../src/App.vue')).default);app.mount(root);
 const text=n=>n.text+n.children.map(text).join('');
 const nodes=()=>{const out=[];function visit(n){out.push(n);n.children.forEach(visit)}visit(root);return out};
 const visible=n=>{for(let p=n;p;p=p.parent)if(p.style.display==='none')return false;return true};
 const flush=async()=>{for(let i=0;i<35;i++){await Promise.resolve();await vue.nextTick()}};
 const button=label=>{const n=nodes().find(n=>n.tag==='button'&&visible(n)&&(text(n).trim()===label||n.props['aria-label']===label));assert.ok(n,`visible button ${label}`);return n};
 const click=async label=>{const n=button(label);assert.ok(!n.props.disabled);n.props.onClick?.({});await flush()};
 return {drafts,calls,nodes,text,visible,button,click,flush,get configurationMounts(){return configurationMounts},pendingSystems(){let resolve;const promise=new Promise(r=>resolve=r);pendingSystems={promise};return ()=>{pendingSystems=null;resolve([])}},unmount(){app.unmount()}};
}

test('system and definition configuration entrypoints retain one editor and one draft',async()=>{
 const h=harness();try{
  await h.flush();await h.click('Configuration language');
  assert.equal(h.configurationMounts,1);
  const source=h.nodes().find(n=>n.tag==='textarea');source.props.onInput({target:{value:'-- shared unsaved edit'}});await h.flush();
  await h.click('Return to system design');await h.click('Definitions');await h.click('Configuration language');
  assert.equal(h.configurationMounts,1,'switching entrypoint cannot create another draft writer');
  assert.equal(h.nodes().filter(n=>n.tag==='textarea').length,1);
  assert.equal(source.props.value,'-- shared unsaved edit','editor instance keeps unsaved source and navigation');
  await h.click('Return to component definition');await h.click('System');await h.click('Configuration language');
  assert.equal(h.configurationMounts,1);
  assert.equal(h.drafts.get('configuration-project-v1').fields.project.value.files['main.lce'],'-- shared unsaved edit');
 }finally{h.unmount()}
});

test('system editing remains inert during recovery and a pending catalog load',async()=>{
 const h=harness({deferSystemRecovery:true});try{
  await h.flush();const section=h.nodes().find(n=>n.props.class==='system-workbench');assert.equal(section.props.inert,true);
  assert.equal(h.calls.some(c=>c.url==='/systems'),false,'catalog actions wait for draft identity');
  const finish=h.pendingSystems();h.drafts.get('system').resolve();await h.flush();assert.equal(section.props.inert,true,'remote loading also blocks editing');
  finish();await h.flush();assert.equal(section.props.inert,false);
 }finally{h.unmount()}
});

test('timing replay disappears and stops when navigating to another workspace',async()=>{
 const h=harness();try{
  await h.flush();await h.click('Timing');await h.click('Run simulation');
  assert.ok(h.nodes().some(n=>n.props.class==='trace-panel'));
  const range=()=>h.nodes().find(n=>n.props['aria-label']==='Seek event replay');
  await h.click('Play replay');
  await h.click('System');
  assert.equal(h.nodes().some(n=>n.props.class==='trace-panel'),false,'timing evidence is not shown beside system evidence');
  await new Promise(r=>setTimeout(r,150));await h.click('Timing');
  assert.equal(range().props.value,-1,'hidden replay cannot keep advancing');
  assert.ok(h.button('Play replay'));
 }finally{h.unmount()}
});
