const assert = require('node:assert/strict');
const {mkdtemp, readFile, rmdir, unlink} = require('node:fs/promises');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {before, test} = require('node:test');
const {pathToFileURL} = require('node:url');
const {gunzipSync} = require('node:zlib');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart} = require('./dashboard_fixture.cjs');
const {snapshot} = require('./dynamic_fixture.cjs');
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

async function comparison(t, period, timezoneId, agentID, editedStart) {
  const editor = await open(t, [graphs[0]], period, timezoneId, agentRequest, agentID);
  const {button, form} = editor;
  await button.click();
  const single = form.getByRole('radio', {name: 'Single period'});
  const compare = form.getByRole('radio', {name: 'Compare periods'});
  const startB = form.locator('#compare-from'), endB = form.locator('#compare-to');
  assert.ok(await form.getByRole('radio', {name: 'Single period', checked: true}).isVisible(),
    'each export starts in Single period');
  assert.ok(await startB.isHidden());
  if (editedStart) await editor.start.fill(editedStart);
  await compare.check();
  return {...editor, single, compare, startB, endB};
}

async function savedPeriods({page, submit}) {
  const [download] = await Promise.all([page.waitForEvent('download'), submit.click()]);
  const file = await readFile(await download.path(), 'utf8');
  const data = file.match(/<script id="report-data"[^>]*>([^<]+)<\/script>/)[1];
  const {state} = JSON.parse(gunzipSync(Buffer.from(data, 'base64')));
  return {name: download.suggestedFilename(), state};
}

test('Compare periods keeps independent drafts, downloads the shorter length and names both local ranges', async t => {
  const period = {from: '2026-12-25T08:00:00Z', to: '2026-12-25T09:00:00Z'};
  const editor = await comparison(t, period, 'Europe/Moscow', 'agent-example', '2026-12-25T11:15');
  const {form, page, posts, start, end, startB, endB: endInputB} = editor;
  const draftB = () => Promise.all([startB.inputValue(), endInputB.inputValue()]);
  assert.deepEqual(await draftB(), ['2026-12-25T10:30', '2026-12-25T11:15']);
  await start.fill('2026-12-25T11:00');
  assert.deepEqual(await draftB(), ['2026-12-25T10:30', '2026-12-25T11:15']);
  await startB.fill('2026-12-18T09:00');
  await endInputB.fill('2026-12-18T10:30');
  assert.equal(await form.locator('#export-duration').innerText(), '1 h');
  assert.equal(await form.locator('#compare-duration').innerText(), '1 h 30 min');
  assert.deepEqual(posts, []);
  assert.equal((await start.boundingBox()).y, (await end.boundingBox()).y);
  assert.equal((await start.boundingBox()).x, (await startB.boundingBox()).x);
  assert.equal((await end.boundingBox()).x, (await endInputB.boundingBox()).x);
  for (const width of [520, 390, 320]) {
    await page.setViewportSize({width, height: 700});
    assert.ok(await page.locator('#export-dialog').evaluate(node => node.scrollWidth <= node.clientWidth));
    assert.ok((await end.boundingBox()).y < (await startB.boundingBox()).y);
    if (width <= 390) assert.ok((await startB.boundingBox()).y < (await endInputB.boundingBox()).y);
  }
  const {name, state} = await savedPeriods(editor);
  assert.equal(posts[0].compare_from, '2026-12-18T06:00:00Z');
  assert.equal(posts[0].compare_to, '2026-12-18T07:30:00Z');
  assert.equal(state.from, period.from);
  assert.equal(state.to, period.to);
  assert.equal(state.compare.from, posts[0].compare_from);
  const endB = new Date(state.compare.to).toLocaleTimeString('en-GB', {timeZone: 'Europe/Moscow'});
  assert.equal(endB, '10:00:00');
  assert.equal(name, 'yama-agent-example-25122026T1100MSK-25122026T1200MSK-vs-18122026T0900MSK-18122026T1000MSK.html');
});

test('the preceding draft preserves nanoseconds and chooses the right occurrences of repeated hours', async t => {
  const period = {from: '2025-11-02T05:30:00.499999999Z', to: '2025-11-02T06:30:00.500000001Z'};
  const editor = await comparison(t, period, 'America/New_York', 'a'.repeat(300));
  const {posts, form} = editor;
  assert.equal(await form.locator('#export-to-occurrence').inputValue(), '2025-11-02T06:30:00Z');
  assert.equal(await form.locator('#compare-to-occurrence').inputValue(), '2025-11-02T05:30:00Z');
  const {state, name} = await savedPeriods(editor);
  assert.equal(posts[0].from, period.from);
  assert.equal(posts[0].to, period.to);
  assert.equal(posts[0].compare_from, '2025-11-02T04:30:00.499999997Z');
  assert.equal(posts[0].compare_to, period.from);
  assert.deepEqual(state.compare, {from: posts[0].compare_from, to: period.from});
  assert.match(name, /^yama-a+-02112025T0130EDT-02112025T0130EST-vs-02112025T0030EDT-02112025T0130EDT\.html$/);
  assert.ok(name.length <= 255);
});

