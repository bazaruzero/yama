#!/usr/bin/env node
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdir, mkdtemp, rm, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {after, before, test} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs} = require('./dashboard_fixture.cjs');

const {fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');

const host = '127.0.0.1';
const requests = [];
const moscowBounds = ['2026-01-01T09:00:01Z', '2026-01-03T11:00:02Z'];
const overrideBounds = ['2026-01-02T12:00:00Z', '2026-01-02T13:00:00Z'];
const paused = {refresh: 'off', 'p.Inherited.series': 'reads', 'p.Override.series': 'commits',
  'p.Override.from': overrideBounds[0], 'p.Override.to': overrideBounds[1],
  'p.Override.zoomBack': 'range=15m', note: 'incident review'};
let agent, child, directory, browser, baseURL;

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

before(async () => {
  agent = http.createServer((request, response) => {
    const url = new URL(request.url, 'http://' + host);
    if (serveSource(url, response)) return;
    assert.equal(url.searchParams.get('source'), fixtureSource.source_id);
    const metric = /^\/api\/v1\/metrics\/([^/]+)\/data$/.exec(url.pathname)?.[1];
    if (!['reads', 'writes', 'commits', 'rollbacks'].includes(metric)) {
      response.writeHead(404).end();
      return;
    }
    const from = url.searchParams.get('from');
    const to = url.searchParams.get('to');
    requests.push({metric, from, to});
    const start = Date.parse(from);
    const end = Date.parse(to);
    const sample = ratio => new Date(start + ratio * (end - start)).toISOString();
    response.writeHead(200, pointHeaders());
    response.end(JSON.stringify([{timestamp: sample(0.25), value: 1}, {timestamp: sample(0.75), value: 3}]));
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const webPort = await listen(reservation);
  directory = await mkdtemp(path.join(tmpdir(), 'yama-picker-'));
  const config = path.join(directory, 'webui.yaml');
  const graphs = path.join(directory, 'graphs.yaml');
  try {
    await writeFile(config, `agent:\n  host: ${host}\n  port: ${agentPort}\nui:\n  listen: ${host}:${webPort}\nrefresh:\n  interval: 10s\n`);
    await writeFile(graphs, `graphs:\n  - name: Inherited\n    metric: [reads, writes]\n  - name: Override\n    metric: [commits, rollbacks]\n`);
  } finally {
    await new Promise(resolve => reservation.close(resolve));
  }

  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  child = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  let output = '';
  let startupError;
  child.stderr.on('data', chunk => { output += chunk; });
  child.on('error', error => { startupError = error; });
  const deadline = Date.now() + 5000;
  while (!output.includes('dashboard listening')) {
    if (startupError) throw startupError;
    if (child.exitCode !== null || Date.now() > deadline) throw new Error('yama-web failed to start\n' + output);
    await delay(25);
  }
  baseURL = `http://${host}:${webPort}`;
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});

after(async () => {
  await browser?.close();
  if (child?.pid && child.exitCode === null && child.signalCode === null) {
    const closed = once(child, 'exit');
    child.kill();
    await closed;
  }
  if (agent?.listening) await new Promise(resolve => agent.close(resolve));
  if (directory) await rm(directory, {recursive: true, force: true});
});

async function newDashboardPage(t, timezoneId, viewport) {
  const context = await browser.newContext({timezoneId, viewport});
  t.after(() => context.close());
  const page = await context.newPage();
  page.setDefaultTimeout(3000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(() => assert.deepEqual(errors, [], 'dashboard JavaScript errors'));
  return page;
}

function dashboardURL(range = {range: '1h'}) {
  return baseURL + '/agents/default/?' + new URLSearchParams({...paused, ...range});
}

async function openDashboard(t, timezoneId, range, viewport) {
  const page = await newDashboardPage(t, timezoneId, viewport);
  await page.goto(dashboardURL(range));
  await showGraphs(page);
  return page;
}

function controls(page) {
  const form = page.getByRole('form', {name: 'Custom period'});
  const dashboardRange = page.getByRole('combobox', {name: 'Dashboard range'});
  return {form, dashboardRange, open: () => dashboardRange.selectOption('custom'),
    start: form.getByLabel('Start', {exact: true}), end: form.getByLabel('End', {exact: true}),
    startOccurrence: form.getByLabel('Start occurrence', {exact: true}),
    endOccurrence: form.getByLabel('End occurrence', {exact: true}), feedback: form.getByRole('status'),
    apply: form.getByRole('button', {name: 'Apply'})};
}

function params(page) {
  return new URL(page.url()).searchParams;
}

async function historyLength(page) {
  return page.evaluate(() => history.length);
}

async function edit(picker, start, end) {
  await picker.start.fill(start);
  await picker.end.fill(end);
}

async function expectDashboardRequests(page, expected, action) {
  const observed = [];
  function observe(request) {
    const url = new URL(request.url());
    if (url.origin === baseURL && !url.pathname.startsWith('/static/')) observed.push(url.pathname);
  }
  page.on('request', observe);
  try {
    await action();
    // Give each action its own settlement window for queued redraws. A
    // document may already have reached Playwright's networkidle state.
    await delay(500);
    assert.deepEqual(observed.sort(), [...expected].sort(), 'dashboard requests during the action');
  } finally {
    page.off('request', observe);
  }
}

function assertRequests(since, expected) {
  assert.deepEqual(requests.slice(since).sort((a, b) => a.metric.localeCompare(b.metric)),
    Object.entries(expected).sort(([a], [b]) => a.localeCompare(b))
      .map(([metric, [from, to]]) => ({metric, from, to})));
}

async function panelResponse(page, name, action) {
  await panelResponses(page, [name], action);
}

async function panelResponses(page, names, action, timeout = 3000) {
  const responses = names.map(name => page.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/panels/' + name && response.ok(), {timeout}));
  await Promise.all([...responses, action()]);
}

async function invalidApply(page, picker, control, message) {
  const originalURL = page.url();
  const originalHistory = await historyLength(page);
  const since = requests.length;
  await expectDashboardRequests(page, [], () => picker.apply.click());
  assert.equal(page.url(), originalURL);
  assert.equal(await historyLength(page), originalHistory);
  assert.match(await picker.feedback.innerText(), message);
  assert.equal(await control.getAttribute('aria-invalid'), 'true');
  assert.match(await control.getAttribute('aria-describedby'), /absolute-feedback/);
  assertRequests(since, {});
}

function assertRolling(since, metric, span) {
  const result = requests.slice(since).find(request => request.metric === metric);
  assert.ok(result, `no ${metric} request for rolling range`);
  assert.equal(Date.parse(result.to) - Date.parse(result.from), span);
  assert.ok(Math.abs(Date.parse(result.to) - Date.now()) < 30_000, 'rolling range must end near now');
  return [result.from, result.to];
}

test('Moscow Apply changes one history entry and only the inheriting panel', async t => {
  const page = await openDashboard(t, 'Europe/Moscow');
  const picker = controls(page);
  await picker.open();
  assert.match(await picker.form.innerText(), /Europe\/Moscow/);

  const originalURL = page.url();
  const originalHistory = await historyLength(page);
  const since = requests.length;
  await expectDashboardRequests(page, [], () => edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02'));
  assertRequests(since, {});
  assert.equal(page.url(), originalURL);
  assert.equal(await historyLength(page), originalHistory);

  await expectDashboardRequests(page, ['/agents/default/panels/Inherited'], () => panelResponse(page, 'Inherited', () => picker.apply.click()));
  assertRequests(since, {reads: moscowBounds});
  assert.equal(await historyLength(page), originalHistory + 1);
  assert.equal(await page.getByLabel('Dashboard range').inputValue(), 'fixed');
  const applied = params(page);
  assert.equal(applied.has('range'), false);
  assert.deepEqual([applied.get('from'), applied.get('to')], moscowBounds);
  for (const [key, value] of Object.entries(paused)) assert.equal(applied.get(key), value);
  await saveScreenshot(page, 'desktop');
});

async function assertCustomPeriodMenu(picker) {
  const options = await picker.dashboardRange.locator('option').allTextContents();
  assert.deepEqual(options.slice(-2), ['24h', 'Custom']);
  assert.equal(await picker.dashboardRange.locator('option[value=custom]').isEnabled(), true);
}

test('both header menus center their native choices between the icon and arrow', async t => {
  const page = await openDashboard(t, 'UTC', {});
  for (const id of ['dashboard-range', 'refresh-cadence']) {
    const menu = page.locator('#' + id);
    assert.equal(await menu.locator('option[value=custom]').textContent(), 'Custom');
    const layout = await menu.evaluate(el => {
      const style = getComputedStyle(el);
      return {
        padding: [style.paddingLeft, style.paddingRight], center: style.textAlignLast,
        icon: el.parentElement.querySelector('svg')?.getBoundingClientRect().width,
        styled: CSS.supports('appearance: base-select') && CSS.supports('selector(select::picker(select))'),
        options: [...el.options].map(option => getComputedStyle(option).justifyContent),
      };
    });
    assert.equal(layout.padding[0], layout.padding[1]);
    assert.equal(layout.center, 'center');
    assert.ok(layout.icon > 0 && layout.icon <= parseFloat(layout.padding[0]));
    if (layout.styled) assert.ok(layout.options.every(value => value === 'center'));
  }
  assert.equal(await page.locator('#dashboard-range option:checked').textContent(), '15m');
  assert.equal(await page.locator('.panel-range option:checked').first().textContent(), 'Dashboard · 15m');
  const cadence = page.getByRole('combobox', {name: 'Auto-refresh'});
  const before = requests.length;
  await cadence.selectOption('custom');
  await page.fill('#custom-cadence', '47m');
  await page.click('#custom-refresh button');
  assert.equal(await cadence.locator('option:checked').textContent(), '47m');
  assert.equal(params(page).get('refresh'), '47m');
  await cadence.selectOption('custom');
  await page.fill('#custom-cadence', '25h');
  await page.click('#custom-refresh button');
  assert.match(await page.locator('#refresh-feedback').innerText(), /Using 10s/);
  assert.equal(await cadence.inputValue(), '10s');
  assert.equal(params(page).has('refresh'), false);
  assert.equal(params(page).has('range'), false);
  assertRequests(before, {});
});

test('Custom period remains a dashboard menu action through Apply and preset changes', async t => {
  const page = await openDashboard(t, 'Europe/Moscow', {range: '3h'});
  const picker = controls(page);
  assert.equal(params(page).get('refresh'), 'off');
  await assertCustomPeriodMenu(picker);
  assert.equal(await page.getByRole('button', {name: /^(Absolute|Custom) period$/}).count(), 0);
  assert.equal(await page.locator('select.panel-range option[value="custom"]').count(), 0);
  assert.equal(await picker.form.isVisible(), false);

  async function openWithoutChangingRange(applied) {
    assert.equal(await picker.dashboardRange.inputValue(), applied);
    const url = page.url();
    const history = await historyLength(page);
    const since = requests.length;
    await expectDashboardRequests(page, [], picker.open);
    assertRequests(since, {});
    assert.equal(page.url(), url);
    assert.equal(await historyLength(page), history);
    assert.equal(await picker.dashboardRange.inputValue(), 'custom');
    assert.deepEqual(await page.locator('.panel-range option:checked').allTextContents(),
      ['Dashboard · ' + (applied === 'fixed' ? 'Fixed' : applied), 'Fixed period']);
    assert.equal(await picker.form.isVisible(), true);
    await assertCustomPeriodMenu(picker);
  }

  await openWithoutChangingRange('3h');
  await edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02');
  let since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: moscowBounds});
  await openWithoutChangingRange('fixed');

  since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.dashboardRange.selectOption('1h'));
  assertRequests(since, {reads: assertRolling(since, 'reads', 3600_000)});
  assert.equal(await picker.form.isVisible(), false, 'choosing 1h should hide the calendar');
  await openWithoutChangingRange('1h');

  since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: moscowBounds});
  await openWithoutChangingRange('fixed');
});

test('Choosing Custom period sets Auto-refresh to Off without applying a new range', async t => {
  const page = await openDashboard(t, 'Europe/Moscow', {
    refresh: '5s', from: moscowBounds[0], to: moscowBounds[1],
  });
  const picker = controls(page);
  const refresh = page.getByLabel('Auto-refresh');
  assert.equal(await picker.form.isVisible(), true);
  assert.equal(await refresh.inputValue(), '5s');

  // Loading a fixed link with an explicit cadence still starts that cadence.
  let since = requests.length;
  await panelResponses(page, ['Override', 'Inherited'], async () => {}, 10_000);
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});

  const expected = new URL(page.url());
  expected.searchParams.set('refresh', 'off');
  const history = await historyLength(page);
  since = requests.length;
  await expectDashboardRequests(page, [], picker.open);
  assertRequests(since, {});
  assert.equal(await refresh.inputValue(), 'off');
  assert.equal(page.url(), expected.href);
  assert.equal(await historyLength(page), history);
  await saveScreenshot(page, 'custom-refresh-off');
});

