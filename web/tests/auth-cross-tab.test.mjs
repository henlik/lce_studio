import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),ts=require('typescript');
const code=ts.transpileModule(fs.readFileSync(new URL('../src/auth.ts',import.meta.url),'utf8'),{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText;

function browserTabs(fallback=false) {
 const channels=new Set(),windows=[],messages=[],stored=[];
 class Channel {
  constructor(name){this.name=name;channels.add(this)}
  postMessage(data){messages.push(structuredClone(data));for(const peer of channels)if(peer!==this&&peer.name===this.name)queueMicrotask(()=>peer.onmessage?.({data:structuredClone(data)}))}
  close(){channels.delete(this)}
 }
 function tab(){
  const listeners=new Map();
  const window={BroadcastChannel:fallback?undefined:Channel,addEventListener:(name,fn)=>listeners.set(name,fn),removeEventListener:name=>listeners.delete(name),localStorage:{setItem(key,value){stored.push({key,value});for(const peer of windows)if(peer!==window)queueMicrotask(()=>peer.listeners.get('storage')?.({key,newValue:value}))}},listeners};
  windows.push(window);
  const module={exports:{}};
  new Function('module','exports','window','crypto',code)(module,module.exports,window,crypto);
  const auth=module.exports,stop=auth.startAuthSynchronization();
  return {auth,stop};
 }
 const sign=(auth,id,broadcast=false)=>auth.setAuthSession({authenticated:true,setupRequired:false,user:{id,username:id,displayName:id,role:'engineer',active:true},csrfToken:id+'-secret-csrf'},{broadcast});
 return {tab,sign,messages,stored,channels,flush:()=>new Promise(resolve=>queueMicrotask(resolve))};
}

test('peer login/logout invalidates tab identity without publishing identities, secrets or loops',async()=>{
 const browser=browserTabs(),first=browser.tab(),second=browser.tab();
 try{
  browser.sign(first.auth,'private-user-a');browser.sign(second.auth,'private-user-a');
  assert.equal(browser.messages.length,0,'opening another tab/session discovery must not invalidate peers');
  browser.sign(second.auth,'private-user-b',true);await browser.flush();
  assert.equal(first.auth.authenticatedUserID(),'');assert.match(first.auth.getAuthState().message,/another tab/);
  assert.equal(second.auth.authenticatedUserID(),'private-user-b');assert.equal(browser.messages.length,1,'receiving a change cannot broadcast another change');
  assert.deepEqual(Object.keys(browser.messages[0]).sort(),['nonce','type']);
  assert.equal(JSON.stringify(browser.messages).includes('private-user'),false);assert.equal(JSON.stringify(browser.messages).includes('csrf'),false);
  browser.sign(first.auth,'private-user-b');
  second.auth.clearAuthSession('Signed out');await browser.flush();
  assert.equal(first.auth.authenticatedUserID(),'');assert.equal(browser.messages.length,2);
 }finally{first.stop();second.stop()}
 assert.equal(browser.channels.size,0);
});

test('fallback storage events contain only a nonce and clear peers without a broadcast loop',async()=>{
 const browser=browserTabs(true),first=browser.tab(),second=browser.tab();
 try{
  browser.sign(first.auth,'private-user-a');browser.sign(second.auth,'private-user-a');
  first.auth.clearAuthSession('Password changed');await browser.flush();
  assert.equal(second.auth.authenticatedUserID(),'');assert.equal(browser.stored.length,1);
  assert.match(browser.stored[0].value,/^[0-9a-f-]{36}$/);assert.equal(JSON.stringify(browser.stored).includes('private-user'),false);
 }finally{first.stop();second.stop()}
});
