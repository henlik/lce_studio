// Run only against an explicitly selected disposable authenticated studio.
import {chromium} from 'playwright';
import assert from 'node:assert/strict';
import fs from 'node:fs/promises';
import {loginBrowser} from './browser-auth-helper.mjs';
import {openWorkspace, createComponent, componentView, componentFrames, documentAction, downloadComponent} from './browser-component-journey-helper.mjs';

const base = process.env.STUDIO_URL;
assert.ok(base, 'Set STUDIO_URL to a disposable studio: this test replaces its browser workspace draft.');
const origin = new URL(base).origin;
const fixtureURL = new URL('../../examples/analysis/two-task-response-time.bundle.json', import.meta.url);
const fixture = JSON.parse(await fs.readFile(fixtureURL, 'utf8'));
const fixtureRoot = fixture.packages.find(lock => lock.package.id === fixture.root.packageId).package;
const initialResponse = fixtureRoot.behavior.nodes.find(node => node.id === 'response');
const browser = await chromium.launch({headless: true, ...(process.env.CHROMIUM_PATH ? {executablePath: process.env.CHROMIUM_PATH} : {}), args: ['--no-sandbox']});
const page = await browser.newPage({viewport: {width: 1512, height: 1100}});
page.setDefaultTimeout(20000);
const errors = [];
page.on('pageerror', error => errors.push(error.message));
page.on('dialog', dialog => dialog.accept());
const studio = page.locator('.component-workspace');
const editor = () => studio.locator('.embedded-component-aspect');

async function dismissNotifications() {
  const dismiss = page.getByRole('button', {name: 'Dismiss notification', exact: true});
  while (await dismiss.count()) await dismiss.first().click();
}

async function nativeCalculations() {
  await componentView(page, 'Inputs & calculations');
  await editor().getByRole('button', {name: 'Calculations', exact: true}).click();
}

function calculationOf(workspace) {
  return workspace.definitions.find(definition => definition.id === workspace.root).aspects.find(aspect => aspect.kind === 'component').body.package;
}

async function importWorkspace(value) {
  const chooser = page.waitForEvent('filechooser');
  await documentAction(page, 'Open workspace JSON');
  await (await chooser).setFiles({name: 'generic-execution.json', mimeType: 'application/json', buffer: Buffer.from(JSON.stringify(value))});
}

