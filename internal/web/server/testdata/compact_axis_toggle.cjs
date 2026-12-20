#!/usr/bin/env node
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {after, before, test} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, isBrowserTabIcon} = require('./dashboard_fixture.cjs');

const {fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');

const host = '127.0.0.1';
const hour = ['2026-01-01T00:00:00.123456789Z', '2026-01-01T01:00:00.123456789Z'];
const exactName = 'DB 查询/path\rName';
const points = Array.from({length: 61}, (_, minute) => ({
  timestamp: new Date(Date.parse(hour[0]) + minute * 60000).toISOString().replace('.123Z', '.123456789Z'),
  value: 12000 + minute * 100,
}));
const dense = Array.from({length: 3601}, (_, second) => ({
  timestamp: new Date(Date.parse(hour[0]) + second * 1000).toISOString().replace('.123Z', '.123456789Z'),
  value: 12000 + second * 2,
}));
const observed = [];
const key = name => 'p.' + name + '.compact';
let agent, web, temp, browser, origin, hold, readsState;

function nanos(text) {
  const [second, fraction = ''] = text.slice(0, -1).split('.');
  return BigInt(Date.parse(second + 'Z')) * 1000000n + BigInt(fraction.padEnd(9, '0'));
}

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

before(async () => {
  agent = http.createServer(async (request, response) => {
    const url = new URL(request.url, 'http://' + host);
    if (serveSource(url, response)) return;
    assert.equal(url.searchParams.get('source'), fixtureSource.source_id);
    const metric = /^\/api\/v1\/metrics\/([^/]+)\/data$/.exec(url.pathname)?.[1];
    if (!['reads', 'writes', 'dense'].includes(metric)) return response.writeHead(404).end();
    const from = url.searchParams.get('from'), to = url.searchParams.get('to');
    observed.push({metric, from, to});
    if (hold?.metric === metric) {
      const gate = hold;
      hold = undefined;
      gate.started();
      await gate.release;
    }
    if (metric === 'reads' && readsState === 'error') return response.writeHead(503).end();
    const samples = metric === 'reads' && readsState === 'empty' ? [] : metric === 'dense' ? dense : points;
    const start = nanos(from), end = nanos(to);
    response.writeHead(200, pointHeaders()).end(JSON.stringify(
      samples.filter(point => nanos(point.timestamp) >= start && nanos(point.timestamp) <= end)));
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  temp = await mkdtemp(path.join(tmpdir(), 'yama-compact-'));
  const config = path.join(temp, 'webui.yaml'), graphs = path.join(temp, 'graphs.yaml');
  try {
    await writeFile(config, 'agent:\n  host: '+host+'\n  port: '+agentPort+'\nui:\n  listen: '+host+':'+port+'\nrefresh:\n  interval: 10s\n');
    await writeFile(graphs, 'graphs:\n  - name: Metrics\n    metric: [reads, writes, dense]\n' +
      '  - name: Other\n    metric: [reads, writes, dense]\n  - name: ' + JSON.stringify(exactName) + '\n    metric: writes\n');
  } finally {
    await new Promise(resolve => reservation.close(resolve));
  }
  origin = 'http://' + host + ':' + port;
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  web = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  let output = '', error;
  web.on('error', e => { error = e; });
  web.stderr.on('data', chunk => { output += chunk; });
  const deadline = Date.now() + 5000;
  while (!output.includes('dashboard listening')) {
    if (error) throw error;
    if (web.exitCode !== null || Date.now() > deadline) throw Error(output || 'Startup timeout');
    await delay(25);
  }
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});

after(async () => {
  await browser?.close();
  if (web?.pid && web.exitCode === null) {
    const stopped = once(web, 'exit');
    web.kill();
    await stopped;
  }
  if (agent?.listening) await new Promise(resolve => agent.close(resolve));
  if (temp) await rm(temp, {recursive: true, force: true});
});

const fixed = {from: hour[0], to: hour[1], refresh: 'off', 'p.Metrics.series': 'reads', 'p.Other.series': 'reads'};
const panel = (page, name = 'Metrics') => page.locator('.panel').filter({
  has: page.getByRole('heading', {name, exact: true}),
});
const control = target => target.locator('button.compact-toggle');
const chart = target => target.locator('svg.chart');
const link = target => target.locator('a.chart-open');
const query = page => new URL(page.url()).searchParams;
const stamp = target => target.locator('[data-updated-at]').getAttribute('data-updated-at');

async function newPage(t, options) {
  const context = await browser.newContext({timezoneId: 'UTC', viewport: {width: 1280, height: 820}, ...options});
  t.after(() => context.close());
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  t.after(() => assert.deepEqual(errors, [], 'uncaught browser errors'));
  return context.newPage();
}

async function open(page, pathname = '/agents/default/', params = {}, suffix = '') {
  const result = await page.goto(origin + pathname + '?' + new URLSearchParams({...fixed, ...params}) + suffix);
  assert.equal(result.status(), 200);
  if (pathname === '/agents/default/') await showGraphs(page);
}

async function mode(target, active, hasChart = true) {
  assert.equal(await control(target).count(), 1, 'panel has a persistent compact axis button');
  assert.equal(await control(target).getAttribute('aria-pressed'), String(active));
  assert.equal(await control(target).getAttribute('title'), 'Compact Y-axis labels');
  if (!hasChart) {
    assert.equal(await chart(target).count(), 0);
    return;
  }
  assert.equal(await chart(target).getAttribute('data-compact'), String(active));
  const ticks = await chart(target).locator('.label-y').evaluateAll(nodes => nodes.map(node => ({
    raw: node.dataset.value, text: node.textContent, accessible: node.getAttribute('aria-label'),
  })));
  assert.ok(ticks.length > 1);
  const abbreviated = ticks.filter(tick => tick.raw !== tick.text);
  assert.equal(abbreviated.some(tick => /K$/.test(tick.text)), active, 'visible captions use the selected K mode');
  for (const tick of abbreviated) assert.equal(tick.accessible, tick.raw, 'abbreviated tick keeps its exact accessible value');
}

async function traffic(page, action) {
  const mark = observed.length;
  const requests = [];
  const collect = request => {
    if (!isBrowserTabIcon(request, origin)) requests.push(new URL(request.url()).pathname);
  };
  page.on('request', collect);
  try {
    await action();
    await delay(200);
    return {requests, agent: observed.slice(mark)};
  } finally {
    page.off('request', collect);
  }
}

const quiet = {requests: [], agent: []};

async function renderData(target, comparePanels = false) {
  return target.locator('.panel-body').evaluate((body, comparePanels) => {
    const svg = body.querySelector('svg.chart');
    const coverage = body.querySelector('.zoom-data');
    const legend = body.querySelector('.legend').cloneNode(true);
    if (comparePanels) legend.removeAttribute('id');
    return {
      domain: {...svg.dataset, compact: undefined}, viewBox: svg.getAttribute('viewBox'),
      ticks: [...svg.querySelectorAll('.label-y')].map(node => node.dataset.value),
      plot: [...svg.querySelectorAll('.grid, .line, .hit, .focus-point')].map(node => node.outerHTML),
      legend: legend.outerHTML,
      coverage: coverage ? JSON.parse(coverage.textContent) : null,
    };
  }, comparePanels);
}

test('keyboard toggles only the selected panel without any network or data changes', async t => {
  const page = await newPage(t);
  await open(page);
  const target = panel(page), sibling = panel(page, 'Other');
  const {coverage: firstCoverage, ...firstPlot} = await renderData(target, true);
  const {coverage: secondCoverage, ...secondPlot} = await renderData(sibling, true);
  assert.deepEqual(firstPlot, secondPlot, 'the fixture panels have identical plotted data');
  assert.deepEqual(firstCoverage.series, secondCoverage.series);
  await mode(target, false);
  await mode(sibling, false);
  await target.locator('.legend-toggle').click();
  const before = await renderData(target);
  const siblingHTML = await sibling.innerHTML();
  const initial = [...query(page)];
  const depth = await page.evaluate(() => history.length);
  const button = target.getByRole('button', {name: 'Compact Y-axis labels'});
  await button.focus();
  assert.deepEqual(await traffic(page, () => page.keyboard.press('Space')), quiet);
  await mode(target, true);
  assert.deepEqual([...query(page)], [...initial, [key('Metrics'), '1']]);
  assert.equal(await page.locator('#refresh-cadence').inputValue(), 'off');
  assert.deepEqual(await renderData(target), before);
  assert.equal(await sibling.innerHTML(), siblingHTML);
  assert.equal(await button.evaluate(element => element === document.activeElement), true);
  assert.equal(await button.evaluate(element => getComputedStyle(element).outlineStyle), 'solid');
  assert.deepEqual(await button.evaluate(el => {
    const icon = el.querySelector('svg').getBoundingClientRect(), rect = el.getBoundingClientRect();
    const style = getComputedStyle(el);
    return [rect.width === rect.height, icon.left - rect.left === rect.right - icon.right,
      icon.top - rect.top === rect.bottom - icon.bottom, el.innerText,
      getComputedStyle(el, '::after').content, style.backgroundColor, style.borderColor];
  }), [true, true, true, '', 'none', 'rgb(239, 237, 233)', 'rgb(148, 136, 125)']);
  assert.deepEqual(await target.locator('.panel-actions').evaluate(actions =>
    Array.from(actions.children, child => child.className)), ['compact-toggle', 'zoom-reset', 'chart-open']);
  assert.equal(await page.evaluate(() => history.length), depth + 1);

  assert.deepEqual(await traffic(page, () => page.keyboard.press('Enter')), quiet);
  await mode(target, false);
  assert.deepEqual([...query(page)], initial);
  assert.deepEqual(await renderData(target), before);
  assert.equal(await target.locator('.legend-toggle').count(), 1);
  assert.ok(await target.locator('.legend-head').isVisible());
});

test('dashboard resize preserves compact focus and exact sample inspection across grid changes', async t => {
  const page = await newPage(t);
  await open(page);
  const target = panel(page), button = control(target);
  await button.press('Enter');
  assert.deepEqual(await traffic(page, async () => {
    for (const width of [935, 780, 750, 375, 1280]) {
      await page.setViewportSize({width, height: 950});
      await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
      const card = await target.boundingBox();
      assert.equal(card.width, width > 750 ? (width - 1) / 2 : width);
      await mode(target, true);
      assert.ok(await button.evaluate(el => el === document.activeElement));
      await assertSample(target, 'reads', 30);
    }
  }), quiet);
});

test('history, reload, and copied or opened native links restore independent exact panel state', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/', {[key('Other')]: '1', note: 'keep'});
  const target = panel(page), other = panel(page, 'Other');
  await mode(other, true);
  await control(target).click();
  await page.reload();
  await showGraphs(page);
  await mode(target, true);
  const compactURL = page.url();
  await control(target).click();
  const fullURL = page.url();
  // A history move changes the URL before the dashboard's popstate reload.
  await Promise.all([page.waitForEvent('load'), page.goBack()]);
  await showGraphs(page);
  assert.equal(page.url(), compactURL);
  await mode(target, true);
  await Promise.all([page.waitForEvent('load'), page.goForward()]);
  await showGraphs(page);
  assert.equal(page.url(), fullURL);
  await mode(target, false);

  const named = panel(page, 'DB 查询/path Name');
  await control(named).click();
  assert.deepEqual(query(page).getAll(key(exactName)), ['1']);
  const address = new URL(await link(named).getAttribute('href'), page.url());
  assert.deepEqual([...address.searchParams], [
    ['panel', exactName], ['from', hour[0]], ['to', hour[1]], ['refresh', 'off'], ['source', fixtureSource.source_id], [key(exactName), '1'],
  ]);
  const [popup] = await Promise.all([page.context().waitForEvent('page'), link(named).press('Enter')]);
  await popup.waitForLoadState();
  assert.equal(await popup.evaluate(() => window.opener), null);
  assert.equal(query(popup).get('panel'), exactName);
  const focused = panel(popup, 'DB 查询/path Name');
  await mode(focused, true);
  await control(focused).click();
  await mode(focused, false);
  await mode(named, true);
  await mode(other, true);
  assert.deepEqual(query(page).getAll(key(exactName)), ['1']);
  await popup.close();

  const copy = await newPage(t, {javaScriptEnabled: false});
  assert.equal((await copy.goto(address.href)).status(), 200);
  await mode(panel(copy, 'DB 查询/path Name'), true);
});

test('compact query parsing and native projection preserve Go-compatible raw fields', async t => {
  const page = await newPage(t);
  for (const {suffix, values, active = false, raw} of [
    {suffix: '&p.Metrics.compact=%ZZ&p.Metrics.compact=1;ignored', values: []},
    {suffix: '&p.Metrics.compact=%ZZ&p.Metrics.compact=%31', values: ['1'], active: true},
    {suffix: '&p.Metrics.compact=1&%70.Metrics.compact=1', values: ['1', '1']},
    {suffix: '&p.Metrics.compact=1&p.Metrics.compact=%FF', values: ['1', '\uFFFD'], raw: 'p.Metrics.compact=%FF'},
    {suffix: '&p.Metrics.compact=1+', values: ['1 ']},
  ]) {
    await open(page, '/agents/default/', {[key('Other')]: '1'}, suffix + '&note=%FE');
    const target = panel(page);
    await mode(target, active);
    const projected = new URL(await link(target).getAttribute('href'), page.url());
    assert.deepEqual(projected.searchParams.getAll(key('Metrics')), values);
    assert.equal(projected.searchParams.has(key('Other')), false);
    if (raw) assert.ok(projected.search.slice(1).split('&').includes(raw), 'preserve Go-valid raw values');
    assert.deepEqual(await traffic(page, () => control(target).click()), quiet);
    assert.deepEqual(query(page).getAll(key('Metrics')), active ? [] : ['1']);
    assert.equal(query(page).get(key('Other')), '1');
    assert.ok(new URL(page.url()).search.slice(1).split('&').includes('note=%FE'));
  }
});

test('actual compact Go markup equals the detached local renderer for identical observations', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/', {[key('Metrics')]: '1'});
  const bounds = [points[15].timestamp, points[20].timestamp];
  const params = new URLSearchParams({...fixed, [key('Metrics')]: '1', 'p.Metrics.from': bounds[0], 'p.Metrics.to': bounds[1], source: fixtureSource.source_id});
  const reference = await fetch(origin + '/agents/default/panels/Metrics?' + params).then(response => {
    assert.equal(response.status, 200);
    return response.text();
  });
  const markup = await page.evaluate(({reference, bounds}) => {
    const parse = text => {
      const [second, fraction = ''] = text.slice(0, -1).split('.');
      return BigInt(Date.parse(second + 'Z')) * 1000000n + BigInt(fraction.padEnd(9, '0'));
    };
    const server = new DOMParser().parseFromString(reference, 'text/html').body.firstElementChild;
    const source = document.querySelector('[data-panel="Metrics"] .panel-body');
    const snapshot = window.YamaZoom.read(source, 'Metrics', parse, document.getElementById('dashboard').dataset.sourceId);
    const local = window.YamaZoom.render(snapshot, ...bounds, new Set(['reads']), parse, true);
    const describe = node => [node.localName, Object.fromEntries([...node.attributes].map(a => [a.name, a.value])),
      node.children.length ? [...node.children].map(describe) : node.textContent];
    const content = root => [...root.children].filter(el => !el.matches('.zoom-data')).map(describe);
    return {
      local: local && content(local), server: content(server), connected: local?.isConnected,
      mode: server.querySelector('svg.chart').dataset.compact,
      tick: server.querySelector('.label-y[data-value="14000"]')?.outerHTML,
    };
  }, {reference, bounds});
  assert.equal(markup.mode, 'true', 'request the Go renderer in compact mode explicitly');
  assert.match(markup.tick, /aria-label="14000".*>14K<\/tspan>/);
  assert.ok(markup.local, 'complete source produces a detached chart');
  assert.equal(markup.connected, false);
  assert.deepEqual(markup.local, markup.server);
});

test('range and cadence controls preserve the selected compact key', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/chart', {panel: 'Metrics', [key('Metrics')]: '1'});
  const target = panel(page);
  assert.deepEqual(await traffic(page, () => page.locator('#refresh-cadence').selectOption('5m')), quiet);
  assert.equal(query(page).get('refresh'), '5m');
  await mode(target, true);

  await target.locator('.panel-range').selectOption('15m');
  await target.locator('.state.nodata').waitFor();
  await mode(target, true, false);
  assert.equal(query(page).get('p.Metrics.range'), '15m');
  const projected = new URL(await link(target).getAttribute('href'), page.url());
  assert.equal(projected.searchParams.get(key('Metrics')), '1');
  assert.equal(projected.searchParams.get('refresh'), '5m');
  assert.equal(projected.searchParams.get('p.Metrics.range'), '15m');

  await target.locator('.panel-range').selectOption('inherit');
  await chart(target).waitFor();
  await mode(target, true);
  assert.deepEqual(await boundsOf(target), hour);
});

