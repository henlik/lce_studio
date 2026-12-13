import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript'),sfc=require('@vue/compiler-sfc');
const clone=value=>JSON.parse(JSON.stringify(value));

function fixture(){
 const input=name=>({name,direction:'input',type:'integer'}),output=name=>({name,direction:'output',type:'integer'});
 const owner={id:'test.owner',name:'Owned composition',version:'1.0.0',description:'',ports:[{...input('left'),binding:{child:'a',interface:'inputs',port:'value'}},{...output('result'),binding:{child:'b',interface:'outputs',port:'result'}}],aspects:[],children:['a','b','c'].map(id=>({id,name:'Part '+id,ports:[input('value'),output('result')]})),connections:[{id:'next',source:{child:'a',interface:'outputs',port:'result'},target:{child:'b',interface:'inputs',port:'value'}}],editor:{otherMetadata:{kept:true}}};
 return {schemaVersion:1,root:owner.id,definitions:[owner]};
}

function harness({readOnly=false,positions={},routes={},document=fixture()}={}){
 const previous=Object.fromEntries(['document','ResizeObserver','DOMPoint','requestAnimationFrame','cancelAnimationFrame'].map(key=>[key,globalThis[key]]));
 const frames=new Map();let frameId=0,hit=null;
 class Point{constructor(x=0,y=0){this.x=x;this.y=y;}matrixTransform(matrix){return{x:this.x*matrix.a+matrix.e,y:this.y*matrix.d+matrix.f};}}
 class Element{
  constructor(tag,text=''){this.__v_skip=true;this.tag=tag;this.text=text;this.children=[];this.parent=null;this.props={};this.clientWidth=900;this.clientHeight=540;this.scrollLeft=0;this.scrollTop=0;this.captures=new Set();}
  matches(selector){return selector.split(',').some(part=>{part=part.trim();if(part.startsWith('[')){const match=/^\[([^=\]]+)(?:=["']?([^"'\]]+)["']?)?\]$/.exec(part);return !!match&&Object.hasOwn(this.props,match[1])&&(match[2]===undefined||String(this.props[match[1]])===match[2]);}if(part.startsWith('.'))return String(this.props.class||'').split(/\s+/).includes(part.slice(1));return this.tag===part;});}
  closest(selector){for(let node=this;node;node=node.parent)if(node.matches(selector))return node;return null;}
  getAttribute(name){return this.props[name]===undefined?null:String(this.props[name]);}
  getScreenCTM(){return{inverse:()=>({a:2,d:2,e:0,f:0})};}
  setPointerCapture(id){this.captures.add(id);}hasPointerCapture(id){return this.captures.has(id);}releasePointerCapture(id){this.captures.delete(id);}
  scrollTo(value){this.scrollLeft=value.left||0;this.scrollTop=value.top||0;}focus(){}addEventListener(){}removeEventListener(){}
 }
 Object.assign(globalThis,{document:{elementFromPoint:()=>hit},ResizeObserver:class{observe(){}disconnect(){}},DOMPoint:Point,requestAnimationFrame:fn=>{const id=++frameId;frames.set(id,fn);return id;},cancelAnimationFrame:id=>frames.delete(id)});
 const noSurface=vue.defineComponent({setup:()=>()=>null}),inspector=vue.defineComponent({props:['title'],emits:['close'],setup:(props,{slots,emit})=>()=>vue.h('aside',{'aria-label':props.title},[vue.h('button',{onClick:()=>emit('close')},'Close canvas settings'),slots.default?.()])});
 const cache=new Map();
 function load(file){
  if(cache.has(file))return cache.get(file);
  let source=fs.readFileSync(file,'utf8');if(file.endsWith('.vue'))source=sfc.compileScript(sfc.parse(source,{filename:file}).descriptor,{id:'wiring-mounted',inlineTemplate:true}).content;
  const module={exports:{}};cache.set(file,module.exports);
  const localRequire=id=>{
   if(id==='vue')return vue;
   if(id.endsWith('CanvasControls.vue'))return{default:noSurface};
   if(id.endsWith('CanvasInspector.vue'))return{default:inspector};
   if(id.includes('useCanvasFocus'))return{useCanvasFocus:()=>({expanded:vue.ref(false),toggleExpand(){}})};
   if(id.startsWith('.')){let resolved=path.resolve(path.dirname(file),id);if(!path.extname(resolved))resolved+='.ts';return load(resolved);}
   return require(id);
  };
  const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;
  new Function('require','module','exports',code)(localRequire,module,module.exports);cache.set(file,module.exports);return module.exports;
 }
 const rootPath=path.resolve(new URL('../src/',import.meta.url).pathname),component=load(path.join(rootPath,'components/ComponentConnectionsCanvas.vue')).default;
 const {endpointOptions}=load(path.join(rootPath,'componentDesignTypes.ts'));
 const state={owner:vue.ref(document.definitions[0]),readOnly:vue.ref(readOnly),positions:vue.ref(clone(positions)),routes:vue.ref(clone(routes))},events={positions:[],routes:[],connect:[],bind:[],select:[],aspect:[],view:[]};
 const root=vue.defineComponent({setup:()=>()=>vue.h(component,{owner:state.owner.value,definitions:document.definitions,options:endpointOptions({...document,definitions:[state.owner.value]},state.owner.value),positions:state.positions.value,routes:state.routes.value,readOnly:state.readOnly.value,viewState:{zoom:.5},'onUpdate:positions':value=>{events.positions.push(clone(value));state.positions.value=value;},'onUpdate:routes':value=>{events.routes.push(clone(value));state.routes.value=value;},'onUpdate:viewState':value=>events.view.push(value),onConnect:(...value)=>events.connect.push(value),onBindOutput:(...value)=>events.bind.push(value),onSelectChild:value=>events.select.push(value),onSelectAspect:value=>events.aspect.push(value)})});
 const renderer=vue.createRenderer({createElement:tag=>new Element(tag),createText:text=>new Element('#text',text),createComment:text=>new Element('#comment',text),setText:(node,text)=>node.text=text,setElementText:(node,text)=>{node.text=text;node.children=[];},patchProp:(node,key,old,value)=>node.props[key]=value,insert:(node,parent,anchor)=>{if(node.parent){const at=node.parent.children.indexOf(node);if(at>=0)node.parent.children.splice(at,1);}node.parent=parent;const index=anchor?parent.children.indexOf(anchor):-1;if(index<0)parent.children.push(node);else parent.children.splice(index,0,node);},remove:node=>{if(node.parent)node.parent.children=node.parent.children.filter(item=>item!==node);},parentNode:node=>node.parent,nextSibling:node=>node.parent?.children[node.parent.children.indexOf(node)+1]||null,insertStaticContent:(content,parent,anchor)=>{const node=new Element('#static',content);node.parent=parent;const index=anchor?parent.children.indexOf(anchor):-1;if(index<0)parent.children.push(node);else parent.children.splice(index,0,node);return[node,node];}});
 const host=new Element('host'),app=renderer.createApp(root);app.mount(host);
 const all=predicate=>{const result=[];function walk(node){if(predicate(node))result.push(node);node.children.forEach(walk);}walk(host);return result;};
 const text=node=>node.text+node.children.map(text).join('');
 function get(attribute,value){const nodes=all(node=>Object.hasOwn(node.props,attribute)&&(value===undefined||String(node.props[attribute])===String(value)));assert.equal(nodes.length,1,attribute+'='+value);return nodes[0];}
 function fire(node,type,values={}){const event={button:0,pointerId:1,clientX:0,clientY:0,target:node,currentTarget:node,preventDefault(){},stopPropagation(){},stopImmediatePropagation(){},...values};const handler=node.props['on'+type[0].toUpperCase()+type.slice(1)];if(Array.isArray(handler))handler.forEach(fn=>fn(event));else handler?.(event);return event;}
 async function flush(){for(let pass=0;pass<5;pass++){await Promise.resolve();await vue.nextTick();const current=[...frames.values()];frames.clear();current.forEach(fn=>fn(0));}}
 const svg=()=>all(node=>node.tag==='svg')[0],button=label=>{const result=all(node=>node.tag==='button'&&text(node)===label);assert.equal(result.length,1,label);return result[0];};
 let closed=false;
 return{state,events,get,all,text,fire,flush,svg,button,setHit:node=>hit=node,document,unmount(){if(!closed){app.unmount();closed=true;}Object.assign(globalThis,previous);}};
}