test('a shorter B trims A just before the offset change using exact elapsed time', async t => {
  const period = {from: '2025-11-02T05:30:00.499999999Z', to: '2025-11-02T06:30:00Z'};
  const editor = await comparison(t, period, 'America/New_York');
  const {form, posts, startB, submit} = editor;
  await startB.fill('2025-11-02T01:00:01');
  await submit.click();
  assert.match(await form.getByRole('status').innerText(), /choose an occurrence/i);
  assert.deepEqual(posts, []);
  await form.locator('#compare-from-occurrence').selectOption('2025-11-02T05:00:01Z');
  const {name, state} = await savedPeriods(editor);
  assert.equal(posts[0].to, period.to);
  assert.equal(state.from, period.from);
  assert.equal(state.to, '2025-11-02T05:59:59.999999998Z');
  assert.deepEqual(state.compare, {from: '2025-11-02T05:00:01Z', to: period.from});
  assert.equal(name, 'yama-default-02112025T0130EDT-02112025T0159EDT-vs-02112025T0100EDT-02112025T0130EDT.html');
});

test('invalid B blocks a comparison but is ignored after switching to Single period', async t => {
  const editor = await comparison(t, {from, to}, 'America/New_York');
  const {form, posts, startB, endB, submit, single, compare, end} = editor;
  await startB.fill('2025-03-09T02:30');
  await submit.click();
  assert.match(await form.getByRole('status').innerText(), /does not exist/i);
  await startB.fill('2026-01-02T12:00');
  await submit.click();
  assert.equal(await endB.getAttribute('aria-invalid'), 'true');
  await single.check();
  assert.ok(await startB.isHidden());
  assert.equal(await form.getByRole('status').innerText(), '');
  await end.fill('2025-12-31T19:45');
  await compare.check();
  assert.equal(await startB.inputValue(), '2026-01-02T12:00');
  await single.check();
  assert.deepEqual(posts, []);
  const {name, state} = await savedPeriods(editor);
  assert.equal(posts[0].from, from);
  assert.equal(posts[0].to, '2026-01-01T00:45:00Z');
  assert.ok(!('compare_from' in posts[0]) && !('compare_to' in posts[0]));
  assert.equal(state.compare, undefined);
  assert.equal(name, 'yama-default-31122025T1900EST-31122025T1945EST.html');
});

test('cancel aborts a pending comparison and reopening starts a fresh draft', async t => {
  const {page, form, button, single, compare, startB, endB, submit} = await comparison(t, {from, to}, 'UTC');
  await startB.fill('2025-12-31T21:00');
  let downloads = 0;
  page.on('download', () => downloads++);
  const release = Promise.withResolvers();
  await page.route('**/export', async route => {
    await release.promise;
    await route.continue();
  });
  const [request] = await Promise.all([page.waitForRequest('**/export'), submit.click()]);
  assert.ok(await submit.isDisabled() && await single.isDisabled() && await endB.isDisabled());
  const failed = page.waitForEvent('requestfailed', req => req === request);
  await form.getByRole('button', {name: 'Cancel'}).click();
  release.resolve();
  await failed;
  assert.equal(downloads, 0);
  await button.click();
  assert.ok(await single.isChecked() && await submit.isEnabled());
  await compare.check();
  assert.equal(await startB.inputValue(), '2025-12-31T22:59:59');
});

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

