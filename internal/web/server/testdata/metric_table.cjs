const assert = require('node:assert/strict');
const {launch} = require('./web_fixture.cjs');
const {before, beforeEach, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart} = require('./dashboard_fixture.cjs');
const {descriptor, fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');

const host = '127.0.0.1';
const prefix = '/agents/default/';
const from = '2026-01-01T00:00:00.123456789Z';
const to = '2026-01-01T01:00:00.987654321Z';
const fixed = new URLSearchParams({from, to, refresh: 'off'}).toString();
const second = descriptor('second.postgres', 5432, 'other');
const cursor = 'opaque +/%&#=';
const role = 'db.<role> +&%/\r\nA';
const version = ' <img src=x onerror=alert(1)> & PostgreSQL 16\r\nbuild\rrevision\n' + 'edition'.repeat(24) + ' ';
const serverVersion = 'PostgreSQL 15.14 on x86_64-pc-linux-gnu, compiled by gcc (Debian 14.2.0-19) 14.2.0, 64-bit';
const label = 'Version <img src=x> & build';
const longTitle = 'Transactions across all monitored instances and databases, including maintenance and reporting';
const metrics = [{name: role, display_name: 'Role'}, {name: 'version', display_name: label},
  'db.empty', 'tx.commits', 'missing', 'db.version', ...Array.from({length: 27}, (_, i) => 'connections.' + i)];
const inactive = Array.from({length: 10}, (_, i) => 'inactive.' + i);
const graphs = [
  {name: 'Sessions', metric: 'sessions'},
  {name: 'State', format: 'table', description: 'PostgreSQL <state>', metric: metrics},
  {name: 'Summary', format: 'table', metric: 'tx.commits'},
  {name: longTitle, metric: 'transactions'},
  {name: 'Other', metric: 'other'},
  {name: 'Closed', category: 'Secondary', format: 'table', metric: inactive},
];

let browser, defaultOrigin, source, unavailable, historyFailure, osHost;
const requests = [];
const reading = (timestamp, value, type = 'text') => ({timestamp, value, type});
function latest(name, cutoff) {
  if (name === role) return reading(cutoff, 'Replica');
  if (name === 'version') return reading('2025-05-10T23:45:18.123456789Z', version);
  if (name === 'db.version') return reading(cutoff, serverVersion);
  if (name === 'db.empty') return reading(cutoff, '');
  if (name === 'tx.commits') return reading(cutoff, 0, 'counter');
  return reading(cutoff, 42, 'gauge');
}

function history(name, query) {
  if (name === 'missing') return {at_start: null, at_end: null, records: [], next: ''};
  const at_end = latest(name, query.to);
  if (name === 'version') return {at_start: at_end, at_end, records: [], next: ''};
  if (name !== role) return {at_start: null, at_end, records: [at_end], next: ''};
  // The 25th and 26th records are different types saved at the same instant.
  const at_start = reading(query.from, 'Replica');
  const stamp = minute => new Date(Date.parse(query.from) + minute * 60000).toISOString().replace(/\.\d+Z$/, '.333333333Z');
  const middle = Array.from({length: 23}, (_, i) => reading(stamp(29 - i), i === 1 ? 'Primary' : 'Replica'));
  const records = query.cursor ? [reading(stamp(5), 0, 'gauge')] : [at_end, ...middle, reading(stamp(5), 'Replica')];
  return {at_start, at_end, records, next: query.cursor ? '' : cursor};
}

function agentRequest(req, res) {
  const url = new URL(req.url, 'http://' + host);
  if (osHost) {
    res.setHeader('Yama-OS-Metrics', 'enabled');
    res.setHeader('Yama-OS-Host-ID', osHost);
    if (url.pathname === '/api/v1/os/info') {
      const requested = url.searchParams.get('host_id');
      requests.push({kind: 'info', requested});
      return res.writeHead(requested === osHost ? 404 : 409, pointHeaders(source)).end('{}');
    }
  }
  if (serveSource(url, res, source)) return;
  const [, metric, kind] = /^\/api\/v1\/metrics\/([^/]+)\/(\w+)$/.exec(url.pathname) || [];
  if (!kind) return res.writeHead(404).end();
  const name = decodeURIComponent(metric), query = Object.fromEntries(url.searchParams);
  requests.push({kind, name, ...query});
  const send = (status, body) => res.writeHead(status, pointHeaders(source)).end(JSON.stringify(body));
  if (query.source !== source.source_id) return send(409, {error: 'source changed'});
  if (kind === 'data') return send(200, [{timestamp: query.from, value: 1}, {timestamp: query.to, value: 3}]);
  if (kind === 'history') {
    if (historyFailure === 404) return res.writeHead(404).end('not found');
    if (historyFailure) return send(historyFailure, {error: 'private upstream detail'});
    return send(200, history(name, query));
  }
  if (kind !== 'latest') return res.writeHead(404).end();
  if (name === 'missing') return send(404, {error: 'no stored value'});
  if (name === unavailable) return send(500, {error: 'temporary failure'});
  send(200, latest(name, query.to));
}

before(async t => {
  defaultOrigin = await launch(t, graphs, agentRequest);
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
});

beforeEach(() => {
  source = fixtureSource;
  osHost = undefined;
  unavailable = undefined;
  historyFailure = undefined;
  requests.length = 0;
});

const panel = '[data-panel=State]';
const settled = page => page.waitForFunction(() => !document.querySelector('.htmx-request, .htmx-settling, .loading'));
const historyRequests = () => requests.filter(r => r.kind === 'history');
async function open(t, {standalone = false, query = fixed, width = 1500, panels = graphs, ...options} = {}) {
  const origin = panels === graphs ? defaultOrigin : await launch(t, panels, agentRequest);
  const page = await browser.newPage({timezoneId: 'Europe/Moscow', viewport: {width, height: 900}, ...options});
  page.setDefaultTimeout(4000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', request => {
    if (new URL(request.url()).origin !== origin) errors.push('off-origin request');
  });
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, [], 'browser errors');
  });
  if (query.includes('refresh=5s')) await page.clock.install();
  await page.goto(origin + prefix + (standalone ? 'chart?panel=State&' : '?') + query);
  if (!standalone && !panels.some(g => g.category === false)) {
    assert.deepEqual(requests, []);
    await page.locator('summary').first().click();
  }
  await page.locator(panel + ' .metric-table').waitFor();
  await settled(page);
  return page;
}

const mixedPanels = [{name: 'State', format: 'table', metric: role},
  {name: 'Machine', source: 'os', format: 'table', metric: 'host.kernel'}];
const refreshMachine = page => page.locator('[data-panel=Machine] .panel-body').evaluate(el => htmx.trigger(el, 'refreshTick'));

