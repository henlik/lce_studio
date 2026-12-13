import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import path from 'node:path';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript'),sfc=require('@vue/compiler-sfc');

test('viewer can select saved evidence with arbitrary names while authoring stays disabled',async()=>{
 class Element {
  constructor(tag,text=''){this.tag=tag;this.text=text;this.children=[];this.parent=null;this.props={};this.style={};this.disabled=false;this.readOnly=false;this.title=''}
  get textContent(){return this.text+this.children.map(n=>n.textContent).join('')}
  getAttribute(name){return this.props[name]??null}
  hasAttribute(name){return Object.hasOwn(this.props,name)}
  closest(selector){for(let n=this;n;n=n.parent){if(selector==='[data-auth-controls]'&&n.hasAttribute('data-auth-controls'))return n;if(selector==='label'&&n.tag==='label')return n;if(selector.startsWith('nav,')&&n.tag==='nav')return n}return null}
  querySelectorAll(){const out=[];const visit=n=>{if(['button','input','select','textarea'].includes(n.tag))out.push(n);n.children.forEach(visit)};this.children.forEach(visit);return out}
 }
 class Button extends Element{}
 class Input extends Element{get type(){return this.getAttribute('type')||'text'}}
 class TextArea extends Element{}
 Object.assign(globalThis,{Element,HTMLElement:Element,HTMLButtonElement:Button,HTMLInputElement:Input,HTMLTextAreaElement:TextArea,MutationObserver:class{observe(){}disconnect(){}}});
 const make=(tag,text='')=>new (tag==='button'?Button:tag==='input'?Input:tag==='textarea'?TextArea:Element)(tag,text);
 function load(file){let source=fs.readFileSync(file,'utf8');if(file.endsWith('.vue'))source=sfc.compileScript(sfc.parse(source,{filename:file}).descriptor,{id:'role-access',inlineTemplate:true}).content;const code=ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;const module={exports:{}};new Function('require','module','exports',code)(id=>id==='vue'?vue:load(path.resolve(path.dirname(file),id+'.ts')),module,module.exports);return module.exports}
 const RoleAccess=load(path.resolve(import.meta.dirname,'../src/components/RoleAccess.vue')).default;
 const renderer=vue.createRenderer({createElement:tag=>make(tag),createText:text=>make('#text',text),createComment:text=>make('#comment',text),setText:(n,v)=>n.text=v,setElementText:(n,v)=>{n.text=v;n.children=[]},patchProp:(n,k,old,v)=>{n.props[k]=v;if(k==='disabled')n.disabled=!!v},insert:(n,p)=>{n.parent=p;p.children.push(n)},remove:n=>n.parent?.children.splice(n.parent.children.indexOf(n),1),parentNode:n=>n.parent,nextSibling:()=>null});
 const write=vue.ref(false),root=make('root'),opened=[];
 const app=renderer.createApp({setup:()=>()=>vue.h(RoleAccess,{write:write.value},()=>[
  vue.h('button',{'data-readonly-action':'',onClick:()=>opened.push('saved-run')},'Run failed · 17/11/2026 · 4 tasks'),
  vue.h('button',{'data-readonly-action':'',onClick:()=>opened.push('catalog')},'Delete queue · 1.0.0'),
  vue.h('button',{onClick:()=>opened.push('write')},'Save system'),
  vue.h('button',{'data-readonly-action':'',disabled:true},'Busy saved row'),
  vue.h('select',{'data-readonly-action':''},[vue.h('option',{},'Installed version')]),
  vue.h('input',{type:'text','aria-label':'Component name'}),
 ])});
 app.mount(root);
 try{
  await vue.nextTick();
  const controls=root.children[0].querySelectorAll(),saved=controls[0],catalog=controls[1],save=controls[2],busy=controls[3],selector=controls[4],name=controls[5];
  assert.equal(saved.disabled,false);assert.equal(catalog.disabled,false);assert.equal(selector.disabled,false);
  assert.equal(save.disabled,true);assert.equal(name.readOnly,true);assert.equal(busy.disabled,true,'safe markers retain the component busy state');
  saved.props.onClick();catalog.props.onClick();assert.deepEqual(opened,['saved-run','catalog']);
  write.value=true;await vue.nextTick();await vue.nextTick();
  assert.equal(save.disabled,false,'role changes restore authoring controls');assert.equal(name.readOnly,false);assert.equal(busy.disabled,true);
 }finally{app.unmount()}
});