function dragCard(h,id='child:a',delta={x:20,y:15}){
 const card=h.get('data-connection-card',id),header=h.get('data-connection-drag',id),start={clientX:250,clientY:45};
 h.fire(card,'pointerdown',{...start,target:header});h.fire(h.svg(),'pointermove',{clientX:start.clientX+delta.x,clientY:start.clientY+delta.y});
 return{card,end:{clientX:start.clientX+delta.x,clientY:start.clientY+delta.y}};
}
async function selectWire(h,id='binding:input:left'){h.fire(h.get('data-connection-arrow',id),'keydown',{key:'Enter'});await h.flush();}

test('real card drag uses SVG coordinates, previews connected geometry and commits layout only on release',async()=>{
 const h=harness(),before=clone(h.document);try{
  await h.flush();const oldPath=h.get('data-connection-arrow','binding:input:left').children.find(node=>node.props.class==='wire-visible').props.d;
  const {card,end}=dragCard(h);await h.flush();assert.equal(card.props.transform,'translate(448 82)');assert.equal(h.events.positions.length,0,'preview must not persist every pointer move');
  assert.notEqual(h.get('data-connection-arrow','binding:input:left').children.find(node=>node.props.class==='wire-visible').props.d,oldPath);
  h.setHit(h.get('data-connection-target',JSON.stringify({child:'c',interface:'inputs',port:'value'})));h.fire(h.svg(),'pointerup',end);await h.flush();h.fire(card,'click');
  assert.deepEqual(h.state.positions.value['child:a'],{x:448,y:82});assert.equal(h.events.positions.length,1);assert.equal(h.events.select.length,0,'a moved card must not open inspection');assert.equal(h.events.connect.length,0);assert.deepEqual(h.document,before);
 }finally{h.unmount();}
});