test('OS host switch preserves visible SQL freshness with the OS category closed', async t => {
  osHost = 'a'.repeat(64);
  const panels = [{...mixedPanels[0], category: false}, {...mixedPanels[1], category: 'OS'},
    {name: 'Connectivity', category: 'Activity', metric: 'select_1'}];
  const page = await open(t, {panels});
  const categories = page.locator('details.category > summary');
  assert.match(await categories.first().textContent(), /\bOS\b/);
  assert.match(await categories.nth(1).textContent(), /\bActivity\b/);
  assert.ok((await page.locator(panel).boundingBox()).y < (await categories.first().boundingBox()).y);
  const stamp = () => page.locator('#last-updated time').getAttribute('datetime');
  const first = await stamp();
  assert.ok(first);
  osHost = 'b'.repeat(64);
  await page.locator('#banner').evaluate(el => htmx.trigger(el, 'refreshTick'));
  await page.waitForFunction(id => new URL(location.href).searchParams.get('host_id') === id, osHost);
  await settled(page);
  assert.equal(await stamp(), first);
  assert.ok(!requests.some(r => r.kind === 'info'));
});

test('OS host switch cannot suppress a delayed source conflict', async t => {
  osHost = 'a'.repeat(64);
  const page = await open(t, {panels: mixedPanels});
  const held = Promise.withResolvers(), release = Promise.withResolvers();
  t.after(() => release.resolve());
  await page.route('**/banner?*', async route => {
    const response = await route.fetch();
    held.resolve(response.status());
    await release.promise;
    await route.fulfill({response});
  }, {times: 1});
  source = second;
  await page.locator('#banner').evaluate(el => htmx.trigger(el, 'refreshTick'));
  assert.equal(await held.promise, 409);
  source = fixtureSource;
  osHost = 'b'.repeat(64);
  await refreshMachine(page);
  await page.waitForFunction(id => new URL(location.href).searchParams.get('host_id') === id, osHost);
  await page.locator('[data-panel=Machine] .state.error').waitFor();
  source = second;
  release.resolve();
  await page.waitForFunction(id => document.querySelector('#dashboard')?.dataset.sourceId === id, second.source_id);
  assert.equal(await page.getByText('Replica', {exact: true}).count(), 0);
});

for (const alternating of [false, true]) {
  test('OS conflicts stop after one retry with ' + (alternating ? 'alternating hosts' : 'the same host'), async t => {
    const first = osHost = 'a'.repeat(64);
    const page = await open(t, {panels: mixedPanels});
    let calls = 0;
    await page.route('**/panels/Machine?*', async route => {
      calls++;
      const next = alternating && calls % 2 ? 'b'.repeat(64) : first;
      await route.fulfill({status: 409, headers: {...pointHeaders(source),
        'Yama-OS-Metrics': 'enabled', 'Yama-OS-Host-ID': next}});
    }, {times: 4});
    await refreshMachine(page);
    await settled(page);
    assert.equal(calls, 2);
    assert.match(await page.locator('[data-panel=Machine] .state.error').innerText(), /unavailable/i);
    assert.equal(await page.getByText('Replica', {exact: true}).count(), 1);
    await refreshMachine(page);
    await settled(page);
    assert.equal(calls, 4);
  });
}

test('OS malformed host pin stays blocked after initial discovery failure', async t => {
  osHost = 'a'.repeat(64);
  const page = await open(t, {panels: mixedPanels});
  const path = new URL(page.url()).pathname;
  source = null;
  await page.goto(new URL(path + '?' + fixed + '&host_id=%zz', page.url()).href);
  await page.getByText(/Metrics source unavailable/).waitFor();
  source = fixtureSource;
  requests.length = 0;
  await page.click('#refresh-now');
  await page.waitForFunction(id => document.querySelector('#dashboard')?.dataset.sourceId === id, source.source_id);
  await page.locator('summary').first().click();
  await page.locator(panel + ' .metric-table').waitFor();
  await settled(page);
  assert.ok(!requests.some(r => r.kind === 'info'), 'an invalid pin must not become a live view');
  assert.equal(await page.getByText('Use current host').count(), 1);
});

test('live OS switch discards a delayed fragment and restored links require consent', async t => {
  const first = osHost = 'a'.repeat(64), second = 'b'.repeat(64);
  const panels = mixedPanels;
  const page = await open(t, {panels});
  const link = page.locator('[data-panel=Machine] .chart-open');
  const saved = page.url();
  assert.equal(new URL(saved).searchParams.get('host_id'), first);
  const held = Promise.withResolvers(), release = Promise.withResolvers(), done = Promise.withResolvers();
  t.after(() => release.resolve());
  await page.route('**/panels/Machine?*', async route => {
    const response = await route.fetch();
    held.resolve();
    await release.promise;
    try {
      await route.fulfill({response, body: '<div>previous machine</div>'});
    } finally {
      done.resolve();
    }
  }, {times: 1});
  await page.locator('[data-panel=Machine] .panel-body').evaluate(el => htmx.trigger(el, 'refreshTick'));
  await held.promise;
  osHost = second;
  await page.locator('#banner').evaluate(el => htmx.trigger(el, 'refreshTick'));
  await page.waitForFunction(id => new URL(location.href).searchParams.get('host_id') === id, second);
  release.resolve();
  await done.promise;
  await settled(page);
  assert.equal(new URL(await link.getAttribute('href'), saved).searchParams.get('host_id'), second);
  assert.equal(await page.getByText('previous machine').count(), 0);
  assert.equal(await page.getByText('Use current host').count(), 0);
  assert.equal(await page.getByText('OS host changed', {exact: true}).count(), 1);
  assert.ok(requests.some(r => r.requested === second));
  assert.equal(await page.getByText('Replica', {exact: true}).count(), 1);
  const machine = page.locator('[data-panel=Machine] .panel-body');
  assert.equal(new URL(await machine.getAttribute('hx-get'), saved).searchParams.get('host_id'), second);
  osHost = 'c'.repeat(64);
  await machine.evaluate(el => htmx.trigger(el, 'refreshTick'));
  await page.waitForFunction(id => new URL(location.href).searchParams.get('host_id') === id, osHost);
  await settled(page);
  assert.ok(requests.some(r => r.requested === osHost), 'a host conflict alone retries with the new host');
  osHost = second;
  requests.length = 0;
  await page.goto(saved);
  await page.locator('summary').first().click();
  await page.locator(panel + ' .metric-table').waitFor();
  assert.ok(!requests.some(r => r.kind === 'info'));
  await page.getByText('Use current host').click();
  await page.waitForFunction(id => new URL(location.href).searchParams.get('host_id') === id, second);
  assert.equal(new URL(page.url()).searchParams.get('source'), source.source_id);
  await page.locator('summary').first().click();
  await settled(page);
  await page.reload();
  await page.locator('summary').first().click();
  await settled(page);
  requests.length = 0;
  osHost = first;
  await machine.evaluate(el => htmx.trigger(el, 'refreshTick'));
  await page.getByText('Use current host').waitFor();
  assert.ok(!requests.some(r => r.requested === first));
  assert.equal(new URL(page.url()).searchParams.get('host_id'), second);
  assert.equal(await page.getByText('Replica', {exact: true}).count(), 1);
});