function holdNext(t, metric) {
  let release;
  const waiting = new Promise(resolve => { release = resolve; });
  const seen = new Promise((resolve, reject) => {
    const timer = setTimeout(() => reject(Error('Expected a held ' + metric + ' request')), 3000);
    hold = {metric, release: waiting, started: () => { clearTimeout(timer); resolve(); }};
    t.after(() => { clearTimeout(timer); hold = undefined; release(); });
  });
  return {seen, release};
}

async function waitForReplacement(target, previous) {
  const body = target.locator('.panel-body');
  await body.locator(':scope > [data-updated-at]').first().waitFor();
  await target.page().waitForFunction(({panelId, previous}) => {
    const target = [...document.querySelectorAll('.panel')].find(node => node.dataset.panel === panelId);
    const stamp = target.querySelector('.panel-body > [data-updated-at]')?.dataset.updatedAt;
    return stamp && stamp !== previous;
  }, {panelId: await target.getAttribute('data-panel'), previous}, {timeout: 3000});
}

async function layout(target) {
  return chart(target).evaluate(svg => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const matrix = svg.querySelector('line.grid').getScreenCTM();
    const start = new DOMPoint(Number(plotLeft), Number(plotTop)).matrixTransform(matrix);
    const end = new DOMPoint(Number(plotRight), Number(plotBottom)).matrixTransform(matrix);
    return {left: start.x, right: end.x, top: start.y, bottom: end.y,
      width: document.documentElement.clientWidth, scrollWidth: document.documentElement.scrollWidth};
  });
}

