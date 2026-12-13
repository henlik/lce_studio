// Uses real HTTP APIs and a disposable authenticated studio. Never run against
// an active user's browser session or an unspecified default server.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace, createComponent, componentView, componentFrames, documentAction, downloadComponent, savedComponentDraft} from './browser-component-journey-helper.mjs';

const base = process.env.STUDIO_URL;
assert.ok(base, 'STUDIO_URL must select a disposable studio for collection scheduling browser acceptance.');
const origin = new URL(base).origin;
const bundlePath = new URL('../../examples/analysis/collection-response-time.bundle.json', import.meta.url);
const bundle = JSON.parse(await fs.readFile(bundlePath, 'utf8'));
const rootPackage = bundle.packages.find(lock => lock.package.id === bundle.root.packageId).package;
const taskStep = bundle.packages.find(lock => lock.package.id === 'sdl.analysis.collection-task-response').package;
const browser = await chromium.launch({headless: true, ...(process.env.CHROMIUM_PATH ? {executablePath: process.env.CHROMIUM_PATH} : {}), args: ['--no-sandbox']});
const page = await browser.newPage({viewport: {width: 1512, height: 1100}});
page.setDefaultTimeout(40000);
const errors = [];
page.on('pageerror', error => errors.push(error.message));
page.on('dialog', dialog => dialog.accept());
const studio = page.locator('.component-workspace');
const editor = () => studio.locator('.embedded-component-aspect');
const rootOf = workspace => workspace.definitions.find(definition => definition.id === workspace.root);
const packageOf = workspace => rootOf(workspace).aspects.find(aspect => aspect.kind === 'component').body.package;