async function genericExecutionFixture(session) {
  const headers = {Origin: origin, 'X-CSRF-Token': session.csrfToken};
  async function post(path, data) {
    const response = await page.context().request.post(base + '/api' + path, {headers, data});
    assert.equal(response.status(), 200, path + ': ' + await response.text());
    return response.json();
  }
  const integer = integer => ({type: 'integer', integer});
  const boolean = boolean => ({type: 'boolean', boolean});
  const string = string => ({type: 'string', string});
  const input = input => ({input});
  const output = (node, port = 'result') => ({node, port});
  const literal = value => ({literal: integer(value)});
  const contract = await post('/data/prepare', {
    schemaVersion: 1, id: 'browser.generic-work-items', version: '1.0.0', name: 'Generic work items', description: 'Disposable browser fixture', author: 'Browser acceptance', license: 'MIT',
    records: [{name: 'WorkItem', fields: [{name: 'id', type: 'string'}, {name: 'remaining', type: 'integer'}, {name: 'release', type: 'integer'}, {name: 'due', type: 'integer'}]}],
    entities: [{name: 'WorkItems', record: 'WorkItem', primaryKey: ['id'], uniqueKeys: []}], relationships: [],
  });
  const recordRef = {contractId: contract.contract.id, version: contract.contract.version, digest: contract.digest, record: 'WorkItem'};
  const item = remaining => ({type: 'record', recordRef, record: {id: string('order-7'), remaining: integer(remaining), release: integer(0), due: integer(3)}});
  const nodes = ['id', 'remaining', 'release', 'due'].map(field => ({id: 'get_' + field, op: 'record_get', field, inputs: {value: input('item')}, position: {x: 0, y: 0}}));
  nodes.push(
    {id: 'hasWork', op: 'less_than', inputs: {left: literal(0), right: output('get_remaining')}, position: {x: 300, y: 0}},
    {id: 'consume', op: 'select', inputs: {condition: output('hasWork'), trueValue: literal(1), falseValue: literal(0)}, position: {x: 300, y: 200}},
    {id: 'remainingAfter', op: 'subtract', inputs: {left: output('get_remaining'), right: output('consume')}, position: {x: 600, y: 0}},
    {id: 'updatedItem', op: 'record_make', recordRef, inputs: {id: output('get_id'), remaining: output('remainingAfter'), release: output('get_release'), due: output('get_due')}, position: {x: 900, y: 0}},
    {id: 'clock', op: 'add', inputs: {left: input('now'), right: literal(1)}, position: {x: 600, y: 200}},
    {id: 'complete', op: 'equal', inputs: {left: output('remainingAfter'), right: literal(0)}, position: {x: 900, y: 200}},
  );
  const decision = await post('/components/prepare', {package: {
    schemaVersion: 3, id: 'browser.generic-work-tick', version: '1.0.0', name: 'Generic work execution', description: 'Consumes one unit, then reports idle. No scheduling-specific names.', author: 'Browser acceptance', license: 'MIT', kernel: 'composite', capabilities: ['design', 'evaluate'], dataContracts: [contract],
    behavior: {inputs: [{name: 'now', type: 'integer'}, {name: 'item', type: 'record', recordRef}], outputs: [{name: 'nextNow', type: 'integer'}, {name: 'updatedItem', type: 'record', recordRef}, {name: 'executed', type: 'boolean'}, {name: 'accepted', type: 'boolean'}, {name: 'complete', type: 'boolean'}],
      nodes, bindings: {nextNow: output('clock'), updatedItem: output('updatedItem'), executed: output('hasWork'), accepted: {literal: boolean(true)}, complete: output('complete')}},
  }, dependencies: []});
  const machine = await post('/state/prepare', {
    schemaVersion: 1, id: 'browser.generic-work-owner', version: '1.0.0', name: 'Generic execution owner', description: 'Disposable browser fixture', author: 'Browser acceptance', license: 'MIT', dataContracts: [contract],
    state: [{name: 'now', type: 'integer', durability: 'durable', initial: integer(0)}, {name: 'item', type: 'record', recordRef, durability: 'durable', initial: item(2)}, {name: 'complete', type: 'boolean', durability: 'durable', initial: boolean(false)}], effects: [],
    commands: [{name: 'tick', inputs: [], outputs: decision.packages.find(lock => lock.package.id === decision.root.packageId).package.behavior.outputs, decision,
      bindings: {now: {state: 'now'}, item: {state: 'item'}}, acceptedOutput: 'accepted', writes: {now: 'nextNow', item: 'updatedItem', complete: 'complete'}, results: {nextNow: 'nextNow', updatedItem: 'updatedItem', executed: 'executed', accepted: 'accepted', complete: 'complete'}, effects: []}],
  });
  const scenario = {schemaVersion: 1, name: 'Generic work with active and idle intervals', instances: [{id: 'worker', name: 'Worker', initial: {}}],
    steps: Array.from({length: 4}, (_, index) => ({kind: 'command', instanceId: 'worker', commandId: 'tick' + (index + 1), command: 'tick', expectedRevision: index, inputs: {}})),
    expected: [{instanceId: 'worker', state: {now: integer(4), item: item(0), complete: boolean(true)}, revision: 4, receipts: 4, effects: 0}]};
  return {schemaVersion: 1, root: 'browser.generic-execution', definitions: [{id: 'browser.generic-execution', version: '1.0.0', name: 'Generic execution timeline', description: '', ports: [], aspects: [{slot: 'state', kind: 'state', body: {machine, scenario}}], children: [], connections: []}]};
}