test('Choosing Custom period stops the scheduled panel and banner polling', async t => {
  const page = await openDashboard(t, 'Europe/Moscow', {range: '3h', refresh: '5s'});
  const picker = controls(page);
  const refresh = page.getByLabel('Auto-refresh');
  let since = requests.length;
  await expectDashboardRequests(page, [], async () => {
    await picker.open();
    await delay(5200);
  });
  assertRequests(since, {});
  assert.equal(params(page).get('range'), '3h');

  await edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02');
  since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: moscowBounds});
  assert.deepEqual([params(page).get('from'), params(page).get('to')], moscowBounds);
  assert.equal(await refresh.inputValue(), 'off');
  assert.equal(params(page).get('refresh'), 'off');

  since = requests.length;
  const refreshNow = page.getByRole('button', {name: 'Refresh', exact: true});
  await expectDashboardRequests(page, ['/agents/default/banner', '/agents/default/panels/Inherited', '/agents/default/panels/Override'], () =>
    panelResponses(page, ['Override', 'Inherited'], () => refreshNow.click()));
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});
  assert.equal(params(page).get('refresh'), 'off');

  since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.dashboardRange.selectOption('1h'));
  assertRequests(since, {reads: assertRolling(since, 'reads', 3600_000)});
  assert.equal(await refresh.inputValue(), 'off');
  assert.equal(params(page).get('refresh'), 'off');
});