async function offline(t, panels, prepare, {os = 'enabled', period = {from, to}, compare,
  timezoneId = 'Europe/Moscow', agent = agentRequest, hasTouch = false} = {}) {
  const file = await reportFile(t);
  // The subtest's teardown stops both services before a fresh browser context reads the file.
  let saved = false, source;
  await t.test('download the applied Custom period with no extra confirmation', async live => {
    const query = {...period, 'p.Load.series': 'reads', 'p.Other.range': '15m'};
    if (os !== 'enabled') query.host_id = host;
    const {page, posts, button, submit} = await open(live, panels, query, 'UTC', (req, res) => agent(req, res, os));
    source = await page.locator('.dashboard-header #metrics-source').innerText();
    if (prepare) await prepare(page);
    const url = page.url();
    await page.fill('#absolute-from', '2026-01-01T00:10:15');
    await button.click();
    if (compare) {
      await page.getByRole('radio', {name: 'Compare periods'}).check();
      await page.fill('#compare-from', compare.from);
      await page.fill('#compare-to', compare.to);
    }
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
  const page = await browser.newPage({offline: true, timezoneId, hasTouch, viewport: {width: 1280, height: 950}});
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

function blockingAgent() {
  const points = [['2026-01-01', 91], ['2026-01-03', 37]].flatMap(([day, peak]) =>
    Array.from({length: 5760}, (_, i) => ({
      timestamp: new Date(Date.parse(day) + (i + 1) * 15000).toISOString(),
      type: 'gauge', value: i + 1 === 2880 ? peak : 0,
    })));
  const times = points.map(point => Date.parse(point.timestamp));
  const cutoff = at => times.findLastIndex(time => time <= at);
  return (req, res) => {
    const url = new URL(req.url, 'http://127.0.0.1');
    if (serveSource(url, res)) return;
    const {source, from, to, cursor} = Object.fromEntries(url.searchParams);
    if (url.pathname !== '/api/v1/metrics/blocked/history' || source !== fixtureSource.source_id) {
      return res.writeHead(404, pointHeaders()).end();
    }
    const start = cutoff(Date.parse(from)), end = cutoff(Date.parse(to));
    const stop = end + 1 - Number(cursor || 0), first = Math.max(start + 1, stop - 25);
    res.writeHead(200, pointHeaders()).end(JSON.stringify({
      at_start: points[start] ?? null, at_end: points[end] ?? null,
      records: points.slice(first, stop).reverse(), next: first > start + 1 ? String(end + 1 - first) : '',
    }));
  };
}

for (const mode of ['single', 'paired']) {
  test('24-hour ' + mode + ' download preserves every gauge reading and pages across noon offline', async t => {
    const panels = [
      {name: 'Blocking', metric: 'blocked', precision: 0, category: 'Locks'},
      {name: 'History', metric: 'blocked', format: 'table', category: 'Locks'},
    ];
    const period = {from: '2026-01-01T00:00:00Z', to: '2026-01-02T00:00:00Z'};
    const compare = mode === 'paired' ? {from: '2026-01-03T00:00', to: '2026-01-04T00:00'} : undefined;
    const page = await offline(t, panels, async live => {
      assert.ok(await live.locator('[data-panel=Blocking]').isHidden());
      // Allow the response the same time as the download while the agent serves hundreds of pages.
      live.setDefaultTimeout(12000);
    }, {period, compare, timezoneId: 'UTC', agent: blockingAgent()});
    if (!page) return;
    const days = [{day: '2026-01-01', end: period.to, peak: '91'}];
    if (compare) days.push({day: '2026-01-03', end: '2026-01-04T00:00:00Z', peak: '37'});
    const blocking = page.locator('[data-panel=Blocking]');
    const charts = blocking.locator('svg.chart');
    const tables = page.locator('[data-panel=History] .table-window');
    async function checkFullDay() {
      assert.equal(await charts.count(), days.length);
      for (const [i, {day, end}] of days.entries()) {
        assert.deepEqual(await bounds(charts.nth(i)), [day + 'T00:00:00Z', end]);
        assert.equal(await charts.nth(i).getAttribute('data-resolution'), 'interval');
      }
    }
    async function openLocks() {
      assert.ok(await blocking.isHidden());
      await page.getByText('Locks', {exact: true}).click();
      await charts.first().waitFor();
      await checkFullDay();
    }
    async function zoom(start, end) {
      await page.fill('#selection-from', start);
      await page.fill('#selection-to', end);
      await page.locator('#selection-range').getByRole('button', {name: 'Apply'}).click();
    }
    await openLocks();
    // Each half fits at original resolution. Check all timestamps, including the repeated zeros.
    for (const [offset, start, end] of [
      [0, '2026-01-01T00:00', '2026-01-01T12:00'],
      [2880, '2026-01-01T12:00:15', '2026-01-02T00:00'],
    ]) {
      await zoom(start, end);
      for (const [i, {day, peak}] of days.entries()) {
        const points = await charts.nth(i).locator('.hit').evaluateAll(hits =>
          hits.map(({dataset}) => [Date.parse(dataset.time), dataset.value]));
        assert.equal(points.length, 2880);
        for (const [index, [at, value]] of points.entries()) {
          const sample = offset + index + 1;
          assert.equal(at, Date.parse(day) + sample * 15000);
          assert.equal(value, sample === 2880 ? peak : '0');
        }
      }
    }
    // The 25 newer readings fill the first page. Noon starts the second page.
    await zoom('2026-01-01T11:59:30', '2026-01-01T12:06:15');
    if (compare) {
      await charts.last().locator('.hit[data-time="2026-01-03T12:00:00Z"]').hover();
      assert.deepEqual(await readings(blocking, 'blocked'), ['91', '37', '+54']);
    }
    const drawer = page.locator('#metric-history');
    const rows = drawer.locator('tbody tr');
    for (const [i, {day, peak}] of days.entries()) {
      const selection = [day + 'T11:59:30Z', day + 'T12:06:15Z'];
      assert.deepEqual(await bounds(charts.nth(i)), selection);
      assert.deepEqual(await bounds(tables.nth(i)), selection);
      assert.deepEqual(await charts.nth(i).locator('.hit').evaluateAll(hits =>
        hits.slice(1, 4).map(hit => hit.dataset.value)), ['0', peak, '0']);
      await tables.nth(i).locator('.table-history').click();
      assert.equal(await rows.count(), 25);
      assert.equal(await rows.last().locator('time').getAttribute('datetime'), day + 'T12:00:15Z');
      await drawer.locator('.history-older').click();
      assert.deepEqual(await rows.locator('time').evaluateAll(times => times.map(time => time.dateTime)),
        [day + 'T12:00:00Z', day + 'T11:59:45Z']);
      assert.deepEqual(await rows.locator('.history-value').allTextContents(), [peak, '0']);
      assert.ok(await drawer.locator('.history-older').isDisabled());
      await page.keyboard.press('Escape');
    }
    await page.click('#dashboard-reset');
    await checkFullDay();
    await zoom('2026-01-01T11:59', '2026-01-01T12:01');
    assert.deepEqual(await bounds(charts.first()), ['2026-01-01T11:59:00Z', '2026-01-01T12:01:00Z']);
    await page.reload();
    await page.locator('#report-status').waitFor({state: 'hidden'});
    await openLocks();
  });
}

function overlapAgent(req, res) {
  const url = new URL(req.url, 'http://127.0.0.1');
  if (!url.pathname.endsWith('/history') || url.searchParams.get('from') !== stamp(10)) {
    return agentRequest(req, res);
  }
  // The same timestamps were captured independently. A lookup by bounds
  // alone would return A's Primary and A's snapshot instead.
  const jobs = url.pathname.includes('/jobs/');
  const value = jobs ? JSON.stringify({format: 'yama.records.v1', key: 'id',
    fields: [{name: 'id', type: 'text'}], rows: [['B ' + hostile]]}) : 'B ' + hostile;
  const record = {timestamp: stamp(jobs ? 22 : 16), type: 'text', value};
  const start = jobs ? null : {timestamp: stamp(10), type: 'text', value: 'Standby'};
  res.writeHead(200, pointHeaders()).end(JSON.stringify({at_start: start, at_end: record, records: [record], next: ''}));
}

const runA = {from: '2026-12-25T08:00:00Z', to: '2026-12-25T09:00:00Z'};
const runB = {from: '2026-12-18T06:00', to: '2026-12-18T07:00'};
const runs = {period: runA, compare: runB, agent: runAgent};

function runAgent(req, res) {
  const url = new URL(req.url, 'http://127.0.0.1');
  if (serveSource(url, res)) return;
  const {from, to, family} = Object.fromEntries(url.searchParams);
  const a = to.startsWith('2026-12-25');
  const at = seconds => new Date(Date.parse(a ? runA.from : runB.from + ':00Z') + seconds * 1000).toISOString();
  const send = data => res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  const inside = ({timestamp}) => Date.parse(from) <= Date.parse(timestamp) && Date.parse(timestamp) <= Date.parse(to);
  if (family === 'events') {
    const counters = [7, 8, 10, a ? 0 : 11, a ? 0 : 12]
      .map((v, i) => snapshot(at(i / 2), [['CPU', v]], 'counter'));
    for (let i = 3; i <= 3001; i++) counters.push(snapshot(at(i), [], 'counter'));
    return send({family, snapshots: counters.filter(inside)});
  }
  if (family === 'filtered') {
    return send({family, snapshots: [4, 6, 8, 12, 7, 5, 4]
      .map((v, i) => snapshot(at(2085 + i * 5), [['CPU', v]])).filter(inside)});
  }
  if (family === 'latency') {
    const values = a ? [['primary', 1.2398765432101], ['other', 12]] :
      [['primary', 4.1987654321098], ['other', 2], [hostile, 17]];
    return send({family, snapshots: [snapshot(at(a ? 2100.123 : 2103.456), values)].filter(inside)});
  }
  if (family) {
    const waits = [['CPU', a ? 6 : 5], ['IO', a ? 5 : 8], ['Lock', a ? 14 : 0], ['LWLock', 1], ['Client', 2]];
    const members = a ? [['common', 0]] : [[hostile, 8], ['common', 5]];
    const values = family === 'waits' ? waits : members;
    return send({family, snapshots: [snapshot(at(2040), [['CPU', 3]]), snapshot(at(2100), values),
      snapshot(at(2160), a ? [] : values)].filter(inside)});
  }
  if (url.pathname.endsWith('/state/history')) {
    const reading = {timestamp: at(120), type: 'text', value: a ? 'ok' : 'poll_failed'};
    return send({at_start: null, at_end: reading, records: [reading], next: ''});
  }
  const name = url.pathname.split('/').at(-2);
  let points = [{timestamp: at(2100), value: a ? 1.004 : 1.001}];
  if (name === 'touch') points = [{timestamp: at(2100), value: a ? 11 : 7}];
  if (name === 'count') points = [{timestamp: at(2100), value: a ? 1234567890123 : 1234567890124}];
  if (name === 'empty') points = a ? [] : [{timestamp: at(2100), value: 12345}];
  if (name === 'columns' || name === 'dense' && a) {
    points = Array.from({length: 3600}, (_, i) => ({timestamp: at(i), value: a ? 4 : 3})).filter((_, i) => i < 1200 || i > 1600);
  }
  send(points.filter(inside));
}

async function inspect(page, svg, fraction, height = 0.5) {
  await svg.scrollIntoViewIfNeeded();
  const {x, y} = await svg.evaluate((chart, {fraction, height}) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = chart.dataset;
    return new DOMPoint(Number(plotLeft) + (plotRight - plotLeft) * fraction,
      Number(plotTop) + (plotBottom - plotTop) * height)
      .matrixTransform(window.YamaChartLayout.surface(chart).getScreenCTM()).toJSON();
  }, {fraction, height});
  await page.mouse.move(x, y);
}

const readings = (panel, key, property = 'textContent') => panel.locator('.comparison-series').evaluateAll((series, {key, property}) => {
  const row = series.find(row => row.dataset.key === key);
  return row && Array.from(row.querySelectorAll('.comparison-value'), cell => cell[property]);
}, {key, property});

test('paired cursor links unequal plots and categories, preserving stack totals, absent keys and zero', async t => {
  const panels = [
    {name: 'Waits', family: 'waits', chart: 'stacked_area', unit: 'sessions', category: false,
      stack_order: ['CPU', 'IO', 'Lock', 'LWLock', 'Client'], status_metric: 'state'},
    {name: 'Members', family: 'members', chart: 'line', category: false},
    {name: 'Bars', family: 'waits', column_chart: true, category: 'More'},
    {name: 'Empty', metric: 'empty', category: 'More'},
  ];
  const page = await offline(t, panels, live => live.click('#toggle-categories'), runs);
  if (!page) return;
  const waits = page.locator('[data-panel=Waits]'), members = page.locator('[data-panel=Members]');
  const bars = page.locator('[data-panel=Bars]'), empty = page.locator('[data-panel=Empty]');
  const guides = page.locator('.crosshair[visibility=visible]');
  const charts = waits.locator('svg.chart');
  const before = await page.evaluate(() => window.draws.length);
  await inspect(page, charts.last(), 35 / 60);
  async function linked(fraction, height = 0.5) {
    assert.equal(await page.locator('.crosshair-horizontal[visibility=visible]').count(), 8);
    const locations = await guides.evaluateAll(lines => lines.map(line => {
      const {plotLeft, plotRight, plotTop, plotBottom} = line.ownerSVGElement.dataset;
      const matrix = window.YamaChartLayout.surface(line.ownerSVGElement).getScreenCTM();
      const horizontal = line.ownerSVGElement.querySelector('.crosshair-horizontal');
      const paint = node => {
        const {stroke, strokeWidth, strokeDasharray} = getComputedStyle(node);
        return [stroke, strokeWidth, strokeDasharray];
      };
      const box = horizontal.getBoundingClientRect();
      return {fraction: (Number(line.getAttribute('x1')) - plotLeft) / (plotRight - plotLeft),
        width: (plotRight - plotLeft) * matrix.a, vertical: paint(line), horizontal: paint(horizontal),
        left: box.x - (plotLeft * matrix.a + matrix.e), widthError: box.width - (plotRight - plotLeft) * matrix.a,
        height: ((box.y - matrix.f) / matrix.d - plotTop) / (plotBottom - plotTop)};
    }));
    assert.equal(locations.length, 8);
    assert.ok(new Set(locations.map(p => p.width)).size > 1);
    for (const p of locations) {
      assert.ok(Math.abs(p.fraction - fraction) < 0.005);
      assert.ok(Math.abs(p.height - height) < 0.005, 'relative height ' + p.height + ' at ' + height);
      assert.ok(Math.abs(p.left) < 0.05 && Math.abs(p.widthError) < 0.05);
      assert.deepEqual(p.vertical, p.horizontal);
      assert.deepEqual(p.vertical.slice(1), ['1px', '3px, 3px']);
    }
    assert.ok(locations.every(p => Math.abs(p.fraction - locations[0].fraction) < 0.00001));
  }
  await linked(35 / 60);
  await inspect(page, charts.last(), 35 / 60, 0.25);
  await linked(35 / 60, 0.25);
  assert.deepEqual(await waits.locator('.period-clock').allTextContents(), ['11:35:00', '09:35:00']);
  assert.equal(await waits.locator('.comparison-elapsed').innerText(), '+35 min');
  assert.deepEqual(await waits.locator('.period-value').allTextContents(), ['28 sessions', '16 sessions']);
  assert.equal(await waits.locator('.comparison-marker[visibility=visible]').count(), 2);
  for (const stack of [waits, bars]) {
    assert.deepEqual(await readings(stack, 'CPU'), ['6', '5', '+1']);
    assert.deepEqual(await readings(stack, 'IO'), ['5', '8', '-3']);
    assert.deepEqual(await readings(stack, 'Lock'), ['14', '0', '+14']);
    assert.deepEqual(await readings(stack, 'LWLock'), ['1', '1', '0']);
    assert.deepEqual(await readings(stack, undefined), ['28', '16', '+12']);
  }
  assert.deepEqual(await readings(members, 'common'), ['0', '5', '-5']);
  assert.deepEqual(await readings(members, hostile), ['—', '8', '—']);
  assert.deepEqual(await readings(empty, 'empty'), ['—', '12345', '—']);
  assert.equal(await members.locator('.comparison-total').count(), 0);
  assert.ok(await page.evaluate(() => !window.compromised && !document.querySelector('img')));
  await inspect(page, members.locator('svg.chart').first(), 36 / 60);
  await linked(36 / 60);
  assert.deepEqual(await readings(waits, 'Lock'), ['—', '0', '—']);
  assert.deepEqual(await readings(waits, undefined), ['—', '16', '—']);
  assert.equal(await waits.locator('.comparison-marker[visibility=visible]').count(), 1);
  assert.equal(await page.evaluate(() => window.draws.length), before);
  await page.mouse.move(1, 1);
  assert.equal(await guides.count(), 0);
  assert.equal(await page.locator('.crosshair-horizontal[visibility=visible]').count(), 0);
  assert.equal(await page.locator('.comparison-marker[visibility=visible]').count(), 0);
  assert.equal(await page.locator('.period-clock:not(:empty)').count(), 0);
  assert.deepEqual(await readings(waits, 'CPU'), ['—', '—', '—']);
  const info = waits.locator('.panel-description-button');
  assert.equal(await info.getAttribute('data-severity'), 'Error');
  await info.click();
  assert.deepEqual(await waits.locator('.family-status strong').allTextContents(), ['Measurements available', 'Poll failed']);
  await page.keyboard.press('Escape');
  await empty.locator('.compact-toggle').click();
  assert.equal(await empty.locator('svg[data-compact=true]').count(), 2);
  const lock = waits.locator('button[data-series=Lock]');
  await lock.click();
  await inspect(page, charts.first(), 35 / 60);
  assert.deepEqual(await readings(waits, undefined), ['14', '0', '+14']);
  assert.equal(await waits.locator('.hit[data-series=IO]').count(), 0);
  await page.setViewportSize({width: 320, height: 740});
  await page.waitForFunction(() => !document.querySelector('.crosshair[visibility=visible]'));
  await inspect(page, charts.last(), 35 / 60);
  await linked(35 / 60);
  assert.deepEqual(await readings(waits, undefined), ['14', '0', '+14']);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await dragChart(page, charts.last(), 0.4, 0.75);
  assert.equal(await guides.count(), 0);
  assert.equal(await page.locator('.crosshair-horizontal[visibility=visible]').count(), 0);
  assert.equal(await page.locator('.period-clock:not(:empty)').count(), 0);
  await inspect(page, charts.first(), 0.5);
  await linked(0.5);
});

test('paired inspection keeps Series statistics visible below the grid without repeating point details', async t => {
  const panels = [{name: 'Latency', family: 'latency', chart: 'line', unit: 'ms', category: false},
    {name: 'Counts', metric: 'count', category: false}];
  const page = await offline(t, panels, null, runs);
  if (!page) return;
  const panel = page.locator('[data-panel=Latency]');
  const toggle = panel.locator('.legend-toggle');
  async function checkStatistics() {
    assert.ok(await toggle.isVisible());
    assert.equal(await toggle.innerText(), 'Series statistics');
    const belowGrid = await panel.locator('.comparison-grid').evaluate(grid => {
      const range = document.createRange();
      range.selectNodeContents(grid.closest('.panel-body'));
      range.setStartAfter(grid);
      return range.toString().trim();
    });
    assert.equal(belowGrid, 'Series statistics');
  }
  for (const width of [1280, 320]) {
    await page.setViewportSize({width, height: 950});
    const beforeHover = await panel.boundingBox();
    for (const period of ['A', 'B']) {
      const chart = panel.locator('[data-period=' + period + '] svg.chart');
      const before = await chart.boundingBox();
      await chart.locator('.hit[data-series=primary]').hover();
      await checkStatistics();
      const [a, b] = await readings(panel, 'primary', 'title');
      assert.match(a, /A · 1\.2398765432101 ms.+11:35:00\.123/);
      assert.match(b, /B · 4\.1987654321098 ms.+09:35:03\.456/);
      assert.deepEqual(await chart.boundingBox(), before);
      if (width === 1280) assert.deepEqual(await panel.boundingBox(), beforeHover);
    }
    await panel.locator('[data-period=B] .hit[data-value="17"]').hover();
    await checkStatistics();
    assert.deepEqual(await readings(panel, hostile), ['—', '17', '—']);
    assert.ok((await panel.locator('.comparison-grid').innerText()).includes(hostile));
    assert.equal(await panel.locator('img').count(), 0);
    await page.mouse.move(1, 1);
    await checkStatistics();
    assert.deepEqual(await readings(panel, 'primary'), ['—', '—', '—']);
  }
});

test('paired touch opens the threshold and reading from the tapped period', async t => {
  const graphs = [{name: 'Taps', metric: 'touch', category: false, thresholds: [{value: 8, label: 'Limit'}]}];
  const page = await offline(t, graphs, null, {...runs, hasTouch: true});
  if (!page) return;
  const panel = page.locator('[data-panel=Taps]');
  for (const [period, value, clock] of [['B', '7.00', '09:35:00'], ['A', '11.00', '11:35:00']]) {
    const line = panel.locator('[data-period=' + period + '] .threshold-line');
    await line.scrollIntoViewIfNeeded();
    const box = await line.boundingBox();
    await page.touchscreen.tap(box.x + box.width / 2, box.y);
    assert.equal(await panel.locator('.threshold-details:visible').innerText(), 'Limit · 8');
    assert.equal(await panel.locator('.reading-row:visible').innerText(), 'touch · ' + value);
    assert.ok((await panel.locator('.chart-tooltip time').innerText()).includes(clock));
  }
});

test('paired cursor distinguishes adjacent 13-digit counters with wrapped headings', async t => {
  // Only B crosses local midnight and needs a second date.
  const page = await offline(t, [{name: 'Counts', metric: 'count', category: false}], null,
    {...runs, timezoneId: 'America/Phoenix'});
  if (!page) return;
  await page.setViewportSize({width: 320, height: 800});
  const panel = page.locator('[data-panel=Counts]');
  const charts = panel.locator('svg.chart');
  const {y} = await charts.first().boundingBox();
  assert.equal((await charts.last().boundingBox()).y, y);
  await inspect(page, charts.first(), 35 / 60);
  for (const chart of await charts.all()) assert.equal((await chart.boundingBox()).y, y);
  assert.deepEqual(await readings(panel, 'count'), ['1234567890123', '1234567890124', '-1']);
});

test('paired cursor keeps small differences and declines incompatible intervals or gaps', async t => {
  const panels = [{name: 'Charge', metric: 'charge', column_chart: true, category: false},
    {name: 'Dense', metric: 'dense', category: false},
    {name: 'Columns', metric: 'columns', column_chart: true, transparency: 100, category: false}];
  const page = await offline(t, panels, null, runs);
  if (!page) return;
  const charge = page.locator('[data-panel=Charge]'), dense = page.locator('[data-panel=Dense]');
  const chart = charge.locator('svg.chart').first();
  await inspect(page, chart, 35 / 60);
  assert.deepEqual(await readings(charge, 'charge'), ['1.004', '1.001', '+0.003']);
  assert.equal(await dense.locator('svg[data-resolution=interval]').count(), 1);
  assert.deepEqual(await readings(dense, 'dense'), ['4', '1.001', '—']);
  const columns = page.locator('[data-panel=Columns]');
  assert.equal(await columns.locator('svg.chart:has(.column-plot g[filter])').count(), 2);
  assert.deepEqual(await readings(columns, 'columns'), ['4', '3', '+1']);
  await inspect(page, columns.locator('svg.chart').first(), 35 / 60);
  assert.match((await readings(columns, 'columns', 'title'))[0], /mean 4.+11:3.+–.+11:3/);
  await inspect(page, chart, 24 / 60);
  assert.deepEqual(await readings(dense, 'dense'), ['—', '1.001', '—']);
  assert.deepEqual(await readings(columns, 'columns'), ['—', '—', '—']);
});

test('paired totals do not compare partial counter buckets after a reset', async t => {
  const page = await offline(t, [{name: 'Events', family: 'events', chart: 'stacked_area', delta: true,
    smoothing_px: 0, category: false}], null, runs);
  if (!page) return;
  const panel = page.locator('[data-panel=Events]');
  await inspect(page, panel.locator('svg.chart').first(), 1 / 3600);
  assert.deepEqual(await readings(panel, 'CPU'), ['3', '4', '—']);
  assert.deepEqual(await readings(panel, undefined), ['3', '4', '—']);
  const [a, b] = await readings(panel, 'CPU', 'title');
  assert.match(a, /A · partial sum 3.+11:00:00.+–.+11:00:02/);
  assert.match(b, /B · sum 4.+09:00:00.+–.+09:00:02/);
  await page.mouse.move(1, 1);
  assert.equal((await readings(panel, 'CPU', 'title'))[0], 'No comparable reading');
});

test('paired inspection shows the original and smoothed readings while the pointer stays in the plot', async t => {
  const page = await offline(t, [{name: 'Filtered', family: 'filtered', chart: 'stacked_area',
    smoothing_px: 11, category: false}], null, runs);
  if (!page) return;
  const panel = page.locator('[data-panel=Filtered]');
  const chart = panel.locator('svg.chart').first();
  const before = await chart.boundingBox();
  await inspect(page, chart, 35 / 60);
  const [a, b] = await readings(panel, 'CPU', 'title');
  assert.match(a, /A · 12 \([\d.]+ smoothed\)/);
  assert.match(b, /B · 12 \([\d.]+ smoothed\)/);
  assert.deepEqual(await chart.boundingBox(), before);
});

test('paired offline navigation maps B and A drags and edits to exact elapsed offsets', async t => {
  const compare = {from: '2026-01-01T00:10', to: '2026-01-01T01:30'};
  const page = await offline(t, graphs.slice(0, 4), async live => {
    await live.locator('[data-panel=Load] .legend-toggle').click();
  }, {compare, agent: overlapAgent});
  if (!page) return;
  const load = page.locator('[data-panel=Load]');
  const charts = await load.locator('svg.chart').all();
  assert.equal(charts.length, 2);
  const [a, b] = charts;
  const saved = [from, to, stamp(10), '2026-01-01T01:10:00.864197532Z'];
  assert.deepEqual(await load.locator('[data-period]').evaluateAll(nodes => nodes.map(n => n.dataset.period)), ['A', 'B']);
  async function checkPlacement() {
    const [left, right, legend] = await Promise.all([a, b, load.locator('.comparison-legend')]
      .map(node => node.boundingBox()));
    const {width} = page.viewportSize();
    assert.ok(left.x + left.width <= right.x, 'A to the left of B');
    assert.equal(left.y, right.y);
    assert.equal(left.height, right.height);
    assert.ok(Math.abs(left.width - right.width) < 1);
    assert.ok(left.width + right.width > width * 0.8 && right.x + right.width <= width);
    assert.ok(legend.y >= left.y + left.height && legend.width >= left.width + right.width);
  }
  await checkPlacement();
  assert.deepEqual(await load.locator('.label-x[text-anchor=start]').allTextContents(), ['03:00', '03:10']);
  assert.deepEqual(await page.evaluate(() => Array.from(document.querySelectorAll('svg [id]'))
    .filter(n => document.getElementById(n.id) !== n).map(n => n.id)), []);
  const times = () => page.locator('.report-periods time').evaluateAll(nodes => nodes.slice(1).map(n => n.dateTime));
  assert.deepEqual(await times(), [...saved, ...saved]);
  assert.match(await page.locator('#selection-range').innerText(), /Period A/);
  assert.equal(await load.locator('.legend-toggle').getAttribute('aria-expanded'), 'true');
  assert.equal(await load.locator('.legend-mean:visible').count(), 4);
  const writes = load.locator('button[data-series=writes]');
  assert.equal(await writes.getAttribute('aria-pressed'), 'false');
  await writes.click({modifiers: ['Control']});
  assert.equal(await writes.getAttribute('aria-pressed'), 'true');
  await load.locator('.compact-toggle').click();
  for (const chart of charts) {
    assert.ok(await chart.locator('rect.hit[data-series=writes]').count() > 0);
    assert.match((await chart.locator('.label-y').allTextContents()).join(' '), /K/);
  }
  await load.locator('.chart-open').click();
  assert.ok(await page.locator('#toggle-categories').isHidden());
  await checkPlacement();
  let previous = saved;
  for (const chart of [b, a]) {
    await dragChart(page, chart, 0.15, 0.8);
    const current = [...await bounds(a), ...await bounds(b)];
    assert.ok(Date.parse(current[0]) > Date.parse(previous[0]) && Date.parse(current[1]) < Date.parse(previous[1]));
    const ns = s => BigInt(Date.parse(s.slice(0, 19) + 'Z')) * 1000000n +
      BigInt(s.slice(20, -1).padEnd(9, '0'));
    for (const i of [0, 1]) assert.equal(ns(current[i + 2]) - ns(current[i]), 599876543211n);
    assert.deepEqual(await times(), [...saved, ...current]);
    previous = current;
  }
  await page.keyboard.press('Escape');
  await page.getByText('Work', {exact: true}).click();
  const other = page.locator('[data-panel=Other] svg.chart');
  assert.deepEqual(await bounds(other.first()), previous.slice(0, 2));
  assert.deepEqual(await bounds(other.last()), previous.slice(2));
  await page.getByText('Work', {exact: true}).click();
  await page.fill('#selection-from', '2026-01-01T03:05');
  await page.fill('#selection-to', '2026-01-01T03:20');
  await page.getByRole('button', {name: 'Apply'}).click();
  const edited = [stamp(5), stamp(20), '2026-01-01T00:14:59.876543211Z', '2026-01-01T00:29:59.876543211Z'];
  assert.deepEqual(await times(), [...saved, ...edited]);
  await page.getByRole('button', {name: 'Show All'}).click();
  const state = page.locator('[data-panel=State]');
  const tableB = state.locator('[data-period=B] .table-window');
  assert.deepEqual(await bounds(tableB), edited.slice(2));
  assert.deepEqual(await bounds(other.last()), edited.slice(2));
  assert.deepEqual(await state.locator('.table-value').allTextContents(), ['Primary', 'B ' + hostile]);
  await state.locator('.panel-description-button').click();
  assert.deepEqual(await state.locator('.table-cutoff time').evaluateAll(nodes => nodes.map(n => n.dateTime)),
    [edited[1], edited[3]]);
  await page.keyboard.press('Escape');
  await tableB.locator('.table-history').click();
  const drawer = page.locator('#metric-history');
  assert.deepEqual(await drawer.locator('dd .history-value').allTextContents(), ['Standby', 'B ' + hostile]);
  assert.equal(await drawer.locator('tbody tr').count(), 1);
  await page.keyboard.press('Escape');
  await page.locator('[data-panel=Jobs] [data-period=B] .table-history').click();
  await drawer.locator('.history-scroll .snapshot-toggle').click();
  assert.equal(await drawer.locator('.history-snapshot td').innerText(), 'B ' + hostile);
  await page.keyboard.press('Escape');
  await page.click('#dashboard-reset');
  assert.deepEqual(await times(), [...saved, ...saved]);
  assert.deepEqual(await bounds(b), saved.slice(2));
  assert.deepEqual(await bounds(tableB), saved.slice(2));
  await page.setViewportSize({width: 320, height: 800});
  await checkPlacement();
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth &&
    !window.compromised && !document.querySelector('img')));
});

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