async function startDrag(target, start = 0.25, end = 0.75) {
  const plot = await layout(target);
  const position = fraction => plot.left + (plot.right - plot.left) * fraction;
  const x1 = position(start), x2 = position(end), y = (plot.top + plot.bottom) / 2;
  const mouse = target.page().mouse;
  await mouse.move(x1, y);
  await mouse.down();
  await mouse.move(x2, y);
  const selected = await target.locator('.zoom-selection').boundingBox();
  assert.ok(selected && Math.abs(selected.x - x1) <= 1 && Math.abs(selected.x + selected.width - x2) <= 1,
    'selection aligns to the current plot');
  return {x: x2, y};
}

async function drag(target, start, end) {
  await startDrag(target, start, end);
  await target.page().mouse.up();
}

const boundsOf = target => chart(target).evaluate(svg => [svg.dataset.from, svg.dataset.to]);

async function assertSample(target, metric, minute) {
  const sample = points[minute];
  const hit = chart(target).locator('.hit[data-series="' + metric + '"][data-time="' + sample.timestamp + '"]');
  const {x, y, sampleX} = await hit.evaluate(node => {
    const rect = node.getBoundingClientRect();
    return {x: rect.x + rect.width / 2, y: rect.y + rect.height / 2,
      sampleX: new DOMPoint(Number(node.dataset.x), 0).matrixTransform(node.getScreenCTM()).x};
  });
  await target.page().mouse.move(x, y);
  const tooltip = target.getByRole('tooltip');
  assert.equal(await tooltip.locator('.reading').textContent(), metric + ' · ' + sample.value.toFixed(2));
  assert.equal(await tooltip.locator('time').getAttribute('datetime'), sample.timestamp);
  const crosshair = await chart(target).locator('.crosshair').evaluate(line => ({
    x: new DOMPoint(line.x1.baseVal.value, line.y1.baseVal.value).matrixTransform(line.getScreenCTM()).x,
    visible: getComputedStyle(line).visibility === 'visible',
  }));
  assert.ok(crosshair.visible && Math.abs(crosshair.x - sampleX) < 0.05, 'hover traces the exact sample location');
}