test('1m hides the calendar before and after Apply and reopening retains the draft', async t => {
  const page = await openDashboard(t, 'Europe/Moscow');
  const picker = controls(page);
  const start = '2026-01-01T12:00:01';
  const end = '2026-01-03T14:00:02';
  await picker.open();
  await edit(picker, start, end);

  async function chooseMinute() {
    const since = requests.length;
    await expectDashboardRequests(page, ['/agents/default/panels/Inherited'], () =>
      panelResponse(page, 'Inherited', () => picker.dashboardRange.selectOption('1m')));
    assertRequests(since, {reads: assertRolling(since, 'reads', 60_000)});
    assert.equal(params(page).get('range'), '1m');
    assert.equal(params(page).has('from'), false);
    assert.equal(params(page).has('to'), false);
    assert.equal(await picker.form.isVisible(), false, 'choosing 1m should hide the calendar');
  }

  async function reopenDraft() {
    await expectDashboardRequests(page, [], picker.open);
    assert.equal(await picker.dashboardRange.inputValue(), 'custom');
    assert.equal(params(page).get('range'), '1m');
    assert.equal(await picker.start.inputValue(), start);
    assert.equal(await picker.end.inputValue(), end);
  }

  await chooseMinute();
  await reopenDraft();
  const since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: moscowBounds});
  await chooseMinute();
  await saveScreenshot(page, 'preset-closed');
  await reopenDraft();
});