test('a large group yields between offline draws and keeps the latest zoom', async t => {
  const graphs = Array.from({length: 16}, (_, i) => ({
    name: 'Plot ' + i, metric: 'load' + i, category: 'Group',
  }));
  const page = await offline(t, graphs, null, {timezoneId: 'UTC'});
  const firstBatch = await page.evaluate(() => new Promise(resolve => {
    setTimeout(() => resolve(Infinity), 5000);
    const load = window.yamaReportBlock;
    window.yamaReportBlock = id => {
      if (window.draws.length === 1) setTimeout(() => resolve(window.draws.length), 0);
      return load(id);
    };
    document.getElementById('toggle-categories').click();
  }));
  assert.ok(firstBatch < graphs.length, 'the first draw must yield before the whole group finishes');
  await page.fill('#selection-from', '2026-01-01T00:05');
  await page.fill('#selection-to', '2026-01-01T00:20');
  await page.locator('#selection-range').getByRole('button', {name: 'Apply'}).click();
  await page.waitForFunction(count =>
    document.querySelectorAll('.panel .chart[data-from="2026-01-01T00:05:00Z"][data-to="2026-01-01T00:20:00Z"]').length === count,
    graphs.length);
});

async function attachment(t, body, headers) {
  const editor = await open(t, [graphs[0]], {from, to});
  // Fetch exposes decoded bytes even when a proxy has applied a content encoding.
  await editor.page.evaluate(({body, headers}) => {
    const fetch = window.fetch;
    window.fetch = (url, ...args) => String(url).endsWith('/export')
      ? Promise.resolve(new Response(body, {headers: {
        'Content-Type': 'text/html', 'Content-Disposition': 'attachment; filename="report.html"', ...headers,
      }}))
      : fetch(url, ...args);
  }, {body, headers});
  await editor.button.click();
  return editor;
}