test('pending refresh replacements use the latest mode and retain local zoom coverage', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/chart', {panel: 'Metrics'});
  const target = panel(page);
  for (const desired of [true, false, true]) {
    const previous = await stamp(target);
    const gate = holdNext(t, 'reads');
    const request = page.waitForRequest(request => new URL(request.url()).pathname === '/agents/default/chart');
    await page.locator('#refresh-now').click();
    assert.deepEqual(new URL((await request).url()).searchParams.getAll(key('Metrics')), desired ? [] : ['1']);
    await gate.seen;
    assert.deepEqual(await traffic(page, () => control(target).click()), quiet);
    await mode(target, desired);
    gate.release();
    await waitForReplacement(target, previous);
    await mode(target, desired);
    assert.deepEqual(await boundsOf(target), hour);
    await assertSample(target, 'reads', 30);
    assert.equal(await target.locator('button[data-series="reads"] .legend-current').textContent(), '18000');
    assert.equal(await target.locator('button[data-series="reads"] .legend-mean').textContent(), '15000.00');
  }
  const beforeZoom = await stamp(target);
  assert.deepEqual(await traffic(page, () => drag(target)), quiet);
  await mode(target, true);
  assert.equal(await stamp(target), beforeZoom, 'local zoom reuses the last fetched data');
  const zoomed = await boundsOf(target);
  assert.ok(nanos(zoomed[0]) > nanos(hour[0]) && nanos(zoomed[1]) < nanos(hour[1]));
  await assertSample(target, 'reads', 30);

  const reset = await traffic(page, async () => {
    await target.getByRole('button', {name: 'Reset time range for Metrics'}).click();
    await waitForReplacement(target, beforeZoom);
  });
  assert.deepEqual(reset, {requests: ['/agents/default/chart'], agent: [{metric: 'reads', from: hour[0], to: hour[1]}]});
  await mode(target, true);
});

