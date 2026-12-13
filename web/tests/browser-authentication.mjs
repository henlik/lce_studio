// Run against a disposable studio. Accounts are independent of design resets.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {randomUUID} from 'node:crypto';

const base=process.env.STUDIO_URL||'http://127.0.0.1:8080',origin=new URL(base).origin;
const adminName=process.env.STUDIO_TEST_USERNAME,adminPassword=process.env.STUDIO_TEST_PASSWORD;
assert.ok(adminName&&adminPassword,'STUDIO_TEST_USERNAME and STUDIO_TEST_PASSWORD are required.');
const suffix=randomUUID().slice(0,8),engineerName='engineer-'+suffix,viewerName='viewer-'+suffix;
const initialPassword='Browser fixture '+randomUUID(),changedPassword='Changed fixture '+randomUUID();
const browser=await chromium.launch({headless:true,...(process.env.CHROMIUM_PATH?{executablePath:process.env.CHROMIUM_PATH}:{}),args:['--no-sandbox']});
const context=await browser.newContext({viewport:{width:1440,height:1000},acceptDownloads:true});
const page=await context.newPage(),errors=[];
page.on('pageerror',error=>errors.push(error.message));
async function session(ctx=context){const r=await ctx.request.get(base+'/api/auth/session');assert.equal(r.status(),200);return r.json();}
async function call(path,method='GET',body,ctx=context,expected=200){
 const auth=await session(ctx),headers={Origin:origin,...(!['GET','HEAD','OPTIONS'].includes(method)?{'X-CSRF-Token':auth.csrfToken}: {})};
 const r=await ctx.request.fetch(base+'/api'+path,{method,headers,...(body===undefined?{}:{data:body})});assert.equal(r.status(),expected,`${method} ${path} returned ${r.status()}`);return expected===204?undefined:r.json();
}
async function login(name,password,target=page){
 await target.getByRole('heading',{name:'Sign in to your studio'}).waitFor();
 await target.getByLabel('Username',{exact:true}).fill(name);await target.getByLabel('Password',{exact:true}).fill(password);
 await target.getByRole('button',{name:'Sign in',exact:true}).click();await target.getByRole('button',{name:'Sign out',exact:true}).waitFor();
}
async function logout(target=page){await target.getByRole('button',{name:'Sign out',exact:true}).click();await target.getByRole('heading',{name:'Sign in to your studio'}).waitFor();}
async function configuration(){
 const expand=page.getByRole('button',{name:'Expand main sidebar',exact:true});if(await expand.isVisible())await expand.click();
 const nav=page.getByRole('navigation',{name:'Studio planes and workspaces'}),group=nav.getByRole('button',{name:'Components',exact:true});
 if(await group.getAttribute('aria-expanded')!=='true')await group.click();
 await nav.getByRole('button',{name:/^Component definitions/}).click();
 await page.getByRole('button',{name:'Configuration language',exact:true}).click();
 await page.locator('.configuration-studio').waitFor();return page.locator('.configuration-studio');
}
async function createComponent(name){const studio=await configuration();await studio.getByRole('button',{name:'+ New component',exact:true}).click();await studio.getByRole('textbox',{name:'Component symbol',exact:true}).fill(name);await studio.getByRole('button',{name:'Create component',exact:true}).click();await page.waitForFunction(name=>document.querySelector('.active-path')?.textContent===`components/${name}/component.lce`,name);}
async function ownDrafts(userID){return page.evaluate(id=>new Promise((resolve,reject)=>{const r=indexedDB.open('lce-studio-drafts',2);r.onsuccess=()=>{const tx=r.result.transaction('drafts'),rows=tx.objectStore('drafts').getAll();tx.oncomplete=()=>{resolve(rows.result.filter(row=>row.key.startsWith('user:'+id+':')));r.result.close()};tx.onerror=()=>reject(tx.error)}}),userID);}
async function createUser(name,role){
 const form=page.getByRole('group',{name:'Create account',exact:true});await form.getByLabel('Username',{exact:true}).fill(name);await form.getByLabel('Display name',{exact:true}).fill(name);await form.getByLabel('Initial password',{exact:true}).fill(initialPassword);await form.getByRole('combobox').selectOption(role);await form.getByRole('button',{name:'Create account',exact:true}).click();await page.getByRole('group',{name,exact:true}).waitFor();
}
try{
 await fs.mkdir('test-results',{recursive:true});
 const initial=await session();await page.goto(base);
 if(initial.setupRequired){
  assert.ok(process.env.STUDIO_SETUP_TOKEN,'STUDIO_SETUP_TOKEN is required for first-account browser setup.');
  await page.getByRole('heading',{name:'Set up the administrator'}).waitFor();await page.getByLabel('Setup token',{exact:true}).fill(process.env.STUDIO_SETUP_TOKEN);
  await page.getByLabel('Username',{exact:true}).fill(adminName);await page.getByLabel('Display name',{exact:true}).fill('Browser administrator');await page.getByLabel('Password',{exact:true}).fill(adminPassword);await page.getByRole('button',{name:'Create administrator',exact:true}).click();await page.getByRole('button',{name:'Sign out',exact:true}).waitFor();
 }else await login(adminName,adminPassword);
 const admin=await session();assert.equal(admin.user.role,'admin');
 const cookie=(await context.cookies()).find(cookie=>cookie.name==='lce_studio_session');assert.ok(cookie?.httpOnly);assert.equal(cookie.sameSite,'Strict');assert.equal(await page.evaluate(()=>document.cookie.includes('lce_studio_session')),false);
 await logout();await page.getByLabel('Username',{exact:true}).fill(adminName);await page.getByLabel('Password',{exact:true}).fill('Wrong fixture password');await page.getByRole('button',{name:'Sign in',exact:true}).click();await page.getByRole('alert').filter({hasText:'Invalid username or password'}).waitFor();assert.equal(await page.locator('.studio-shell').count(),0);
 await login(adminName,adminPassword);
 await page.getByRole('button',{name:'Manage accounts',exact:true}).click();await createUser(engineerName,'engineer');await createUser(viewerName,'viewer');
 let users=await call('/auth/users');const engineer=users.find(user=>user.username===engineerName),viewer=users.find(user=>user.username===viewerName);assert.ok(engineer&&viewer);
 if(users.filter(user=>user.role==='admin'&&user.active).length===1){const own=page.getByRole('group',{name:adminName,exact:true});await own.getByRole('combobox').selectOption('viewer');await own.getByRole('button',{name:'Save '+adminName,exact:true}).click();await page.getByRole('alert').filter({hasText:'Keep at least one active administrator'}).waitFor();await own.getByRole('combobox').selectOption('admin');}
 await page.getByRole('button',{name:'Close account settings',exact:true}).click();
 await createComponent('AdminPrivate'+suffix.replace(/[0-9]/g,'x'));
 // These pages share the HttpOnly cookie. Merely discovering the existing
 // session must leave its peer intact; explicit logout/login invalidates peers.
 const sibling=await context.newPage();await sibling.goto(base);await sibling.getByRole('button',{name:'Sign out',exact:true}).waitFor();
 assert.equal(await page.getByRole('button',{name:'Sign out',exact:true}).isVisible(),true,'opening a second tab must not log out the first');
 await logout(sibling);await page.getByRole('heading',{name:'Sign in to your studio'}).waitFor();assert.equal(await page.locator('.studio-shell').count(),0,'peer logout must unmount private draft buffers');
 await login(engineerName,initialPassword,sibling);await page.waitForTimeout(250);
 assert.equal(await page.locator('.studio-shell').count(),0,'peer login must not expose the previous account workspace');
 assert.equal(await sibling.getByRole('button',{name:'Sign out',exact:true}).isVisible(),true,'peer invalidation must not produce a logout broadcast loop');
 assert.equal((await session()).user.id,engineer.id);await sibling.close();
 const adminDrafts=await ownDrafts(admin.user.id);assert.ok(adminDrafts.some(row=>row.data.includes('AdminPrivate')));
 await login(engineerName,initialPassword);assert.equal(await page.getByRole('button',{name:'Manage accounts',exact:true}).count(),0);
 const studio=await configuration();const exported=page.waitForEvent('download');await studio.getByRole('button',{name:'Export source',exact:true}).click();const downloaded=await exported;assert.equal((await fs.readFile(await downloaded.path(),'utf8')).includes('AdminPrivate'),false,'another account must not adopt the administrator draft');
 await createComponent('EngineerPrivate'+suffix.replace(/[0-9]/g,'x'));
 const project=await call('/example');project.id='auth-browser-'+suffix;project.name='Engineer-authored fixture';await call('/projects','POST',project,context,200);await call('/projects/'+encodeURIComponent(project.id),'DELETE',undefined,context,204);
 const secondary=await browser.newContext();const secondaryLogin=await secondary.request.post(base+'/api/auth/login',{headers:{Origin:origin},data:{username:engineerName,password:initialPassword}});assert.equal(secondaryLogin.status(),200);
 await page.getByRole('button',{name:'Change password',exact:true}).click();await page.getByLabel('Current password',{exact:true}).fill(initialPassword);await page.getByLabel('New password',{exact:true}).fill(changedPassword);await page.getByRole('button',{name:'Save new password',exact:true}).click();await page.getByRole('heading',{name:'Sign in to your studio'}).waitFor();assert.equal((await session(secondary)).authenticated,false,'password change revokes the other session');await secondary.close();
 await login(viewerName,initialPassword);assert.equal(await page.getByRole('button',{name:'Manage accounts',exact:true}).count(),0);await page.getByText('Read-only access',{exact:true}).waitFor();
 const create=page.getByRole('button',{name:'+ Component',exact:true});await create.waitFor();assert.equal(await create.isDisabled(),true);await call('/projects','POST',project,context,403);await call('/auth/users','GET',undefined,context,403);
 await page.setViewportSize({width:390,height:844});assert.equal(await page.evaluate(()=>document.documentElement.scrollWidth>innerWidth+1),false,'account toolbar mobile overflow');await page.screenshot({path:'test-results/authentication-viewer-mobile.png',fullPage:true});await page.setViewportSize({width:1440,height:1000});
 const adminContext=await browser.newContext();const adminLogin=await adminContext.request.post(base+'/api/auth/login',{headers:{Origin:origin},data:{username:adminName,password:adminPassword}});assert.equal(adminLogin.status(),200);
 await call('/auth/users/'+encodeURIComponent(viewer.id),'PATCH',{active:false},adminContext);
 await page.locator('.system-library').getByRole('button',{name:'Refresh',exact:true}).click();await page.getByRole('heading',{name:'Sign in to your studio'}).waitFor();await page.getByText('Your session ended. Sign in again to continue.',{exact:true}).waitFor();await adminContext.close();
 await login(adminName,adminPassword);await configuration();assert.ok((await ownDrafts(admin.user.id)).some(row=>row.data.includes('AdminPrivate')));assert.equal((await ownDrafts(admin.user.id)).some(row=>row.data.includes('EngineerPrivate')),false);
 await page.getByRole('button',{name:'Manage accounts',exact:true}).click();
 let viewerRow=page.getByRole('group',{name:viewerName,exact:true});await viewerRow.getByRole('combobox').selectOption('engineer');await viewerRow.getByRole('checkbox',{name:'Account active',exact:true}).check();await viewerRow.getByRole('button',{name:'Save '+viewerName,exact:true}).click();await page.getByRole('status').filter({hasText:'Account updated.'}).waitFor();
 viewerRow=page.getByRole('group',{name:viewerName,exact:true});await viewerRow.getByLabel('New password for '+viewerName,{exact:true}).fill(changedPassword);await viewerRow.getByRole('button',{name:'Reset password',exact:true}).click();await page.getByRole('status').filter({hasText:'Password reset.'}).waitFor();
 await page.getByRole('button',{name:'Close account settings',exact:true}).click();
 users=await call('/auth/users');assert.equal(users.find(user=>user.id===viewer.id).role,'engineer');assert.equal(users.find(user=>user.id===viewer.id).active,true);await call('/auth/users/'+encodeURIComponent(engineer.id),'PATCH',{active:false});await call('/auth/users/'+encodeURIComponent(viewer.id),'PATCH',{active:false});
 assert.deepEqual(errors,[]);console.log('Authentication browser acceptance passed: setup/sign-in, wrong credentials, HttpOnly cookie, account administration, last-admin protection, engineer writes, viewer restrictions, password/session revocation, cross-tab account fencing, per-user browser drafts and mobile toolbar.');
}catch(error){await page.screenshot({path:'test-results/authentication-failure.png',fullPage:true}).catch(()=>{});console.error('Browser page errors:',errors);throw error;}finally{await browser.close();}
