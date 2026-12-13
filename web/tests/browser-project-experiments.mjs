// Real authenticated browser/API acceptance. Select an isolated studio explicitly.
import { chromium } from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import { loginBrowser } from './browser-auth-helper.mjs';

const base = process.env.STUDIO_URL;
assert.ok(base, 'STUDIO_URL must select a disposable studio.');
const browser = await chromium.launch({ headless: true, ...(process.env.CHROMIUM_PATH ? { executablePath: process.env.CHROMIUM_PATH } : {}), args: ['--no-sandbox'] });
const page = await browser.newPage({ viewport: { width: 1512, height: 1100 } });
page.setDefaultTimeout(45000);
const errors = [];
page.on('pageerror', error => errors.push(error.message));
page.on('dialog', dialog => dialog.accept());
const studio = page.locator('.experiment-workbench');

async function projectExperiments() {
  const expand = page.getByRole('button', { name: 'Expand main sidebar', exact: true });
  if (await expand.isVisible()) await expand.click();
  const nav = page.getByRole('navigation', { name: 'Studio planes and workspaces' });
  const simulation = nav.getByRole('button', { name: 'Simulation', exact: true });
  const target=nav.getByRole('button', { name: /Project experiments/ });
  for(let i=0;i<5 && !await target.isVisible();i++){await simulation.click();await page.waitForTimeout(200);}
  await target.click();
  await studio.getByRole('heading', { name: 'Experiments', exact: true }).waitFor();
}
async function get(path) {
  const response = await page.context().request.get(base + '/api' + path);
  assert.equal(response.ok(), true, await response.text());
  return response.json();
}
async function waitSuite(id) {
  const deadline = Date.now() + 180000;
  while (Date.now() < deadline) {
    const value = await get('/experiments/suites/' + id);
    if (value.cases.every(item => !['queued', 'running', 'pausing', 'resuming'].includes(item.status))) return value;
    await new Promise(resolve => setTimeout(resolve, 350));
  }
  throw new Error('The bounded reference suite did not finish.');
}
function scalarField(values, name) {
  for (const [key, value] of Object.entries(values || {})) {
    if (key === name && value.type === 'integer') return value.integer;
    if (value.type === 'record') { const found = scalarField(value.record, name); if (found !== undefined) return found; }
  }
}
async function noPageOverflow() {
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 2), false, 'The page must not overflow horizontally.');
}