test('selected straight wires offer bend handles; bend drag keeps the wire identity and never creates a connection',async()=>{
 const h=harness(),before=clone(h.document);try{
  await h.flush();await selectWire(h);let bend=h.all(node=>node.props['data-connection-bend-wire']==='binding:input:left')[0];assert.ok(bend,'straight bindings have an editable midpoint');
  h.fire(h.button('Close canvas settings'),'click');await h.flush();bend=h.all(node=>node.props['data-connection-bend-wire']==='binding:input:left')[0];assert.ok(bend,'closing the inspector leaves route controls available');
  const [,x,y]=/translate\(([-\d.]+) ([-\d.]+)\)/.exec(bend.props.transform),start={clientX:Number(x)/2,clientY:Number(y)/2};
  h.fire(bend,'pointerdown',start);h.fire(h.svg(),'pointermove',{clientX:start.clientX+55,clientY:start.clientY+125});await h.flush();assert.equal(h.events.routes.length,0);
  h.setHit(h.get('data-connection-target',JSON.stringify({child:'c',interface:'inputs',port:'value'})));h.fire(h.svg(),'pointerup',{clientX:start.clientX+55,clientY:start.clientY+125});await h.flush();
  assert.equal(h.events.routes.length,1);assert.ok(h.state.routes.value['binding:input:left'].length);assert.equal(h.events.connect.length,0);assert.equal(h.events.bind.length,0);assert.deepEqual(h.document,before);
 }finally{h.unmount();}
});

test('Escape cancels card and bend previews, and lower bounds do not drop dragged cards',async()=>{
 const h=harness();try{await h.flush();dragCard(h);await h.flush();h.fire(h.all(node=>node.tag==='section')[0],'keydown',{key:'Escape',target:h.svg()});await h.flush();h.fire(h.svg(),'pointerup');assert.deepEqual(h.state.positions.value,{});
  const moved=dragCard(h,'child:a',{x:-1000,y:-1000});await h.flush();h.fire(h.svg(),'pointerup',moved.end);await h.flush();assert.deepEqual(h.state.positions.value['child:a'],{x:16,y:16});
 }finally{h.unmount();}
 const route=harness();try{await route.flush();await selectWire(route);const bend=route.all(node=>node.props['data-connection-bend-wire']==='binding:input:left')[0];route.fire(bend,'pointerdown',{clientX:175,clientY:65});route.fire(route.svg(),'pointermove',{clientX:225,clientY:180});await route.flush();route.fire(route.all(node=>node.tag==='section')[0],'keydown',{key:'Escape',target:route.svg()});route.fire(route.svg(),'pointerup');await route.flush();assert.deepEqual(route.state.routes.value,{});assert.equal(route.events.routes.length,0);}finally{route.unmount();}
});

test('layout gestures clear a click-armed producer while background panning preserves it',async()=>{
 const h=harness();try{await h.flush();const source=h.get('data-connection-port',JSON.stringify({child:'a',interface:'outputs',port:'result'}));h.fire(source,'keydown',{key:'Enter'});const moved=dragCard(h);h.fire(h.svg(),'pointerup',moved.end);await h.flush();h.fire(h.get('data-connection-target',JSON.stringify({child:'c',interface:'inputs',port:'value'})),'click');assert.equal(h.events.connect.length,0,'a later target click must not reuse the producer armed before card movement');}finally{h.unmount();}
 const pan=harness();try{await pan.flush();pan.fire(pan.get('data-connection-port',JSON.stringify({child:'a',interface:'outputs',port:'result'})),'keydown',{key:'Enter'});pan.fire(pan.svg(),'pointerdown',{clientX:200,clientY:100});pan.fire(pan.svg(),'pointermove',{clientX:180,clientY:90});pan.fire(pan.svg(),'pointerup',{clientX:180,clientY:90});await pan.flush();pan.fire(pan.get('data-connection-target',JSON.stringify({child:'c',interface:'inputs',port:'value'})),'click');assert.equal(pan.events.connect.length,1,'panning can locate a distant receiver for the explicit connection mode');assert.equal(pan.events.positions.length,0);assert.equal(pan.events.routes.length,0);}finally{pan.unmount();}
});