async function dismissNotifications() {
  const dismiss = page.getByRole('button', {name: 'Dismiss notification', exact: true});
  while (await dismiss.count()) await dismiss.first().click();
}
async function nativeCalculations() {
  await componentView(page, 'Inputs & calculations');
  await editor().getByRole('button', {name: 'Calculations', exact: true}).click();
}
async function importBundle() {
  await nativeCalculations();
  const show = editor().getByRole('button', {name: 'Show library', exact: true});
  if (await show.isVisible()) await show.click();
  const palette = editor().getByRole('complementary', {name: 'Component palette'});
  const sharing = palette.locator('.palette-sharing');
  if (await sharing.getAttribute('open') === null) await sharing.locator('summary').click();
  const chooser = page.waitForEvent('filechooser');
  await palette.getByRole('button', {name: 'Import bundle', exact: true}).click();
  await (await chooser).setFiles(bundlePath.pathname);
  await editor().getByRole('button', {name: 'Select behavior node analyseTasks', exact: true}).waitFor();
}
async function importWorkspace(value) {
  const chooser = page.waitForEvent('filechooser');
  await documentAction(page, 'Open workspace JSON');
  await (await chooser).setFiles({name: 'collection-scheduling.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(value))});
}
async function fillRecord(prefix, values) {
  for (const [name, value] of Object.entries(values))
    await editor().getByRole('textbox', {name: prefix + '.' + name, exact: true}).fill(String(value));
}
async function evaluate() {
  const response = page.waitForResponse(response => response.url().endsWith('/api/components/evaluate') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Evaluate & record', exact: true}).click();
  const http = await response;
  assert.equal(http.status(), 201, await http.text());
  return http.json();
}
async function runState() {
  const response = page.waitForResponse(response => response.url().endsWith('/api/state/runs') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Run scenario', exact: true}).click();
  const http = await response;
  assert.equal(http.status(), 201, await http.text());
  const run = await http.json();
  assert.equal(run.result.passed, true, 'Independent State expectations must pass.');
  await editor().getByRole('heading', {name: 'Expectations passed', exact: true}).waitFor();
  return run;
}
async function capture(name, locator = studio) {
  await dismissNotifications();
  await locator.scrollIntoViewIfNeeded();
  await componentFrames(page);
  await locator.screenshot({path: 'test-results/collection-' + name + '.png', animations: 'disabled'});
}
function scenarioWorkspace(original, example) {
  const document = structuredClone(original);
  const state = rootOf(document).aspects.find(aspect => aspect.kind === 'state');
  state.body = {machine: example.machine, scenario: example.scenario};
  return document;
}

await fs.mkdir('test-results', {recursive: true});
try {
  const session = await loginBrowser(page.context(), base);
  await page.goto(base);
  await openWorkspace(page);
  await createComponent(page, 'Collection analysis acceptance', {task: 'implement', purpose: 'Changing task records changes the data, not the analytical graph.'});
  await componentView(page, 'Inputs & calculations', {create: true});
  await importBundle();
  const profile = editor().getByRole('combobox', {name: 'Calculation execution profile', exact: true});
  assert.equal(await profile.inputValue(), 'collections');
  const originalGraph = packageOf(await downloadComponent(page));

  await profile.selectOption('');
  const rejected = page.waitForResponse(response => response.url().endsWith('/api/components/prepare') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Validate composition', exact: true}).click();
  assert.equal((await rejected).status(), 422, 'Standard limits must reject the large nested fold, not silently raise the budget.');
  await profile.selectOption('collections');
  const admitted = page.waitForResponse(response => response.url().endsWith('/api/components/prepare') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Validate composition', exact: true}).click();
  assert.equal((await admitted).status(), 200);

  await componentView(page, 'Current model experiment');
  const suiteHTTP = page.waitForResponse(response => response.url().endsWith('/api/components/test') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Run definition tests', exact: true}).click();
  const suite = await suiteHTTP;
  assert.equal(suite.status(), 200, await suite.text());
  const cases = await suite.json();
  assert.equal(cases.passed, true);
  assert.equal(cases.cases.length, 12);

  await editor().getByRole('button', {name: 'Add record to Input tasks', exact: true}).click();
  await fillRecord('Input tasks[1]', {taskId: 'B', offset: 0, wcet: 3, deadline: 6, period: 6});
  let analytical = await evaluate();
  assert.equal(analytical.result.outputs.status.string, 'schedulable');
  assert.equal(analytical.result.outputs.taskCount.integer, 2);
  assert.equal(analytical.result.outputs.results.collection[1].record.responseTime.integer, 4);
  await editor().getByRole('button', {name: 'Add record to Input tasks', exact: true}).click();
  await fillRecord('Input tasks[2]', {taskId: 'C', offset: 0, wcet: 1, deadline: 12, period: 12});
  analytical = await evaluate();
  assert.equal(analytical.result.outputs.status.string, 'schedulable');
  assert.equal(analytical.result.outputs.taskCount.integer, 3);
  assert.equal(analytical.result.outputs.results.collection.length, 3);
  assert.equal(analytical.result.outputs.results.collection[2].record.responseTime.integer, 6);
  assert.equal(analytical.result.traceMode, 'calls');
  const resultTable = editor().locator('.behavior-evidence').getByRole('table', {name: 'results', exact: true});
  await resultTable.waitFor();
  assert.equal(await resultTable.getByRole('row').count(), 4, 'Per-task evidence should be a readable three-row table.');
  const headers = await resultTable.locator('thead th').allTextContents();
  const cRow = resultTable.locator('tbody tr').filter({has: page.getByRole('cell', {name: 'C', exact: true})});
  assert.equal((await cRow.locator('th,td').allTextContents())[headers.indexOf('responseTime')], '6');
  assert.deepEqual(packageOf(await downloadComponent(page)).behavior, originalGraph.behavior, 'Adding tasks must not add or alter calculation nodes.');
  await capture('analysis-results-desktop', editor().locator('.behavior-evidence'));
  await page.setViewportSize({width: 390, height: 844}); await componentFrames(page);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'Analytical collection results overflow the mobile page.');
  await capture('analysis-results-mobile', editor().locator('.behavior-evidence'));
  await page.setViewportSize({width: 1512, height: 1100});

  // Editing a callback requires an explicit root draft. Its existing summary
  // trace setting and nominal interfaces must survive a bound-only edit.
  await nativeCalculations();
  await editor().getByRole('button', {name: 'Select behavior node analyseTasks', exact: true}).click();
  await editor().getByRole('button', {name: 'Inspect nested definition', exact: false}).click();
  await editor().getByRole('button', {name: 'Open as root draft', exact: false}).click();
  await editor().getByRole('button', {name: 'Select behavior node response', exact: true}).click();
  const bound = editor().getByRole('spinbutton', {name: 'Maximum calculation iterations', exact: true});
  const trace = editor().getByRole('combobox', {name: 'Calculation iteration evidence', exact: true});
  assert.equal(await trace.inputValue(), 'summary');
  await bound.fill('24'); await bound.press('Tab');
  assert.equal(await trace.inputValue(), 'summary');
  const edited = packageOf(await downloadComponent(page));
  assert.deepEqual(edited.behavior.inputs, taskStep.behavior.inputs);
  assert.deepEqual(edited.behavior.outputs, taskStep.behavior.outputs);
  assert.deepEqual(edited.behavior.bindings, taskStep.behavior.bindings);
  assert.equal(edited.behavior.nodes.find(node => node.id === 'response').iteration.trace, 'summary');
  assert.equal(edited.behavior.nodes.find(node => node.id === 'response').iteration.maxIterations, 24);
  await bound.fill('16'); await bound.press('Tab');
  assert.deepEqual(packageOf(await downloadComponent(page)).behavior, taskStep.behavior);

  const documentHTTP = await page.context().request.get(base + '/api/component-designs/collection-scheduling-example');
  assert.equal(documentHTTP.status(), 200, await documentHTTP.text());
  const document = await documentHTTP.json();
  await importWorkspace(document);
  await componentView(page, 'State');
  await editor().getByRole('button', {name: 'Execution limits', exact: true}).click();
  assert.equal(await editor().getByRole('combobox', {name: 'State execution profile', exact: true}).inputValue(), 'collections');
  await componentView(page, 'Current model experiment');
  const baseline = await runState();
  assert.equal(baseline.result.steps.length, 13);
  assert.equal(baseline.result.instances[0].state.runtimeTasks.collection.length, 2);

  await editor().getByRole('button', {name: 'Scenario', exact: true}).click();
  await editor().getByRole('textbox', {name: 'State scenario name', exact: true}).fill('Collection RM · three tasks over 12 units');
  await editor().getByRole('checkbox', {name: 'Override cpu.tasks', exact: true}).check();
  await editor().getByRole('button', {name: 'Add record to Initial cpu.tasks', exact: true}).click();
  const c = {taskId: 'C', offset: 0, wcet: 1, deadline: 12, period: 12};
  await fillRecord('Initial cpu.tasks[2]', c);
  await editor().getByRole('button', {name: 'Add record to Expected cpu.tasks', exact: true}).click();
  await fillRecord('Expected cpu.tasks[2]', c);
  await editor().getByRole('button', {name: 'Add record to Expected cpu.runtimeTasks', exact: true}).click();
  await fillRecord('Expected cpu.runtimeTasks[2]', {...c, order: 3, jobNumber: 2, releaseTime: 12, absoluteDeadline: 24, remainingTime: 1, nextRelease: 24});
  const three = await runState();
  assert.equal(three.result.machineHash, baseline.result.machineHash, 'Task records should change scenario inputs, not the handler graph.');
  assert.notEqual(three.result.scenarioHash, baseline.result.scenarioHash);
  assert.equal(three.result.instances[0].state.runtimeTasks.collection.length, 3);
  assert.equal(three.result.instances[0].revision, 13);
  assert.equal(three.result.instances[0].receipts.length, 13);
  const runtimeTable = editor().locator('.state-evidence').getByRole('table', {name: 'runtimeTasks', exact: true}).first();
  await runtimeTable.waitFor();
  assert.equal(await runtimeTable.getByRole('row').count(), 4);

  const timeline = editor().getByRole('region', {name: 'Execution timeline', exact: true});
  const mapping = timeline.locator('.timeline-mapping');
  if (await mapping.getAttribute('open') === null) await mapping.locator('summary').click();
  await timeline.getByRole('combobox', {name: 'Timeline clock', exact: true}).selectOption('now');
  const source = timeline.getByRole('combobox', {name: 'Timeline execution source', exact: true});
  const leaf = source.locator('option').filter({hasText: 'sdl.scheduling.execute-runtime-unit'}).first();
  await source.selectOption(await leaf.getAttribute('value'));
  await timeline.getByRole('combobox', {name: 'Timeline activity output', exact: true}).selectOption('executed');
  await timeline.getByRole('combobox', {name: 'Timeline item input', exact: true}).selectOption('item');
  await timeline.getByRole('checkbox', {name: 'Timeline identity taskId', exact: true}).check();
  await timeline.getByRole('checkbox', {name: 'Timeline identity jobNumber', exact: true}).check();
  await timeline.getByRole('combobox', {name: 'Timeline release field', exact: true}).selectOption('releaseTime');
  await timeline.getByRole('combobox', {name: 'Timeline deadline field', exact: true}).selectOption('absoluteDeadline');
  await timeline.getByRole('checkbox', {name: 'Timeline marker slot runtimeTasks', exact: true}).check();
  await timeline.getByRole('combobox', {name: 'Timeline flag marker', exact: true}).selectOption('deadlineMiss');
  await timeline.getByRole('textbox', {name: 'Timeline time unit', exact: true}).fill('ticks');
  await timeline.getByRole('button', {name: 'Draw timeline', exact: true}).click();
  const chart = timeline.getByRole('img', {name: 'Recorded execution Gantt chart', exact: true});
  await chart.waitFor();
  assert.equal(await chart.locator('.timeline-span[data-idle="false"]').count(), 10);
  assert.equal(await chart.locator('.timeline-span[data-idle="true"]').count(), 2);
  assert.match(await chart.textContent(), /C · 2 release/, 'A job released at final time12 must appear even before it executes.');
  await chart.getByRole('button', {name: /C · 1, 5 to 6/}).click();
  assert.match(await editor().locator('.state-step-list button.selected').getAttribute('aria-label'), /Inspect state step 7/);
  const pendingSVG = page.waitForEvent('download');
  await timeline.getByRole('button', {name: 'Export SVG', exact: true}).click();
  const downloaded = await pendingSVG;
  await downloaded.saveAs('test-results/collection-scheduling-timeline.svg');
  const svgSource = await fs.readFile(await downloaded.path(), 'utf8');
  const metadata = await page.evaluate(source => {
    const parsed = new DOMParser().parseFromString(source, 'image/svg+xml');
    if (parsed.querySelector('parsererror')) throw new Error('Invalid SVG export.');
    return JSON.parse(parsed.querySelector('metadata').textContent);
  }, svgSource);
  assert.equal(metadata.run, three.id);
  assert.deepEqual(metadata.mapping.identityFields, ['taskId', 'jobNumber']);
  assert.deepEqual(metadata.mapping.stateItemSlots, ['runtimeTasks']);
  await capture('scheduling-timeline-desktop', timeline);
  await page.setViewportSize({width: 390, height: 844}); await componentFrames(page);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'Collection timeline overflows the mobile page.');
  await capture('scheduling-timeline-mobile', timeline);
  await page.setViewportSize({width: 1512, height: 1100});

  const portable = await downloadComponent(page);
  assert.ok(Buffer.byteLength(JSON.stringify(portable)) < 2 * 1024 * 1024, 'Recorded collection evidence must not consume the portable workspace budget.');
  await page.waitForFunction(({userID, recordID}) => new Promise(resolve => {
    const open = indexedDB.open('lce-studio-drafts', 2);
    open.onsuccess = () => {
      const database = open.result;
      const transaction = database.transaction('drafts');
      const request = transaction.objectStore('drafts').get('user:' + userID + ':component-design');
      transaction.oncomplete = () => {
        let matched = false;
        try {
          const snapshot = JSON.parse(request.result.data);
          matched = Object.values(snapshot.editorStates || {}).some(state => state?.recordId === recordID && state.record === null);
        } catch {}
        database.close(); resolve(matched);
      };
    };
  }), {userID: session.user.id, recordID: three.id});
  const saved = await savedComponentDraft(page, session.user.id);
  const stateSnapshot = Object.values(saved.editorStates).find(state => state?.recordId === three.id);
  assert.equal(stateSnapshot.record, null);
  const rehydrate = page.waitForResponse(response => response.url().endsWith('/api/state/runs/' + three.id) && response.request().method() === 'GET');
  await page.reload();
  await openWorkspace(page);
  const restoredHTTP = await rehydrate;
  assert.equal(restoredHTTP.status(), 200);
  assert.equal((await restoredHTTP.json()).id, three.id);
  await editor().getByRole('heading', {name: 'Expectations passed', exact: true}).waitFor();
  assert.equal(await editor().locator('.state-evidence').getByRole('table', {name: 'runtimeTasks', exact: true}).first().locator('tbody tr').count(), 3);

  const casesHTTP = await page.context().request.get(base + '/api/state/collection-examples');
  assert.equal(casesHTTP.status(), 200, await casesHTTP.text());
  const examples = await casesHTTP.json();
  const dm = examples.find(example => example.scenario.name.includes('Collection DM'));
  assert.ok(dm, 'A separate DM scheduling witness should be offered.');
  await importWorkspace(scenarioWorkspace(document, dm));
  await componentView(page, 'State');
  await componentView(page, 'Current model experiment');
  const dmRun = await runState();
  assert.equal(dmRun.result.instances[0].state.policy.string, 'DM');
  assert.equal(dmRun.result.instances[0].state.deadlineMiss.boolean, false);
  assert.equal(dmRun.result.instances[0].state.now.integer, 10);
  assert.deepEqual(errors, [], 'Collection authoring/evidence produced JavaScript errors.');
  console.log('Collection scheduling browser acceptance passed: explicit profiles, 12 analytical cases, task count 2→3 without graph changes, summary-preserving bounds, real RM/DM State runs, collection timelines/SVG, evidence-reference reload and desktop/mobile layouts.');
} catch (error) {
  await page.screenshot({path: 'test-results/collection-scheduling-failure.png', fullPage: true}).catch(() => {});
  console.error('Browser errors:', errors);
  throw error;
} finally {
  await browser.close();
}
