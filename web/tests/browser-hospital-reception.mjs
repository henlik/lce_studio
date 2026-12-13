// Explicit bundled-example loading preserves the engineer's current draft and stays honest about execution.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace,openOutline,documentAction,downloadComponent,createComponent,componentTask,componentView,chooseComponent,componentFrames} from './browser-component-journey-helper.mjs';
const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const fixture=JSON.parse(await fs.readFile(new URL('../../examples/component-designs/hospital-reception.json',import.meta.url),'utf8'));
const root=fixture.definitions.find(d=>d.id===fixture.root),entry=fixture.definitions.find(d=>d.id==='health.reception.entry-routing'),history=fixture.definitions.find(d=>d.id==='health.reception.observation-history');assert.ok(root&&entry&&history);
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const page=await browser.newPage({viewport:{width:1440,height:1000}}),errors=[];page.on('pageerror',error=>errors.push(error.message));page.on('dialog',dialog=>dialog.accept());
const studio=page.locator('.component-workspace');await fs.mkdir('test-results',{recursive:true});
try{
 const session=await loginBrowser(page.context(),base);await page.goto(base);await openWorkspace(page);
 assert.equal(await studio.locator('.library-definition').count(),0,'first use does not load an example implicitly');
 await createComponent(page,'Private draft before reception',{task:'implement',purpose:'Retain my authored source before loading a public example.'});await componentView(page,'Data',{create:true});
 const editor=studio.locator('.embedded-component-aspect');await editor.getByRole('button',{name:'Advanced JSON',exact:true}).click();const buffer=editor.getByRole('textbox',{name:'Advanced data JSON',exact:true}),pendingText=(await buffer.inputValue())+'\n ';await buffer.fill(pendingText);
 await documentAction(page,'Hospital reception example');await studio.getByRole('alert').filter({hasText:'Apply pending JSON or use Export recovery copy'}).waitFor();assert.equal((await studio.locator('[data-current-component]').textContent()).trim(),'Private draft before reception');assert.equal(await buffer.inputValue(),pendingText);
 const recovery=await downloadComponent(page,'Export recovery copy');assert.ok(Object.values(recovery.editorStates).some(state=>state.jsonText===pendingText));
 await editor.getByRole('button',{name:'Reset data JSON',exact:true}).click();await documentAction(page,'Hospital reception example');await studio.locator('[data-current-component]').filter({hasText:root.name}).waitFor();
 assert.equal(await studio.getByRole('navigation',{name:'Component tasks'}).getByRole('button',{name:'Design',exact:true}).getAttribute('aria-current'),'page');assert.equal(await studio.getByRole('navigation',{name:'Design view'}).getByRole('button',{name:'Process flow',exact:true}).getAttribute('aria-pressed'),'true');
 const loaded=await downloadComponent(page);assert.equal(loaded.root,fixture.root);assert.deepEqual(loaded.definitions.map(d=>d.id),fixture.definitions.map(d=>d.id));
 const fresh=await downloadComponent(page,'Export recovery copy');assert.deepEqual(fresh.inputs,{});assert.deepEqual(fresh.editorStates,{});assert.equal(fresh.evidence,null);assert.deepEqual(fresh.contractCache,[]);
 await page.waitForFunction(id=>new Promise(resolve=>{const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts'),rows=tx.objectStore('drafts').getAll();tx.oncomplete=()=>{resolve(rows.result.some(row=>row.key.startsWith('user:'+id+':component-design:backup:')&&row.data.includes('Private draft before reception')));db.close()};tx.onerror=()=>{db.close();resolve(false)}}}),session.user.id);
 await openOutline(page);await studio.getByRole('button',{name:'This design',exact:true}).click();for(const child of root.children)assert.ok((await studio.locator('.hierarchy-row').allTextContents()).some(text=>text.includes(child.name)),child.name+' is discoverable in its owning hierarchy');
 await page.evaluate(()=>scrollTo(0,0));await componentFrames(page);await page.screenshot({path:'test-results/hospital-reception-top-down.png',fullPage:true,animations:'disabled'});
 let rootEvaluations=0;page.on('request',request=>{if(request.method()==='POST'&&new URL(request.url()).pathname==='/api/components/evaluate')rootEvaluations++;});
 await componentView(page,'Overview');await studio.locator('.readiness').waitFor();assert.ok((await studio.locator('.readiness').textContent()).match(/unavailable|unsupported|not supported|independent|walkthrough/i),'the mixed reception draft distinguishes design review from combined execution');
 await componentView(page,'Component contract');for(const label of ['Evaluate component','Run component tests']){const action=studio.getByRole('button',{name:label,exact:true});if(await action.count())assert.equal(await action.isDisabled(),true,'the Reception root must not offer a runnable hierarchy');}assert.equal(rootEvaluations,0);
 await chooseComponent(page,entry.name);await componentView(page,'Component contract');await studio.getByRole('button',{name:'Run component tests',exact:true}).click();await studio.locator('.hierarchy-evidence pre').waitFor();const report=JSON.parse(await studio.locator('.hierarchy-evidence pre').textContent());assert.equal(report.passed,true);assert.equal(report.cases.length,4);
 await chooseComponent(page,history.name);await componentView(page,'State');await componentTask(page,'Verify');const state=studio.locator('.embedded-component-aspect');await state.locator('[aria-current="page"]').filter({hasText:'Scenario'}).waitFor();assert.equal(await state.getByRole('tab',{name:'File',exact:true}).count(),0);await state.getByRole('button',{name:'Run scenario',exact:true}).click();await state.locator('.state-notice').filter({hasText:'Independent final expectations passed'}).waitFor();
 await page.evaluate(()=>scrollTo(0,0));await componentFrames(page);await page.screenshot({path:'test-results/hospital-reception-component-example.png',fullPage:true,animations:'disabled'});assert.deepEqual(errors,[]);
 console.log('Hospital reception UI acceptance passed: task-led example loading, pending-source protection/checkpoint recovery, honest root capabilities and independent entry/history engines.');
}catch(error){await page.screenshot({path:'test-results/hospital-reception-example-failure.png',fullPage:true}).catch(()=>{});console.error('Browser errors:',errors);throw error;}finally{await browser.close();}