test('fetched dense zoom, series changes, and error or no-data recovery keep compact mode', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/chart', {panel: 'Metrics', 'p.Metrics.series': 'dense'});
  const target = panel(page);
  const raw = await renderData(target);
  assert.equal(raw.domain.resolution, 'interval');
  assert.equal(raw.coverage, null);
  assert.deepEqual(await traffic(page, () => control(target).click()), quiet);
  assert.equal(await chart(target).getAttribute('data-compact'), 'true');
  const toggled = await renderData(target);
  assert.deepEqual(toggled.domain, raw.domain);
  assert.deepEqual(toggled.coverage, raw.coverage);
  assert.deepEqual(toggled.legend, raw.legend);

  const previous = await stamp(target);
  const changed = await traffic(page, async () => {
    await drag(target);
    await waitForReplacement(target, previous);
  });
  const zoomed = await boundsOf(target);
  assert.deepEqual(changed, {requests: ['/agents/default/chart'], agent: [{metric: 'dense', from: zoomed[0], to: zoomed[1]}]});
  await mode(target, true);
  assert.deepEqual(query(page).getAll(key('Metrics')), ['1']);

  const denseStamp = await stamp(target);
  await target.locator('button[data-series="reads"]').click();
  await waitForReplacement(target, denseStamp);
  await mode(target, true);
  assert.deepEqual(query(page).getAll('p.Metrics.series'), ['reads']);
  await assertSample(target, 'reads', 30);

  t.after(() => { readsState = undefined; });
  for (const [agentState, panelState] of [['error', '.state.error'], ['empty', '.state.nodata']]) {
    readsState = agentState;
    await page.locator('#refresh-now').click();
    await target.locator(panelState).waitFor();
    await mode(target, true, false);
    assert.deepEqual(await traffic(page, async () => {
      await control(target).click();
      await mode(target, false, false);
      await control(target).click();
      await mode(target, true, false);
    }), quiet);
    readsState = undefined;
    await page.locator('#refresh-now').click();
    await chart(target).waitFor();
    await mode(target, true);
    await assertSample(target, 'reads', 30);
    assert.deepEqual(await boundsOf(target), zoomed);
  }
});

