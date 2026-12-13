// Run against a disposable authenticated studio after the production web build.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {chooseComponent,componentFrames,componentProperties,componentView,componentWorkspace,createComponent,documentAction,downloadComponent,openOutline,openWorkspace,savedComponentDraft} from './browser-component-journey-helper.mjs';

const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const errors=[];
await fs.mkdir('test-results',{recursive:true});
const outline=page=>componentWorkspace(page).getByRole('complementary',{name:'Current design components',exact:true});
async function thisDesign(page,root){
  await openOutline(page);const side=outline(page);
  await page.waitForFunction(id=>document.querySelector('[aria-label="Current design components"]')?.getAttribute('data-outline-root')===id,root);
  assert.equal(await side.getByRole('button',{name:'This design',exact:true}).getAttribute('aria-pressed'),'true','opening a design context must reveal its current hierarchy');
  return side;
}
async function rows(page){return outline(page).locator('.hierarchy-row').evaluateAll(elements=>elements.map(element=>({name:element.querySelector('strong')?.textContent,definition:element.getAttribute('data-outline-definition'),path:JSON.parse(element.getAttribute('data-outline-path')),child:element.getAttribute('data-outline-child')})));}
async function activePath(page,path,definition){
  await page.waitForFunction(expected=>{
    const active=document.querySelectorAll('[aria-label="Current design components"] .hierarchy-row.active');
    return active.length===1&&active[0].getAttribute('data-outline-path')===JSON.stringify(expected.path)&&active[0].getAttribute('data-outline-definition')===expected.definition;
  },{path,definition});
}
async function openHome(page,name){
  const studio=componentWorkspace(page);await studio.getByRole('button',{name:'Workspace home',exact:true}).click();
  const home=studio.getByRole('region',{name:'Component workspace home',exact:true});await home.waitFor();
  await home.getByRole('button',{name:'Open '+name,exact:true}).click();await studio.locator('[data-current-component]').filter({hasText:name}).waitFor();await componentFrames(page);
}
async function closeSettings(page){const close=componentWorkspace(page).getByRole('button',{name:'Close canvas settings',exact:true});if(await close.isVisible())await close.click();}
async function check(context,document,session){
  const response=await context.request.post(base+'/api/component-designs/check',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:document});
  assert.equal(response.status(),200);return(await response.json()).check;
}
async function savedSelection(page,userID,path){
  await page.waitForFunction(({userID,path})=>new Promise(resolve=>{
    const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts'),get=tx.objectStore('drafts').get('user:'+userID+':component-design');tx.oncomplete=()=>{let ready=false;try{const saved=JSON.parse(get.result.data);ready=saved.workspaceScreen==='editor'&&JSON.stringify(saved.selection.path)===JSON.stringify(path);}catch{}db.close();resolve(ready);};};
  }),{userID,path});
}
async function screenshot(page,name){await page.screenshot({path:'test-results/'+name,fullPage:true,animations:'disabled'});}
async function loadExample(page){
  await documentAction(page,'Hospital reception example');
  await page.waitForFunction(()=>{const workspace=document.querySelector('.component-workspace');return workspace?.getAttribute('aria-busy')==='false'&&workspace.querySelector('[data-current-component]')?.textContent?.trim()==='Hospital reception';});
}

