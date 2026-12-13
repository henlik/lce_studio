// Run against a disposable authenticated studio after the production web build.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace,createComponent,componentTask,componentView,documentAction,downloadComponent} from './browser-component-journey-helper.mjs';

const base=process.env.STUDIO_URL||'http://127.0.0.1:8080';
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const context=await browser.newContext({viewport:{width:1512,height:1100}}),page=await context.newPage(),errors=[];
page.on('pageerror',error=>errors.push(error.message));
page.on('dialog',dialog=>dialog.accept());
const studio=page.locator('.component-workspace'),canvas=()=>studio.locator('.component-flow');
const inspector=()=>canvas().locator('.canvas-context-inspector');
const frames=()=>page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));
async function canvasContext(){return canvas().evaluate(element=>{const viewport=element.querySelector('.flow-viewport');return{left:viewport.scrollLeft,top:viewport.scrollTop,zoom:element.querySelector('.canvas-zoom')?.textContent,selected:element.querySelector('.flow-node.selected')?.getAttribute('data-flow-node'),inspector:element.querySelector('.canvas-context-inspector')?.getAttribute('aria-label')}});}
async function exportModel(target=page){
  const area=target.locator('.component-workspace'),flow=area.locator('.component-flow');
  const restore=flow.getByRole('button',{name:/^Restore (control |component )?flow$/i}),expanded=await restore.count()>0;
  if(expanded)await restore.click();
  const model=await downloadComponent(target,'Export workspace');
  if(expanded)await flow.getByRole('button',{name:/^Expand (control |component )?flow$/i}).click();
  return model;
}
async function closeSettings(){if(await inspector().isVisible()){await inspector().getByRole('button',{name:'Close canvas settings',exact:true}).click();await inspector().waitFor({state:'hidden'});}}
async function fit(){await canvas().getByRole('button',{name:/^Fit (control |component )?flow$/i}).click();await frames();}
async function backgroundPoint(){
  return canvas().locator('.flow-viewport').evaluate(viewport=>{
    const b=viewport.getBoundingClientRect();
    const matrix=viewport.querySelector('svg')?.getScreenCTM(),width=244*(matrix?.a||1),height=116*(matrix?.d||1);
    for(const fy of [.3,.55,.75,.15])for(const fx of [.4,.2,.7,.55]){
      const x=b.left+b.width*fx,y=b.top+b.height*fy,element=document.elementFromPoint(x,y);
      const free=[[0,0],[width/2,0],[width,0],[0,height/2],[width,height/2],[0,height],[width/2,height],[width,height]].every(([dx,dy])=>{
        const target=document.elementFromPoint(x+dx,y+dy);
        return x+dx<b.right-2&&y+dy<b.bottom-2&&target?.closest('svg')&&!target.closest('[data-flow-node],[data-flow-edge],.canvas-context-inspector');
      });
      if(free&&element?.closest('svg'))return{x,y};
    }
    throw Error('The canvas has no visible empty placement point.');
  });
}
async function addStep(kind,label){
  await closeSettings();await fit();await canvas().getByRole('button',{name:'Add '+kind+' step',exact:true}).click();
  const point=await backgroundPoint();await page.mouse.click(point.x,point.y);
  await inspector().waitFor();
  await inspector().getByRole('textbox',{name:'Selected flow node label',exact:true}).fill(label);
  await inspector().getByRole('textbox',{name:'Selected flow node label',exact:true}).press('Tab');
  const node=canvas().locator('[data-flow-node]').filter({has:page.locator('title',{hasText:label})});
  const id=await node.getAttribute('data-flow-node');assert.ok(id,'a canvas placement must create a selectable node');return id;
}
async function connect(source,target,kind='sequence',label=''){
  await closeSettings();await fit();
  const output=canvas().locator(`[data-flow-output="${source}"]`),input=canvas().locator(`[data-flow-input="${target}"]`);
  const a=await output.boundingBox(),b=await input.boundingBox();assert.ok(a&&b,'both canvas connection handles must be available');
  const hits=await page.evaluate(({a,b})=>({source:document.elementFromPoint(a.x+a.width/2,a.y+a.height/2)?.closest('[data-flow-output]')?.getAttribute('data-flow-output'),target:document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)?.closest('[data-flow-input],[data-flow-node]')?.getAttribute('data-flow-input')||document.elementFromPoint(b.x+b.width/2,b.y+b.height/2)?.closest('[data-flow-node]')?.getAttribute('data-flow-node')}),{a,b});
  assert.equal(hits.source,source,'the output handle must be visible for a genuine pointer connection');assert.equal(hits.target,target,'the target handle must not be covered by another card');
  await page.mouse.move(a.x+a.width/2,a.y+a.height/2);await page.mouse.down();
  await page.mouse.move(b.x+b.width/2,b.y+b.height/2,{steps:14});await page.mouse.up();
  await inspector().waitFor();
  await inspector().getByRole('combobox',{name:'Flow edge kind',exact:true}).selectOption(kind);
  await inspector().getByRole('textbox',{name:'Flow edge label',exact:true}).fill(label);
  await inspector().getByRole('textbox',{name:'Flow edge label',exact:true}).press('Tab');
  assert.equal(await inspector().getByRole('textbox',{name:'Flow edge label',exact:true}).inputValue(),label);
}
async function inspectNode(id){await closeSettings();await canvas().locator(`[data-flow-node="${id}"]`).click();await inspector().waitFor();}
async function snapshot(name){await fs.mkdir('test-results',{recursive:true});await frames();const expanded=canvas().locator('.flow-canvas-shell.canvas-focus--expanded');if(await expanded.count())await expanded.screenshot({path:'test-results/'+name});else await page.screenshot({path:'test-results/'+name,fullPage:true});}
async function checkDocument(document,session){
  const response=await context.request.post(base+'/api/component-designs/check',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:document});
  assert.equal(response.status(),200);return(await response.json()).check;
}
// Measure the rendered path rather than duplicating the routing algorithm.
// A badge can be moved aside for legibility, but its leader must still identify
// the exact condition route while a pointer gesture is in progress.
async function attachedLabels(ids,stage){
  const labels=await canvas().locator('.flow-viewport > svg').evaluate((svg,ids)=>ids.map(id=>{
    const route=svg.querySelector(`[data-flow-edge="${CSS.escape(id)}"] .arrow-line`),label=svg.querySelector(`[data-flow-label="${CSS.escape(id)}"]`),rect=label?.querySelector('rect');
    if(!route||!label||!rect)return{id,missing:true};
    const anchor={x:Number(label.getAttribute('data-label-anchor-x')),y:Number(label.getAttribute('data-label-anchor-y'))};
    const midpoint=route.getPointAtLength(route.getTotalLength()/2),box=rect.getBBox(),leader=label.querySelector(`[data-flow-label-leader="${CSS.escape(id)}"]`);
    const start=leader?.getPointAtLength(0),end=leader?.getPointAtLength(leader.getTotalLength());
    const inside=point=>point.x>=box.x-.25&&point.x<=box.x+box.width+.25&&point.y>=box.y-.25&&point.y<=box.y+box.height+.25;
    const border=point=>inside(point)?Math.min(Math.abs(point.x-box.x),Math.abs(point.x-box.x-box.width),Math.abs(point.y-box.y),Math.abs(point.y-box.y-box.height)):Infinity;
    return{id,path:route.getAttribute('d'),anchor,midpoint:{x:midpoint.x,y:midpoint.y},box:{x:box.x,y:box.y,width:box.width,height:box.height},leader:leader?.getAttribute('d'),leaderStart:start&&{x:start.x,y:start.y},leaderEnd:end&&{x:end.x,y:end.y},endBorderDistance:end?border(end):null,anchorInside:inside(anchor),text:label.querySelector('text')?.textContent};
  }),ids);
  for(const label of labels){
    assert.equal(label.missing,undefined,stage+': a labeled route must have a rendered badge '+label.id);
    assert.ok(Number.isFinite(label.anchor.x)&&Number.isFinite(label.anchor.y),stage+': finite attachment '+label.id);
    assert.ok(Math.hypot(label.anchor.x-label.midpoint.x,label.anchor.y-label.midpoint.y)<.25,stage+': anchor must stay on its own rendered route '+label.id);
    assert.ok(label.box.width>0&&label.box.height>0,stage+': visible badge extent '+label.id);
    if(label.leader){
      assert.ok(Math.hypot(label.leaderStart.x-label.anchor.x,label.leaderStart.y-label.anchor.y)<.25,stage+': leader starts on its own route '+label.id);
      assert.ok(label.endBorderDistance<.25,stage+': leader ends on its own badge border '+label.id);
    }else assert.equal(label.anchorInside,true,stage+': an offset badge requires an explicit attachment '+label.id);
  }
  return labels;
}
async function dragWithAttachedLabels(id,ids,{dx=66,dy=42,stage=id,zoom=false}={}){
  await closeSettings();await fit();
  if(zoom){await canvas().getByRole('button',{name:/^Zoom (control |component )?flow in$/i}).click();await frames();}
  const node=canvas().locator(`[data-flow-node="${id}"]`);await node.scrollIntoViewIfNeeded();
  const box=await node.boundingBox();assert.ok(box);const x=box.x+box.width*.42,y=box.y+box.height*.52;
  const before=await attachedLabels(ids,stage+' before drag'),transform=await node.getAttribute('transform');
  await page.mouse.move(x,y);await page.mouse.down();
  try{
    await page.mouse.move(x+dx*.55,y+dy*.55,{steps:8});await frames();
    assert.equal(await canvas().locator('.flow-canvas-stage.dragging').count(),1,stage+': test must inspect a live pointer drag');
    const live=await attachedLabels(ids,stage+' pointer held');
    assert.notEqual(await node.getAttribute('transform'),transform,stage+': the source or target must really move');
    assert.ok(live.some((label,i)=>label.path!==before[i].path),stage+': moving an endpoint must update an attached route during the gesture');
    await page.mouse.move(x+dx,y+dy,{steps:8});await frames();await attachedLabels(ids,stage+' before release');
  }finally{await page.mouse.up();}
  await frames();await attachedLabels(ids,stage+' after release');
}
function denseLabelDocument(){
  const node=(id,kind,label)=>({id,kind,label}),edge=(id,source,target,kind,label)=>({id,source,target,kind,label});
  const flow={entry:'begin',nodes:[node('begin','start','Request received'),node('first','decision','Sending review'),node('second','decision','Receiving review'),node('missing','wait','Await missing information'),node('available','wait','Await receiving availability'),node('reassess','wait','Await reassessment'),node('alternate','wait','Await alternate handoff'),node('finish','end','Handoff complete')],edges:[
    edge('begin-review','begin','first','sequence','Begin explicit request review'),
    edge('send-receive','first','second','branch','Confirmed receiving handoff with the complete reviewed information and an acknowledged destination'),
    edge('missing-information','first','missing','branch','Information remains incomplete and the sender must await the requested response'),
    edge('response-supplied','missing','first','repeat','Requested information supplied for another sending review'),
    edge('return-review','second','first','repeat','Receiver requests another review before accepting the same handoff'),
    edge('receiver-available','second','available','branch','Receiving availability confirmed and the destination can accept responsibility'),
    edge('transfer-accepted','available','finish','sequence','Transfer accepted by the available destination'),
    edge('interrupted-review','first','reassess','interrupt','Review interrupted and a separate reassessment must be acknowledged'),
    edge('reassessment-result','reassess','second','sequence','Reassessment result supplied to the receiving review'),
    edge('alternate-disposition','second','alternate','interrupt','Alternate disposition requires an explicitly acknowledged receiving handoff'),
    edge('alternate-accepted','alternate','finish','sequence','Alternate destination accepts the handoff'),
  ]};
  return{schemaVersion:1,root:'test.route-label-attachment',definitions:[{id:'test.route-label-attachment',version:'1.0.0',name:'Route label attachment',description:'A bounded visual regression for labeled handoffs, reverse routes and crowded conditions.',ports:[],aspects:[],children:[],connections:[],flow,editor:{flowPositions:{begin:{x:430,y:35},first:{x:430,y:220},second:{x:430,y:650},missing:{x:60,y:435},available:{x:850,y:435},reassess:{x:60,y:825},alternate:{x:850,y:825},finish:{x:430,y:1080}}}}]};
}