async function resize(page, width) {
  await page.setViewportSize({width, height: 900});
  // Read geometry after resize handlers and header observers have run.
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
}

async function checkShortTable(table, count) {
  const layout = await table.evaluate(card => {
    const rows = card.querySelectorAll('tbody tr');
    const scroll = card.querySelector('.table-scroll');
    const style = getComputedStyle(card);
    const bottom = card.getBoundingClientRect().bottom - parseFloat(style.borderBottomWidth) - parseFloat(style.paddingBottom);
    return {rows: rows.length, gap: bottom - rows[rows.length - 1].getBoundingClientRect().bottom,
      overflow: scroll.scrollHeight - scroll.clientHeight, width: innerWidth};
  });
  assert.equal(layout.rows, count);
  assert.ok(Math.abs(layout.gap) <= 1, layout.width + ': extra space below last row ' + layout.gap);
  assert.equal(layout.overflow, 0);
}

async function checkRows(page, grid) {
  assert.deepEqual(await grid.locator('.panel').evaluateAll(nodes => nodes.map(n => n.dataset.panel)),
    ['Sessions', 'State', 'Summary', longTitle, 'Other']);
  for (const width of [1500, 958, 860, 751, 750, 390, 320]) {
    await resize(page, width);
    const bounds = await grid.evaluate(grid => {
      const rect = node => node.getBoundingClientRect();
      const panels = [...grid.querySelectorAll('.panel')];
      return {grid: rect(grid), cards: panels.map(rect), plots: panels.map(n => rect(n.querySelector('.panel-body'))),
        overflow: document.documentElement.scrollWidth - innerWidth};
    });
    const [odd, state, summary, left, right] = bounds.cards;
    for (const table of [state, summary]) assert.equal(table.width, bounds.grid.width, 'grid width at ' + width);
    assert.ok(Math.abs(state.height - odd.height) <= 1, width + ': ' + state.height + ' vs ' + odd.height);
    await checkShortTable(grid.locator('[data-panel=Summary]'), 1);
    assert.equal(bounds.overflow, 0);
    assert.ok(odd.bottom < state.y && state.bottom < summary.y && summary.bottom < left.y);
    if (width > 750) {
      assert.ok(left.x < right.x && left.y === right.y);
      assert.ok(Math.abs(bounds.plots[3].y - bounds.plots[4].y) <= 1);
      assert.ok(Math.abs(left.height - right.height) <= 1);
    } else assert.ok(left.bottom < right.y);
  }
  const state = page.locator(panel);
  const closed = await state.boundingBox();
  await page.locator('[data-panel=Sessions] .legend-toggle').click();
  assert.equal((await state.boundingBox()).height, closed.height);
  assert.equal(historyRequests().length, 0);
  assert.ok(!requests.some(r => inactive.includes(r.name)));
}

test('full-width tables stop at the last row or closed chart height and only adjacent charts align', async t => {
  const page = await open(t);
  await checkRows(page, page.locator('details[open] .grid').first());
});

test('ungrouped charts and tables load once above closed sections and keep their grid through bulk actions', async t => {
  const ungrouped = graphs.map(g => g.category ? g : {...g, category: false});
  const page = await open(t, {panels: ungrouped});
  const grid = page.locator('.categories > .grid');
  assert.deepEqual(await page.locator('summary').allTextContents(), ['Secondary']);
  assert.equal(await page.locator('details[open]').count(), 0);
  assert.equal(await grid.locator('.table-value').first().innerText(), 'Replica');
  assert.equal(await grid.locator('svg.chart:visible').count(), 3);
  assert.ok(requests.every(r => r.source === fixtureSource.source_id && r.to === to));
  assert.equal(requests.length, metrics.length + 4);
  const stamp = () => page.locator('#last-updated time').getAttribute('datetime');
  const first = await stamp();
  assert.ok(first);
  await checkRows(page, grid);
  const reads = requests.length;
  await page.click('#toggle-categories');
  await page.locator('details .metric-table').waitFor();
  await page.click('#toggle-categories');
  await page.getByRole('button', {name: 'Show All', exact: true}).waitFor();
  assert.deepEqual(requests.slice(reads).map(r => r.name).sort(), inactive);
  assert.equal(await stamp(), first);
  assert.ok(await grid.locator('.legend:visible').isVisible());
  assert.deepEqual(await page.locator('.panel:visible h2').allTextContents(), ['Sessions', 'State', 'Summary', longTitle, 'Other']);
  await page.selectOption('#dashboard-range', '1h');
  await settled(page);
  assert.notEqual(await grid.locator('.table-cutoff time').first().getAttribute('datetime'), to);
  assert.equal(requests.length, reads * 2 + inactive.length);
  await page.click('#refresh-now');
  await settled(page);
  assert.equal(requests.length, reads * 3 + inactive.length);
  assert.equal(historyRequests().length, 0);
});

for (const view of ['grouped', 'ungrouped', 'standalone']) {
  test(view + ' table fits two rows as values expand and wrap', async t => {
    const state = {...graphs[1], metric: [metrics[0], {name: 'version', display_name: 'Version'}]};
    if (view === 'ungrouped') state.category = false;
    const page = await open(t, {standalone: view === 'standalone', panels: [state]});
    const table = page.locator(panel);
    await checkShortTable(table, 2);
    const closed = await table.boundingBox();
    await table.locator('.table-value').last().focus();
    assert.ok((await table.boundingBox()).height > closed.height, 'expanded value grows the panel');
    await checkShortTable(table, 2);
    await table.locator('.table-history').first().focus();
    assert.equal((await table.boundingBox()).height, closed.height);
    await resize(page, 390);
    await checkShortTable(table, 2);
  });
}

test('an ungrouped table measures wrapped controls before a chart opens and waits for a verified source', async t => {
  const page = await open(t, {panels: [graphs[0], {name: 'State', format: 'table', category: false, metric: inactive}]});
  assert.deepEqual(requests.map(r => r.name).sort(), inactive);
  await resize(page, 910);
  const state = page.locator(panel);
  const initial = await state.boundingBox();
  await page.click('summary');
  await page.locator('svg.chart').waitFor();
  assert.ok(Math.abs(initial.height - (await page.locator('[data-panel=Sessions]').boundingBox()).height) <= 1);
  source = null;
  await page.reload();
  await state.locator('.error').waitFor();
  assert.equal(requests.length, inactive.length + 1);
  source = fixtureSource;
  await page.click('#refresh-now');
  await state.locator('.metric-table').waitFor();
  assert.equal(requests.length, inactive.length * 2 + 1);
});