test('Reselecting the applied preset with the keyboard hides the calendar', async t => {
  const page = await openDashboard(t, 'Europe/Moscow', {range: '1m'});
  const picker = controls(page);
  await picker.open();
  assert.equal(await picker.form.isVisible(), true);
  const url = page.url();
  const history = await historyLength(page);
  const since = requests.length;

  await expectDashboardRequests(page, [], async () => {
    await picker.dashboardRange.focus();
    await page.keyboard.press('Space');
    await page.keyboard.press('Home');
    await page.keyboard.press('Enter');
  });
  assertRequests(since, {});
  assert.equal(page.url(), url);
  assert.equal(await historyLength(page), history);
  assert.equal(await picker.dashboardRange.inputValue(), '1m');
  assert.equal(await picker.form.isVisible(), false, 'reselecting 1m should hide the calendar');
});

async function saveScreenshot(page, size) {
  const output = process.env.YAMA_PICKER_SCREENSHOTS;
  if (!output) return;
  await mkdir(output, {recursive: true});
  await page.screenshot({path: path.join(output, `ui02-${size}.png`), fullPage: true});
}

test('UTC displays a shared Moscow period with the same instants', async t => {
  const since = requests.length;
  const page = await openDashboard(t, 'UTC', {from: moscowBounds[0], to: moscowBounds[1]});
  const picker = controls(page);
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});
  assert.equal(await picker.form.isVisible(), true, 'fixed link did not open the calendar');
  assert.match(await picker.form.innerText(), /Timezone: UTC/);
  assert.equal(await picker.start.inputValue(), '2026-01-01T09:00:01');
  assert.equal(await picker.end.inputValue(), '2026-01-03T11:00:02');
});

