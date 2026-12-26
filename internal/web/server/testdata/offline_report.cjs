const assert = require('node:assert/strict');
const {mkdtemp, rmdir, unlink} = require('node:fs/promises');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {before, test} = require('node:test');
const {pathToFileURL} = require('node:url');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart} = require('./dashboard_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');

const from = '2026-01-01T00:00:00.123456789Z', to = '2026-01-01T01:00:00.987654321Z';
const host = 'b'.repeat(64);
const hostile = '</script><img src=x onerror="window.compromised=true">';
const stamp = minute => '2026-01-01T00:' + String(minute).padStart(2, '0') + ':00Z';
const table = {name: 'State', format: 'table', metric: 'role', category: 'Server'};
const graphs = [
  {name: 'Load', metric: ['reads', 'writes'], category: false, description: hostile},
  {name: 'Other', metric: 'other', category: 'Work'},
  table,
  {name: 'Jobs', format: 'records', metric: 'jobs', category: 'Server'},
  {name: 'Memory', source: 'os', metric: 'memory.utilization', category: 'Server'},
];
let browser;
before(async t => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
});

function agentRequest(req, res, os = 'enabled') {
  const url = new URL(req.url, 'http://127.0.0.1');
  res.setHeader('Yama-OS-Metrics', os);
  if (os === 'enabled') res.setHeader('Yama-OS-Host-ID', host);
  if (serveSource(url, res)) return;
  const q = Object.fromEntries(url.searchParams);
  const send = (code, data) => res.writeHead(code, pointHeaders()).end(JSON.stringify(data));
  if (q.source !== fixtureSource.source_id) return send(409, {});
  const inside = at => Date.parse(at) >= Date.parse(q.from) && Date.parse(at) <= Date.parse(q.to);
  if (url.pathname === '/api/v1/os/history' && q.host_id === host) {
    return send(200, [{timestamp: stamp(30), values: {'memory.utilization': 42}}].filter(p => inside(p.timestamp)));
  }
  const [, name, action] = url.pathname.match(/^\/api\/v1\/metrics\/(\w+)\/(\w+)$/) || [];
  if (action === 'data') {
    const points = Array.from({length: 59}, (_, i) => ({
      timestamp: stamp(i + 1), value: name === 'writes' ? 12345 : i + 1,
    }));
    return send(200, points.filter(p => inside(p.timestamp)));
  }
  if (action === 'history') {
    const reading = (timestamp, value) => ({timestamp, value, type: 'text'});
    const start = reading('2025-12-31T23:00:00Z', 'Replica');
    const role = Array.from({length: 30}, (_, i) => reading(stamp(30 - i), i ? 'Primary' : hostile));
    const jobs = [reading(stamp(22), JSON.stringify({format: 'yama.records.v1', key: 'id',
      fields: [{name: 'id', type: 'text'}], rows: [[hostile]]}))];
    const points = name === 'jobs' ? jobs : role;
    const records = points.slice(q.cursor ? 25 : 0, q.cursor ? undefined : 25);
    return send(200, {at_start: name === 'jobs' ? null : start, at_end: points[0],
      records, next: !q.cursor && points.length > 25 ? 'older' : ''});
  }
  send(404, {});
}

async function open(t, panels, query, timezoneId = 'UTC', agent = agentRequest, agentID) {
  const origin = await launch(t, panels, agent, agentID);
  const page = await browser.newPage();
  const session = await page.context().newCDPSession(page);
  const setTimezone = timezoneId => session.send('Emulation.setTimezoneOverride', {timezoneId});
  await setTimezone(timezoneId);
  page.setDefaultTimeout(5000);
  const errors = [], posts = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('dialog', dialog => { errors.push(dialog.message()); void dialog.dismiss(); });
  page.on('request', req => { if (req.url().endsWith('/export')) posts.push(req.postDataJSON()); });
  t.after(async () => { await page.close(); assert.deepEqual(errors, []); });
  await page.goto(origin + '/agents/' + (agentID || 'default') + '/?' + new URLSearchParams({refresh: 'off', ...query}));
  const button = page.getByRole('button', {name: 'Export HTML', exact: true});
  assert.ok(await button.isVisible(), 'the main dashboard offers Export HTML');
  const form = page.getByRole('form', {name: 'Export period'});
  return {page, posts, button, form, setTimezone, start: form.getByLabel('Start', {exact: true}),
    end: form.getByLabel('End', {exact: true}), submit: form.getByRole('button', {name: 'Export', exact: true})};
}