test('a long table in its own category accounts for wrapped controls with all charts closed', async t => {
  const page = await open(t);
  const first = page.locator('summary').first();
  const expected = [];
  for (const width of [1500, 1100, 910, 751, 750, 390, 375]) {
    await resize(page, width);
    expected.push([width, (await page.locator('[data-panel=Sessions]').boundingBox()).height]);
  }
  await first.click();
  const count = requests.length;
  await page.locator('summary').last().click();
  const only = page.locator('[data-panel=Closed]');
  await only.locator('.metric-table').waitFor();
  for (const [width, closed] of expected) {
    await resize(page, width);
    const {height} = await only.boundingBox();
    assert.ok(Math.abs(height - closed) <= 1, width + ': ' + height + ' vs ' + closed);
  }
  assert.deepEqual(requests.slice(count).map(r => r.name).sort(), inactive);
});

for (const standalone of [false, true]) {
  for (const description of ['PostgreSQL <state>\nRole & version', '']) {
    const name = (standalone ? 'standalone' : 'dashboard') + ' table details ' + (description ? 'with text' : 'without text');
    test(name + ' show the local cutoff only inside the information popup', async t => {
      const panels = [{...graphs[1], metric: 'version', description}];
      const page = await open(t, {standalone, panels, width: 320, hasTouch: standalone});
      const table = page.locator(panel);
      const url = page.url();
      const button = table.getByRole('button', {name: 'Details for State'});
      const popup = table.locator('.panel-description-popup');
      assert.equal(await table.locator('.table-cutoff:visible, .panel-title svg').count(), 0);
      assert.equal(await table.locator('.panel-title button').count(), 1);
      assert.equal(await button.getAttribute('aria-expanded'), 'false');
      assert.equal(await button.getAttribute('aria-controls'), await popup.getAttribute('id'));
      if (standalone) await button.tap();
      else {
        await button.hover();
        assert.ok(await popup.isVisible());
        await page.mouse.move(0, 0);
        assert.ok(await popup.isHidden());
        await button.focus();
      }
      assert.equal(await button.getAttribute('aria-expanded'), 'true');
      const stamp = popup.locator('.table-cutoff');
      assert.equal(await stamp.locator('strong').innerText(), 'As of');
      assert.ok(await stamp.evaluate(el => Number(getComputedStyle(el.querySelector('strong')).fontWeight) >= 600 &&
        getComputedStyle(el.querySelector('time')).fontWeight === '400'));
      const time = stamp.locator('time');
      assert.equal(await time.getAttribute('datetime'), to);
      assert.equal(await time.getAttribute('title'), '2026-01-01 04:00:00.987654321 UTC+03:00');
      const firstLine = 'As of 2026-01-01 04:00:00 UTC+03:00';
      assert.equal(await popup.innerText(), firstLine + (description ? '\n' + description : ''));
      assert.equal(await popup.locator('state').count(), 0);
      const box = await popup.boundingBox();
      assert.ok(box.x >= 0 && box.x + box.width <= 320);
      assert.ok(await popup.evaluate(el => el.scrollWidth <= el.clientWidth && document.documentElement.scrollWidth <= innerWidth));
      if (standalone) await button.tap();
      else {
        await button.press('Space');
        await page.keyboard.press('Tab');
        assert.ok(await popup.isVisible(), 'keyboard activation pins the preview');
        await page.keyboard.press('Escape');
      }
      assert.ok(await popup.isHidden());
      assert.equal(await button.getAttribute('aria-expanded'), 'false');
      assert.equal(page.url(), url);
      assert.deepEqual(requests.map(r => r.kind), ['latest']);
    });
  }
}

test('standalone table details expose the exact server cutoff without scripting', async t => {
  const panels = [{...graphs[2], name: 'State'}];
  const page = await open(t, {standalone: true, panels, javaScriptEnabled: false, width: 320});
  const table = page.locator(panel);
  assert.equal(await table.locator('.table-cutoff:visible').count(), 0);
  await table.getByRole('button', {name: 'Details for State'}).press('Enter');
  const time = table.locator('.panel-description-popup .table-cutoff time');
  assert.ok(await time.isVisible());
  assert.equal(await time.innerText(), to);
  assert.equal(await time.getAttribute('datetime'), to);
  await page.keyboard.press('Escape');
  assert.ok(await time.isHidden());
  assert.deepEqual(requests.map(r => r.kind), ['latest']);
});

test('pinned table details follow the displayed snapshot through rolling refresh', async t => {
  const panels = [{...graphs[2], name: 'State'}];
  const page = await open(t, {panels, query: 'range=1h&refresh=5s'});
  const table = page.locator(panel);
  const snapshot = () => table.locator('.table-window').getAttribute('data-to');
  const before = await snapshot();
  assert.equal(await table.locator('.panel-description-button:visible').count(), 1);
  await table.locator('.panel-description-button').click();
  await page.mouse.move(0, 0);
  const time = table.locator('.panel-description-popup .table-cutoff time');
  assert.equal(await time.getAttribute('datetime'), before);
  await page.clock.fastForward(5000);
  await page.waitForFunction(old => document.querySelector('.table-window').dataset.to !== old, before);
  await settled(page);
  assert.ok(await time.isVisible());
  assert.equal(await time.getAttribute('datetime'), await snapshot());
  assert.deepEqual(requests.map(r => r.kind), ['latest', 'latest']);
});