async function openTimezoneChangeDashboard(t) {
  const page = await newDashboardPage(t);
  const session = await page.context().newCDPSession(page);
  const setTimezone = timezoneId => session.send('Emulation.setTimezoneOverride', {timezoneId});
  await setTimezone('UTC');
  await page.goto(dashboardURL());
  await showGraphs(page);
  return {page, setTimezone};
}

async function expectTimezoneBlock(page, picker, timezone, action) {
  const originalURL = page.url();
  const originalHistory = await historyLength(page);
  const since = requests.length;
  await expectDashboardRequests(page, [], action);
  assertRequests(since, {});
  assert.equal(page.url(), originalURL);
  assert.equal(await historyLength(page), originalHistory);
  assert.equal(params(page).get('range'), '1h');
  assert.equal(await picker.dashboardRange.inputValue(), 'custom');
  assert.equal(await picker.form.getByText('Timezone: ' + timezone, {exact: true}).isVisible(), true);
  assert.match(await picker.feedback.innerText(), /timezone changed.*reload/i);
}

test('A browser timezone change between bounds blocks Apply until reload', async t => {
  const {page, setTimezone} = await openTimezoneChangeDashboard(t);
  const picker = controls(page);
  await picker.open();
  await picker.start.fill('2026-01-01T12:00');

  await expectTimezoneBlock(page, picker, 'America/New_York', async () => {
    await setTimezone('America/New_York');
    await picker.end.fill('2026-01-01T13:00');
    await picker.apply.click();
  });

  await page.reload();
  await showGraphs(page);
  await picker.open();
  assert.equal(await picker.form.getByText('Timezone: America/New_York', {exact: true}).isVisible(), true);
  assert.equal(await picker.feedback.innerText(), '');
  await edit(picker, '2026-01-01T12:00', '2026-01-01T13:00');
  const since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  const bounds = ['2026-01-01T17:00:00Z', '2026-01-01T18:00:00Z'];
  assertRequests(since, {reads: bounds});
  assert.deepEqual([params(page).get('from'), params(page).get('to')], bounds);
});

test('A browser timezone change detected during input stays blocked after returning to the original zone', async t => {
  const {page, setTimezone} = await openTimezoneChangeDashboard(t);
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-01-01T12:00', '2026-01-01T13:00');

  await expectTimezoneBlock(page, picker, 'UTC', async () => {
    await setTimezone('America/New_York');
    // The same field text must still cause the browser timezone to be checked.
    await picker.end.dispatchEvent('input');
    await setTimezone('UTC');
    await picker.end.dispatchEvent('input');
    await picker.start.fill('2026-01-01T12:15');
    await picker.apply.click();
  });
});

test('A browser timezone change first detected on Apply leaves the current range in place', async t => {
  const {page, setTimezone} = await openTimezoneChangeDashboard(t);
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-01-01T12:00', '2026-01-01T13:00');

  await expectTimezoneBlock(page, picker, 'America/New_York', async () => {
    await setTimezone('America/New_York');
    await picker.apply.click();
  });
});

