import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace,componentView,chooseComponent,documentAction,downloadComponent,componentFrames} from './browser-component-journey-helper.mjs';
const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const document=JSON.parse(await fs.readFile(new URL('../../examples/component-designs/hospital-reception.json',import.meta.url),'utf8'));
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const page=await browser.newPage({viewport:{width:1512,height:1100}}),errors=[];
page.on('pageerror',error=>errors.push(error.message));page.on('dialog',dialog=>dialog.accept());
const studio=page.locator('.component-workspace'),canvas=()=>studio.locator('.component-flow');
const definition=id=>document.definitions.find(d=>d.id===id);
async function choose(id,view='Process walkthrough'){await chooseComponent(page,definition(id).name);await componentView(page,view);await canvas().waitFor();}
async function start(){await canvas().getByRole('button',{name:/^(Start|Restart) design walkthrough$/}).click();}
async function edge(id){await canvas().locator(`[data-flow-choice="${id}"]`).click();}
async function current(id,owner='health.reception'){assert.equal(await canvas().locator('.walk-current strong').textContent(),definition(owner).flow.nodes.find(n=>n.id===id).label);}
async function exportModel(){return downloadComponent(page,'Export workspace');}
async function canvasContext(){return canvas().evaluate(element=>{const viewport=element.querySelector('.flow-viewport');return{left:viewport.scrollLeft,top:viewport.scrollTop,zoom:element.querySelector('.canvas-zoom')?.textContent,selected:element.querySelector('.flow-arrow.selected')?.getAttribute('data-flow-edge'),inspector:element.querySelector('.canvas-context-inspector')?.getAttribute('aria-label')}});}
async function screenshot(name){await page.evaluate(()=>scrollTo(0,0));await page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));await page.screenshot({path:'test-results/'+name,fullPage:true});}
await fs.mkdir('test-results',{recursive:true});
try{
 const session=await loginBrowser(page.context(),base);await page.goto(base);await openWorkspace(page);
 await documentAction(page,'Hospital reception example');await componentView(page,'Process walkthrough');await canvas().waitFor();
 assert.equal(await canvas().locator('[data-flow-output],[data-flow-input]').count(),0,'verification is a read-only design walkthrough even for an engineer');
 assert.equal(await canvas().locator('[data-flow-edge]').count(),definition('health.reception').flow.edges.length);
 assert.equal(await canvas().locator('.flow-arrow.interrupt').count(),4);assert.ok(await canvas().locator('.flow-node.decision').count());
 await start();await current('arrival');await edge('screenArrival');await current('entryRouting');await edge('assessRoute');await edge('routeRoutine');await current('routineIntake');
 for(const id of ['intakeBeforeClinical','clinicalBeforeDispatch','acceptedConsultation'])await edge(id);await current('consultationAccepted');assert.equal(await canvas().locator('.flow-node.current').getAttribute('data-flow-node'),'consultationAccepted');
 await start();for(const id of ['screenArrival','assessRoute','routeEmergency','acceptedEmergency'])await edge(id);await current('emergencyAccepted');assert.equal((await canvas().locator('.walk-trace').textContent()).includes(definition('health.reception').flow.nodes.find(n=>n.id==='routineIntake').label),false);
 await start();for(const id of ['screenArrival','assessRoute','routeAwaitAssessment'])await edge(id);await current('awaitAssessment');assert.equal(await canvas().locator('[data-flow-choice="repeatScreening"]').isDisabled(),true);await canvas().getByRole('button',{name:'Acknowledge wait',exact:true}).click();await edge('repeatScreening');await current('entryRouting');await edge('interruptScreening');await current('emergencyHandoff');
 // The flow step opens the referenced responsibility rather than a copied card.
 await canvas().getByRole('button',{name:'Open current responsibility',exact:true}).click();await studio.locator('[data-current-component]').filter({hasText:definition('health.reception.emergency-handoff').name}).waitFor();assert.equal(await canvas().locator('[data-flow-edge]').count(),definition('health.reception.emergency-handoff').flow.edges.length);
 await studio.locator('.component-breadcrumbs').getByRole('button',{name:definition('health.reception').name,exact:true}).click();await canvas().waitFor();await componentFrames(page);await current('emergencyHandoff');
 assert.ok((await canvas().locator('.walk-trace').textContent()).includes('Assessment response or reassessment'),'returning to the parent resumes its chosen repeated path');
 // Nested clinical flow and repeat path preserve the historical arrival tag.
 await choose('health.reception.clinical-readiness');await start();
 for(const id of ['beginPresentingCapture','recordPresentingObservation','assessPresentingObservation','arrivalFeverIdentified','tagBeforeAuthorization','checkProtocolAuthorization','protocolAuthorized'])await edge(id);
 await canvas().getByRole('button',{name:'Acknowledge wait',exact:true}).click();
 for(const id of ['protocolTaskDisposition','protocolFollowedByReassessment','recordReassessment','assessReassessment','considerClinicalRelease','checkClinicalRelease','clinicianReleased'])await edge(id);
 await current('clinicalReady','health.reception.clinical-readiness');assert.equal((await canvas().locator('.walk-trace li').allTextContents()).filter(text=>text.includes('Record the historical fever-arrival tag')).length,1);
 // Edit an authored arrow, then prove the semantic flow survives export/reload.
 await choose('health.reception','Process flow');await canvas().locator('[data-flow-edge="routeRoutine"]').focus();await canvas().locator('[data-flow-edge="routeRoutine"]').press('Enter');
 await canvas().getByRole('textbox',{name:'Flow edge label',exact:true}).fill('Routine path reviewed');await canvas().getByRole('textbox',{name:'Flow edge label',exact:true}).press('Tab');
 let exported=await exportModel();assert.equal(exported.definitions.find(d=>d.id==='health.reception').flow.edges.find(e=>e.id==='routeRoutine').label,'Routine path reviewed');
 await componentFrames(page);const remembered=await canvasContext();
 await choose('health.reception.clinical-readiness');await current('clinicalReady','health.reception.clinical-readiness');
 await chooseComponent(page,definition('health.reception').name);await canvas().waitFor();await componentFrames(page);assert.deepEqual(await canvasContext(),remembered,'each definition retains its own plan selection and viewport');
 await page.waitForFunction(({userID})=>new Promise(resolve=>{const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts'),get=tx.objectStore('drafts').get('user:'+userID+':component-design');tx.oncomplete=()=>{let matches=false;try{const saved=JSON.parse(get.result.data);matches=saved.flowStates?.['health.reception']?.selection?.id==='routeRoutine'&&saved.project.definitions.find(d=>d.id==='health.reception').flow.edges.find(e=>e.id==='routeRoutine').label==='Routine path reviewed';}catch{}db.close();resolve(matches);};};}),{userID:session.user.id});
 await page.reload();await openWorkspace(page);await canvas().waitFor();await componentFrames(page);assert.deepEqual(await canvasContext(),remembered,'reload restores the selected route and its viewport');exported=await exportModel();assert.equal(exported.definitions.find(d=>d.id==='health.reception').flow.edges.find(e=>e.id==='routeRoutine').label,'Routine path reviewed');
 await canvas().getByRole('button',{name:'Close canvas settings',exact:true}).click();await screenshot('reception-connected-flow-desktop.png');
 await page.setViewportSize({width:390,height:844});await page.evaluate(()=>scrollTo(0,0));await page.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,'mobile diagram must scroll inside its viewport');
 await componentView(page,'Process walkthrough');await start();await current('arrival');await page.waitForFunction(()=>{const node=document.querySelector('.component-flow [data-flow-node="arrival"]');if(!node)return false;const v=node.closest('.flow-viewport').getBoundingClientRect(),r=node.getBoundingClientRect();return r.left>=v.left-1&&r.right<=v.right+1&&r.top>=v.top-1});await screenshot('reception-connected-flow-mobile.png');
 // A Viewer can follow design paths but has no flow authoring controls.
 const auth=await(await page.context().request.get(base+'/api/auth/session')).json(),viewerName='flow-viewer-'+Date.now(),viewerPassword='isolated-flow-viewer-password';
 const created=await page.context().request.post(base+'/api/auth/users',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':auth.csrfToken},data:{username:viewerName,displayName:'Flow viewer',password:viewerPassword,role:'viewer'}});assert.equal(created.status(),201);
 const viewerContext=await browser.newContext(),signedIn=await viewerContext.request.post(base+'/api/auth/login',{headers:{Origin:new URL(base).origin},data:{username:viewerName,password:viewerPassword}});assert.equal(signedIn.status(),200);const viewer=await viewerContext.newPage();viewer.on('pageerror',error=>errors.push(error.message));await viewer.goto(base);await viewer.locator('.studio-shell:not([inert])').waitFor();
 await openWorkspace(viewer);await documentAction(viewer,'Hospital reception example');await componentView(viewer,'Process walkthrough');const viewerStudio=viewer.locator('.component-workspace'),viewerFlow=viewerStudio.locator('.component-flow');await viewerFlow.waitFor();assert.equal(await viewerFlow.getByRole('toolbar',{name:'Create flow elements'}).count(),0);assert.equal(await viewerFlow.locator('[data-flow-output],[data-flow-input]').count(),0);await viewerFlow.getByRole('button',{name:'Start design walkthrough',exact:true}).click();await viewerFlow.locator('[data-flow-choice="screenArrival"]').click();assert.equal(await viewerFlow.locator('.walk-current strong').textContent(),definition('health.reception').flow.nodes.find(n=>n.id==='entryRouting').label);await viewerContext.close();
 assert.deepEqual(errors,[]);console.log('Connected component flow browser acceptance passed: arrows, routine/emergency branches, waits, repeat/interrupt choices, responsibility navigation, clinician-directed reassessment, editable persisted flow, Viewer browsing and mobile entry visibility.');
}catch(error){await screenshot('reception-connected-flow-failure.png').catch(()=>{});console.error('Browser errors:',errors);throw error;}finally{await browser.close();}