test('table rows separate cutoff, observed time, empty string, zero and absence without chart controls', async t => {
  const page = await open(t, {width: 390});
  const table = page.locator(panel);
  assert.deepEqual(await table.locator('thead th').allTextContents(), ['Metric', 'Value', 'Last updated']);
  assert.deepEqual((await table.locator('.table-label').allTextContents()).slice(0, 5),
    ['Role', label, 'db.empty', 'tx.commits', 'missing']);
  assert.equal(await table.locator('.table-history').first().getAttribute('title'), role);
  const actual = table.locator('.table-value');
  assert.deepEqual((await actual.allTextContents()).slice(0, 5), ['Replica', version, 'Empty string', '0', '—']);
  assert.equal(await actual.nth(1).getAttribute('title'), version);
  assert.equal(await table.locator('img, .chart, .chart-tooltip, .empty-plot, .legend, .zoom-reset, .compact-toggle').count(), 0);
  assert.ok(await actual.evaluateAll(nodes => nodes.every(n => getComputedStyle(n).color === 'rgb(0, 0, 0)')));
  const cutoff = table.locator('.table-cutoff time');
  assert.equal(await cutoff.getAttribute('datetime'), to);
  assert.match(await cutoff.innerText(), /2026-01-01 04:00:00 UTC\+03:00/);
  const updated = table.locator('.table-updated').nth(1);
  const observation = updated.locator('time');
  assert.equal(await observation.getAttribute('datetime'), '2025-05-10T23:45:18.123456789Z');
  assert.equal(await observation.innerText(), '2025-05-11 02:45:18');
  assert.equal(await observation.getAttribute('title'), '2025-05-11 02:45:18.123456789 UTC+03:00');
  assert.ok((await actual.first().boundingBox()).width > 100);
  assert.ok((await updated.boundingBox()).width > 60);
  assert.ok(requests.every(r => r.source === fixtureSource.source_id && r.to === to));
  await table.locator('.panel-description-button').click();
  assert.equal(await table.locator('.panel-description-text').innerText(), 'As of 2026-01-01 04:00:00 UTC+03:00\nPostgreSQL <state>');
  await table.locator('.panel-range').selectOption('1h');
  await settled(page);
  assert.equal(await actual.nth(1).textContent(), version);
  assert.notEqual(await cutoff.getAttribute('datetime'), to);
  const link = new URL(await table.locator('.chart-open').getAttribute('href'), page.url());
  assert.equal(link.searchParams.get('p.State.range'), '1h');
  assert.equal(link.searchParams.get('source'), fixtureSource.source_id);
  await table.locator('.panel-range').selectOption('inherit');
  await settled(page);
  assert.equal(await cutoff.getAttribute('datetime'), to);
  await page.locator('summary').first().click();
  const count = requests.length;
  await page.click('#refresh-now');
  await settled(page);
  assert.equal(requests.length, count);
});

test('focused table Dashboard link returns its own cutoff and follows the applied period', async t => {
  const page = await open(t, {standalone: true, query: fixed + '&p.State.range=3h&p.Other.range=1h'});
  const back = page.getByRole('link', {name: 'Dashboard', exact: true});
  assert.equal(await back.count(), 1);
  const destination = async () => new URL(await back.getAttribute('href'), page.url());
  const initial = await destination();
  assert.equal(initial.pathname, prefix);
  assert.equal(initial.searchParams.get('p.State.range'), '3h');
  assert.equal(initial.searchParams.has('p.Other.range'), false);
  await page.selectOption('.panel-range', 'inherit');
  await settled(page);
  const inherited = await destination();
  assert.deepEqual([...inherited.searchParams].sort(), [
    ['from', from], ['refresh', 'off'], ['source', fixtureSource.source_id], ['to', to],
  ]);
  await back.click();
  await page.waitForURL(inherited.href);
  assert.equal(await page.locator('details[open]').count(), 0);
  await page.locator('summary').first().click();
  await page.locator(panel + ' .metric-table').waitFor();
  assert.equal(await page.locator(panel + ' .table-cutoff time').getAttribute('datetime'), to);
});

for (const standalone of [false, true]) {
  test((standalone ? 'standalone' : 'dashboard') + ' leaves a readable row under sticky headings with tall controls', async t => {
    const panels = standalone ? graphs : [graphs[1], {...graphs[1], name: longTitle + ' ' + longTitle}];
    const page = await open(t, {standalone, panels, viewport: {width: 320, height: 520}});
    const room = await page.locator('.table-scroll').last().evaluate(scroll =>
      scroll.getBoundingClientRect().bottom - scroll.querySelector('tbody tr').getBoundingClientRect().bottom);
    assert.ok(room >= -1, 'first row clipped by ' + -room + 'px');
  });

  test((standalone ? 'standalone' : 'dashboard') + ' keeps column proportions and fits the server version on wide screens', async t => {
    const page = await open(t, {standalone});
    const versionText = page.locator(panel).getByText(serverVersion, {exact: true});
    for (const width of [1500, 935, 390, 320]) {
      await resize(page, width);
      assert.ok(await versionText.isVisible());
      const layout = await versionText.evaluate(entry => {
        const table = entry.closest('table');
        const scroll = table.closest('.table-scroll');
        return {
          table: table.getBoundingClientRect().width,
          cells: [...entry.closest('tr').cells].map(cell => cell.getBoundingClientRect().width),
          overflow: scroll.scrollWidth - scroll.clientWidth,
          pageOverflow: document.documentElement.scrollWidth - innerWidth,
          clipped: entry.scrollWidth > entry.clientWidth || entry.scrollHeight > entry.clientHeight,
          dateLines: table.querySelector('tbody time').getClientRects().length,
          rowHeight: table.querySelector('tbody tr').getBoundingClientRect().height,
          alignment: [...entry.closest('tr').cells].map(cell => getComputedStyle(cell).textAlign),
        };
      });
      assert.equal(layout.overflow, 0);
      assert.equal(layout.pageOverflow, 0);
      assert.deepEqual(layout.alignment, ['left', 'left', 'right']);
      if (width < 400) {
        assert.equal(layout.dateLines, 2, 'date above time');
        assert.ok(layout.cells[1] > 100, 'room to inspect wrapped values');
        continue;
      }
      assert.ok(layout.rowHeight >= 30 && layout.rowHeight <= 32, 'compact single-line readings');
      assert.equal(layout.dateLines, 1);
      if (width === 1500) assert.equal(layout.clipped, false, 'server version clipped at ' + width);
      for (const [i, share] of [0.27, 0.50, 0.23].entries()) {
        const expected = layout.table * share;
        assert.ok(Math.abs(layout.cells[i] - expected) <= 1, width + ': ' + layout.cells[i] + ' vs ' + expected);
      }
    }
  });

  test((standalone ? 'standalone' : 'dashboard') + ' keeps sticky headings, scroll and last success through partial refreshes', async t => {
    const page = await open(t, {standalone});
    const table = page.locator(panel);
    const scroll = table.locator('.table-scroll');
    if (standalone) {
      assert.equal(await page.locator('.panel').count(), 1);
      assert.equal(await page.evaluate(() => document.documentElement.scrollHeight), 900);
      assert.ok((await scroll.boundingBox()).height > 450);
    }
    const stamp = () => page.locator('#last-updated time').getAttribute('datetime');
    // The initial dashboard time may come from a faster chart. Once the
    // other cards refresh, this table's previous success must be oldest.
    const success = await table.locator('.table-window').getAttribute('data-updated-at');
    assert.ok(success && success !== to);
    await scroll.evaluate(el => { el.scrollTop = 152; });
    const top = () => scroll.evaluate(el => el.scrollTop);
    assert.equal(await top(), 152);
    const header = table.locator('thead th').first();
    assert.ok(Math.abs((await header.boundingBox()).y - (await scroll.boundingBox()).y) <= 1);
    for (const failure of ['version', 'version', undefined]) {
      unavailable = failure;
      await page.click('#refresh-now');
      await settled(page);
      assert.equal(await top(), 152);
      assert.equal(await table.locator('.table-unavailable').count(), failure ? 1 : 0);
      assert.equal(await table.locator('.table-value').first().innerText(), 'Replica');
      if (failure) assert.equal(await stamp(), success);
      else assert.notEqual(await stamp(), success);
    }
    assert.deepEqual(historyRequests(), []);
  });
}