test('Kolkata resolves a non-whole-hour timezone', async t => {
  const page = await openDashboard(t, 'Asia/Kolkata');
  const picker = controls(page);
  await picker.open();
  const since = requests.length;
  await edit(picker, '2026-01-01T12:00:01', '2026-01-01T13:00:02');
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: ['2026-01-01T06:30:01Z', '2026-01-01T07:30:02Z']});
});

test('New York spring gap leaves the applied dashboard unchanged', async t => {
  const page = await openDashboard(t, 'America/New_York');
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-03-08T02:30', '2026-03-08T05:00');
  await invalidApply(page, picker, picker.start, /Start.*does not exist.*America\/New_York/);
});

async function assertOccurrences(control, candidates) {
  assert.equal(await control.isVisible(), true, 'missing repeated-time occurrence control');
  const options = await control.locator('option').allTextContents();
  for (const [index, [offset, instant]] of candidates.entries()) {
    assert.ok(options[index + 1].includes(offset), `option ${index + 1} must display ${offset}`);
    assert.ok(options[index + 1].includes(instant), `option ${index + 1} must display ${instant}`);
  }
  assert.equal(options.length, candidates.length + 1);
  assert.equal(await control.inputValue(), '', 'an occurrence was selected without operator input');
}

test('New York repeated bounds are ordered by their selected instants', async t => {
  const page = await openDashboard(t, 'America/New_York');
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-11-01T01:30', '2026-11-01T01:15');
  await assertOccurrences(picker.startOccurrence, [
    ['UTC-04:00', '2026-11-01T05:30:00Z'], ['UTC-05:00', '2026-11-01T06:30:00Z'],
  ]);
  await assertOccurrences(picker.endOccurrence, [
    ['UTC-04:00', '2026-11-01T05:15:00Z'], ['UTC-05:00', '2026-11-01T06:15:00Z'],
  ]);
  await picker.startOccurrence.selectOption('2026-11-01T05:30:00Z');
  await picker.endOccurrence.selectOption('2026-11-01T06:15:00Z');
  const since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: ['2026-11-01T05:30:00Z', '2026-11-01T06:15:00Z']});
});

test('Lord Howe displays both sides of a half-hour overlap', async t => {
  const page = await openDashboard(t, 'Australia/Lord_Howe');
  const picker = controls(page);
  await picker.open();
  await picker.start.fill('2026-04-05T01:45');
  await assertOccurrences(picker.startOccurrence, [
    ['UTC+11:00', '2026-04-04T14:45:00Z'], ['UTC+10:30', '2026-04-04T15:15:00Z'],
  ]);
});

test('A fixed New York link restores its later occurrence', async t => {
  const bounds = ['2026-11-01T06:30:00Z', '2026-11-01T08:00:00Z'];
  const page = await openDashboard(t, 'America/New_York', {from: bounds[0], to: bounds[1]});
  const picker = controls(page);
  assert.equal(await picker.form.isVisible(), true);
  assert.equal(await picker.start.inputValue(), '2026-11-01T01:30');
  assert.equal(await picker.startOccurrence.inputValue(), bounds[0]);
  assert.match(await picker.startOccurrence.locator('option:checked').innerText(), /UTC-05:00/);
  const since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: bounds});
});

test('An unchanged Apply preserves exact nanosecond bounds from a shared URL', async t => {
  const bounds = ['2026-01-01T09:00:01.123456789Z', '2026-01-03T11:00:02.987654321Z'];
  const page = await openDashboard(t, 'Europe/Moscow', {
    from: '2026-01-01T12:00:01.123456789+03:00', to: '2026-01-03T14:00:02.987654321+03:00',
  });
  const picker = controls(page);
  assert.equal(await picker.form.isVisible(), true);
  assert.equal(await picker.start.inputValue(), '2026-01-01T12:00:01');
  assert.equal(await picker.end.inputValue(), '2026-01-03T14:00:02');
  const since = requests.length;
  await panelResponse(page, 'Inherited', () => picker.apply.click());
  assertRequests(since, {reads: bounds});
  assert.deepEqual([params(page).get('from'), params(page).get('to')], bounds);
});

