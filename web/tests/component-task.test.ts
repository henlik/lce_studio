import test from 'node:test';
import assert from 'node:assert/strict';
import { createRenderer, defineComponent, h, nextTick, provide, ref } from 'vue';
import { componentTaskContext, nativeComponentIssuePath, useComponentTask, type ComponentTask } from '../src/composables/useComponentTask.ts';

const profiles = { implement: [{id:'model',label:'Model'},{id:'interface',label:'Interface'}], verify: [{id:'scenario',label:'Scenario'},{id:'evidence',label:'Evidence'},{id:'history',label:'History'}] };
function harness(options: { task?: ComponentTask; tab?: string; views?: Record<string,string>; embedded?: boolean; deferred?: boolean } = {}) {
  const task=ref<ComponentTask>(options.task || 'implement'), tab=ref(options.tab || 'model'), views=ref(options.views || {}), focusPath=ref<string>(), focusNonce=ref<number>();
  const requests:ComponentTask[]=[], focused:string[]=[], sourceRequests:string[]=[];
  let resolveReady!:()=>void;
  const ready=options.deferred ? new Promise<void>(resolve=>{resolveReady=resolve}) : Promise.resolve();
  let controls:ReturnType<typeof useComponentTask>;
  const child=defineComponent({setup(){controls=useComponentTask(tab,profiles,ready,issue=>{focused.push(issue.path);tab.value=issue.path.startsWith('scenario')?'scenario':'model'},()=>sourceRequests.push('open-source'));return()=>null;}});
  const root=defineComponent({setup(){if(options.embedded!==false)provide(componentTaskContext,{task,ownerName:ref('Reception'),views,focusPath,focusNonce,requestTask:requested=>{requests.push(requested);task.value=requested}});return()=>h(child);}});
  const renderer=createRenderer<any,any>({insert(){},remove(){},createElement:()=>({}),createText:()=>({}),createComment:()=>({}),setText(){},setElementText(){},parentNode:()=>null,nextSibling:()=>null,patchProp(){}});
  const app=renderer.createApp(root);app.mount({});
  return {task,tab,views,requests,focused,sourceRequests,focusPath,focusNonce,controls:()=>controls!,resolveReady:()=>resolveReady?.(),unmount:()=>app.unmount()};
}
const settle=async()=>{await Promise.resolve();await nextTick();await Promise.resolve();};

test('owned task switches preserve distinct editor views and recover a pre-task experiment after draft restoration',async()=>{
  const editor=harness({deferred:true});
  assert.equal(editor.tab.value,'model');
  editor.tab.value='history'; // Existing native draft recovery happens before task routing.
  editor.resolveReady();await settle();
  assert.equal(editor.tab.value,'model');
  assert.equal(editor.views.value.verify,'history');
  editor.tab.value='interface';
  editor.task.value='verify';await settle();
  assert.equal(editor.tab.value,'history');
  editor.tab.value='evidence';
  editor.task.value='implement';await settle();
  assert.equal(editor.tab.value,'interface');
  editor.task.value='verify';await settle();
  assert.equal(editor.tab.value,'evidence');
  assert.deepEqual(editor.controls().views.value,profiles.verify);
  editor.unmount();
});

test('native validation navigation requests the matching outer task and keeps diagnostic focus',async()=>{
  const editor=harness({task:'verify'});await settle();
  assert.equal(editor.tab.value,'scenario');
  editor.focusPath.value='machine.commands[2].writes';editor.focusNonce.value=1;await settle();
  assert.equal(editor.task.value,'implement');
  assert.equal(editor.tab.value,'model');
  assert.deepEqual(editor.requests,['implement']);
  assert.deepEqual(editor.focused,['machine.commands[2].writes']);
  editor.focusNonce.value=2;await settle();
  assert.equal(editor.focused.length,2,'the same issue can be located again explicitly');
  editor.unmount();
});

test('task routing rejects obsolete saved view names',async()=>{
  const editor=harness({task:'verify',views:{implement:'removed',verify:'foreign-view'}});
  await settle();assert.equal(editor.tab.value,'scenario');
  editor.task.value='implement';await settle();assert.equal(editor.tab.value,'model');
  editor.task.value='verify';await settle();
  editor.unmount();
});

test('standalone workbenches keep their native tab and delayed recovery cannot affect a disposed editor',async()=>{
  const standalone=harness({embedded:false,tab:'history'});await settle();
  assert.equal(standalone.controls().embedded,false);assert.equal(standalone.tab.value,'history');standalone.unmount();
  const disposed=harness({deferred:true,tab:'history'});disposed.unmount();disposed.resolveReady();await settle();
  assert.equal(disposed.tab.value,'history');assert.deepEqual(disposed.views.value,{});
});


test('owned diagnostic paths normalize exact body wrappers without damaging scenario or component paths',()=>{
  const cases = [
    ['definitions[0].aspects[2].body.machine.machine.state[1].initial','machine.state[1].initial'],
    ['definitions[1].aspects[0].body.contract.contract.records[0].fields[1].name','contract.records[0].fields[1].name'],
    ['definitions[1].aspects[3].body.workflow.workflow.nodes[4].next','workflow.nodes[4].next'],
    ['definitions[1].aspects[4].body.model.model.routes[2].target','model.routes[2].target'],
    ['definitions[1].aspects[4].body.scenario.events[2].inputs','scenario.events[2].inputs'],
    ['definitions[0].aspects[0].body.package.behavior.nodes[2].inputs','package.behavior.nodes[2].inputs'],
    ['definitions[0].aspects[0].body.bundle.packages[0].package.behavior.bindings','package.behavior.bindings'],
    ['scenario.expected.outcome','scenario.expected.outcome'],
    ['machine.commands[1].bindings','machine.commands[1].bindings'],
  ];
  for (const [input,expected] of cases) assert.equal(nativeComponentIssuePath(input),expected,input);
});


test('pending-source review invokes the explicit source callback instead of native issue navigation',async()=>{
  const editor=harness({deferred:true});editor.focusPath.value='$source';editor.focusNonce.value=1;
  assert.deepEqual(editor.sourceRequests,[],'source waits for the owned draft seed');
  editor.resolveReady();await settle();
  assert.deepEqual(editor.sourceRequests,['open-source']);assert.deepEqual(editor.focused,[]);
  editor.focusNonce.value=2;await settle();assert.equal(editor.sourceRequests.length,2,'the same retained source can be reviewed again');
  editor.unmount();editor.focusNonce.value=3;await settle();assert.equal(editor.sourceRequests.length,2,'a disposed editor cannot reopen source');
});


test('cleared or replaced focus requests cannot reach a native editor after its render tick',async()=>{
  const editor=harness();await settle();
  editor.focusPath.value='machine.state[0]';await Promise.resolve();
  editor.focusPath.value=undefined;await settle();
  assert.deepEqual(editor.focused,[],'clearing focus cancels the queued request instead of forwarding undefined');
  editor.focusPath.value='machine.commands[0]';await Promise.resolve();
  editor.focusPath.value='scenario.expected';editor.focusNonce.value=1;await settle();
  assert.deepEqual(editor.focused,['scenario.expected'],'only the replacement request may navigate to its native view');
  assert.equal(editor.task.value,'verify');
  editor.focusPath.value='$source';editor.focusNonce.value=2;await Promise.resolve();
  editor.focusNonce.value=3;await settle();
  assert.deepEqual(editor.sourceRequests,['open-source'],'a newer nonce for the same path replaces the queued source action');
  editor.unmount();
});
