// Native acceptance for task sequencing, responsibility creation, typed wiring
// and saved navigation. Expected model results come from the checked-in fixtures.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {chooseComponent,componentFrames,componentProperties,componentTask,componentView,componentWorkspace,createComponent,documentAction,downloadComponent,openDocument,openWorkspace,savedComponentDraft} from './browser-component-journey-helper.mjs';

const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const hierarchy=JSON.parse(await fs.readFile(new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),'utf8'));
const reception=JSON.parse(await fs.readFile(new URL('../../examples/component-designs/hospital-reception.json',import.meta.url),'utf8'));
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
await fs.mkdir('test-results',{recursive:true});
const errors=[];

async function usingPage(name,work,{context:provided,session:providedSession}={}){
 const context=provided||await browser.newContext({viewport:{width:1366,height:768}}),page=await context.newPage();
 page.on('pageerror',error=>errors.push(name+': '+error.message));page.on('dialog',dialog=>dialog.accept());
 try{const session=providedSession||await loginBrowser(context,base);await page.goto(base);await openWorkspace(page);await work(page,context,session);}
 catch(error){await page.screenshot({path:`test-results/component-journey-${name}-failure.png`,fullPage:true,animations:'disabled'}).catch(()=>{});throw error;}
 finally{if(!provided)await context.close();else await page.close();}
}
async function importDocument(page,document){
 const picker=page.waitForEvent('filechooser');await documentAction(page,'Open workspace JSON');
 await(await picker).setFiles({name:'journey-acceptance.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(document))});
 await componentWorkspace(page).locator('[data-current-component]').filter({hasText:document.definitions.find(definition=>definition.id===document.root).name}).waitFor();await componentFrames(page);
}
async function closeInspectors(page){
 const close=componentWorkspace(page).getByRole('button',{name:'Close canvas settings',exact:true});
 while(await close.count()&&await close.first().isVisible())await close.first().click();
}
async function exclusive(page){
 await componentFrames(page);const studio=componentWorkspace(page);
 const tasks=studio.getByRole('navigation',{name:'Component tasks'});
 assert.equal(await tasks.getByRole('button').count(),3);assert.deepEqual((await tasks.getByRole('button').allTextContents()).map(text=>text.trim()),['Design','Implement','Verify']);
 assert.equal(await tasks.locator('[aria-current="page"]').count(),1);
 const contexts=await studio.locator('.component-flow:visible,.component-connections-canvas:visible,.embedded-component-aspect:visible').count();assert.ok(contexts<=1,'one selected design/model canvas must be visible at a time');
}
async function firstActionInFold(page){
 const studio=componentWorkspace(page);await page.evaluate(()=>scrollTo(0,0));await componentFrames(page);
 const tasks=await studio.getByRole('navigation',{name:'Component tasks'}).boundingBox(),action=await studio.getByRole('button',{name:'Add responsibility step',exact:true}).boundingBox(),height=page.viewportSize().height;
 assert.ok(tasks&&tasks.y>=0&&tasks.y+tasks.height<=height,'all three tasks are visible above the fold');
 assert.ok(action&&action.y>=0&&action.y+action.height<=height,'the first canvas editing action is visible above the fold');
 assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,'the workspace must not create page-wide horizontal overflow');
}
async function returnToParent(page,name){
 const button=componentWorkspace(page).getByRole('button',{name:'Return to '+name,exact:true});await button.click();
 await componentWorkspace(page).locator('[data-current-component]').filter({hasText:name}).waitFor();await componentFrames(page);
}
async function savedWhen(page,userId,predicate,message){
 for(let attempt=0;attempt<100;attempt++){const value=await savedComponentDraft(page,userId);if(value&&predicate(value))return value;await page.waitForTimeout(80);}
 assert.fail(message||'the expected component draft was not persisted');
}
async function backend(context,path,body,session){
 const response=await context.request.post(base+'/api'+path,{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:body});assert.ok(response.ok(),path+' must succeed: '+response.status());return response.json();
}

try{
 await usingPage('creation',async(page,context,session)=>{
  await importDocument(page,hierarchy);
  const planName='Journey reception plan',purpose='Coordinate arrival responsibilities and explicit receiving handoffs.';
  await createComponent(page,planName,{purpose,task:'design'});await exclusive(page);
  for(const viewport of [{width:1366,height:768},{width:390,height:844}]){await page.setViewportSize(viewport);await firstActionInFold(page);await page.screenshot({path:`test-results/component-journey-design-${viewport.width}.png`,fullPage:true,animations:'disabled'});}
  await page.setViewportSize({width:1366,height:768});
  const studio=componentWorkspace(page),canvas=studio.locator('.component-flow');
  await canvas.getByRole('button',{name:'Add responsibility step',exact:true}).click();await canvas.getByRole('button',{name:'Place step in view',exact:true}).click();
  let exported=await downloadComponent(page),plan=exported.definitions.find(definition=>definition.name===planName);
  assert.equal(plan.description,purpose);assert.equal(plan.children.length,1);assert.equal(plan.flow.nodes.length,1);assert.equal(plan.flow.nodes[0].childId,plan.children[0].id,'placing a responsibility atomically creates and links its owned placeholder');
  const stepId=plan.flow.nodes[0].id,childId=plan.children[0].id;
  await canvas.getByRole('textbox',{name:'Selected flow node label',exact:true}).fill('Assess entry route');await canvas.getByRole('textbox',{name:'Selected flow node label',exact:true}).press('Tab');
  await canvas.getByRole('button',{name:/^Calculate(?:\s|$)/}).click();await studio.locator('.behavior-workbench').waitFor();await exclusive(page);
  exported=await downloadComponent(page);plan=exported.definitions.find(definition=>definition.name===planName);
  const implemented=exported.definitions.find(definition=>definition.id===plan.children.find(child=>child.id===childId).definitionId);
  assert.ok(implemented.aspects.some(aspect=>aspect.kind==='component'));assert.equal(implemented.flow,undefined,'a calculation implementation must not receive a fabricated process plan');
  assert.equal(plan.flow.nodes.find(node=>node.id===stepId).childId,childId);
  await returnToParent(page,planName);assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Design');
  assert.equal(await canvas.locator(`[data-flow-node="${stepId}"].selected`).count(),1,'returning from implementation restores the selected parent responsibility');
  await closeInspectors(page);await canvas.getByRole('button',{name:'Reuse component',exact:true}).click();
  await canvas.getByRole('combobox',{name:'Reuse component definition',exact:true}).selectOption('test.leaf');await canvas.getByRole('button',{name:'Add reusable component',exact:true}).click();
  exported=await downloadComponent(page);plan=exported.definitions.find(definition=>definition.name===planName);
  assert.equal(plan.children.length,2);assert.equal(plan.flow.nodes.length,2);
  const reused=plan.children.find(child=>child.definitionId==='test.leaf');assert.ok(reused);assert.ok(plan.flow.nodes.some(node=>node.childId===reused.id));
  assert.deepEqual(exported.definitions.find(definition=>definition.id==='test.leaf'),hierarchy.definitions.find(definition=>definition.id==='test.leaf'),'direct reuse keeps the original reusable definition and exact closure');
  await createComponent(page,'Journey reusable calculation',{task:'implement',purpose:'Produce a reusable value from declared inputs.'});
  await studio.getByRole('button',{name:/^Calculate values(?:\s|$)/}).click();await studio.locator('.behavior-workbench').waitFor();await exclusive(page);
  exported=await downloadComponent(page);const bottomUp=exported.definitions.find(definition=>definition.name==='Journey reusable calculation');assert.equal(bottomUp.flow,undefined);assert.equal(bottomUp.children.length,0);assert.ok(bottomUp.aspects.some(aspect=>aspect.kind==='component'));
  assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Implement');
  await savedWhen(page,session.user.id,draft=>draft.selection.definitionId===bottomUp.id&&draft.task==='implement');
 });

 await usingPage('typed-wiring',async(page,context,session)=>{
  await importDocument(page,hierarchy);const studio=componentWorkspace(page);
  const properties=await componentProperties(page);await properties.getByRole('textbox',{name:/Component (description|purpose)/i}).fill('Independent integer contracts edited inside component properties.');
  const ports=properties.locator('.component-port-editor');await ports.getByRole('button',{name:'Add input port',exact:true}).click();assert.equal(await ports.locator('fieldset').count(),5);await ports.locator('fieldset').last().getByRole('button',{name:'Remove port',exact:true}).click();
  await componentView(page,'Value connections');await exclusive(page);
  const canvas=studio.locator('.component-connections-canvas');await canvas.waitFor();assert.equal(await canvas.locator('.value-arrow.input-binding').count(),2);assert.equal(await canvas.locator('.value-arrow.output-binding').count(),2);
  for(const id of ['binding:input:left','binding:input:right','binding:output:leftResult','binding:output:rightResult']){const arrow=canvas.locator(`[data-connection-arrow="${id}"]`);await arrow.focus();await arrow.press('Enter');await canvas.getByRole('button',{name:'Remove public binding',exact:true}).click();}
  await closeInspectors(page);await canvas.getByRole('button',{name:'Fit component wiring',exact:true}).click();
  const handle=(label)=>canvas.getByRole('button',{name:label,exact:true}).locator('circle');
  async function clickWire(from,to){await handle(from).click();await handle(to).click();await componentFrames(page);}
  async function dragWire(from,to){const a=await handle(from).boundingBox(),b=await handle(to).boundingBox();assert.ok(a&&b);await page.mouse.move(a.x+a.width/2,a.y+a.height/2);await page.mouse.down();await page.mouse.move(b.x+b.width/2,b.y+b.height/2,{steps:12});await page.mouse.up();await componentFrames(page);}
  await clickWire('Connect from Public input / left · integer','Connect to First middle instance / value · integer');
  await clickWire('Connect from Public input / right · integer','Connect to First middle instance / value · integer');
  assert.match(await canvas.locator('[role="alert"]').textContent(),/already has a producer/);await closeInspectors(page);
  await dragWire('Connect from Public input / right · integer','Connect to Second middle instance / value · integer');
  await clickWire('Connect from First middle instance / result · integer','Connect to Public output / leftResult · integer');
  await dragWire('Connect from Second middle instance / result · integer','Connect to Public output / rightResult · integer');
  const exported=await downloadComponent(page),owner=exported.definitions.find(definition=>definition.id===exported.root);
  assert.equal(owner.connections.length,2);assert.ok(owner.connections.every(connection=>connection.source.interface==='inputs'&&!connection.source.child&&!!connection.target.child));
  assert.deepEqual(owner.ports.filter(port=>port.direction==='output').map(port=>port.binding),[{child:'first',interface:'outputs',port:'result'},{child:'second',interface:'outputs',port:'result'}]);
  assert.ok(owner.ports.filter(port=>port.direction==='input').every(port=>!port.binding));
  for(const definition of hierarchy.definitions.filter(definition=>definition.id!==hierarchy.root))assert.deepEqual(exported.definitions.find(item=>item.id===definition.id),definition,'wiring must not rewrite reusable model formats or pins');
  const prepared=await backend(context,'/component-designs/prepare',exported,session);assert.equal(prepared.check.readyToRun,true);assert.ok(prepared.bundle);
  const tests=await backend(context,'/components/test',{bundle:prepared.bundle},session);assert.equal(tests.passed,true);assert.equal(tests.cases.length,2,'the fixture supplies independently authored root expectations');
  await page.screenshot({path:'test-results/component-journey-wiring.png',fullPage:true,animations:'disabled'});
 });

 await usingPage('boundary-race',async(page)=>{
  const document=structuredClone(hierarchy);document.root='test.leaf';await importDocument(page,document);
  const studio=componentWorkspace(page);await studio.locator('.behavior-workbench').waitFor();
  const properties=await componentProperties(page),name=properties.getByRole('textbox',{name:'Public port 1 name',exact:true});
  let release,started;const held=new Promise(resolve=>release=resolve),requestStarted=new Promise(resolve=>started=resolve);
  const handler=async route=>{started();const response=await route.fetch();await held;await route.fulfill({response});};
  await page.route('**/api/components/prepare',handler);
  try{
   const completed=page.waitForResponse(response=>response.url().endsWith('/api/components/prepare')&&response.request().method()==='POST');
   await properties.getByRole('button',{name:'Use calculation interface',exact:true}).click();await requestStarted;
   assert.equal(await name.isEditable(),true);await name.fill('retainedDuringPrepare');release();await completed;
   await studio.getByText('The calculation or public contract changed during checking. Your current boundary was retained.',{exact:true}).waitFor();
   assert.equal(await name.inputValue(),'retainedDuringPrepare','a delayed preparation must not overwrite newer public-boundary edits');
   const exported=await downloadComponent(page),owner=exported.definitions.find(definition=>definition.id==='test.leaf');assert.equal(owner.ports[0].name,'retainedDuringPrepare');assert.deepEqual(owner.aspects,document.definitions.find(definition=>definition.id==='test.leaf').aspects);
  }finally{release();await page.unroute('**/api/components/prepare',handler);}
 });

 await usingPage('extraction-capacity',async(page)=>{
  const source=hierarchy.definitions.find(definition=>definition.id==='test.leaf');
  const definitions=Array.from({length:32},(_,index)=>({...structuredClone(source),id:'test.capacity-'+index,name:'Capacity component '+index}));
  const atDefinitionsLimit={schemaVersion:1,root:definitions[0].id,definitions};
  const owner={...structuredClone(source),id:'test.children-capacity',name:'Owned children capacity'},childDefinition={...structuredClone(source),id:'test.capacity-child',name:'Reusable capacity child'};
  owner.children=Array.from({length:32},(_,index)=>({id:'child'+index,name:'Owned part '+index,definitionId:childDefinition.id,ports:childDefinition.ports.map(({binding,...port})=>port)}));
  for(const document of [atDefinitionsLimit,{schemaVersion:1,root:owner.id,definitions:[owner,childDefinition]}]){
   await importDocument(page,document);const before=await downloadComponent(page),properties=await componentProperties(page);
   const advanced=properties.locator('details').filter({has:page.locator('summary').filter({hasText:/^Identity, reuse & advanced actions$/})});if(await advanced.getAttribute('open')===null)await advanced.locator('summary').click();
   await properties.getByRole('button',{name:'Extract calculation as reusable part',exact:true}).click();
   assert.deepEqual(await downloadComponent(page),before,'capacity rejection must retain the original calculation, children and definitions atomically');
  }
 });

 await usingPage('pending-scope',async(page)=>{
  const first=structuredClone(hierarchy.definitions.find(definition=>definition.id==='test.leaf')),second=structuredClone(first);first.id='test.pending-a';first.name='Pending owner A';second.id='test.pending-b';second.name='Pending owner B';
  await importDocument(page,{schemaVersion:1,root:second.id,definitions:[first,second]});const studio=componentWorkspace(page);
  const pendingA='{ "pendingOwner": "A", "unapplied": true }',pendingB='{ "pendingOwner": "B", "unapplied": true }';
  await chooseComponent(page,first.name);await componentTask(page,'Implement');await studio.getByRole('button',{name:'Advanced JSON',exact:true}).click();await studio.locator('.behavior-workbench textarea.advanced-json').fill(pendingA);
  await chooseComponent(page,second.name);await componentTask(page,'Implement');await studio.getByRole('button',{name:'Advanced JSON',exact:true}).click();await studio.locator('.behavior-workbench textarea.advanced-json').fill(pendingB);
  await componentView(page,'Overview');const pending=studio.locator('.verification-overview .pending-source');await pending.waitFor();
  assert.equal(await pending.getByRole('button',{name:'Review Pending owner B / rule JSON',exact:true}).count(),1);assert.equal(await pending.getByRole('button',{name:'Review Pending owner A / rule JSON',exact:true}).count(),0,'current-component review excludes unrelated library source buffers');
  await studio.getByRole('button',{name:'Review source',exact:true}).click();await studio.locator('[data-current-component]').filter({hasText:second.name}).waitFor();
  assert.equal(await studio.locator('.behavior-workbench textarea.advanced-json').inputValue(),pendingB,'the current-owner suggestion must focus its own pending source');
  const recovery=await downloadComponent(page,'Export recovery copy');assert.equal(recovery.editorStates[first.id+':rule'].advancedJSON,pendingA);assert.equal(recovery.editorStates[second.id+':rule'].advancedJSON,pendingB);
 });

 await usingPage('owned-slots',async(page,context,session)=>{
  const definition=structuredClone(reception.definitions.find(item=>item.id==='health.reception.observation-history'));definition.id='test.two-state-slots';definition.name='Two state slots';
  const original=definition.aspects.find(aspect=>aspect.kind==='state'),second=structuredClone(original);second.slot='secondHistory';second.body.machine.machine.id='health.reception.second-history-owner';second.body.machine.machine.name='Second history owner';second.body.machine.digest='';definition.aspects.push(second);
  const document={schemaVersion:1,root:definition.id,definitions:[definition]};
  const checked=await backend(context,'/component-designs/check',document,session);assert.equal(checked.check.draftValid,true);assert.equal(checked.check.readyToPublish,true,'the two-state-slots fixture is a valid closed canonical definition');
  await importDocument(page,document);await componentView(page,'Overview');const studio=componentWorkspace(page);
  assert.equal(await studio.getByRole('button',{name:/^Two state slots \/ history · State experiment/}).count(),1);assert.equal(await studio.getByRole('button',{name:/^Two state slots \/ secondHistory · State experiment/}).count(),1);
  await studio.getByRole('button',{name:/^Two state slots \/ secondHistory · State experiment/}).click();await studio.locator('.state-workbench:not(.delivery-workbench)').waitFor();await componentTask(page,'Implement');
  assert.equal(await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).inputValue(),'secondHistory');
  const state=studio.locator('.state-workbench:not(.delivery-workbench)'),identity=state.locator('details').filter({has:page.locator('summary').filter({hasText:/^Machine identity and description$/})});if(await identity.getAttribute('open')===null)await identity.locator('summary').click();
  assert.equal(await state.getByRole('textbox',{name:'State machine ID',exact:true}).inputValue(),second.body.machine.machine.id,'the second experiment opens its exact owned state artifact');
  await state.getByRole('button',{name:'Advanced JSON',exact:true}).click();const pending='{ "slot": "secondHistory", "pending": true }';await state.getByRole('textbox',{name:'Advanced State JSON',exact:true}).fill(pending);
  await componentView(page,'Overview');await studio.locator('.verification-overview .pending-source').getByRole('button',{name:'Review Two state slots / secondHistory JSON',exact:true}).click();
  assert.equal(await state.getByRole('textbox',{name:'Advanced State JSON',exact:true}).inputValue(),pending,'reviewing pending source must honor its owned slot');
  let saved=await savedWhen(page,session.user.id,draft=>draft.selectedSlots?.[definition.id]?.state==='secondHistory');assert.equal(saved.editorStates[definition.id+':secondHistory'].jsonText,pending);
  await page.reload();await openWorkspace(page);await state.waitFor();assert.equal(await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).inputValue(),'secondHistory');assert.equal(await state.getByRole('textbox',{name:'Advanced State JSON',exact:true}).inputValue(),pending,'slot selection and its pending source survive reload without reselection');
  await componentView(page,'Value connections');const card=studio.locator('[data-connection-card="aspect:history"]');await card.focus();await card.press('Enter');await state.waitFor();
  const originalIdentity=state.locator('details').filter({has:page.locator('summary').filter({hasText:/^Machine identity and description$/})});if(await originalIdentity.getAttribute('open')===null)await originalIdentity.locator('summary').click();assert.equal(await state.getByRole('textbox',{name:'State machine ID',exact:true}).inputValue(),original.body.machine.machine.id,'wiring selection displays the first slot’s actual artifact rather than a cached second model');
  saved=await savedWhen(page,session.user.id,draft=>draft.selectedSlots?.[definition.id]?.state==='history');assert.equal(saved.editorStates[definition.id+':history'].machine.id,original.body.machine.machine.id,'the selected wiring aspect routes back to its own model');
  const recovery=await downloadComponent(page,'Export recovery copy');assert.equal(recovery.editorStates[definition.id+':secondHistory'].jsonText,pending);assert.equal(recovery.project.definitions[0].aspects.find(aspect=>aspect.slot==='secondHistory').body.machine.machine.id,second.body.machine.machine.id);
  await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).selectOption('secondHistory');await state.getByRole('button',{name:'Reset State JSON',exact:true}).click();await state.getByRole('button',{name:'Hide State JSON',exact:true}).click();
  await componentView(page,'Value connections');await studio.getByRole('button',{name:'Continue',exact:true}).click();await state.waitFor();assert.equal(await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).inputValue(),'history','the suggested experiment opens its named exact slot even when a different slot was previously selected');
  // Recover an actual older IndexedDB checkpoint into a currently loaded new
  // journey. Missing new fields must migrate, rather than inheriting this view.
  await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).selectOption('secondHistory');await savedWhen(page,session.user.id,draft=>draft.task==='verify'&&draft.selectedSlots?.[definition.id]?.state==='secondHistory');
  const legacy=structuredClone(recovery);legacy.project.definitions[0].flow={entry:'legacyStart',nodes:[{id:'legacyStart',kind:'start',label:'Legacy start'},{id:'legacyEnd',kind:'end',label:'Legacy end'}],edges:[{id:'legacyFinish',source:'legacyStart',target:'legacyEnd'}]};legacy.selection={definitionId:definition.id,path:[definition.id]};legacy.facet='children';legacy.flowView='flow';legacy.viewVersion=1;
  for(const key of ['task','designFacet','implementationFacet','verificationView','journeyVersion','locations','flowStates','connectionStates','selectedSlots'])delete legacy[key];
  const backupKey=await page.evaluate(({userId,legacy})=>new Promise((resolve,reject)=>{
   const request=indexedDB.open('lce-studio-drafts',2);request.onerror=()=>reject(request.error);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts','readwrite'),store=tx.objectStore('drafts'),key='user:'+userId+':component-design',get=store.get(key),backupKey=key+':backup:legacy-journey';get.onsuccess=()=>{if(!get.result){tx.abort();return;}store.put({...get.result,key:backupKey,revision:42,updated:new Date().toISOString(),data:JSON.stringify(legacy)});};tx.oncomplete=()=>{db.close();resolve(backupKey)};tx.onabort=tx.onerror=()=>{db.close();reject(tx.error||Error('Could not install the isolated legacy checkpoint'))};};
  }),{userId:session.user.id,legacy});
  await page.reload();await openWorkspace(page);await state.waitFor();assert.equal(await studio.getByRole('combobox',{name:'Owned model slot',exact:true}).inputValue(),'secondHistory');
  const menu=await openDocument(page),recover=menu.getByRole('combobox',{name:'Recover earlier draft',exact:true});await recover.selectOption(backupKey);await studio.locator('.component-flow').waitFor();await componentFrames(page);
  assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Design','live legacy recovery migrates to the original process-plan task without another reload');assert.equal(await studio.locator('[data-flow-node="legacyStart"]').count(),1);assert.equal(await studio.locator('[data-flow-node="legacyEnd"]').count(),1);
  const restored=await downloadComponent(page,'Export recovery copy');assert.deepEqual(restored.project,legacy.project);assert.equal(restored.editorStates[definition.id+':secondHistory'].jsonText,pending);assert.deepEqual(restored.selectedSlots,{},'a legacy checkpoint must not inherit the current model-slot selection');
 });

 await usingPage('saved-process',async(page,context,session)=>{
  await importDocument(page,reception);const studio=componentWorkspace(page),root=reception.definitions.find(definition=>definition.id===reception.root);
  await componentView(page,'Process walkthrough');const canvas=studio.locator('.component-flow');await canvas.getByRole('button',{name:'Start design walkthrough',exact:true}).click();await canvas.locator('[data-flow-choice="screenArrival"]').click();
  const step=canvas.locator('[data-flow-node="entryRouting"]');await step.focus();await step.press('Enter');
  await canvas.getByRole('button',{name:'Zoom control flow out',exact:true}).click();await componentFrames(page);
  const scroll=await canvas.locator('.flow-viewport').evaluate(element=>{element.scrollLeft+=45;element.scrollTop+=65;return {left:element.scrollLeft,top:element.scrollTop}});
  let saved=await savedWhen(page,session.user.id,draft=>draft.flowStates?.[root.id]?.walk?.steps.length===2&&draft.flowStates[root.id].selection?.id==='entryRouting'&&Math.abs(draft.flowStates[root.id].viewport.left-scroll.left)<3&&Math.abs(draft.flowStates[root.id].viewport.top-scroll.top)<3);
  const state=structuredClone(saved.flowStates[root.id]);
  await canvas.getByRole('button',{name:'Open responsibility',exact:true}).click();await studio.locator('.behavior-workbench').waitFor();await returnToParent(page,root.name);await exclusive(page);
  assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Verify');assert.equal(await canvas.locator('[data-flow-node="entryRouting"].selected').count(),1);
  assert.equal(await canvas.locator('.walk-current strong').textContent(),root.flow.nodes.find(node=>node.id==='entryRouting').label);
  await componentFrames(page);let actual=await canvas.locator('.flow-viewport').evaluate(element=>({left:element.scrollLeft,top:element.scrollTop}));assert.ok(Math.abs(actual.left-state.viewport.left)<4&&Math.abs(actual.top-state.viewport.top)<4,'returning to the parent restores its exact process viewport');
  await page.reload();await openWorkspace(page);await studio.locator('[data-current-component]').filter({hasText:root.name}).waitFor();await canvas.waitFor();await componentFrames(page);
  assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Verify');assert.equal(await canvas.locator('[data-flow-node="entryRouting"].selected').count(),1);assert.equal(await canvas.locator('.walk-current strong').textContent(),root.flow.nodes.find(node=>node.id==='entryRouting').label);
  actual=await canvas.locator('.flow-viewport').evaluate(element=>({left:element.scrollLeft,top:element.scrollTop}));assert.ok(Math.abs(actual.left-state.viewport.left)<4&&Math.abs(actual.top-state.viewport.top)<4,'reload restores the process viewport without reselection');
  await componentView(page,'Overview');await studio.getByText(/pure hierarchy adapter does not execute|pure hierarchy.*unavailable|combined execution.*unavailable/i).first().waitFor();
  const runButtons=studio.getByRole('button',{name:/^(Run (?:component|hierarchy) tests|Evaluate (?:component|hierarchy))$/});for(let index=0;index<await runButtons.count();index++)if(await runButtons.nth(index).isVisible())assert.equal(await runButtons.nth(index).isEnabled(),false,'unsupported root execution must be explained before an enabled Run action');
  await componentView(page,'Component contract');assert.equal(await studio.getByRole('button',{name:'Run component tests',exact:true}).isDisabled(),true);assert.equal(await studio.getByRole('button',{name:'Evaluate component',exact:true}).isDisabled(),true);await studio.getByText('Component execution is unavailable for this design.',{exact:false}).waitFor();await componentView(page,'Overview');
  await studio.getByRole('button',{name:/^Entry routing · Calculation tests and evaluation/}).click();await studio.locator('.behavior-workbench').waitFor();await exclusive(page);await returnToParent(page,root.name);await componentView(page,'Overview');
  await studio.getByRole('button',{name:/^Observation history · State experiment/}).click();const stateEditor=studio.locator('.state-workbench:not(.delivery-workbench)');await stateEditor.waitFor();await exclusive(page);
  await stateEditor.evaluate(element=>element.dataset.journeyInstance='same-state-owner');
  const response=page.waitForResponse(response=>response.url().endsWith('/api/state/runs')&&response.request().method()==='POST');await stateEditor.getByRole('button',{name:'Run scenario',exact:true}).click();const recorded=await(await response).json();assert.equal(recorded.result.verified,true);assert.equal(recorded.result.passed,true,'the checked-in state scenario supplies independent history/latest expectations');
  await componentTask(page,'Implement');assert.equal(await stateEditor.getAttribute('data-journey-instance'),'same-state-owner');await componentTask(page,'Verify');assert.equal(await stateEditor.getAttribute('data-journey-instance'),'same-state-owner','Implement/Verify should retain the active native owner instance');
  saved=await savedWhen(page,session.user.id,draft=>Object.values(draft.editorStates||{}).some(value=>value.record?.id===recorded.id));assert.ok(Object.values(saved.editorStates).some(value=>value.record?.result?.verified&&value.record?.id===recorded.id));
  await page.reload();await openWorkspace(page);await stateEditor.waitFor();assert.equal((await studio.getByRole('navigation',{name:'Component tasks'}).locator('[aria-current="page"]').textContent()).trim(),'Verify');
  saved=await savedComponentDraft(page,session.user.id);assert.ok(Object.values(saved.editorStates).some(value=>value.record?.id===recorded.id),'saved evidence survives reload with its owner');
 });

 // A separate local Viewer account exercises the same native navigation and
 // saved design inspection while its canonical model remains unchanged.
 const admin=await browser.newContext(),adminSession=await loginBrowser(admin,base),viewerName='journey-viewer-'+Date.now(),viewerPassword='isolated-journey-viewer-password';
 const response=await admin.request.post(base+'/api/auth/users',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':adminSession.csrfToken},data:{username:viewerName,displayName:'Journey inspection',password:viewerPassword,role:'viewer'}});assert.equal(response.status(),201);
 const viewer=await browser.newContext({viewport:{width:390,height:844}}),signedIn=await viewer.request.post(base+'/api/auth/login',{headers:{Origin:new URL(base).origin},data:{username:viewerName,password:viewerPassword}});assert.equal(signedIn.status(),200);const viewerSession=await signedIn.json();
 await usingPage('viewer',async(page,context,session)=>{
  await documentAction(page,'Hospital reception example');await componentWorkspace(page).locator('.component-flow').waitFor();
  const before=await downloadComponent(page),beforeCheck=await backend(context,'/component-designs/check',before,session),studio=componentWorkspace(page);
  await componentView(page,'Process walkthrough');const canvas=studio.locator('.component-flow');assert.equal(await canvas.getByRole('toolbar',{name:'Create flow elements'}).count(),0);assert.equal(await canvas.locator('[data-flow-output],[data-flow-input]').count(),0);
  await canvas.getByRole('button',{name:'Start design walkthrough',exact:true}).click();await canvas.locator('[data-flow-choice="screenArrival"]').click();await canvas.getByRole('button',{name:'Open current responsibility',exact:true}).click();await studio.locator('.behavior-workbench').waitFor();
  await componentTask(page,'Verify');await exclusive(page);await returnToParent(page,'Hospital reception');await componentView(page,'Value connections');await exclusive(page);
  const wiring=studio.locator('.component-connections-canvas');assert.equal(await wiring.getByRole('button',{name:'Add owned component',exact:true}).count(),0);assert.equal(await wiring.getByRole('button',{name:'Connect values',exact:true}).count(),0);
  const after=await downloadComponent(page),afterCheck=await backend(context,'/component-designs/check',after,session);assert.equal(afterCheck.check.documentHash,beforeCheck.check.documentHash);assert.deepEqual(after,before,'Viewer inspection and task navigation cannot mutate the canonical document');
 },{context:viewer,session:viewerSession});await viewer.close();await admin.close();
 assert.deepEqual(errors,[]);console.log('Component journey browser acceptance passed: three tasks and first editing action, atomic top-down creation, explicit/bottom-up implementation, direct reuse, native typed wiring and public bindings, saved process context, independent experiments, native model retention and Viewer inspection.');
}finally{await browser.close();}