test('Changing a repeated occurrence twice uses the latest applied precision', async t => {
  const page = await openDashboard(t, 'America/New_York', {
    from: '2026-11-01T06:30:00.123456789Z', to: '2026-11-01T08:00:00Z',
  });
  const picker = controls(page);
  for (const start of ['2026-11-01T05:30:00Z', '2026-11-01T06:30:00Z']) {
    const since = requests.length;
    await picker.startOccurrence.selectOption(start);
    await panelResponse(page, 'Inherited', () => picker.apply.click());
    const bounds = [start, '2026-11-01T08:00:00Z'];
    assertRequests(since, {reads: bounds});
    assert.deepEqual([params(page).get('from'), params(page).get('to')], bounds);
  }
});

test('Invalid draft feedback identifies the bad field and leaves the dashboard unchanged', async t => {
  const page = await openDashboard(t, 'UTC');
  const picker = controls(page);
  await picker.open();
  const jan1 = '2026-01-01T09:00:01';
  const jan3 = '2026-01-03T11:00:02';
  for (const [label, start, end, field, message] of [
    ['missing start', '', jan3, picker.start, /start/i],
    ['missing end', jan1, '', picker.end, /end/i],
    ['equal bounds', jan1, jan1, picker.end, /end must be after start/i],
    ['reversed bounds', jan3, jan1, picker.end, /end must be after start/i],
    ['unsupported long span', '2000-01-01T00:00', '2500-01-01T00:00', picker.end, /too long/i],
  ]) {
    await t.test(label, async () => {
      await edit(picker, start, end);
      await invalidApply(page, picker, field, message);
    });
  }
});

test('A UTC year outside the supported RFC 3339 range is rejected', async t => {
  const page = await openDashboard(t, 'Pacific/Honolulu');
  const picker = controls(page);
  await picker.open();
  await edit(picker, '9999-12-31T01:00', '9999-12-31T23:59');
  await invalidApply(page, picker, picker.end, /end.*outside.*supported/i);
});

test('Changing a repeated bound clears its selected occurrence and error state', async t => {
  const page = await openDashboard(t, 'America/New_York');
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-11-01T01:30', '2026-11-01T03:00');
  await t.test('unresolved choice', async () => {
    await invalidApply(page, picker, picker.startOccurrence, /choose an occurrence.*start/i);
  });
  await picker.startOccurrence.selectOption('2026-11-01T06:30:00Z');
  assert.equal(await picker.startOccurrence.getAttribute('aria-invalid'), null);
  assert.equal(await picker.feedback.innerText(), '');
  await picker.start.fill('');
  assert.equal(await picker.startOccurrence.isVisible(), false);
  await picker.start.fill('2026-11-01T01:30');
  assert.equal(await picker.startOccurrence.inputValue(), '');
  await picker.startOccurrence.selectOption('2026-11-01T05:30:00Z');
  await picker.start.fill('2026-11-01T01:31');
  assert.equal(await picker.startOccurrence.inputValue(), '');
});

test('Reload and Back restore the applied controls and actual query bounds', async t => {
  const page = await openDashboard(t, 'Europe/Moscow');
  const originalURL = page.url();
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02');
  await panelResponse(page, 'Inherited', () => picker.apply.click());

  let since = requests.length;
  await page.reload();
  await showGraphs(page);
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});
  assert.equal(await page.getByLabel('Dashboard range').inputValue(), 'fixed');
  assert.equal(await picker.start.inputValue(), '2026-01-01T12:00:01');
  assert.equal(await picker.end.inputValue(), '2026-01-03T14:00:02');

  since = requests.length;
  const restored = page.waitForResponse(response => response.url() === originalURL && response.request().isNavigationRequest());
  await page.goBack();
  await restored;
  await page.waitForLoadState('load');
  await showGraphs(page);
  assert.equal(page.url(), originalURL);
  assert.equal(await page.getByLabel('Dashboard range').inputValue(), '1h');
  assert.equal(await picker.form.isVisible(), false);
  await picker.open();
  assert.equal(await picker.start.inputValue(), '');
  assert.equal(await picker.end.inputValue(), '');
  assertRequests(since, {reads: assertRolling(since, 'reads', 3600_000), commits: overrideBounds});
});