const trigger = (page, index = 0) => page.locator(panel + ' .table-history').nth(index);
const records = drawer => drawer.locator('tbody tr');
const older = drawer => drawer.getByRole('button', {name: 'Older'});
const newer = drawer => drawer.getByRole('button', {name: 'Newer'});
const close = drawer => drawer.getByRole('button', {name: 'Close history'});
const focused = control => control.evaluate(el => el === document.activeElement);
const bounds = drawer => drawer.locator('.history-period time').evaluateAll(nodes => nodes.map(n => n.dateTime));
const historyPath = url => url.pathname === prefix + 'table-history';

async function activate(page, index = 0, action = control => control.click()) {
  await action(trigger(page, index));
  const drawer = page.getByRole('dialog', {name: /Metric history/});
  assert.ok(await drawer.isVisible(), 'history opens immediately');
  return drawer;
}

for (const width of [935, 320]) {
  test('reading and history rows highlight on hover and clear on exit at ' + width, async t => {
    const page = await open(t, {width, panels: [graphs[1]]});
    const row = page.locator(panel + ' tbody tr').first();
    const history = row.getByRole('button', {name: 'View history for Role', exact: true});
    const label = await history.locator('.table-label').boundingBox();
    const glyph = await history.locator('svg[aria-hidden=true]').boundingBox();
    assert.ok(glyph.x >= label.x + label.width && glyph.x - label.x - label.width <= 8, 'glyph follows the name');
    const highlight = 'rgb(250, 248, 244)';
    const background = row => row.evaluate(el => getComputedStyle(el).backgroundColor);
    async function hoverAndExit(row) {
      const initial = await background(row);
      assert.notEqual(initial, highlight);
      await row.locator('td').last().hover();
      assert.equal(await background(row), highlight);
      await page.mouse.move(0, 0);
      assert.equal(await background(row), initial);
    }
    const original = await background(row);
    await hoverAndExit(row);
    await history.focus();
    assert.equal(await background(row), highlight);
    await page.keyboard.press('Tab');
    assert.notEqual(await background(row), highlight);
    assert.deepEqual(historyRequests(), []);
    const drawer = await activate(page, 0, button => button.press('Space'));
    assert.ok(await drawer.evaluate(el => el.contains(document.activeElement)));
    assert.equal(await background(row), original, 'the originating row clears when focus enters history');
    await records(drawer).nth(24).waitFor();
    await hoverAndExit(records(drawer).first());
    const scroll = drawer.locator('.history-scroll');
    await scroll.evaluate(el => { el.scrollTop = el.scrollHeight; });
    assert.ok(Math.abs((await scroll.boundingBox()).y - (await scroll.locator('th').first().boundingBox()).y) <= 1);
    await page.keyboard.press('Escape');
    assert.ok(await focused(history));
    assert.equal(await background(row), highlight);
    assert.equal(historyRequests().length, 1);
  });
}

test('dashboard zoom and Reset preserve long-table scroll and restore the focused row after a drag', async t => {
  const page = await open(t);
  const scroll = page.locator(panel + ' .table-scroll');
  const top = () => scroll.evaluate(el => el.scrollTop);
  const row = trigger(page, 7);
  await row.focus();
  await scroll.evaluate(el => { el.scrollTop = 152; });
  assert.equal(await top(), 152);
  await dragChart(page, page.locator('[data-panel=Sessions] svg.chart'), 0.14, 0.88);
  await settled(page);
  const afterZoom = await top();
  const restoredFocus = await focused(row);
  await scroll.evaluate(el => { el.scrollTop = 167; });
  await page.click('#dashboard-reset');
  await settled(page);
  assert.deepEqual([afterZoom, await top()], [152, 167]);
  assert.ok(restoredFocus);
  assert.deepEqual(historyRequests(), []);
});

test('dashboard zoom coordinates ungrouped charts, overridden table snapshots and on-demand history', async t => {
  const panels = [graphs[0], {...graphs[1], metric: 'tx.commits'}, graphs[4]].map(g => ({...g, category: false}));
  const page = await open(t, {panels, query: fixed + '&p.State.range=3h&p.Other.range=15m'});
  const table = page.locator(panel);
  const before = await page.evaluate(() => history.length);
  requests.length = 0;
  await dragChart(page, page.locator('[data-panel=Sessions] svg.chart'), 0.14, 0.88);
  await settled(page);
  const query = new URL(page.url()).searchParams;
  const selected = [query.get('zoom.from'), query.get('zoom.to')];
  assert.equal(await page.evaluate(() => history.length), before + 1);
  assert.deepEqual(await page.locator('[data-panel=Other] svg.chart').evaluate(svg => [svg.dataset.from, svg.dataset.to]), selected);
  assert.ok(await page.locator('[data-panel=Sessions] .nodata').isVisible(), 'covered empty window reuses originals');
  assert.deepEqual(requests.map(r => [r.kind, r.source, r.to]).sort(), [
    ['data', fixtureSource.source_id, selected[1]], ['latest', fixtureSource.source_id, selected[1]],
  ]);
  assert.equal(requests.find(r => r.kind === 'data').from, selected[0]);
  assert.equal(await table.locator('.table-cutoff time').getAttribute('datetime'), selected[1]);
  assert.ok(await table.locator('.panel-range').isDisabled());
  assert.equal(await table.locator('.zoom-reset').count(), 0);
  const link = new URL(await table.locator('.chart-open').getAttribute('href'), page.url()).searchParams;
  assert.deepEqual([link.get('p.State.from'), link.get('p.State.to')], selected);
  assert.equal(link.get('p.State.zoomBack'), 'range=3h');
  const drawer = await activate(page);
  await records(drawer).first().waitFor();
  assert.deepEqual(await bounds(drawer), selected);
  assert.deepEqual(historyRequests().map(r => [r.from, r.to]), [selected]);
  await close(drawer).click();
  await page.click('[data-panel=Sessions] .zoom-reset');
  await settled(page);
  assert.equal(await table.locator('.panel-range').inputValue(), '3h');
  assert.equal(historyRequests().length, 1);
});