try {
  console.log('Signing in and opening the real experiment workspace.');
  await loginBrowser(page.context(), base);
  await page.goto(base);
  await projectExperiments();
  await studio.getByRole('button',{name:'Plan & models',exact:true}).click();
  const modelsHTTP=page.waitForResponse(response=>response.url().endsWith('/api/experiments/models/test')&&response.request().method()==='POST');
  await studio.getByRole('button',{name:'Test all component models',exact:true}).click();
  const modelResponse=await modelsHTTP;assert.equal(modelResponse.ok(),true,await modelResponse.text());
  const checkedModels=await modelResponse.json();assert.equal(checkedModels.verified,true);assert.equal(checkedModels.passed,true);
  await studio.getByRole('table',{name:'Native model test results',exact:true}).waitFor();
  const contractDownload=page.waitForEvent('download');await studio.getByRole('button',{name:'Download data contract',exact:true}).first().click();
  const contractFile=await contractDownload;const downloadedContract=JSON.parse(await fs.readFile(await contractFile.path(),'utf8'));assert.ok(downloadedContract.digest&&downloadedContract.contract.records.length);
  await studio.getByRole('button',{name:'Datasets & matrix',exact:true}).click();
  await studio.getByRole('button',{name:'Use supplied task sets',exact:true}).click();
  await studio.getByText('60 supplied datasets loaded with exact typed rows.',{exact:true}).waitFor();
  await studio.getByText('180 cases',{exact:true}).waitFor();
  await studio.getByRole('button',{name:'Use reference expectations',exact:true}).click();
  await studio.getByText('4,320 input-hash expectations loaded',{exact:true}).waitFor();
  console.log('Supplied datasets, one-core preset, independent expectations, native model tests and exact schema download verified.');
  const reference = await get('/experiments/examples/scheduling');
  const originalDigest = reference.definition.digest;
  const inputDraft = {
    format: 'sdl.experiment-inputs.v1', name: 'Project runner browser acceptance',
    definition: reference.definition, importSpec: reference.importSpec, datasets: [], datasetInput: 'tasks',
    baseInputs: reference.baseInputs,
    axes: [{ name: 'request.algorithm', values: ['RM', 'DM', 'EDF'].map(string => ({ type: 'string', string })) }], expectationsText: '{}',
  };
  const request = inputDraft.baseInputs.request.record;
  request.coreCount = { type: 'integer', integer: 1 };
  request.heuristic = { type: 'string', string: 'FF' };
  request.sortOrder = { type: 'string', string: 'DU' };
  await studio.locator('input[aria-label="Import experiment plan JSON"]').setInputFiles({ name: 'browser-inputs.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(inputDraft)) });
  await studio.getByText('Input draft restored.', { exact: false }).waitFor();
  console.log('Pinned input draft restored; importing offset task records.');

  // Supplied asynchronous/constrained taskset-6. Its first deadline miss occurs
  // beyond the old 64-command experiment limit: RM77, DM77, EDF158.
  const fixture = '12;7;11;27\n28;2;16;23\n28;1;6;7\n34;4;6;13\n';
  await studio.locator('input[aria-label="Import experiment dataset"]').setInputFiles({ name: 'async-constrained-6.txt', mimeType: 'text/plain', buffer: Buffer.from(fixture) });
  await studio.getByRole('table', { name: 'Dataset async-constrained-6.txt', exact: true }).waitFor();
  assert.equal(await studio.getByRole('table', { name: 'Dataset async-constrained-6.txt', exact: true }).locator('tbody tr').count(), 4);
  await studio.getByText('3 cases', { exact: true }).waitFor();
  await studio.locator('summary').filter({hasText:/^Execution limits$/}).click();
  await studio.getByRole('textbox',{name:'Maximum experiment transitions',exact:true}).fill('0');
  assert.equal(await studio.getByRole('button',{name:'Run selected datasets',exact:true}).isDisabled(),true,'Invalid limits must block execution without generating a model verdict.');
  await studio.getByRole('textbox',{name:'Maximum experiment transitions',exact:true}).fill('3000000');
  await studio.getByRole('textbox',{name:'Experiment transitions per chunk',exact:true}).fill('7');
  const suiteResponse = page.waitForResponse(response => response.url().endsWith('/api/experiments/suites') && response.request().method() === 'POST');
  await studio.getByRole('button', { name: 'Run selected datasets', exact: true }).click();
  const started = await suiteResponse;
  assert.equal(started.ok(), true, await started.text());
  const initialSuite = await started.json(), finished = await waitSuite(initialSuite.id);
  console.log('Three-policy suite reached terminal states.');
  assert.equal(finished.definition.digest, originalDigest, 'Inputs and matrix must not change the pinned model.');
  assert.equal(finished.cases.length, 3);
  const records = [];
  for (const item of finished.cases) {
    const record = await get('/experiments/runs/' + item.id);
    assert.equal(record.status, 'completed', record.message);
    const algorithm = record.inputs.request.record.algorithm.string;
    assert.equal(scalarField(record.checkpoint.outputs, 'exitCode'), 4, algorithm + ' must find a simulated miss.');
    assert.equal(scalarField(record.checkpoint.outputs, 'firstMissTime'), algorithm === 'EDF' ? 158 : 77);
    assert.ok(record.checkpoint.sequence > 64, 'The saved experiment must cross the previous session limit.');
    assert.ok(record.chunkCount > 1, 'More than one durable evidence chunk is required.');
    assert.equal(record.limits.chunkTransitions,7,'The configured execution budget must survive the suite request.');
    assert.equal(record.checkpoint.verified, false, 'An empty expectation map must remain unverified.');
    records.push(record);
  }
  await studio.getByRole('button', { name: 'Refresh', exact: true }).click();
  await studio.getByRole('combobox', { name: 'Saved experiment suite', exact: true }).selectOption(initialSuite.id);
  const edfIndex = records.findIndex(record => record.inputs.request.record.algorithm.string === 'EDF');
  await studio.locator('.case-group table tbody tr').nth(edfIndex).getByRole('button', { name: 'Inspect', exact: true }).click();
  await studio.locator('.run-evidence').getByText('158', { exact: false }).first().waitFor();
  const next = studio.getByRole('button', { name: 'Load next evidence page', exact: true });
  await studio.locator('.step-list button').first().waitFor();
  for(let pageNumber=0;pageNumber<10 && await studio.locator('.step-list button').count()<records[edfIndex].checkpoint.sequence;pageNumber++){
    const response=page.waitForResponse(value=>value.url().includes('/api/experiments/runs/'+records[edfIndex].id+'/evidence?')&&value.request().method()==='GET');
    await next.click();const http=await response;assert.equal(http.ok(),true,await http.text());const body=await http.json();
    if(body.steps.length)await studio.locator('.step-list button').filter({hasText:new RegExp('^'+body.steps.at(-1).sequence+' ·')}).waitFor();
    if(!body.hasMore)break;
  }
  const plot = studio.getByRole('img', { name: 'Experiment execution timeline', exact: true });
  await plot.waitFor();
  assert.ok(await plot.locator('g[role="button"]').count() > 0, 'The timeline must contain actual recorded activities.');
  const legend=await plot.locator('g[aria-label="Activity color legend"] text').allTextContents();
  for(const label of ['T1','T2','T3','T4','Idle','Flag / miss'])assert.ok(legend.includes(label),'Missing visible legend: '+label);
  const colors=await plot.locator('g[role="button"]').evaluateAll(elements=>{
    const values={};for(const element of elements){const title=element.querySelector('title')?.textContent||'',rect=element.querySelector('rect');if(!title.startsWith('execution · ')||!rect)continue;const key=title.split(' · ')[1];(values[key]||=[]).push(rect.getAttribute('fill'));}return values;
  });
  assert.equal(new Set(Object.values(colors).map(values=>values[0])).size,4,'Each task must have a visually distinct color.');
  for(const values of Object.values(colors))assert.equal(new Set(values).size,1,'One task must retain its color across jobs.');
  await plot.locator('g[role="button"]').first().click();
  const svgDownload = page.waitForEvent('download');
  await studio.getByRole('button', { name: 'Export visible timeline SVG', exact: true }).click();
  const download = await svgDownload;
  const svg = await fs.readFile(await download.path(), 'utf8');
  assert.ok(svg.includes(records[edfIndex].id) && svg.includes(originalDigest), 'Timeline export must retain run and definition identity.');
  await fs.mkdir('test-results',{recursive:true});
  await fs.writeFile('test-results/project-experiments-timeline.svg',svg);
  await studio.locator('.run-evidence').screenshot({path:'test-results/project-experiments-timeline-desktop.png',animations:'disabled'});
  await page.setViewportSize({width:390,height:844});await noPageOverflow();
  await studio.locator('.run-evidence').screenshot({path:'test-results/project-experiments-timeline-mobile.png',animations:'disabled'});
  await page.setViewportSize({width:1512,height:1100});

  // Native inspection preserves the imported matrix in the mounted runner.
  await studio.getByRole('button', { name: 'Plan & models', exact: true }).click();
  await studio.getByRole('button', { name: 'Open native editor', exact: true }).click();
  await page.getByRole('button', { name: 'Return to project experiments', exact: true }).click();
  await studio.getByRole('button', { name: 'Datasets & matrix', exact: true }).click();
  assert.equal(await studio.getByRole('table', { name: 'Dataset async-constrained-6.txt', exact: true }).locator('tbody tr').count(), 4);

  const restoredRun = page.waitForResponse(response => response.url().endsWith('/api/experiments/runs/' + records[edfIndex].id) && response.request().method() === 'GET');
  await page.reload();
  await projectExperiments();
  assert.equal((await restoredRun).ok(), true, 'Reload must retrieve the selected run by its server identity.');
  await studio.locator('.run-evidence').waitFor();
  await studio.getByRole('button', { name: 'Datasets & matrix', exact: true }).click();

  if (process.env.STUDIO_DATASETS_PATH) {
    await studio.locator('input[aria-label="Import experiment dataset"]').setInputFiles(process.env.STUDIO_DATASETS_PATH);
    await studio.getByText('60 datasets imported and validated.', { exact: false }).waitFor();
    await studio.getByText('180 cases', { exact: true }).waitFor();
  }else{await studio.getByRole('button',{name:'Use supplied task sets',exact:true}).click();await studio.getByText('180 cases',{exact:true}).waitFor();}
  // Exercise suite-wide controls on queued work, then cancel the temporary
  // remainder so this acceptance script leaves no background suite running.
  await studio.getByRole('button',{name:'Use reference expectations',exact:true}).click();
  const budgetDetails=studio.locator('details').filter({has:page.locator('summary').filter({hasText:/^Execution limits$/})});
  if(await budgetDetails.getAttribute('open')===null)await budgetDetails.locator('summary').click();
  await studio.getByRole('textbox',{name:'Experiment transitions per chunk',exact:true}).fill('1');
  const bulkHTTP=page.waitForResponse(response=>response.url().endsWith('/api/experiments/suites')&&response.request().method()==='POST');
  await studio.getByRole('button',{name:'Run selected datasets',exact:true}).click();
  const bulkStarted=await bulkHTTP;assert.equal(bulkStarted.ok(),true,await bulkStarted.text());const bulkSuite=await bulkStarted.json();
  for(const [label,action] of [['Pause suite','pause'],['Resume suite','resume'],['Cancel unfinished cases','cancel']]){
    const response=page.waitForResponse(value=>value.url().endsWith('/api/experiments/suites/'+bulkSuite.id+'/'+action)&&value.request().method()==='POST');
    await studio.getByRole('button',{name:label,exact:true}).click();
    const result=await response;assert.equal(result.ok(),true,await result.text());
    const value=await result.json();
    if(action==='pause'){const paused=await waitSuite(bulkSuite.id);assert.ok(paused.cases.some(item=>item.status==='paused'),'Suite pause must preserve pending cases.');}
    if(action==='cancel')assert.ok(value.cases.some(item=>item.status==='cancelled'),'Suite cancellation must terminate unfinished cases.');
  }
  const cancelled=await waitSuite(bulkSuite.id);assert.ok(cancelled.cases.every(item=>!['queued','running','paused'].includes(item.status)));
  await studio.getByRole('button',{name:'Datasets & matrix',exact:true}).click();
  await fs.mkdir('test-results', { recursive: true });
  await noPageOverflow();
  await studio.screenshot({ path: 'test-results/project-experiments-desktop.png', animations: 'disabled' });
  await page.setViewportSize({ width: 390, height: 844 });
  await noPageOverflow();
  await studio.screenshot({ path: 'test-results/project-experiments-mobile.png', animations: 'disabled' });
  assert.deepEqual(errors, []);
  console.log('Project experiment browser acceptance passed: typed import, three algorithms, >64 commands, durable chunks, real activities, native model navigation, SVG provenance, responsive layout.');
} catch(error) {
  await fs.mkdir('test-results',{recursive:true});
  await page.screenshot({path:'test-results/project-experiments-failure.png',fullPage:true}).catch(()=>{});
  console.error('Browser failure at',page.url(),await studio.locator('.error').allTextContents().catch(()=>[]));
  throw error;
} finally { await browser.close(); }