test('Export freezes the current preset, validates local times and discards cancelled edits', async t => {
  const {page, posts, button, start, end, form, submit} = await open(t, [table], {range: '1h', refresh: '5s'}, 'America/New_York');
  assert.equal(await button.innerText(), '');
  assert.equal(await button.getAttribute('title'), 'Export HTML');
  assert.ok(await button.locator('svg[aria-hidden=true]').isVisible());
  const appearance = action => action.evaluate(node => {
    const style = getComputedStyle(node);
    return [style.width, style.height, style.backgroundColor, style.borderWidth, style.color];
  });
  assert.deepEqual(await appearance(button), await appearance(page.locator('#refresh-now')));
  await page.clock.setFixedTime(new Date('2026-01-01T12:30:03Z'));
  await page.setViewportSize({width: 320, height: 820});
  await button.click();
  assert.equal(await start.inputValue(), '2026-01-01T06:30:03');
  assert.equal(await end.inputValue(), '2026-01-01T07:30:03');
  assert.match(await form.innerText(), /America\/New_York/);
  assert.equal(await form.getByRole('status').innerText(), '');
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await page.clock.setFixedTime(new Date('2026-01-01T13:30:03Z'));
  assert.equal(await end.inputValue(), '2026-01-01T07:30:03');
  await end.fill('2026-01-01T06:00');
  await submit.click();
  assert.match(await form.innerText(), /after start/i);
  await start.fill('2025-11-02T01:30');
  await submit.click();
  assert.match(await form.innerText(), /choose an occurrence/i);
  await start.fill('2025-03-09T02:30');
  await submit.click();
  assert.match(await form.innerText(), /does not exist/i);
  await form.getByRole('button', {name: 'Cancel'}).click();
  assert.ok(await form.isHidden());
  await button.click();
  assert.equal(await start.inputValue(), '2026-01-01T07:30:03');
  assert.equal(await page.inputValue('#refresh-cadence'), '5s');
  assert.deepEqual(posts, []);
  const base = new URL(page.url()).origin + '/agents/default/';
  for (const suffix of ['chart?panel=State', 'self-monitoring/']) {
    const response = await page.goto(base + suffix);
    assert.equal(response.status(), 200);
    assert.equal(await button.count(), 0);
  }
});

test('Export edits a zoom independently and reports failed capture without a download', async t => {
  const zoomFrom = '2026-01-01T00:11:12.999999999Z';
  const {page, posts, button, form, start, end, submit} = await open(t, [table],
    {from, to, 'zoom.from': zoomFrom, 'zoom.to': stamp(44), 'p.State.range': '30m'}, 'UTC',
    (req, res) => {
      if (!serveSource(new URL(req.url, 'http://127.0.0.1'), res)) res.writeHead(422, pointHeaders()).end();
    });
  const url = page.url();
  let downloads = 0;
  page.on('download', () => downloads++);
  await page.fill('#absolute-to', '2026-01-01T00:51:23');
  await button.click();
  assert.equal(await start.inputValue(), '2026-01-01T00:11:12');
  assert.equal(await end.inputValue(), '2026-01-01T00:44');
  await end.fill('2026-01-01T00:48:21');
  assert.deepEqual(posts, []);
  await submit.click();
  await form.getByText(/shorter period/i).waitFor();
  assert.equal(posts.length, 1);
  assert.equal(posts[0].from, zoomFrom);
  assert.equal(posts[0].to, '2026-01-01T00:48:21Z');
  assert.equal(downloads, 0);
  assert.ok(await submit.isEnabled());
  assert.equal(page.url(), url);
  assert.equal(await page.inputValue('#absolute-to'), '2026-01-01T00:51:23');
  assert.equal(await page.locator('.panel-range').getAttribute('data-base-range'), '30m');
});