for (const [caseName, body, headers] of [
  ['uncompressed', '<html></html>', {'Content-Length': '500'}],
  ['proxy-encoded', '<html></html>', {'Content-Encoding': 'gzip', 'Yama-Report-Bytes': '500'}],
  ['missing both lengths', '<html></html>', {}],
  ['missing the decoded length', '<html></html>', {'Content-Encoding': 'gzip', 'Content-Length': '13'}],
  ['given a malformed decoded length', '<html></html>', {'Yama-Report-Bytes': '1.3e1', 'Content-Length': '13'}],
  ['given a malformed plain length', '<html></html>', {'Content-Length': '+13'}],
  ['missing the closing tag', '<html>', {'Content-Length': '6'}],
]) {
  test('an incomplete attachment never becomes a dashboard download when ' + caseName, async t => {
    const {page, submit, form} = await attachment(t, body, headers);
    const downloads = [];
    page.on('download', entry => downloads.push(entry));
    await submit.click();
    await form.getByText(/Could not download the report/).waitFor({timeout: 3000});
    assert.equal(downloads.length, 0);
    assert.ok(await submit.isEnabled());
  });
}

for (const [caseName, headers] of [
  ['uncompressed', {'Content-Length': '13'}],
  ['proxy-encoded', {'Content-Encoding': 'gzip', 'Content-Length': '30', 'Yama-Report-Bytes': '13'}],
]) {
  test('a complete attachment becomes a dashboard download when ' + caseName, async t => {
    const {page, submit} = await attachment(t, '<html></html>', headers);
    const [download] = await Promise.all([page.waitForEvent('download'), submit.click()]);
    assert.equal(await readFile(await download.path(), 'utf8'), '<html></html>');
  });
}