test('dashboard zoom clears old table details while replacements are pending', async t => {
  const page = await open(t, {panels: [graphs[0], {...graphs[1], metric: 'version'}, graphs[2]]});
  const release = Promise.withResolvers();
  t.after(() => release.resolve());
  await page.route(url => ['State', 'Summary'].some(name => url.pathname === prefix + 'panels/' + name), async route => {
    await release.promise;
    await route.continue();
  });
  const summary = page.locator('[data-panel=Summary]');
  const state = page.locator(panel);
  assert.equal(await summary.locator('.panel-description-button:visible').count(), 1);
  await summary.locator('.panel-description-button').click();
  await dragChart(page, page.locator('svg.chart'), 0.18, 0.83);
  await page.locator('[data-table] .state.loading').nth(1).waitFor();
  assert.equal(await page.locator('.table-window, .table-cutoff time').count(), 0);
  assert.equal(await summary.locator('.panel-description-button:visible, .panel-description-popup:visible').count(), 0);
  assert.equal(await summary.locator('.panel-description-button').getAttribute('aria-expanded'), 'false');
  await state.locator('.panel-description-button').focus();
  assert.equal(await state.locator('.panel-description-popup').innerText(), 'PostgreSQL <state>');
  const cutoff = new URL(page.url()).searchParams.get('zoom.to');
  assert.ok(cutoff && cutoff !== to);
  release.resolve();
  await settled(page);
  assert.ok(await state.locator('.table-cutoff').isVisible());
  assert.ok(await summary.locator('.panel-description-popup').isHidden(), 'empty details were dismissed');
  await summary.locator('.panel-description-button').focus();
  for (const table of [state, summary]) {
    assert.equal(await table.locator('.table-window').getAttribute('data-to'), cutoff);
    assert.equal(await table.locator('.panel-description-popup time').getAttribute('datetime'), cutoff);
  }
  assert.equal(requests.filter(r => r.kind === 'latest').length, 4);
  assert.deepEqual(historyRequests(), []);
});

test('dashboard zoom removes obsolete readings on failed chart and table requests and allows retry', async t => {
  const page = await open(t, {panels: [graphs[0], {...graphs[1], metric: 'tx.commits'}, graphs[4]],
    query: fixed + '&p.Other.range=1h'});
  for (const name of ['Other', 'State']) {
    await page.route(url => url.pathname === prefix + 'panels/' + name, route => route.fulfill({status: 503}), {times: 1});
  }
  await dragChart(page, page.locator('[data-panel=Sessions] svg.chart'), 0.18, 0.83);
  await settled(page);
  assert.equal(await page.locator('.panel-body .error:visible').count(), 2);
  assert.equal(await page.locator('.metric-table, .table-cutoff:visible, [data-panel=Other] .hit').count(), 0);
  assert.ok(await page.locator('[data-panel=Sessions] .nodata').isVisible());
  const query = new URL(page.url()).searchParams;
  await page.click('#refresh-now');
  await settled(page);
  assert.equal(await page.locator('.panel-body .error').count(), 0);
  assert.equal(await page.locator('.table-cutoff time').getAttribute('datetime'), query.get('zoom.to'));
  for (const svg of await page.locator('svg.chart').all()) {
    assert.deepEqual(await svg.evaluate(svg => [svg.dataset.from, svg.dataset.to]), [query.get('zoom.from'), query.get('zoom.to')]);
  }
});

test('keyboard inspection keeps nanosecond bounds, repetitions and the type switch between 25 and 1', async t => {
  const query = new URLSearchParams({range: '3h', refresh: 'off', 'p.State.from': from, 'p.State.to': to});
  const page = await open(t, {query: query.toString()});
  const url = page.url();
  assert.deepEqual(historyRequests(), []);
  const drawer = await activate(page, 0, button => button.press('Enter'));
  await records(drawer).nth(24).waitFor();
  const box = await drawer.boundingBox();
  assert.equal(box.x + box.width, 1500);
  assert.ok(box.width < 600 && box.height === 900);
  assert.ok(await focused(close(drawer)));
  assert.deepEqual(await bounds(drawer), [from, to]);
  assert.match(await drawer.locator('.history-period').innerText(), /03:00:00/);
  assert.equal(await drawer.getByRole('heading', {name: 'Role'}).getAttribute('title'), role);
  const hint = drawer.getByRole('button', {name: 'Metric identifier'});
  await hint.press('Space');
  assert.equal(await drawer.locator('#history-identifier:visible').textContent(), role);
  await hint.press('Enter');
  assert.ok(await drawer.locator('#history-identifier').isHidden());
  assert.deepEqual(await drawer.locator('dt').allTextContents(), ['At start', 'At end']);
  assert.deepEqual(await drawer.locator('dd .history-value').allTextContents(), ['Replica', 'Replica']);
  assert.deepEqual(await drawer.locator('dd time').evaluateAll(nodes => nodes.map(n => n.dateTime)), [from, to]);
  assert.equal(await records(drawer).count(), 25);
  assert.deepEqual((await records(drawer).locator('.history-value').allTextContents()).slice(0, 4),
    ['Replica', 'Replica', 'Primary', 'Replica']);
  const times = await records(drawer).locator('time').evaluateAll(nodes => nodes.map(n => n.dateTime));
  assert.equal(times[0], to);
  assert.equal(times[24], '2026-01-01T00:05:00.333333333Z');
  assert.ok(!times.includes(from));
  assert.ok(await drawer.locator('.history-value').evaluateAll(nodes =>
    nodes.every(node => getComputedStyle(node).color === 'rgb(0, 0, 0)')));
  assert.ok(await drawer.locator('.history-scroll').evaluate(n => n.scrollHeight > n.clientHeight));
  assert.ok(await newer(drawer).isDisabled());
  assert.equal(historyRequests().length, 1);
  await older(drawer).click();
  await drawer.getByText('0', {exact: true}).waitFor();
  assert.equal(await records(drawer).count(), 1);
  assert.equal(await records(drawer).locator('time').getAttribute('datetime'), times[24]);
  assert.ok(await older(drawer).isDisabled());
  await newer(drawer).press('Space');
  await records(drawer).nth(24).waitFor();
  assert.deepEqual(historyRequests().map(r => r.cursor), [undefined, cursor, undefined]);
  for (const r of historyRequests()) {
    assert.deepEqual([r.name, r.source, r.from, r.to], [role, fixtureSource.source_id, from, to]);
  }
  await page.keyboard.press('Escape');
  assert.ok(await drawer.isHidden());
  assert.ok(await focused(trigger(page)));
  assert.equal(page.url(), url);
});