test('download name uses the edited Moscow period and the timezone at submission', async t => {
  const period = {from: '2026-12-01T08:00:25.123456789Z', to: '2026-12-02T12:30:00Z'};
  const {page, posts, button, end, submit, setTimezone} = await open(t, [graphs[0]], period,
    'Europe/Moscow', agentRequest, 'agent-example');
  await button.click();
  await end.fill('2026-12-02T16:00:45');
  await page.route('**/export', async route => {
    await setTimezone('UTC');
    await route.continue();
  });
  const [download, response] = await Promise.all([
    page.waitForEvent('download'), page.waitForResponse(r => r.url().endsWith('/export')), submit.click(),
  ]);
  assert.equal(download.suggestedFilename(), 'yama-agent-example-01122026T1100MSK-02122026T1600MSK.html');
  assert.equal(response.headers()['content-disposition'],
    'attachment; filename="yama-agent-example-01122026T0800UTC-02122026T1300UTC.html"');
  assert.equal(posts[0].from, period.from);
  assert.equal(posts[0].to, '2026-12-02T13:00:45Z');
});

for (const [zone, period, expected] of [
  ['UTC', {from, to}, '01012026T0000UTC-01012026T0100UTC'],
  ['America/New_York', {from: '2025-11-02T05:30:00Z', to: '2025-11-02T06:30:00Z'}, '02112025T0130EDT-02112025T0130EST'],
  ['Asia/Kathmandu', {from, to}, '01012026T0545UTC+0545-01012026T0645UTC+0545'],
]) {
  test('download name uses each bound in ' + zone, async t => {
    const {page, button, submit} = await open(t, [graphs[0]], period, zone, agentRequest, 'Prod.US_2');
    await button.click();
    const [download] = await Promise.all([page.waitForEvent('download'), submit.click()]);
    assert.equal(download.suggestedFilename(), 'yama-Prod.US_2-' + expected + '.html');
  });
}

test('a long agent ID is shortened in the filename and complete in the report header', async t => {
  const agentID = 'prod-' + 'a'.repeat(300);
  const {page, button, submit} = await open(t, [graphs[0]], {from, to}, 'UTC', agentRequest, agentID);
  await button.click();
  const [download, response] = await Promise.all([
    page.waitForEvent('download'), page.waitForResponse(r => r.url().endsWith('/export')), submit.click(),
  ]);
  const name = download.suggestedFilename();
  assert.match(name, /^yama-prod-a+-01012026T0000UTC-01012026T0100UTC\.html$/);
  assert.ok(name.length <= 255);
  assert.equal(response.headers()['content-disposition'], 'attachment; filename="' + name + '"');
  const file = await reportFile(t);
  await download.saveAs(file);
  await page.goto(pathToFileURL(file).href);
  await page.locator('#report-status').waitFor({state: 'hidden'});
  assert.equal(await page.locator('.dashboard-header .agent-id').innerText(), agentID);
});

async function reportFile(t) {
  const directory = await mkdtemp(path.join(tmpdir(), 'yama-offline-'));
  const file = path.join(directory, 'report.html');
  t.after(async () => {
    await unlink(file).catch(error => { if (error.code !== 'ENOENT') throw error; });
    await rmdir(directory);
  });
  return file;
}