await fs.mkdir('test-results', {recursive: true});
try {
  const session = await loginBrowser(page.context(), base);
  await page.goto(base);
  await openWorkspace(page);
  await createComponent(page, 'Portable analysis acceptance', {task: 'implement', purpose: 'Exercise portable iteration and proof classification in an isolated fixture.'});
  await componentView(page, 'Inputs & calculations', {create: true});
  await nativeCalculations();
  const showLibrary = editor().getByRole('button', {name: 'Show library', exact: true});
  if (await showLibrary.isVisible()) await showLibrary.click();
  const palette = editor().getByRole('complementary', {name: 'Component palette'});
  for (const name of ['Multiply', 'Integer divide', 'Ceiling divide']) assert.equal(await palette.getByRole('button', {name: 'Add primitive ' + name, exact: true}).count(), 1, name + ' must be available in the calculation library.');
  for (const name of ['Two-task RM / DM response time analysis', 'Two-task EDF implicit-deadline analysis']) assert.equal(await palette.locator('.palette-card').filter({hasText: name}).count(), 1);
  await palette.locator('.palette-sharing summary').click();
  const chooser = page.waitForEvent('filechooser');
  await palette.getByRole('button', {name: 'Import bundle', exact: true}).click();
  await (await chooser).setFiles(fixtureURL.pathname);
  await editor().getByRole('button', {name: 'Select behavior node response', exact: true}).waitFor();

  await componentView(page, 'Current model experiment');
  const suiteResponse = page.waitForResponse(response => response.url().endsWith('/api/components/test') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Run definition tests', exact: true}).click();
  const suite = await suiteResponse;
  assert.equal(suite.status(), 200);
  const result = await suite.json();
  assert.equal(result.passed, true);
  assert.equal(result.cases.length, 10);
  await editor().locator('.behavior-test-results').getByText('10 / 10 passed', {exact: true}).waitFor();

  await nativeCalculations();
  await editor().getByRole('button', {name: 'Select behavior node response', exact: true}).click();
  assert.equal(await editor().getByRole('combobox', {name: 'Calculation execution mode', exact: true}).inputValue(), 'until');
  const limit = editor().getByRole('spinbutton', {name: 'Maximum calculation iterations', exact: true});
  assert.equal(await limit.inputValue(), '16');
  const initialBinding = await editor().getByRole('combobox', {name: 'response.value source', exact: true}).inputValue();
  await limit.fill('24'); await limit.press('Tab');
  const changed = calculationOf(await downloadComponent(page));
  assert.deepEqual(changed.behavior.inputs, fixtureRoot.behavior.inputs);
  assert.deepEqual(changed.behavior.outputs, fixtureRoot.behavior.outputs);
  assert.deepEqual(changed.behavior.bindings, fixtureRoot.behavior.bindings);
  const changedResponse = changed.behavior.nodes.find(node => node.id === 'response');
  assert.equal(changedResponse.iteration.maxIterations, 24);
  assert.deepEqual(changedResponse.inputs, initialResponse.inputs);
  assert.equal(await editor().getByRole('combobox', {name: 'response.value source', exact: true}).inputValue(), initialBinding);

  await editor().getByRole('button', {name: 'Advanced JSON', exact: true}).click();
  const advanced = editor().getByRole('textbox', {name: 'Advanced component definition JSON', exact: true});
  const source = JSON.parse(await advanced.inputValue());
  assert.equal(source.package.behavior.nodes.find(node => node.id === 'response').iteration.maxIterations, 24);
  source.package.behavior.nodes.find(node => node.id === 'response').iteration.maxIterations = 16;
  await advanced.fill(JSON.stringify(source, null, 2));
  const applyResponse = page.waitForResponse(response => response.url().endsWith('/api/components/prepare') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Validate & apply JSON', exact: true}).click();
  assert.equal((await applyResponse).status(), 200);
  await nativeCalculations();
  const hideAdvanced = editor().getByRole('button', {name: 'Hide advanced JSON', exact: true});
  if (await hideAdvanced.isVisible()) await hideAdvanced.click();
  await editor().getByRole('button', {name: 'Select behavior node response', exact: true}).click();
  assert.equal(await editor().getByRole('spinbutton', {name: 'Maximum calculation iterations', exact: true}).inputValue(), '16');
  const restored = calculationOf(await downloadComponent(page));
  assert.deepEqual(restored.behavior, fixtureRoot.behavior, 'Editing the bound and restoring it through JSON preserves the full graph and typed wiring.');
  await dismissNotifications();
  await page.evaluate(() => scrollTo(0, 0)); await componentFrames(page);
  await page.screenshot({path: 'test-results/analysis-iteration-desktop.png', fullPage: true, animations: 'disabled'});
  await page.setViewportSize({width: 390, height: 844}); await componentFrames(page);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'Iteration editor causes mobile page overflow.');
  await page.screenshot({path: 'test-results/analysis-iteration-mobile.png', fullPage: true, animations: 'disabled'});

  await page.setViewportSize({width: 1512, height: 1100});
  await importWorkspace(await genericExecutionFixture(session));
  await componentView(page, 'State');
  await componentView(page, 'Current model experiment');
  const runResponse = page.waitForResponse(response => response.url().endsWith('/api/state/runs') && response.request().method() === 'POST');
  await editor().getByRole('button', {name: 'Run scenario', exact: true}).click();
  const runHTTP = await runResponse;
  assert.equal(runHTTP.status(), 201, await runHTTP.text());
  const run = await runHTTP.json();
  assert.equal(run.result.passed, true);
  await editor().getByRole('heading', {name: 'Expectations passed', exact: true}).waitFor();
  const timeline = editor().getByRole('region', {name: 'Execution timeline', exact: true});
  const mapping = timeline.locator('.timeline-mapping');
  if (await mapping.getAttribute('open') === null) await mapping.locator('summary').click();
  assert.equal(await timeline.getByRole('combobox', {name: 'Timeline clock', exact: true}).inputValue(), 'now');
  await timeline.getByRole('combobox', {name: 'Timeline activity output', exact: true}).selectOption('executed');
  await timeline.getByRole('combobox', {name: 'Timeline item input', exact: true}).selectOption('item');
  assert.equal(await timeline.getByRole('checkbox', {name: 'Timeline identity id', exact: true}).isChecked(), true);
  await timeline.getByRole('combobox', {name: 'Timeline deadline field', exact: true}).selectOption('due');
  await timeline.getByRole('combobox', {name: 'Timeline flag marker', exact: true}).selectOption('complete');
  await timeline.getByRole('textbox', {name: 'Timeline flag label', exact: true}).fill('Finished work');
  await timeline.getByRole('textbox', {name: 'Timeline time unit', exact: true}).fill('ticks');
  await timeline.getByRole('button', {name: 'Draw timeline', exact: true}).click();
  const chart = timeline.getByRole('img', {name: 'Recorded execution Gantt chart', exact: true});
  await chart.waitFor();
  assert.equal(await chart.locator('.timeline-span[data-idle="false"]').count(), 2);
  assert.equal(await chart.locator('.timeline-span[data-idle="true"]').count(), 2);
  for (const kind of ['release', 'deadline', 'flag']) assert.equal(await chart.locator('.timeline-marker[data-marker-kind="' + kind + '"]').count(), 1);
  await chart.locator('.timeline-span[data-idle="true"]').first().click();
  assert.match(await editor().locator('.state-step-list button.selected').getAttribute('aria-label'), /Inspect state step 3/);
  await timeline.scrollIntoViewIfNeeded(); await componentFrames(page);
  const svgDownload = page.waitForEvent('download');
  await timeline.getByRole('button', {name: 'Export SVG', exact: true}).click();
  const downloaded = await svgDownload;
  await downloaded.saveAs('test-results/analysis-execution-timeline.svg');
  const svgSource = await fs.readFile(await downloaded.path(), 'utf8');
  const metadata = await page.evaluate(source => {
    const document = new DOMParser().parseFromString(source, 'image/svg+xml');
    if (document.querySelector('parsererror')) throw new Error('Exported timeline is not valid SVG XML.');
    return JSON.parse(document.querySelector('metadata').textContent);
  }, svgSource);
  assert.equal(metadata.run, run.id);
  assert.equal(metadata.machineHash, run.result.machineHash);
  assert.equal(metadata.scenarioHash, run.result.scenarioHash);
  assert.equal(metadata.mapping.itemInput, 'item');
  assert.deepEqual(metadata.mapping.identityFields, ['id']);
  assert.equal(metadata.mapping.deadlineField, 'due');
  assert.equal(metadata.mapping.timeUnit, 'ticks');
  await dismissNotifications();
  await page.screenshot({path: 'test-results/analysis-timeline-desktop.png', fullPage: true, animations: 'disabled'});
  await timeline.screenshot({path: 'test-results/analysis-timeline-region-desktop.png', animations: 'disabled'});
  await page.setViewportSize({width: 390, height: 844}); await timeline.scrollIntoViewIfNeeded(); await componentFrames(page);
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth > innerWidth + 1), false, 'Timeline causes mobile page overflow.');
  assert.equal(await chart.locator('.timeline-span[data-idle="false"]').count(), 2);
  await page.screenshot({path: 'test-results/analysis-timeline-mobile.png', fullPage: true, animations: 'disabled'});
  await timeline.screenshot({path: 'test-results/analysis-timeline-region-mobile.png', animations: 'disabled'});
  assert.deepEqual(errors, [], 'The real authoring/evidence flows produced JavaScript errors.');
  console.log('Analysis browser acceptance passed: arithmetic library, portable proof examples, real definition tests, typed bounded iteration/JSON round trip, generic real state-run timeline, clickable evidence, SVG identity metadata and desktop/mobile layouts.');
} catch (error) {
  await page.screenshot({path: 'test-results/analysis-iteration-failure.png', fullPage: true}).catch(() => {});
  console.error('Browser errors:', errors);
  throw error;
} finally {
  await browser.close();
}