test('Applying a period cancels a pending inherited-chart zoom', async t => {
  const page = await openDashboard(t, 'Europe/Moscow');
  const picker = controls(page);
  await picker.open();
  await edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02');
  await picker.apply.focus();

  const chart = page.locator('[data-panel="Inherited"] svg.chart');
  const points = await chart.evaluate(svg => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const x = Number(plotLeft);
    const width = Number(plotRight) - x;
    const y = (Number(plotTop) + Number(plotBottom)) / 2;
    return [0.25, 0.75].map(ratio => new DOMPoint(x + ratio * width, y)
      .matrixTransform(svg.getScreenCTM()).toJSON());
  });
  await page.mouse.move(points[0].x, points[0].y);
  await page.mouse.down();
  await page.mouse.move(points[1].x, points[1].y);
  assert.equal(await chart.locator('.zoom-selection').count(), 1);

  const since = requests.length;
  const originalHistory = await historyLength(page);
  await panelResponse(page, 'Inherited', () => page.keyboard.press('Enter'));
  await page.mouse.up();
  assert.equal(await chart.locator('.zoom-selection').count(), 0);
  assert.equal(await historyLength(page), originalHistory + 1);
  assert.equal(params(page).has('p.Inherited.from'), false);
  assert.equal(params(page).has('zoom.from'), false);
  assertRequests(since, {reads: moscowBounds});
});

test('Refresh keeps fixed ranges and returning to 1h restores rolling requests', async t => {
  const page = await openDashboard(t, 'Europe/Moscow', {range: '1h', refresh: '5s'});
  const picker = controls(page);
  const refresh = page.getByLabel('Auto-refresh');
  await picker.open();
  await edit(picker, '2026-01-01T12:00:01', '2026-01-03T14:00:02');
  await panelResponse(page, 'Inherited', () => picker.apply.click());

  let since = requests.length;
  const refreshNow = page.getByRole('button', {name: 'Refresh', exact: true});
  await panelResponses(page, ['Override', 'Inherited'], () => refreshNow.click());
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});

  since = requests.length;
  await panelResponses(page, ['Override', 'Inherited'], () => refresh.selectOption('5s'), 10_000);
  await refresh.selectOption('off');
  assertRequests(since, {reads: moscowBounds, commits: overrideBounds});

  for (const [metric, pressed] of [['reads', true], ['writes', false], ['commits', true], ['rollbacks', false]]) {
    assert.equal(await page.locator(`button[data-series="${metric}"]`).getAttribute('aria-pressed'), String(pressed));
  }
  assert.equal(await page.getByRole('button', {name: 'Reset time range for Override'}).isVisible(), true);

  since = requests.length;
  await panelResponse(page, 'Inherited', () => page.getByLabel('Dashboard range').selectOption('1h'));
  assert.equal(params(page).get('range'), '1h');
  assert.equal(params(page).has('from'), false);
  assert.equal(params(page).has('to'), false);
  assertRolling(since, 'reads', 3600_000);
  assert.equal(requests.length - since, 1);

  since = requests.length;
  await panelResponses(page, ['Override', 'Inherited'], () => refreshNow.click());
  assertRequests(since, {reads: assertRolling(since, 'reads', 3600_000), commits: overrideBounds});
});

test('The narrow calendar wraps controls and applies with the keyboard', async t => {
  const page = await openDashboard(t, 'America/New_York', undefined, {width: 320, height: 760});
  const picker = controls(page);
  await picker.dashboardRange.focus();
  await page.keyboard.press('Space');
  await page.keyboard.press('End');
  await page.keyboard.press('Enter');
  assert.equal(await picker.form.isVisible(), true);
  assert.equal(await picker.dashboardRange.inputValue(), 'custom');
  await edit(picker, '2026-11-01T01:30', '2026-11-01T01:15');
  await picker.startOccurrence.selectOption('2026-11-01T05:30:00Z');
  await picker.endOccurrence.selectOption('2026-11-01T06:15:00Z');
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth), 320, 'calendar causes horizontal overflow');
  const since = requests.length;
  await picker.apply.focus();
  await panelResponse(page, 'Inherited', () => page.keyboard.press('Enter'));
  assertRequests(since, {reads: ['2026-11-01T05:30:00Z', '2026-11-01T06:15:00Z']});
  await saveScreenshot(page, 'narrow');
});