async function offline(t, panels, prepare, {os = 'enabled', period = {from, to}, timezoneId = 'Europe/Moscow'} = {}) {
  const file = await reportFile(t);
  // The subtest's teardown stops both services before a fresh browser context reads the file.
  let saved = false, source;
  await t.test('download the applied Custom period with no extra confirmation', async live => {
    const query = {...period, 'p.Load.series': 'reads', 'p.Other.range': '15m'};
    if (os !== 'enabled') query.host_id = host;
    const {page, posts, button, submit} = await open(live, panels, query, 'UTC', (req, res) => agentRequest(req, res, os));
    source = await page.locator('.dashboard-header #metrics-source').innerText();
    if (prepare) await prepare(page);
    const url = page.url();
    await page.fill('#absolute-from', '2026-01-01T00:10:15');
    await button.click();
    assert.deepEqual(posts, []);
    const [download] = await Promise.all([
      page.waitForEvent('download', {timeout: 12000}),
      page.waitForResponse(r => r.url().endsWith('/export')).then(r => assert.equal(r.status(), 200)),
      submit.click(),
    ]);
    await download.saveAs(file);
    assert.equal(posts.length, 1);
    assert.equal(posts[0].from, period.from);
    assert.equal(posts[0].to, period.to);
    assert.equal(posts[0].host_id, os === 'enabled' && panels.some(p => p.source === 'os') ? host : '');
    assert.equal(page.url(), url);
    assert.equal(await page.inputValue('#absolute-from'), '2026-01-01T00:10:15');
    saved = true;
  });
  if (!saved) return;
  const page = await browser.newPage({offline: true, timezoneId, viewport: {width: 1280, height: 950}});
  const networkRequests = [], errors = [];
  page.setDefaultTimeout(10000);
  page.on('request', request => {
    if (request.url() !== pathToFileURL(file).href || request.resourceType() !== 'document') networkRequests.push(request.url());
  });
  page.on('pageerror', error => errors.push(error.message));
  page.on('console', message => { if (message.type() === 'error') errors.push(message.text()); });
  t.after(async () => {
    await page.close();
    assert.deepEqual(networkRequests, []);
    assert.deepEqual(errors, []);
  });
  await page.addInitScript(() => {
    window.draws = [];
    window.toggles = 0;
    document.addEventListener('toggle', event => {
      if (event.target.matches('details.category')) window.toggles++;
    }, true);
    // Count actual calls into the embedded renderer, including queued native toggles.
    let render;
    Object.defineProperty(window, 'yamaReportPanel', {
      set(fn) { render = (...args) => { window.draws.push(args[0]); return fn(...args); }; },
      get() { return render; },
    });
  });
  await page.goto(pathToFileURL(file).href);
  await page.locator('#report-status').waitFor({state: 'hidden'});
  assert.equal(await page.locator('a[href], [hx-get], #dashboard-range, .panel-range, #refresh-now, #export-html, #connection-details, #connection-info').count(), 0);
  assert.deepEqual(await page.locator('.dashboard-header .identity .agent-id, .dashboard-header #metrics-source').allInnerTexts(),
    ['default', source]);
  assert.equal(await page.locator('#report-saved-from').getAttribute('datetime'), period.from);
  assert.equal(await page.locator('#report-saved-to').getAttribute('datetime'), period.to);
  assert.ok((await page.locator('#report-timezone').innerText()).includes(timezoneId));
  return page;
}

const bounds = node => node.evaluate(el => [el.dataset.from, el.dataset.to]);

for (const os of ['disabled', 'unsupported']) {
  test('a shared host pin permits export when OS metrics are ' + os, async t => {
    const page = await offline(t, [graphs[0], graphs.at(-1)], async live => {
      assert.equal(new URL(live.url()).searchParams.get('host_id'), host);
      await live.click('#toggle-categories');
    }, {os});
    if (!page) return;
    assert.equal(await page.locator('[data-panel=Load] rect.hit').count(), 59);
    assert.equal(await page.locator('[data-panel=Memory] .state').innerText(), 'OS metrics ' + os + '.');
  });
}

for (const [scenario, timezoneId, period, expected] of [
  ['a repeated hour', 'America/New_York', {from: '2025-11-02T05:30:00Z', to: '2025-11-02T06:30:00Z'},
    ['2025-11-02 01:30:00 UTC-04:00', '01:30:00 UTC-05:00']],
  ['local midnight', 'Atlantic/Azores', {from, to}, ['2025-12-31 23:00:00', '2026-01-01 00:00:00']],
  ['a nanosecond', 'UTC', {from, to: '2026-01-01T00:00:00.12345679Z'},
    ['2026-01-01 00:00:00.123456789', '00:00:00.12345679']],
]) {
  test('report times distinguish ' + scenario, async t => {
    const page = await offline(t, [graphs[0]], null, {period, timezoneId});
    if (!page) return;
    assert.deepEqual(await page.locator('#report-saved-from, #report-saved-to').allTextContents(), expected);
    assert.deepEqual(await page.locator('#report-from, #report-to').allTextContents(), expected);
  });
}

async function checkSummary(page, exported, viewing) {
  const times = await page.locator('.report-periods time').evaluateAll(nodes => nodes.map(n => ({
    utc: n.dateTime, title: n.title, label: n.getAttribute('aria-label'), text: n.textContent,
  })));
  const instants = [exported, from, to, ...viewing];
  assert.deepEqual(times.map(t => t.utc), instants);
  assert.deepEqual(times.map(t => t.title), instants);
  const saved = times.slice(1, 3), selected = times.slice(3);
  assert.deepEqual(saved.map(t => t.label),
    ['2026-01-01 03:00:00.123456789 UTC+03:00', '2026-01-01 04:00:00.987654321 UTC+03:00']);
  assert.match(times[0].text, /^\d{4}-\d\d-\d\d \d\d:\d\d:\d\d$/);
  assert.deepEqual(saved.map(t => t.text), ['2026-01-01 03:00:00', '04:00:00']);
  if (viewing[0] === from && viewing[1] === to) assert.deepEqual(selected, saved);
}