test('owner replacement and read-only changes discard a pending gesture before it can persist',async()=>{
 for(const replacement of ['owner','readonly']){const h=harness();try{await h.flush();const moved=dragCard(h);await h.flush();if(replacement==='owner')h.state.owner.value={...clone(h.state.owner.value),name:'Replacement with same ID'};else h.state.readOnly.value=true;await h.flush();h.fire(h.svg(),'pointerup',moved.end);await h.flush();assert.equal(h.events.positions.length,0,replacement);assert.equal(h.events.routes.length,0,replacement);assert.equal(h.events.connect.length,0,replacement);}finally{h.unmount();}}
 const h=harness({readOnly:true});try{await h.flush();dragCard(h);h.fire(h.svg(),'pointerup');await selectWire(h);assert.equal(h.all(node=>Object.hasOwn(node.props,'data-connection-bend')).length,0);assert.equal(h.all(node=>node.tag==='button'&&h.text(node)==='Arrange automatically').length,0);assert.equal(h.events.positions.length,0);assert.equal(h.events.routes.length,0);}finally{h.unmount();}
});

test('colours and hover follow actual endpoints; an existing type mismatch remains connected but visibly invalid',async()=>{
 const h=harness();try{await h.flush();const arrow=h.get('data-connection-arrow','connection:next');h.fire(arrow,'pointerenter');await h.flush();const hovered=h.all(node=>node.props['data-connection-port']&&node.props['data-connection-hovered']===true).map(node=>node.props['data-connection-port']).sort();assert.deepEqual(hovered,[JSON.stringify({child:'a',interface:'outputs',port:'result'}),JSON.stringify({child:'b',interface:'inputs',port:'value'})].sort());
  const producer=h.get('data-connection-port',hovered.find(value=>value.includes('outputs'))),receiver=h.get('data-connection-port',hovered.find(value=>value.includes('inputs')));assert.equal(producer.props['data-connection-color'],receiver.props['data-connection-color']);assert.equal(arrow.props['data-connection-color'],producer.props['data-connection-color']);
  h.state.owner.value.children[1].ports[0].type='string';await h.flush();assert.equal(h.get('data-connection-arrow','connection:next').props['data-connection-invalid'],true);assert.equal(h.get('data-connection-port',JSON.stringify({child:'b',interface:'inputs',port:'value'})).props['data-connection-connected'],true);await selectWire(h,'connection:next');assert.ok(h.all(node=>node.props.role==='alert').some(node=>h.text(node).length>0));
 }finally{h.unmount();}
});

test('declared nominal records are black-filled without inventing a producer',async()=>{
 const document=fixture(),ref={contractId:'test.record',version:'1.0.0',digest:'a'.repeat(64),record:'Arrival'};document.definitions[0].ports.push({name:'arrival',direction:'input',type:'record',recordRef:ref},{name:'unbound',direction:'output',type:'record',recordRef:ref});document.definitions[0].children[2].ports[0]={name:'value',direction:'input',type:'record',recordRef:ref};
 const h=harness({document});try{await h.flush();const records=h.all(node=>node.props['data-connection-exact-record']===true);assert.equal(records.length,3);for(const port of records){assert.equal(port.props['data-connection-connected'],false);assert.match(port.props['data-connection-color'],/^(#000(?:000)?|black)$/);assert.equal(port.props.style['--port-fill'],port.props['data-connection-color']);}assert.equal(h.events.connect.length,0);assert.equal(h.events.bind.length,0);}finally{h.unmount();}
});

test('reset route and automatic arrangement update only their owned presentation maps',async()=>{
 const h=harness({positions:{'child:a':{x:500,y:260}},routes:{'binding:input:left':[{x:340,y:220}]}}),before=clone(h.document);try{await h.flush();await selectWire(h);h.fire(h.button('Reset wire route'),'click');await h.flush();assert.deepEqual(h.state.routes.value,{});assert.deepEqual(h.state.positions.value,{'child:a':{x:500,y:260}});h.fire(h.button('Arrange automatically'),'click');await h.flush();assert.deepEqual(h.state.positions.value,{});assert.deepEqual(h.state.routes.value,{});assert.deepEqual(h.document,before);}finally{h.unmount();}
});
