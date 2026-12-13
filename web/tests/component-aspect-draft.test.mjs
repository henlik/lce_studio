import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript');

function harness(){
 let standaloneCalls=0,parentFlushes=0;
 const parent={ready:Promise.resolve(),status:vue.ref('saved'),message:vue.ref('saved'),updated:vue.ref(''),backups:vue.ref([]),flush:async()=>{parentFlushes++},unsaved:()=>false};
 const source=fs.readFileSync(new URL('../src/composables/useAspectDraft.ts',import.meta.url),'utf8');
 const module={exports:{}};
 new Function('require','module','exports',ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText)(id=>id==='vue'?vue:{useWorkspaceDraft:()=>{standaloneCalls++;return parent}},module,module.exports);
 const {useAspectDraft,embeddedAspectDraft}=module.exports;
 const owners={a:{draft:{name:'Component A'}},b:{draft:{name:'Component B'}}},updates=[],fields={},adapters={};
 const selected=vue.ref('a');
 const Child=vue.defineComponent({props:['owner'],setup(props){const draft=vue.ref({name:'empty'});fields[props.owner]=draft;adapters[props.owner]=useAspectDraft('data',{draft});return()=>null}});
 const Host=vue.defineComponent({props:['owner'],setup(props){const owner=props.owner;vue.provide(embeddedAspectDraft,{parent,seed:structuredClone(owners[owner]),update:snapshot=>{updates.push({owner,snapshot});owners[owner]=snapshot}});return()=>vue.h(Child,{owner})}});
 const Root=vue.defineComponent({setup:()=>()=>vue.h(Host,{key:selected.value,owner:selected.value})});
 const node=()=>({children:[],parent:null});
 const renderer=vue.createRenderer({createElement:node,createText:node,createComment:node,setText(){},setElementText(){},patchProp(){},insert(n,p){n.parent=p;p.children.push(n)},remove(n){if(n.parent)n.parent.children=n.parent.children.filter(c=>c!==n)},parentNode:n=>n.parent,nextSibling:()=>null});
 const app=renderer.createApp(Root);app.mount(node());
 const flush=async()=>{for(let i=0;i<5;i++){await Promise.resolve();await vue.nextTick()}};
 return {app,owners,updates,fields,adapters,selected,flush,get standaloneCalls(){return standaloneCalls},get parentFlushes(){return parentFlushes},mountStandalone(){const standalone=renderer.createApp(vue.defineComponent({setup(){useAspectDraft('standalone',{draft:vue.ref({})});return()=>null}}));standalone.mount(node());standalone.unmount()}};
}

test('embedded aspect drafts use one parent writer and capture the original owner through selection changes',async()=>{
 const h=harness();await h.flush();assert.equal(h.fields.a.value.name,'Component A');assert.equal(h.standaloneCalls,0);
 h.fields.a.value.name='A edited';await h.adapters.a.flush();assert.equal(h.parentFlushes,1);assert.equal(h.owners.a.draft.name,'A edited');
 const stale=h.fields.a;h.selected.value='b';await h.flush();assert.equal(h.fields.b.value.name,'Component B');
 stale.value.name='late asynchronous result';await h.flush();assert.equal(h.owners.a.draft.name,'A edited');assert.equal(h.owners.b.draft.name,'Component B');
 h.fields.b.value.name='B edited';h.selected.value='a';await h.flush();assert.equal(h.fields.a.value.name,'A edited');assert.equal(h.owners.b.draft.name,'B edited');assert.equal(h.standaloneCalls,0);
 h.app.unmount();h.mountStandalone();assert.equal(h.standaloneCalls,1,'standalone editors retain their existing independent recovery');
});

test('an aspect unmounted before its seed microtask cannot write back into the component document',async()=>{
 const h=harness();h.app.unmount();await h.flush();assert.equal(h.updates.length,0);assert.equal(h.standaloneCalls,0);
});