test('a saved dashboard replays all panels and nested zoom with no network', async t => {
  const page = await offline(t, graphs, async live => {
    await live.locator('[data-panel=Load] .legend-toggle').click();
    await live.locator('[data-panel=Load] .compact-toggle').click();
    await live.getByText('Work', {exact: true}).click();
  });
  if (!page) return;
  assert.equal(await page.locator('.dashboard-header time').count(), 0);
  const summary = page.locator('.dashboard-header + .report-periods');
  assert.deepEqual(await summary.locator('dt').allTextContents(), ['Exported', 'Saved', 'Viewing']);
  const columns = await summary.locator('dd').evaluateAll(nodes => nodes.map(n => n.getBoundingClientRect().toJSON()));
  assert.equal(columns[0].y, columns[1].y);
  assert.equal(columns[0].y, columns[2].y);
  assert.ok(columns[0].right <= columns[1].left && columns[1].right <= columns[2].left);
  const exported = await summary.locator('#report-generated').getAttribute('datetime');
  await checkSummary(page, exported, [from, to]);
  const load = page.locator('[data-panel=Load]'), state = page.locator('[data-panel=State]');
  const chart = load.locator('svg.chart'), other = page.locator('[data-panel=Other] svg.chart');
  const writes = load.locator('button[data-series=writes]');
  await page.waitForFunction(() => window.toggles >= 1);
  assert.deepEqual(await page.evaluate(() => window.draws), ['Load', 'Other']);
  assert.ok(await writes.isVisible());
  assert.equal(await writes.getAttribute('aria-pressed'), 'false');
  assert.equal(await load.locator('.compact-toggle').getAttribute('aria-pressed'), 'true');
  assert.ok(await other.isVisible());
  assert.deepEqual(await bounds(other), [from, to]);
  assert.ok(await state.isHidden());
  await writes.click({modifiers: ['Control']});
  assert.equal(await load.locator('rect.hit[data-series=writes]').count(), 59);
  await load.locator('.compact-toggle').click();
  assert.equal(await load.locator('.compact-toggle').getAttribute('aria-pressed'), 'false');
  await load.locator('.panel-description-button').click();
  assert.equal(await load.locator('.panel-description-text').innerText(), hostile);
  await page.keyboard.press('Escape');
  const work = page.getByText('Work', {exact: true});
  await work.click();
  await page.waitForFunction(() => window.toggles >= 2);
  await load.locator('.chart-open').click();
  assert.equal(await load.locator('.chart-open').getAttribute('aria-pressed'), 'true');
  assert.ok((await chart.boundingBox()).width > 900);
  await chart.locator('rect.hit').nth(23).hover();
  assert.ok(await load.locator('.chart-tooltip').isVisible());
  assert.ok(await chart.locator('.crosshair[visibility=visible]').count() > 0);
  await dragChart(page, chart, 0.1, 0.8);
  const first = await bounds(chart);
  await checkSummary(page, exported, first);
  assert.ok(Date.parse(first[0]) > Date.parse(from) && Date.parse(first[1]) < Date.parse(to));
  await load.locator('.chart-open').click();
  await work.click();
  await page.waitForFunction(() => window.toggles >= 3);
  assert.deepEqual(await bounds(other), first);
  assert.equal(await page.evaluate(() => window.draws.filter(name => name === 'Other').length), 2);
  await dragChart(page, other, 0.15, 0.5);
  const second = await bounds(chart);
  await checkSummary(page, exported, second);
  assert.ok(Date.parse(second[0]) > Date.parse(first[0]) && Date.parse(second[1]) < Date.parse(first[1]));
  assert.deepEqual(await bounds(other), second);
  await page.getByRole('button', {name: 'Show All'}).click();
  await state.locator('.table-window').waitFor();
  assert.deepEqual(await bounds(state.locator('.table-window')), second);
  assert.equal(await state.locator('.table-value').innerText(), 'Primary');
  await state.locator('.panel-description-button').click();
  assert.equal(await state.locator('.table-cutoff time').getAttribute('datetime'), second[1]);
  await page.click('#dashboard-reset');
  await checkSummary(page, exported, [from, to]);
  assert.deepEqual(await bounds(chart), [from, to]);
  assert.equal(await state.locator('.table-value').innerText(), hostile);
  assert.equal(await page.locator('[data-panel=Memory] rect.hit').count(), 1);
  const drawer = page.locator('#metric-history');
  await state.locator('.table-history').click();
  assert.deepEqual(await drawer.locator('dd .history-value').allTextContents(), ['Replica', hostile]);
  assert.equal(await drawer.locator('tbody tr').count(), 25);
  await drawer.locator('.history-older').click();
  assert.equal(await drawer.locator('tbody tr').count(), 5);
  await drawer.locator('.history-newer').click();
  assert.equal(await drawer.locator('tbody tr').count(), 25);
  await page.keyboard.press('Escape');
  await page.locator('[data-panel=Jobs] .table-history').click();
  await drawer.locator('.history-scroll .snapshot-toggle').click();
  assert.equal(await drawer.locator('.history-snapshot td').innerText(), hostile);
  assert.ok(await page.evaluate(() => !window.compromised && !document.querySelector('img')));
  await page.keyboard.press('Escape');
  await page.getByRole('button', {name: 'Hide All'}).click();
  await other.waitFor({state: 'hidden'});
  await page.reload();
  await other.waitFor();
  assert.ok(await state.isHidden());
  assert.equal(await writes.getAttribute('aria-pressed'), 'false');
  assert.equal(await load.locator('.compact-toggle').getAttribute('aria-pressed'), 'true');
});