try{
  const session=await loginBrowser(context,base);await page.goto(base);await openWorkspace(page);
  await createComponent(page,'Canvas-authored review',{task:'design',purpose:'Review explicit outcomes and wait for missing information.'});
  await componentView(page,'Process flow');
  await canvas().waitFor();
  assert.equal(await canvas().locator('.design-walkthrough').count(),0,'Design contains authoring; walkthrough controls belong to Verify');
  const expand=canvas().getByRole('button',{name:/^Expand (control |component )?flow$/i});await expand.click();
  assert.equal(await canvas().locator('.flow-editor').count(),0,'direct authoring must not require a form beneath the canvas');
  const start=await addStep('start','Arrival'),end=await addStep('end','Review completed');

  // One placement creates the call and its owned responsibility together.
  const review=await addStep('responsibility','Review work');
  assert.equal(await inspector().getByRole('button',{name:'Create responsibility',exact:true}).count(),0,'placing a responsibility must not require a second creation step');
  let exported=await exportModel(),owner=exported.definitions.find(d=>d.name==='Canvas-authored review');assert.ok(owner);
  const rootID=owner.id;assert.equal(owner.flow.entry,start);
  const reviewNode=owner.flow.nodes.find(n=>n.id===review),child=owner.children.find(c=>c.id===reviewNode.childId);
  assert.equal(child?.name,'Review work','the placed call must reference the owned placeholder created in its overlay');
  assert.equal(child.definitionId,undefined,'authoring a responsibility must not claim a runtime implementation');

  // Refine the selected occurrence, return to its parent, and reuse that same
  // definition in a second occurrence through the canvas settings.
  await inspector().getByRole('button',{name:/^Decompose\b/}).click();
  await page.waitForFunction(()=>document.querySelector('[data-current-component]')?.textContent?.trim()==='Review work');await canvas().waitFor();
  assert.equal(await canvas().getByRole('button',{name:'Add responsibility step',exact:true}).count(),1,'a new child implementation must open its own empty canvas');
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);
  const implementation=owner.children.find(c=>c.id===child.id).definitionId;
  assert.ok(implementation&&exported.definitions.some(d=>d.id===implementation));
  await studio.locator('.component-breadcrumbs').getByRole('button',{name:'Canvas-authored review',exact:true}).click();await canvas().waitFor();
  await canvas().getByRole('button',{name:/^Expand (control |component )?flow$/i}).click();await inspectNode(review);
  await inspector().getByRole('textbox',{name:'Canvas responsibility name',exact:true}).fill('Review responsibility');
  await inspector().getByRole('textbox',{name:'Canvas responsibility name',exact:true}).press('Tab');
  await closeSettings();await canvas().getByRole('button',{name:'Reuse component',exact:true}).click();
  await inspector().getByRole('combobox',{name:'Reuse component definition',exact:true}).selectOption(implementation);
  await inspector().getByRole('button',{name:'Add reusable component',exact:true}).click();
  await page.waitForFunction(()=>document.querySelector('.component-flow .canvas-context-inspector')?.getAttribute('aria-label')==='Configure flow step');
  const reused=await canvas().locator('.flow-node.selected').getAttribute('data-flow-node');assert.ok(reused&&reused!==review);
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);
  const shared=owner.children.filter(c=>c.definitionId===implementation);assert.equal(shared.length,2);assert.notEqual(shared[0].id,shared[1].id);
  assert.equal(owner.children.find(c=>c.id===child.id).name,'Review responsibility','renaming an occurrence must retain its identity');
  await inspector().getByRole('button',{name:'Remove flow step',exact:true}).click();
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);
  assert.equal(owner.flow.nodes.some(n=>n.id===reused),false);assert.equal(Object.hasOwn(owner.editor?.flowPositions||{},reused),false,'removing a step must remove its saved canvas coordinates');
  const decision=await addStep('decision','Review outcome'),waiting=await addStep('wait','Await more information');

  // Every arrow uses the pointer gesture, including labeled branches and a loop.
  await connect(start,review);await connect(review,decision);
  await connect(decision,end,'branch','Approved');await connect(decision,waiting,'branch','Needs more information');
  await connect(waiting,review,'repeat','Response supplied');
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);
  assert.equal(owner.flow.edges.length,5);
  assert.deepEqual(owner.flow.edges.filter(e=>e.source===decision).map(e=>[e.target,e.kind,e.label]).sort(),[[end,'branch','Approved'],[waiting,'branch','Needs more information']].sort());
  const repeat=owner.flow.edges.find(e=>e.source===waiting&&e.target===review);assert.equal(repeat.kind,'repeat');assert.equal(repeat.label,'Response supplied');
  const beforeMove=structuredClone(owner),beforeCheck=await checkDocument(exported,session);assert.equal(beforeCheck.draftValid,true);
  assert.ok(beforeMove.editor?.flowPositions?.[review],'placing the responsibility must save its canvas location');
  assert.equal(beforeCheck.issues.some(issue=>issue.path.includes('.flow')&&issue.phase!=='run'),false,'the pointer-authored flow must satisfy the same flow checker');

  // Drag in a zoomed view and verify position metadata, semantic stability and reload.
  const labeledEdges=owner.flow.edges.filter(edge=>edge.label).map(edge=>edge.id);
  await dragWithAttachedLabels(review,labeledEdges,{zoom:true,stage:'zoomed connected responsibility'});
  await dragWithAttachedLabels(decision,labeledEdges,{dx:58,dy:32,stage:'condition source'});
  await dragWithAttachedLabels(end,labeledEdges,{dx:-52,dy:30,stage:'condition target'});
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);
  assert.deepEqual(owner.flow,beforeMove.flow,'moving a step must not rewrite control semantics');
  const moved=owner.editor?.flowPositions?.[review];assert.ok(moved&&Number.isFinite(moved.x)&&Number.isFinite(moved.y),'a graph drag must persist finite owner-scoped coordinates');
  assert.notDeepEqual(moved,beforeMove.editor?.flowPositions?.[review]);
  assert.equal((await checkDocument(exported,session)).documentHash,beforeCheck.documentHash,'layout metadata must not change semantic identity');
  const arrowCount=owner.flow.edges.length;
  await closeSettings();await fit();await canvas().locator(`[data-flow-output="${review}"]`).click();await page.keyboard.press('Escape');
  await inspectNode(decision);assert.equal(await inspector().getAttribute('aria-label'),'Configure flow step');
  assert.equal((await exportModel()).definitions.find(d=>d.id===rootID).flow.edges.length,arrowCount,'Escape must cancel an unfinished connection');
  await closeSettings();await snapshot('component-flow-canvas-authoring-desktop.png');
  await canvas().getByRole('button',{name:/^Restore (control |component )?flow$/i}).click();
  await inspectNode(decision);await frames();const remembered=await canvasContext();
  await componentTask(page,'Implement');assert.equal(await canvas().count(),0,'the implementation task replaces the plan canvas');
  await componentView(page,'Process flow');await inspector().waitFor();await frames();
  assert.deepEqual(await canvasContext(),remembered,'returning from implementation restores the selected plan step and viewport');
  await page.waitForFunction(({userID,rootID,review,moved,decision})=>new Promise(resolve=>{
    const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{
      const db=request.result,transaction=db.transaction('drafts'),get=transaction.objectStore('drafts').get('user:'+userID+':component-design');
      transaction.oncomplete=()=>{let matches=false;try{const draft=JSON.parse(get.result.data),position=draft.project.definitions.find(d=>d.id===rootID).editor.flowPositions[review];matches=position.x===moved.x&&position.y===moved.y&&draft.flowStates?.[rootID]?.selection?.id===decision;}catch{}db.close();resolve(matches);};
    };
  }),{userID:session.user.id,rootID,review,moved,decision});
  await page.reload();await openWorkspace(page);await canvas().waitFor();
  await inspector().waitFor();await frames();assert.deepEqual(await canvasContext(),remembered,'reload restores plan selection, inspector and viewport');
  exported=await exportModel();owner=exported.definitions.find(d=>d.id===rootID);assert.deepEqual(owner.editor.flowPositions[review],moved);assert.deepEqual(owner.flow,beforeMove.flow);

  // A mobile editor remains inside the canvas and closes without losing selection focus.
  await page.setViewportSize({width:390,height:844});await canvas().getByRole('button',{name:/^Expand (control |component )?flow$/i}).click();await fit();await inspectNode(decision);await frames();
  const bounds=await inspector().evaluate(element=>{
    const b=element.getBoundingClientRect(),s=element.closest('.flow-canvas-stage').getBoundingClientRect();
    return{left:b.left,right:b.right,top:b.top,bottom:b.bottom,stageLeft:s.left,stageRight:s.right,stageTop:s.top,stageBottom:s.bottom,width:innerWidth,height:innerHeight};
  });
  assert.ok(bounds.left>=Math.max(0,bounds.stageLeft)-1&&bounds.right<=Math.min(bounds.width,bounds.stageRight)+1,'mobile overlay must stay horizontally inside the canvas');
  assert.ok(bounds.top>=Math.max(0,bounds.stageTop)-1&&bounds.bottom<=Math.min(bounds.height,bounds.stageBottom)+1,'mobile overlay must remain visible within the expanded canvas');
  assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false);
  await snapshot('component-flow-canvas-authoring-mobile.png');await page.keyboard.press('Escape');await inspector().waitFor({state:'hidden'});
  assert.equal(await canvas().locator(`[data-flow-node="${decision}"]`).evaluate(element=>element===document.activeElement),true,'closing canvas settings must return focus to the selected step');
  await page.keyboard.press('Escape');assert.equal(await canvas().getByRole('button',{name:/^Expand (control |component )?flow$/i}).count(),1);

  // Dense and reverse routes must retain a visible relationship to their own
  // condition. This also exercises badge displacement around nearby cards.
  await page.setViewportSize({width:1512,height:1100});
  const dense=denseLabelDocument(),denseCheck=await checkDocument(dense,session);
  assert.equal(denseCheck.draftValid,true);
  assert.equal(denseCheck.issues.some(issue=>issue.path.includes('.flow')&&issue.phase!=='run'),false,'the dense attachment fixture has a complete, explicitly repeated flow');
  const chooser=page.waitForEvent('filechooser');await documentAction(page,'Open workspace JSON');
  await(await chooser).setFiles({name:'route-label-attachment.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(dense))});
  await studio.locator('[data-current-component]').filter({hasText:'Route label attachment'}).waitFor();await componentView(page,'Process flow');await canvas().waitFor();
  await canvas().getByRole('button',{name:/^Expand (control |component )?flow$/i}).click();await fit();
  const denseIDs=dense.definitions[0].flow.edges.map(edge=>edge.id),denseBefore=await attachedLabels(denseIDs,'dense initial layout');
  assert.ok(denseBefore.some(label=>label.leader),'the crowded fixture must exercise visible offset-label attachments');
  const outgoing=canvas().locator('[data-flow-label="send-receive"]');await outgoing.hover();await frames();
  assert.equal(await canvas().locator('[data-flow-edge="send-receive"]').evaluate(element=>element.classList.contains('hovered')),true,'hovering a separate-layer condition must identify its own arrow');
  assert.equal(await canvas().locator('[data-flow-edge="return-review"]').evaluate(element=>element.classList.contains('hovered')),false,'a reverse arrow must retain its separate condition identity');
  await dragWithAttachedLabels('first',denseIDs,{dx:70,dy:36,stage:'dense forward source and reverse target'});
  await dragWithAttachedLabels('second',denseIDs,{dx:-62,dy:-28,stage:'dense forward target and reverse source'});
  const denseAfter=await exportModel();assert.deepEqual(denseAfter.definitions[0].flow,dense.definitions[0].flow,'routing labels and moving endpoints must preserve every authored outcome');
  assert.equal((await checkDocument(denseAfter,session)).documentHash,denseCheck.documentHash,'label attachment and layout must not alter semantic evidence identity');
  await closeSettings();await fit();await attachedLabels(denseIDs,'dense final layout');await snapshot('component-flow-label-attachment.png');
  await canvas().getByRole('button',{name:/^Restore (control |component )?flow$/i}).click();await page.setViewportSize({width:390,height:844});

  // An automatically arranged example must expose its entry beneath the
  // in-canvas palette, including when that palette wraps on a phone.
  await documentAction(page,'Hospital reception example');await canvas().waitFor();await frames();
  await page.waitForFunction(()=>{
    const flow=document.querySelector('.component-flow'),entry=flow?.querySelector('[data-flow-node="arrival"]'),palette=flow?.querySelector('.flow-palette'),viewport=flow?.querySelector('.flow-viewport');
    if(!entry||!palette||!viewport)return false;
    const a=entry.getBoundingClientRect(),p=palette.getBoundingClientRect(),v=viewport.getBoundingClientRect();
    return a.top>=p.bottom-1&&a.left>=v.left-1&&a.right<=v.right+1&&a.top>=v.top-1;
  });

  // Viewer inspection and walkthrough remain usable, while palette and gestures cannot mutate.
  const viewerName='canvas-viewer-'+Date.now(),viewerPassword='isolated-canvas-viewer-password';
  const created=await context.request.post(base+'/api/auth/users',{headers:{Origin:new URL(base).origin,'X-CSRF-Token':session.csrfToken},data:{username:viewerName,displayName:'Canvas viewer',password:viewerPassword,role:'viewer'}});assert.equal(created.status(),201);
  const viewerContext=await browser.newContext({viewport:{width:1280,height:1000}});
  try{
    const signedIn=await viewerContext.request.post(base+'/api/auth/login',{headers:{Origin:new URL(base).origin},data:{username:viewerName,password:viewerPassword}});assert.equal(signedIn.status(),200);
    const viewer=await viewerContext.newPage();viewer.on('pageerror',error=>errors.push(error.message));await viewer.goto(base);const viewerStudio=await openWorkspace(viewer);
    await documentAction(viewer,'Hospital reception example');
    const readonly=viewerStudio.locator('.component-flow');await readonly.waitFor();
    assert.equal(await readonly.getByRole('button',{name:/^Add (responsibility|decision|wait|start|end) step$/}).count(),0);
    assert.equal(await readonly.locator('[data-flow-output],[data-flow-input]').count(),0,'read-only canvases must not offer editable connection handles');
    const before=await exportModel(viewer),first=readonly.locator('[data-flow-node="entryRouting"]');await first.scrollIntoViewIfNeeded();
    const b=await first.boundingBox();assert.ok(b);await viewer.mouse.move(b.x+b.width*.4,b.y+b.height*.5);await viewer.mouse.down();await viewer.mouse.move(b.x+b.width*.4+50,b.y+b.height*.5+30,{steps:10});await viewer.mouse.up();
    await first.click();const settings=readonly.locator('.canvas-context-inspector');await settings.waitFor();
    assert.equal(await settings.getByRole('button',{name:'Save flow step',exact:true}).count(),0);
    const after=await exportModel(viewer);assert.deepEqual(after,before,'Viewer inspection or drag attempts must not change model or layout metadata');
    await settings.getByRole('button',{name:'Close canvas settings',exact:true}).click();
    await componentView(viewer,'Process walkthrough');await readonly.getByRole('button',{name:'Start design walkthrough',exact:true}).click();await readonly.locator('[data-flow-choice="screenArrival"]').click();
    assert.equal(await readonly.locator('[data-flow-node="entryRouting"]').getAttribute('class').then(value=>value.includes('current')),true);
  }finally{await viewerContext.close();}
  assert.deepEqual(errors,[]);
  console.log('In-canvas flow authoring acceptance passed: create owned calls, place decisions/waits, drag arrows, inline branch labels, repeat edge, live source/target label attachment, dense bidirectional handoffs, zoomed node movement, metadata-only positions, reload, Escape cancellation, mobile overlay bounds and Viewer inspection.');
}catch(error){console.error('Authoring acceptance failed:',error);console.error('Browser errors:',errors);await snapshot('component-flow-canvas-authoring-failure.png').catch(()=>{});throw error;}finally{await browser.close();}
