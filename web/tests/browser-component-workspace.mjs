// Run against a disposable authenticated studio after the production web build.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace,openDocument,documentAction,downloadComponent,createComponent,componentView,chooseComponent,componentDraftKeys,componentFrames} from './browser-component-journey-helper.mjs';
const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const fixturePath=new URL('../../internal/componentdesign/testdata/reused-hierarchy.json',import.meta.url),fixture=JSON.parse(await fs.readFile(fixturePath,'utf8')),leaf=fixture.definitions.find(d=>d.id==='test.leaf');
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const page=await browser.newPage({viewport:{width:1512,height:1100}}),errors=[];page.on('pageerror',error=>errors.push(error.message));page.on('dialog',dialog=>dialog.accept());
const studio=page.locator('.component-workspace'),editor=()=>studio.locator('.embedded-component-aspect');
const exportDocument=()=>downloadComponent(page);
async function addOwnedRecord(name){await componentView(page,'Data',{create:true});await editor().getByRole('button',{name:'+ Record',exact:true}).click();const field=editor().getByRole('textbox',{name:'Record type name',exact:true});await field.fill(name);await field.press('Tab');}
async function importWorkspace(value){const chooser=page.waitForEvent('filechooser');await documentAction(page,'Open workspace JSON');await(await chooser).setFiles({name:'replacement.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(value))});}
await fs.mkdir('test-results',{recursive:true});
try{
 const session=await loginBrowser(page.context(),base);await page.goto(base);await openWorkspace(page);
 await createComponent(page,'Top-down root',{task:'design',purpose:'Declare a reusable boundary before choosing its implementation.'});
 await componentView(page,'Value connections');await studio.getByRole('button',{name:'Add owned component',exact:true}).click();
 const occurrenceName=studio.getByRole('textbox',{name:'Selected responsibility name',exact:true});await occurrenceName.fill('Increment responsibility');await occurrenceName.press('Tab');
 const boundary=studio.getByRole('region',{name:'Occurrence ports'});await boundary.getByRole('button',{name:'Add input port',exact:true}).click();await boundary.getByRole('textbox',{name:'Occurrence port 1 name',exact:true}).fill('value');await boundary.getByRole('button',{name:'Add output port',exact:true}).click();await boundary.getByRole('textbox',{name:'Occurrence port 2 name',exact:true}).fill('result');
 const before=await exportDocument(),rootID=before.root,occurrenceID=before.definitions.find(d=>d.id===rootID).children[0].id;
 const checked=await page.context().request.post(base+'/api/component-designs/check',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:before});assert.equal(checked.status(),200);const draftCheck=(await checked.json()).check;assert.equal(draftCheck.draftValid,true);assert.equal(draftCheck.readyToPublish,false);assert.equal(draftCheck.readyToRun,false);
 const chooser=page.waitForEvent('filechooser');await documentAction(page,'Import reusable components');await(await chooser).setFiles(fixturePath.pathname);
 await studio.getByRole('combobox',{name:'Reusable definition',exact:true}).selectOption('test.leaf');await studio.getByRole('button',{name:'Resolve with reusable definition',exact:true}).click();
 const resolved=await exportDocument(),child=resolved.definitions.find(d=>d.id===rootID).children[0];assert.equal(child.id,occurrenceID);assert.equal(child.definitionId,'test.leaf');assert.deepEqual(child.ports,before.definitions.find(d=>d.id===rootID).children[0].ports,'resolution retains the declared occurrence boundary');
 await chooseComponent(page,fixture.definitions.find(d=>d.id===fixture.root).name);await componentView(page,'Component contract');await studio.getByRole('button',{name:'Run component tests',exact:true}).click();await studio.locator('.hierarchy-evidence pre').waitFor();assert.equal(JSON.parse(await studio.locator('.hierarchy-evidence pre').textContent()).passed,true);
 // Graphical data stays with its owner; choosing an owner restores its task and model.
 await chooseComponent(page,leaf.name);await addOwnedRecord('LeafRecord');
 await createComponent(page,'Other owner',{task:'implement'});await addOwnedRecord('OtherRecord');
 await chooseComponent(page,leaf.name);await editor().getByRole('textbox',{name:'Record type name',exact:true}).waitFor();assert.equal(await editor().getByRole('textbox',{name:'Record type name',exact:true}).inputValue(),'LeafRecord');
 let exported=await exportDocument();const other=exported.definitions.find(d=>d.name==='Other owner');assert.equal(other.aspects.find(a=>a.kind==='data').body.contract.contract.records[0].name,'OtherRecord');assert.equal(exported.definitions.find(d=>d.id==='test.leaf').aspects.find(a=>a.kind==='data').body.contract.contract.records[0].name,'LeafRecord');
 await chooseComponent(page,'Other owner');await editor().getByRole('textbox',{name:'Record type name',exact:true}).waitFor();
 await page.waitForFunction(({userID,ownerID})=>new Promise(resolve=>{const r=indexedDB.open('lce-studio-drafts',2);r.onsuccess=()=>{const tx=r.result.transaction('drafts'),get=tx.objectStore('drafts').get('user:'+userID+':component-design');tx.oncomplete=()=>{let saved=false;try{const snapshot=JSON.parse(get.result.data);saved=snapshot.selection.definitionId===ownerID&&snapshot.project.definitions.find(d=>d.id===ownerID)?.aspects.some(a=>a.kind==='data'&&a.body.contract.contract.records[0]?.name==='OtherRecord');}catch{}resolve(saved);r.result.close();}}}),{userID:session.user.id,ownerID:other.id});
 await page.reload();await openWorkspace(page);await studio.locator('[data-current-component]').filter({hasText:'Other owner'}).waitFor();await editor().getByRole('textbox',{name:'Record type name',exact:true}).waitFor();assert.equal(await editor().getByRole('textbox',{name:'Record type name',exact:true}).inputValue(),'OtherRecord','reload restores the owner, task and editor without manual reselection');
 // Restore a checkpoint with identical IDs, then keep authoring its owned data.
 const replacement=await exportDocument();replacement.root=other.id;replacement.definitions.find(d=>d.id===other.id).aspects.find(a=>a.kind==='data').body.contract.contract.records[0].name='ImportedRecord';await importWorkspace(replacement);
 await componentView(page,'Data');await editor().getByText('ImportedRecord',{exact:true}).first().click();await page.waitForFunction(()=>document.querySelector('.embedded-component-aspect input[aria-label="Record type name"]')?.value==='ImportedRecord');
 const menu=await openDocument(page),recovery=menu.getByRole('combobox',{name:'Recover earlier draft',exact:true});const checkpoint=await recovery.locator('option').nth(1).getAttribute('value');assert.ok(checkpoint);await recovery.selectOption(checkpoint);
 await page.waitForFunction(()=>document.querySelector('.embedded-component-aspect input[aria-label="Record type name"]')?.value==='OtherRecord');
 const recoveredField=editor().getByRole('textbox',{name:'Record type name',exact:true});await recoveredField.fill('RecoveredRecord');await recoveredField.press('Tab');
 const recovered=await exportDocument();assert.equal(recovered.definitions.find(d=>d.id===other.id).aspects.find(a=>a.kind==='data').body.contract.contract.records[0].name,'RecoveredRecord','restored same-ID facet keeps accepting edits');
 for(const label of ['State','Messages','Workflow implementation','Inputs & calculations']){
  await componentView(page,label,{create:true});await editor().locator('.component-task-toolbar').waitFor();assert.equal(await editor().getByRole('tab',{name:'File',exact:true}).count(),0);assert.equal(await editor().locator('.ribbon-document,.document-bar').count(),0,'owned models have no standalone document toolbar');
 }
 for(const label of ['Inputs & calculations','State','Workflow implementation']){await componentView(page,label);await studio.getByRole('button',{name:'Attach owned data',exact:true}).click();await page.waitForFunction(()=>[...document.querySelectorAll('.component-workspace button')].find(button=>button.textContent?.trim()==='Attach owned data')?.disabled===false);}
 await componentView(page,'Data');await editor().getByRole('textbox',{name:'Record type name',exact:true}).waitFor();
 const complete=await exportDocument(),completedOwner=complete.definitions.find(d=>d.id===other.id);assert.deepEqual(completedOwner.aspects.map(a=>a.kind).sort(),['component','data','messages','state','workflow']);assert.equal(completedOwner.aspects.find(a=>a.kind==='data').body.contract.contract.records[0].name,'RecoveredRecord');
 const ownData=completedOwner.aspects.find(a=>a.kind==='data').body.contract.contract;for(const [kind,key]of [['component','package'],['state','machine'],['workflow','workflow']]){const body=completedOwner.aspects.find(a=>a.kind===kind).body,model=kind==='component'?body.package:body[key][key];assert.equal(model.dataContracts[0].contract.id,ownData.id);assert.match(model.dataContracts[0].digest,/^[0-9a-f]{64}$/);}
 assert.equal((await componentDraftKeys(page,session.user.id)).some(key=>/:(data|components|state|messages|workflows)$/.test(key)),false,'embedded facets must not create standalone draft writers');
 await page.evaluate(()=>scrollTo(0,0));await componentFrames(page);await page.screenshot({path:'test-results/component-workspace-desktop.png',fullPage:true,animations:'disabled'});await page.setViewportSize({width:390,height:844});await page.evaluate(()=>scrollTo(0,0));await componentFrames(page);assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,'component workspace mobile overflow');await page.screenshot({path:'test-results/component-workspace-mobile.png',fullPage:true,animations:'disabled'});
 assert.deepEqual(errors,[]);console.log('Component workspace browser acceptance passed: task-led creation, top-down boundary fulfillment, reusable hierarchy tests, five compact owned editors, data ownership and return/reload/checkpoint recovery.');
}catch(error){await page.screenshot({path:'test-results/component-workspace-failure.png',fullPage:true}).catch(()=>{});console.error('Browser errors:',errors);throw error;}finally{await browser.close();}