const context=await browser.newContext({viewport:{width:1366,height:1000}}),page=await context.newPage();
page.on('pageerror',error=>errors.push(error.message));page.on('dialog',dialog=>dialog.accept());
try{
  const session=await loginBrowser(context,base);await page.goto(base);await openWorkspace(page);await loadExample(page);
  const studio=componentWorkspace(page),example=await downloadComponent(page),designA=example.definitions.find(definition=>definition.id===example.root);
  await thisDesign(page,designA.id);const exampleRows=await rows(page);
  assert.equal(exampleRows[0].name,'Hospital reception');assert.ok(exampleRows.some(row=>row.name==='Routine intake'));assert.ok(exampleRows.some(row=>row.name==='Emergency handoff'));
  const entry=designA.children.find(child=>child.name==='Entry routing');assert.ok(entry?.definitionId);

  // Starting another top-level design changes the outline context, never the
  // canonical root used by publication or the original example's hierarchy.
  await createComponent(page,'Independent outline design',{purpose:'Keep this design’s responsibilities separate from another saved design.'});
  let model=await downloadComponent(page),designB=model.definitions.find(definition=>definition.name==='Independent outline design');assert.ok(designB);assert.equal(model.root,designA.id);
  await thisDesign(page,designB.id);assert.deepEqual((await rows(page)).map(row=>row.name),['Independent outline design']);await activePath(page,[designB.id],designB.id);
  const properties=await componentProperties(page);await properties.getByRole('textbox',{name:'Component name',exact:true}).fill('Independent outline work');await properties.getByRole('textbox',{name:'Component name',exact:true}).press('Tab');await closeSettings(page);
  await thisDesign(page,designB.id);assert.deepEqual((await rows(page)).map(row=>row.name),['Independent outline work']);

  // Add, rename and remove an owned placeholder through the native editor.
  await componentView(page,'Value connections');const wiring=studio.locator('.component-connections-canvas');await wiring.getByRole('button',{name:'Add owned component',exact:true}).click();
  const responsibility=wiring.getByRole('textbox',{name:'Selected responsibility name',exact:true});await responsibility.fill('Temporary owned work');await responsibility.press('Tab');
  await thisDesign(page,designB.id);assert.deepEqual((await rows(page)).map(row=>row.name),['Independent outline work','Temporary owned work']);
  await responsibility.fill('Renamed owned work');await responsibility.press('Tab');assert.deepEqual((await rows(page)).map(row=>row.name),['Independent outline work','Renamed owned work']);
  await wiring.getByRole('button',{name:'Remove occurrence',exact:true}).click();await componentFrames(page);assert.deepEqual((await rows(page)).map(row=>row.name),['Independent outline work']);

  // Distinct occurrences of one definition must remain distinct tree locations.
  await componentView(page,'Process flow');const flow=studio.locator('.component-flow');
  for(const name of ['First routing occurrence','Second routing occurrence']){
    await closeSettings(page);await flow.getByRole('button',{name:'Reuse component',exact:true}).click();
    await flow.getByRole('combobox',{name:'Reuse component definition',exact:true}).selectOption(entry.definitionId);await flow.getByRole('button',{name:'Add reusable component',exact:true}).click();
    const field=flow.getByRole('textbox',{name:'Canvas responsibility name',exact:true});await field.fill(name);await field.press('Tab');
  }
  model=await downloadComponent(page);designB=model.definitions.find(definition=>definition.id===designB.id);const [first,second]=designB.children;
  assert.equal(first.definitionId,entry.definitionId);assert.equal(second.definitionId,entry.definitionId);assert.notEqual(first.id,second.id);assert.equal(model.root,designA.id);assert.deepEqual(model.definitions.find(definition=>definition.id===designA.id),designA);
  await closeSettings(page);await thisDesign(page,designB.id);const bRows=await rows(page);assert.deepEqual(bRows.map(row=>row.name),['Independent outline work','First routing occurrence','Second routing occurrence']);
  const beforeNavigation=await downloadComponent(page),beforeCheck=await check(context,beforeNavigation,session);assert.equal(beforeCheck.draftValid,true);

  await openHome(page,designA.name);await thisDesign(page,designA.id);assert.deepEqual(await rows(page),exampleRows);
  await openHome(page,designB.name);await thisDesign(page,designB.id);assert.deepEqual(await rows(page),bRows);
  await chooseComponent(page,designA.name);await thisDesign(page,designA.id);assert.deepEqual(await rows(page),exampleRows);
  await chooseComponent(page,designB.name);await thisDesign(page,designB.id);assert.deepEqual(await rows(page),bRows);
  await outline(page).getByRole('button').filter({has:page.getByText('First routing occurrence',{exact:true})}).click();await thisDesign(page,designB.id);await activePath(page,[designB.id,first.id],entry.definitionId);assert.deepEqual(await rows(page),bRows,'drilling into a child retains its parent and sibling occurrences');
  await outline(page).getByRole('button').filter({has:page.getByText('Second routing occurrence',{exact:true})}).click();await thisDesign(page,designB.id);await activePath(page,[designB.id,second.id],entry.definitionId);assert.deepEqual(await rows(page),bRows);
  await componentView(page,'Overview');await studio.locator('.available-experiments').getByRole('button',{name:/^Entry routing · Calculation tests and evaluation/}).click();await studio.locator('.behavior-workbench').waitFor();
  await thisDesign(page,designB.id);await activePath(page,[designB.id,second.id],entry.definitionId);assert.deepEqual(await rows(page),bRows,'an independent experiment retains the exact current occurrence and its parent context');
  await savedSelection(page,session.user.id,[designB.id,second.id]);await page.reload();await openWorkspace(page);await thisDesign(page,designB.id);await activePath(page,[designB.id,second.id],entry.definitionId);assert.deepEqual(await rows(page),bRows,'reload restores the selected occurrence and its original design context');
  const afterReload=await downloadComponent(page);assert.deepEqual(afterReload,beforeNavigation,'Home, library, drill and reload navigation must preserve the canonical document');assert.equal((await check(context,afterReload,session)).documentHash,beforeCheck.documentHash);
  const recovered=await savedComponentDraft(page,session.user.id);assert.equal(recovered.project.root,designA.id);await screenshot(page,'component-outline-shared-occurrence.png');

  // Directly opening a reusable definition intentionally starts its own outline;
  // subsequently drilling from the parent must use that occurrence's path again.
  const leafName=model.definitions.find(definition=>definition.id===entry.definitionId).name;
  await chooseComponent(page,leafName);await thisDesign(page,entry.definitionId);assert.deepEqual((await rows(page)).map(row=>row.name),[leafName]);await activePath(page,[entry.definitionId],entry.definitionId);
  await openHome(page,designB.name);await thisDesign(page,designB.id);await outline(page).getByRole('button').filter({has:page.getByText('First routing occurrence',{exact:true})}).click();await thisDesign(page,designB.id);await activePath(page,[designB.id,first.id],entry.definitionId);
  assert.deepEqual(await downloadComponent(page),beforeNavigation);await screenshot(page,'component-outline-active-design.png');

  // Viewer uses the same context navigation without authoring privileges.
  const username='outline-viewer-'+Date.now(),password='isolated-outline-viewer-password';
  const created=await context.request.post(base+'/api/auth/users',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:{username,displayName:'Outline inspection',password,role:'viewer'}});assert.equal(created.status(),201);
  const viewerContext=await browser.newContext({viewport:{width:1366,height:1000}});
  try{
    const login=await viewerContext.request.post(base+'/api/auth/login',{headers:{Origin:new URL(base).origin},data:{username,password}});assert.equal(login.status(),200);const viewerSession=await login.json(),viewer=await viewerContext.newPage();viewer.on('pageerror',error=>errors.push(error.message));
    await viewer.goto(base);await openWorkspace(viewer);await loadExample(viewer);await thisDesign(viewer,designA.id);const original=await downloadComponent(viewer),hash=(await check(viewerContext,original,viewerSession)).documentHash;
    await outline(viewer).getByRole('button').filter({has:viewer.getByText('Routine intake',{exact:true})}).click();await thisDesign(viewer,designA.id);assert.deepEqual(await rows(viewer),exampleRows);
    await chooseComponent(viewer,leafName);await thisDesign(viewer,entry.definitionId);await activePath(viewer,[entry.definitionId],entry.definitionId);assert.deepEqual((await rows(viewer)).map(row=>row.name),[leafName]);
    await openHome(viewer,designA.name);await thisDesign(viewer,designA.id);await outline(viewer).getByRole('button').filter({has:viewer.getByText('Entry routing',{exact:true})}).click();await thisDesign(viewer,designA.id);await activePath(viewer,[designA.id,entry.id],entry.definitionId);
    assert.equal(await componentWorkspace(viewer).getByRole('button',{name:'New component',exact:true}).isDisabled(),true);assert.equal(await componentWorkspace(viewer).locator('.flow-palette').count(),0);
    const inspected=await downloadComponent(viewer);assert.deepEqual(inspected,original);assert.equal((await check(viewerContext,inspected,viewerSession)).documentHash,hash);await screenshot(viewer,'component-outline-viewer.png');
  }finally{await viewerContext.close();}
  assert.deepEqual(errors,[]);console.log('Component outline browser acceptance passed: independent design creation, live rename/add/remove, Home/library context switches, parent/sibling preservation, exact shared-occurrence highlight, reload, direct reuse inspection and immutable Viewer navigation.');
}catch(error){await screenshot(page,'component-outline-failure.png').catch(()=>{});console.error('Outline browser errors:',errors);throw error;}finally{await browser.close();}