test('touch inspection in a narrow standalone tab shows full inert values, empty strings and absent readings', async t => {
  const page = await open(t, {width: 390, hasTouch: true, standalone: true});
  assert.equal(await page.locator('.table-value').nth(1).textContent(), version);
  for (const [index, title, closing] of [[1, label, version], [2, 'db.empty', 'Empty string'],
    [3, 'tx.commits', '0'], [4, 'missing', '—']]) {
    const drawer = await activate(page, index, button => button.tap());
    await drawer.locator('dd .history-value').last().waitFor();
    assert.ok(await drawer.getByRole('heading', {name: title, exact: true}).isVisible());
    assert.equal(await drawer.locator('dd .history-value').last().textContent(), closing);
    assert.equal(await drawer.locator('img').count(), 0);
    assert.ok(await drawer.evaluate(n => n.scrollWidth <= n.clientWidth && n.clientWidth <= innerWidth));
    if (index === 1 || index === 4) {
      assert.ok(await drawer.getByText(/No stored readings/).isVisible());
      assert.equal(await records(drawer).count(), 0);
    }
    await close(drawer).tap();
    assert.ok(await focused(trigger(page, index)));
  }
});

test('touch and keyboard can read a clipped table value in full without history support', async t => {
  historyFailure = 404;
  const page = await open(t, {width: 390, hasTouch: true});
  const values = page.locator(panel + ' .table-value');
  const long = values.nth(1);
  const height = async () => (await long.boundingBox()).height;
  const collapsed = await height();
  assert.ok(collapsed < 80);
  await long.tap();
  assert.ok(await height() > 150, 'tap reveals the complete stored value');
  assert.equal(await long.textContent(), version);
  await trigger(page, 1).focus();
  assert.equal(await height(), collapsed);
  await page.keyboard.press('Tab');
  assert.ok(await height() > 150, 'keyboard focus reveals the complete stored value');
  await trigger(page).focus();
  await page.keyboard.press('Tab');
  assert.ok(await focused(trigger(page, 1)), 'short values do not create a tab stop');
  assert.deepEqual(historyRequests(), []);
});

test('rolling refresh advances the table behind the frozen page, restores focus and reopens on the new bounds', async t => {
  const page = await open(t, {query: 'range=1h&refresh=5s'});
  const window = () => page.locator(panel + ' .table-window').evaluate(n => [n.dataset.from, n.dataset.to]);
  const before = await window();
  const drawer = await activate(page);
  await older(drawer).click();
  await drawer.getByText('0', {exact: true}).waitFor();
  await page.clock.fastForward(5000);
  await page.waitForFunction(to => document.querySelector('[data-panel=State] .table-window').dataset.to !== to, before[1]);
  await settled(page);
  const after = await window();
  assert.deepEqual(await bounds(drawer), before);
  assert.equal(await records(drawer).count(), 1);
  assert.equal(historyRequests().length, 2);
  await newer(drawer).click();
  await records(drawer).nth(24).waitFor();
  assert.deepEqual(historyRequests().map(r => [r.from, r.to]), [before, before, before]);
  await page.mouse.click(5, 5);
  assert.ok(await drawer.isHidden());
  assert.ok(await focused(trigger(page)));
  await activate(page);
  await records(drawer).nth(24).waitFor();
  assert.deepEqual(await bounds(drawer), after);
  assert.deepEqual([historyRequests().at(-1).from, historyRequests().at(-1).to], after);
});

test('legacy, oversized and unverified history leave the verified table usable without an unbounded fallback', async t => {
  const page = await open(t, {standalone: true});
  const reads = requests.length;
  for (const [status, message] of [[404, /does not support/], [422, /response limit/], [500, /unavailable/], [0, /unavailable/]]) {
    historyFailure = status;
    if (!status) await page.route(historyPath, async route => {
      const response = await route.fetch();
      await route.fulfill({response, headers: {...response.headers(), 'yama-source-id': second.source_id}});
    }, {times: 1});
    const drawer = await activate(page);
    await drawer.getByText(message).waitFor();
    assert.doesNotMatch(await drawer.innerText(), /private|No stored readings|Replica/);
    assert.equal(await records(drawer).count(), 0);
    await close(drawer).click();
    assert.equal(await page.locator('.table-value').first().innerText(), 'Replica');
  }
  assert.equal(historyRequests().length, 4);
  assert.equal(requests.length, reads + 4);
});

test('a failed older page retains the last successful page and retries its exact continuation', async t => {
  const page = await open(t);
  const drawer = await activate(page);
  await records(drawer).nth(24).waitFor();
  historyFailure = 500;
  await older(drawer).click();
  await drawer.getByText(/unavailable/).waitFor();
  assert.equal(await records(drawer).count(), 25);
  assert.ok(await newer(drawer).isDisabled());
  historyFailure = undefined;
  await older(drawer).click();
  await drawer.getByText('0', {exact: true}).waitFor();
  assert.deepEqual(historyRequests().map(r => r.cursor), [undefined, cursor, cursor]);
  assert.doesNotMatch(await drawer.innerText(), /unavailable/);
});

test('a closed drawer cannot overwrite another metric with a late response', {timeout: 15000}, async t => {
  const page = await open(t);
  const held = Promise.withResolvers(), release = Promise.withResolvers();
  t.after(() => release.resolve());
  await page.route(historyPath, async route => {
    const response = await route.fetch();
    held.resolve();
    await release.promise;
    await route.fulfill({response});
  }, {times: 1});
  const drawer = await activate(page);
  await held.promise;
  const failed = page.waitForEvent('requestfailed', request => historyPath(new URL(request.url())));
  await close(drawer).click();
  await activate(page, 1);
  await drawer.getByText(/No stored readings/).waitFor();
  release.resolve();
  await failed;
  assert.equal(await drawer.locator('dd .history-value').last().textContent(), version);
  assert.equal(await records(drawer).count(), 0);
});

test('a verified history conflict invalidates all old table and drawer readings', async t => {
  const page = await open(t);
  const drawer = await activate(page);
  await records(drawer).nth(24).waitFor();
  await page.evaluate(() => {
    window.addEventListener('pagehide', () => {
      sessionStorage.remaining = document.querySelectorAll('.table-value, .table-cutoff time, dialog[open], dialog .history-value').length;
    });
  });
  source = second;
  await older(drawer).click();
  await page.locator('.banner-notice').waitFor();
  // The new server-rendered banner can appear before the deferred dashboard
  // script pins the verified source in the browser URL.
  await page.waitForURL(url => url.searchParams.get('source') === second.source_id);
  assert.equal(await page.evaluate(() => sessionStorage.remaining), '0');
  assert.ok(await drawer.isHidden());
  assert.equal(await page.locator('.table-window').count(), 0);
});
