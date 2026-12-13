import assert from 'node:assert/strict';
import fs from 'node:fs/promises';

export const componentWorkspace=page=>page.locator('.component-workspace');
export async function componentFrames(page){await page.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(resolve))));}
export async function restoreComponentCanvas(page){
  const restore=componentWorkspace(page).locator('.canvas-controls button[aria-pressed="true"][aria-label^="Restore "]');
  if(!await restore.count())return null;
  const label=await restore.first().getAttribute('aria-label');await restore.first().click();return label?.replace(/^Restore /,'Expand ')||null;
}
export async function openWorkspace(page){
  await page.locator('.studio-shell:not([inert])').waitFor();const studio=componentWorkspace(page);if(await studio.isVisible())return studio;
  const nav=page.getByRole('navigation',{name:'Studio planes and workspaces'}),expand=page.getByRole('button',{name:'Expand main sidebar',exact:true});
  if(await expand.isVisible())await expand.click();const entry=nav.getByRole('button',{name:/^Interface & behavior/});
  if(!await entry.isVisible())await nav.getByRole('button',{name:'Components',exact:true}).click();await entry.click();await studio.waitFor();return studio;
}
export async function closeDocument(page){
  const menu=componentWorkspace(page).locator('details[open]').filter({has:page.locator('summary').filter({hasText:/^Document$/})});if(await menu.count())await menu.locator('summary').click();
}
export async function openDocument(page){
  await restoreComponentCanvas(page);const studio=componentWorkspace(page),menu=studio.locator('details').filter({has:page.locator('summary').filter({hasText:/^Document$/})});
  await menu.waitFor();if(await menu.getAttribute('open')===null)await menu.locator('summary').click();return menu;
}
export async function documentAction(page,label){const menu=await openDocument(page);const action=menu.getByRole('button',{name:label,exact:true});await action.click();}
export async function downloadComponent(page,label='Export workspace'){
  const expand=await restoreComponentCanvas(page),pending=page.waitForEvent('download');await documentAction(page,label);
  const downloaded=await pending,body=JSON.parse(await fs.readFile(await downloaded.path(),'utf8'));
  const menu=componentWorkspace(page).locator('details[open]').filter({has:page.locator('summary').filter({hasText:/^Document$/})});
  if(await menu.count())await menu.locator('summary').click();
  if(expand){const button=componentWorkspace(page).getByRole('button',{name:expand,exact:true});if(await button.count())await button.click();}
  return body;
}
export async function createComponent(page,name,{task='design',purpose=''}={}){
  await restoreComponentCanvas(page);await closeDocument(page);const studio=componentWorkspace(page),newButton=studio.getByRole('button',{name:'New component',exact:true});
  if(!await newButton.isVisible())await openDocument(page);await newButton.click();
  const dialog=page.locator('dialog[open]');await dialog.getByRole('textbox',{name:'New component name',exact:true}).fill(name);
  await dialog.getByRole('textbox',{name:'Component purpose',exact:true}).fill(purpose);
  await dialog.getByRole('combobox',{name:'Starting task',exact:true}).selectOption(task);
  await dialog.getByRole('button',{name:'Create component',exact:true}).click();await studio.locator('[data-current-component]').filter({hasText:name}).waitFor();
  return studio;
}
export async function componentTask(page,label){
  await restoreComponentCanvas(page);await closeDocument(page);const studio=componentWorkspace(page);await studio.getByRole('navigation',{name:'Component tasks'}).getByRole('button',{name:label,exact:true}).click();
  await page.locator(`[data-workspace-task="${label.toLowerCase()}"]`).waitFor();await componentFrames(page);
}
const views={
  'Process flow':{task:'Design',nav:'Design view',id:'flow'},'Value connections':{task:'Design',nav:'Design view',id:'children'},'Components & wiring':{task:'Design',nav:'Design view',id:'children',label:'Value connections'},
  'Inputs & calculations':{task:'Implement',nav:'Implementation tools',id:'interface',choice:'Calculate values'},Data:{task:'Implement',nav:'Implementation tools',id:'data',choice:'Define data'},State:{task:'Implement',nav:'Implementation tools',id:'state',choice:'Remember information'},Messages:{task:'Implement',nav:'Implementation tools',id:'messages',choice:'Exchange messages'},'Workflow implementation':{task:'Implement',nav:'Implementation tools',id:'workflow',choice:'Coordinate tasks'},
  Overview:{task:'Verify',nav:'Verification views'},'Process walkthrough':{task:'Verify',nav:'Verification views',id:'flow'},'Component contract':{task:'Verify',nav:'Verification views',id:'tests'},'Tests & evaluation':{task:'Verify',nav:'Verification views',id:'tests',label:'Component contract'},'Current model experiment':{task:'Verify',nav:'Verification views'},
};
export async function componentView(page,label,{create=false}={}){
  const view=views[label];assert.ok(view,'Unknown component view '+label);await componentTask(page,view.task);
  const studio=componentWorkspace(page),button=studio.getByRole('navigation',{name:view.nav}).getByRole('button',{name:view.label||label,exact:true});
  if(await button.count())await button.click();else{
    assert.ok(create&&view.choice,'The requested capability has not been authored: '+label);
    const choice=studio.getByRole('button',{name:new RegExp('^'+view.choice+'(?:\\s|$)')});if(!await choice.isVisible())await studio.getByRole('button',{name:'Add capability',exact:true}).click();await choice.click();
  }
  if(view.id)await studio.locator(`[data-component-view="${view.id}"]`).waitFor();await componentFrames(page);
}
export async function openOutline(page){
  await restoreComponentCanvas(page);await closeDocument(page);const studio=componentWorkspace(page),show=studio.getByRole('button',{name:'Show components',exact:true});if(await show.isVisible())await show.click();return studio;
}
export async function chooseComponent(page,name){
  const studio=await openOutline(page);await studio.getByRole('button',{name:'Reusable components',exact:true}).click();
  await studio.locator('.library-definition').filter({has:page.getByText(name,{exact:true})}).click();
  await studio.locator('[data-current-component]').filter({hasText:name}).waitFor();await componentFrames(page);
}
export async function componentProperties(page){
  const studio=componentWorkspace(page),panel=studio.getByRole('region',{name:'Component properties',exact:true});
  if(!await panel.isVisible())await studio.getByRole('button',{name:'Component properties',exact:true}).click();return panel;
}
export async function componentDraftKeys(page,userID){return page.evaluate(id=>new Promise(resolve=>{const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts'),get=tx.objectStore('drafts').getAllKeys();tx.oncomplete=()=>{resolve(get.result.filter(key=>key.startsWith('user:'+id+':')));db.close();};};}),userID);}
export async function savedComponentDraft(page,userID){return page.evaluate(id=>new Promise(resolve=>{const request=indexedDB.open('lce-studio-drafts',2);request.onsuccess=()=>{const db=request.result,tx=db.transaction('drafts'),get=tx.objectStore('drafts').get('user:'+id+':component-design');tx.oncomplete=()=>{resolve(get.result?JSON.parse(get.result.data):null);db.close();};};}),userID);}