test('table-only files accept local subintervals and reject both out-of-bounds edits', async t => {
  const page = await offline(t, [table]);
  if (!page) return;
  await page.click('#toggle-categories');
  const window = page.locator('.table-window');
  const form = page.getByRole('form', {name: 'Report period'});
  for (const width of [320, 390]) {
    await page.setViewportSize({width, height: 820});
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const rows = await page.locator('.report-periods dd').evaluateAll(nodes => nodes.map(n => n.getBoundingClientRect().toJSON()));
    assert.equal(rows.length, 3);
    assert.ok(rows[0].bottom <= rows[1].top && rows[1].bottom <= rows[2].top);
    const wrapped = await page.locator('.report-periods time').evaluateAll(times => times.filter(time => {
      const text = document.createRange();
      text.selectNodeContents(time);
      return text.getClientRects().length !== 1;
    }).map(time => time.textContent));
    assert.deepEqual(wrapped, [], 'keep each timestamp and its UTC offset together');
  }
  const start = form.getByLabel('Start', {exact: true}), end = form.getByLabel('End', {exact: true});
  const apply = form.getByRole('button', {name: 'Apply'});
  const exported = await page.locator('#report-generated').getAttribute('datetime');
  await end.fill('2026-01-01T03:14');
  await apply.click();
  await checkSummary(page, exported, [from, stamp(14)]);
  assert.deepEqual(await page.locator('#report-from, #report-to').allTextContents(), ['2026-01-01 03:00:00', '03:14:00']);
  // The whole second looks like the saved end, but lacks its fractional part.
  await end.fill('2026-01-01T04:00');
  await apply.click();
  await checkSummary(page, exported, [from, '2026-01-01T01:00:00Z']);
  assert.deepEqual(await page.locator('#report-from, #report-to').allTextContents(), ['2026-01-01 03:00:00', '04:00:00']);
  await page.click('#dashboard-reset');
  await checkSummary(page, exported, [from, to]);
  await start.fill('2026-01-01T02:59');
  await apply.click();
  assert.equal(await start.getAttribute('aria-invalid'), 'true');
  await start.fill('2026-01-01T03:05');
  await end.fill('2026-01-01T04:01');
  await apply.click();
  assert.equal(await end.getAttribute('aria-invalid'), 'true');
  assert.deepEqual(await bounds(window), [from, to]);
  await end.fill('2026-01-01T03:14');
  await apply.click();
  assert.deepEqual(await bounds(window), [stamp(5), stamp(14)]);
  assert.deepEqual(await page.locator('#report-from, #report-to').allTextContents(), ['2026-01-01 03:05:00', '03:14:00']);
  assert.equal(await page.locator('.table-updated time').getAttribute('datetime'), stamp(14));
  await page.click('.table-history');
  assert.equal(await page.locator('.history-scroll tbody tr').count(), 9);
  await page.keyboard.press('Escape');
  await page.click('#dashboard-reset');
  assert.deepEqual(await bounds(window), [from, to]);
});
