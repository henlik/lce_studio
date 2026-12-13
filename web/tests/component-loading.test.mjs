import test from 'node:test';
import assert from 'node:assert/strict';
import fs from 'node:fs';
import {createRequire} from 'node:module';
const require=createRequire(import.meta.url),vue=require('vue'),ts=require('typescript');

test('switching away from loading facets clears their progress and retains other active owners',async()=>{
 const module={exports:{}};
 const source=fs.readFileSync(new URL('../src/composables/useNotifications.ts',import.meta.url),'utf8');
 new Function('require','module','exports',ts.transpileModule(source,{compilerOptions:{module:ts.ModuleKind.CommonJS,target:ts.ScriptTarget.ES2022}}).outputText)(()=>vue,module,module.exports);
 const {useActionFeedback,pendingActions}=module.exports,node=()=>({children:[],parent:null});
 const renderer=vue.createRenderer({createElement:node,createText:node,createComment:node,setText(){},setElementText(){},patchProp(){},insert(n,p){n.parent=p;p.children.push(n)},remove(n){if(n.parent)n.parent.children=n.parent.children.filter(c=>c!==n)},parentNode:n=>n.parent,nextSibling:()=>null});
 function owner(){const busy=vue.ref(''),app=renderer.createApp(vue.defineComponent({setup(){useActionFeedback('Data',busy,vue.ref(''),vue.ref(''));return()=>null}}));app.mount(node());return {busy,app}}
 const first=owner(),second=owner();first.busy.value='Loading first';await vue.nextTick();second.busy.value='Loading second';await vue.nextTick();
 first.app.unmount();assert.equal(pendingActions.get('Data'),'Loading second');second.app.unmount();assert.equal(pendingActions.has('Data'),false);
 first.busy.value='Late completion';await vue.nextTick();assert.equal(pendingActions.size,0);
});