test('focused resize and keyboard toggle cancel a held drag and preserve usable hover and zoom', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/chart', {panel: 'Metrics'});
  const target = panel(page), button = control(target);
  assert.deepEqual(await traffic(page, async () => {
    await button.focus();
    await page.keyboard.press('Enter');
    await mode(target, true);
    await assertSample(target, 'reads', 30);
    await page.setViewportSize({width: 320, height: 820});
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    await mode(target, true);
    const narrow = await layout(target);
    assert.equal(narrow.scrollWidth, narrow.width);
    assert.ok(narrow.right - narrow.left >= 96, 'narrow plot remains usable');
    const exact = chart(target).locator('.label-y[data-value="12000"]');
    assert.match(await exact.ariaSnapshot(), /img "12000"/);
    await assertSample(target, 'reads', 30);
    await startDrag(target);
    await page.keyboard.press('Space');
    assert.equal(await target.locator('.zoom-selection').count(), 0, 'toggle cancels the held selection');
    await page.mouse.up();
    await mode(target, false);
    await assertSample(target, 'reads', 30);
  }), quiet);
  assert.equal(await button.evaluate(element => element === document.activeElement), true);
  assert.deepEqual(await boundsOf(target), hour);
  assert.equal(query(page).has('p.Metrics.from'), false, 'cancelling does not write mismatched bounds');
  await page.setViewportSize({width: 1280, height: 820});
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  assert.deepEqual(await traffic(page, async () => {
    await page.keyboard.press('Enter');
    await drag(target);
    await mode(target, true);
    await assertSample(target, 'reads', 30);
  }), quiet);
  assert.notDeepEqual(await boundsOf(target), hour, 'a subsequent gesture commits valid new bounds');
});

test('toggle during a held drag resumes its interrupted series request using the new mode', async t => {
  const page = await newPage(t);
  await open(page, '/agents/default/chart', {panel: 'Metrics'});
  const target = panel(page);
  const previous = await stamp(target);
  const gate = holdNext(t, 'writes');
  await target.locator('button[data-series="writes"]').click();
  await gate.seen;
  await control(target).focus();
  await startDrag(target);
  const recovered = await traffic(page, async () => {
    await page.keyboard.press('Space');
    assert.equal(await target.locator('.zoom-selection').count(), 0);
    await page.mouse.up();
    await waitForReplacement(target, previous);
  });
  assert.deepEqual(recovered, {requests: ['/agents/default/chart'], agent: [{metric: 'writes', from: hour[0], to: hour[1]}]});
  gate.release();
  await mode(target, true);
  assert.deepEqual(await boundsOf(target), hour);
  assert.equal(query(page).get('p.Metrics.series'), 'writes');
  await assertSample(target, 'writes', 30);
});
