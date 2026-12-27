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
const punctuation = 'db/queries?x';
const carriageReturnName = 'First\rSecond';
const longDescription = '<b>Reads & writes</b>\n' + 'unbroken'.repeat(35) + '\n' +
  Array.from({length: 60}, (_, i) => 'Line ' + (i + 1)).join('\n');
const hour = ['2026-01-01T00:00:00.123456789Z', '2026-01-01T01:00:00.123456789Z'];
const zoomed = ['2026-01-01T00:15:00.123456789Z', '2026-01-01T00:20:00.123456789Z'];
const points = Array.from({length: 61}, (_, minute) => ({
  timestamp: new Date(Date.parse(hour[0]) + minute * 60000).toISOString().replace('.123Z', '.123456789Z'),
  value: minute,
}));
const densePoints = Array.from({length: 3601}, (_, second) => ({
  timestamp: new Date(Date.parse(hour[0]) + second * 1000).toISOString().replace('.123Z', '.123456789Z'),
  value: second / 60,
}));
const observed = [];
let agent, processWeb, directory, browser, origin, denseReads = false;

function nanos(time) {
  const [second, fraction] = time.slice(0, -1).split('.');
  return BigInt(Date.parse(second + 'Z')) * 1000000n + BigInt((fraction || '').padEnd(9, '0'));
}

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
    if (!metric) return response.writeHead(404).end();
    const from = url.searchParams.get('from'), to = url.searchParams.get('to');
    observed.push({metric, from, to});
    if (metric === 'unavailable') return response.writeHead(503).end();
    const start = nanos(from), end = nanos(to);
    const series = denseReads && metric === 'reads' ? densePoints : points;
    let data = series.filter(p => nanos(p.timestamp) >= start && nanos(p.timestamp) <= end);
    if (!data.length) data = [{timestamp: from, value: 1}, {timestamp: to, value: 2}];
    if (metric.startsWith('large_')) data = data.map(p => ({...p, value: 1234567890000 + p.value * 1000}));
    if (metric === 'tiny_values') data = data.map(p => ({...p, value: (p.value + 1) * 1e-34}));
    if (metric === 'huge_values') data = data.map(p => ({...p, value: (p.value - 30) * 1e35}));
    response.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  directory = await mkdtemp(path.join(tmpdir(), 'yama-chart-tab-'));
  const config = path.join(directory, 'webui.yaml'), graphs = path.join(directory, 'graphs.yaml');
  try {
    await writeFile(config, 'agent:\n  host: '+host+'\n  port: '+agentPort+'\nui:\n  listen: '+host+':'+port+'\nrefresh:\n  interval: 10s\n');
    await writeFile(graphs, 'graphs:\n  - name: Queries\n    metric: [writes, reads]\n    description: ' + JSON.stringify(longDescription) + '\n' +
      '  - name: Other\n    metric: commits\n    description: "Committed transactions"\n' +
      '  - name: "db/queries?x"\n    metric: rows\n    description: "  "\n' +
      '  - name: ".."\n    metric: checks\n  - name: 查询\n    metric: scans\n  - name: Offline\n    metric: unavailable\n' +
      '  - name: ' + JSON.stringify(carriageReturnName) + '\n    metric: [first_writes, first_reads]\n' +
      '  - name: Magnitudes\n    metric: [' +
      Array.from({length: 12}, (_, i) => 'large_' + (i + 1)).join(', ') + ']\n' +
      '  - name: Tiny values\n    metric: tiny_values\n  - name: Huge values\n    metric: huge_values\n');
  } finally {
    await new Promise(resolve => reservation.close(resolve));
  }
  origin = 'http://' + host + ':' + port;
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  processWeb = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  let output = '', error;
  processWeb.on('error', e => { error = e; });
  processWeb.stderr.on('data', chunk => { output += chunk; });
  const deadline = Date.now() + 5000;
  while (!output.includes('dashboard listening')) {
    if (error) throw error;
    if (processWeb.exitCode !== null || Date.now() > deadline) throw Error(output || 'Startup timeout');
    await delay(25);
  }
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});

after(async () => {
  await browser?.close();
  if (processWeb?.pid && processWeb.exitCode === null) {
    const stopped = once(processWeb, 'exit');
    processWeb.kill();
    await stopped;
  }
  if (agent?.listening) await new Promise(resolve => agent.close(resolve));
  if (directory) await rm(directory, {recursive: true, force: true});
});

async function newContext(t, options = {}) {
  const context = await browser.newContext({timezoneId: 'UTC', viewport: {width: 1280, height: 960}, ...options});
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  return context;
}

async function dashboard(t, query) {
  const page = await (await newContext(t)).newPage();
  await page.goto(origin + '/agents/default/?' + new URLSearchParams(query));
  await showGraphs(page);
  return page;
}

const panel = (page, name = 'Queries') => page.locator('.panel').filter({
  has: page.getByRole('heading', {name, exact: true}),
});
const chartLink = (page, name = 'Queries') => panel(page, name).getByRole('link', {name: 'Open chart '+name+' in a new tab'});
const linkAddress = async (page, name) => new URL(await chartLink(page, name).getAttribute('href'), page.url());

async function returnAddress(page) {
  const link = page.getByRole('link', {name: 'Dashboard', exact: true});
  assert.equal(await link.count(), 1);
  const back = new URL(await link.getAttribute('href'), page.url());
  assert.equal(back.origin, origin);
  assert.equal(back.pathname, '/agents/default/');
  assert.equal(back.searchParams.has('panel'), false);
  assert.equal(back.searchParams.get('source'), fixtureSource.source_id);
  return back;
}

test('the icon-only new-tab link sits immediately after Reset and opens from the keyboard', async t => {
  const source = await dashboard(t, {
    refresh: 'off', 'p.Queries.from': hour[0], 'p.Queries.to': hour[1], 'p.Queries.series': 'reads',
  });
  const button = panel(source).getByRole('button', {name: 'Reset time range for Queries'});
  const anchor = chartLink(source);
  assert.equal((await anchor.innerText()).trim(), '', 'the native link uses an icon without visible text');
  assert.equal(await anchor.getAttribute('title'), 'Open chart Queries in a new tab');
  const icon = anchor.locator('svg[aria-hidden="true"]');
  assert.equal(await icon.count(), 1);
  assert.ok((await icon.locator('path').count()) > 0, 'the SVG contains the new-tab mark');
  const [reset, link] = await Promise.all([button, anchor].map(control => control.evaluate(element => {
    const {top, height, left, right} = element.getBoundingClientRect();
    const {backgroundColor, borderColor, borderRadius, borderWidth} = getComputedStyle(element);
    return {top, height, left, right, chrome: [backgroundColor, borderColor, borderRadius, borderWidth]};
  })));
  assert.equal(link.height, reset.height);
  assert.equal(link.top, reset.top);
  assert.deepEqual(link.chrome, reset.chrome);
  assert.ok(link.left >= reset.right && link.left - reset.right <= 8, 'the link is next to Reset');
  const copied = await linkAddress(source);
  await button.focus();
  await source.keyboard.press('Tab');
  assert.equal(await anchor.evaluate(element => element === document.activeElement), true);
  const popup = source.context().waitForEvent('page', {timeout: 5000});
  await source.keyboard.press('Enter');
  const focused = await popup;
  await focused.waitForLoadState('load');
  assert.equal(focused.url(), copied.href);
  assert.equal(await focused.evaluate(() => window.opener), null);
});

async function chartRequest(page, pathname, action) {
  const response = page.waitForResponse(r => new URL(r.url()).pathname === pathname &&
    r.request().headers()['hx-request'] === 'true', {timeout: 5000});
  await action();
  const result = await response;
  assert.equal(result.status(), 200);
  await result.finished();
  return new URL(result.url());
}

test('a native chart link reflects a new panel preset and series before activation', async t => {
  const page = await dashboard(t, {range: '3h', refresh: 'off', 'p.Queries.range': '15m', 'p.Other.range': '5m'});
  assert.equal((await linkAddress(page)).searchParams.get('p.Queries.range'), '15m');
  const target = panel(page);
  await chartRequest(page, '/agents/default/panels/Queries', () => target.locator('.panel-range').selectOption('30m'));
  await target.locator('.legend-toggle').click();
  await chartRequest(page, '/agents/default/panels/Queries', () => target.locator('button[data-series="reads"]').click());
  const copied = await linkAddress(page);
  assert.equal(copied.pathname, '/agents/default/chart');
  assert.equal(copied.searchParams.get('p.Queries.range'), '30m', 'copied link must reflect the currently applied panel range');
  assert.deepEqual([...copied.searchParams].sort(), [
    ['p.Queries.range', '30m'], ['p.Queries.series', 'reads'], ['panel', 'Queries'], ['range', '3h'], ['refresh', 'off'],
    ['source', fixtureSource.source_id],
  ]);
});

async function openChart(source, name) {
  const popup = source.context().waitForEvent('page', {timeout: 5000});
  await chartLink(source, name).click();
  const page = await popup;
  await page.waitForLoadState('load');
  const expectedName = name ?? 'Queries';
  assert.deepEqual(await page.locator('.panel h2').allTextContents(), [expectedName]);
  assert.equal(await page.title(), expectedName + ' — YAMA');
  assert.equal(await page.evaluate(() => window.opener === null), true);
  return page;
}

function metricRequests(mark, metric, [from, to]) {
  assert.deepEqual(observed.slice(mark), [{metric, from, to}]);
}

function rollingRequest(mark, metric, minutes) {
  const requests = observed.slice(mark);
  assert.equal(requests.length, 1);
  assert.equal(requests[0].metric, metric);
  assert.equal(nanos(requests[0].to) - nanos(requests[0].from), BigInt(minutes) * 60000000000n);
  assert.ok(Math.abs(Date.now() - Date.parse(requests[0].to)) < 5000, 'rolling range ends at the request time');
}

async function bounds(page, name) {
  return panel(page, name).locator('svg.chart').evaluate(svg => [svg.dataset.from, svg.dataset.to]);
}

async function assertWidth(page) {
  const layout = await page.locator('main').evaluate(grid => {
    const panel = grid.querySelector('.panel');
    const svg = panel.querySelector('svg.chart');
    return {
      grid: grid.clientWidth, panel: panel.getBoundingClientRect().width,
      plot: svg.getBoundingClientRect().width, body: svg.closest('.panel-body').clientWidth,
      scroll: document.documentElement.scrollWidth, viewport: document.documentElement.clientWidth,
    };
  });
  assert.ok(Math.abs(layout.grid - layout.panel) < 1, 'the chart panel fills the grid');
  assert.ok(Math.abs(layout.plot - layout.body) < 1, 'the SVG fills the panel body');
  assert.equal(layout.scroll, layout.viewport, 'the page fits without horizontal scrolling');
}

async function focusedChart(t, query = {}, options) {
  const page = await (await newContext(t, options)).newPage();
  const params = new URLSearchParams({
    panel: 'Queries', refresh: 'off', 'p.Queries.from': hour[0], 'p.Queries.to': hour[1],
    'p.Queries.series': 'reads', ...query,
  });
  await page.goto(origin + '/agents/default/chart?' + params);
  return page;
}

async function settleLayout(page) {
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
}

function description(page, name) {
  const target = panel(page, name);
  const button = target.getByRole('button', {name: 'Description for ' + name, exact: true});
  const popup = target.locator('.panel-description-popup');
  return {button, popup, content: popup.locator('.panel-description-text'), async check(open) {
    assert.equal(await button.getAttribute('aria-expanded'), String(open), name + ' description expanded');
    assert.equal(await popup.isVisible(), open, name + ' description visible');
  }};
}

test('graph description preview, pin and dismissal stay local to the active dashboard header', async t => {
  const page = await dashboard(t, {refresh: 'off'});
  const first = description(page, 'Queries'), second = description(page, 'Other');
  const plot = panel(page).locator('svg.chart');
  const url = page.url();
  await settleLayout(page);
  const original = await plot.boundingBox();
  assert.equal(await page.getByRole('button', {name: /^Description for /}).count(), 2);
  await withoutRequests(page, async () => {
    await first.check(false);
    await first.button.hover();
    await first.check(true);
    const rect = await first.content.boundingBox();
    const anchor = await first.button.boundingBox();
    await page.mouse.move(anchor.x + anchor.width / 2, rect.y + 6, {steps: 15});
    await first.check(true);
    await page.mouse.move(0, 0);
    await first.check(false);
    await first.button.click();
    await page.mouse.move(0, 0);
    await first.check(true);
    assert.deepEqual(await plot.boundingBox(), original);
    await first.button.click();
    await first.check(false);
    await first.button.click();
    await second.button.click();
    await first.check(false);
    await second.check(true);
    assert.equal(await second.content.innerText(), 'Committed transactions');
    await panel(page, 'Other').getByRole('heading').click();
    await second.check(false);
    await first.button.focus();
    await first.check(true);
    await page.keyboard.press('Tab');
    // A tall description is keyboard scrollable before leaving its header.
    assert.equal(await first.content.evaluate(el => el === document.activeElement), true);
    await page.keyboard.press('Tab');
    await first.check(false);
    await first.button.focus();
    await page.keyboard.press('Enter');
    await page.keyboard.press('Tab');
    await page.keyboard.press('Tab');
    await first.check(true);
    await page.keyboard.press('Escape');
    await first.check(false);
    await first.button.focus();
    await page.keyboard.press('Space');
    await page.keyboard.press('Space');
    await first.check(false);
    assert.equal(await first.button.evaluate(el => el === document.activeElement), true);
    await page.keyboard.press('Enter');
    await page.keyboard.press('Escape');
    await first.check(false);
    assert.equal(await first.button.evaluate(el => el === document.activeElement), true);
    assert.equal(page.url(), url);
  });
});

test('graph description on a narrow chart supports first tap, long literal text and body refresh', async t => {
  const page = await focusedChart(t, {}, {viewport: {width: 320, height: 620}, hasTouch: true, isMobile: true});
  const {button, popup, content, check} = description(page, 'Queries');
  const plot = panel(page).locator('svg.chart');
  await settleLayout(page);
  const original = await plot.boundingBox(), url = page.url();
  await withoutRequests(page, async () => {
    await button.tap();
    await check(true);
    assert.equal(await content.innerText(), longDescription);
    assert.equal(await content.locator('b').count(), 0);
    const rect = await popup.boundingBox();
    assert.ok(rect.x >= 0 && rect.x + rect.width <= 320 && rect.y >= 0 && rect.y + rect.height <= 620);
    assert.equal(await content.evaluate(el => el.scrollWidth === el.clientWidth && el.scrollHeight > el.clientHeight), true);
    await content.focus();
    await page.keyboard.press('End');
    await page.waitForFunction(() => document.activeElement.scrollTop > 0);
    await page.keyboard.press('Escape');
    await check(false);
    assert.equal(await button.evaluate(el => el === document.activeElement), true);
    await button.tap();
    await check(true);
    assert.deepEqual(await plot.boundingBox(), original);
    assert.equal(page.url(), url);
  });
  const oldPlot = await plot.elementHandle();
  await chartRequest(page, '/agents/default/chart', () => page.locator('.panel-body').evaluate(body => htmx.trigger(body, 'refreshTick')));
  await page.waitForFunction(svg => !svg.isConnected, oldPlot);
  await settleLayout(page);
  await check(true);
  const session = await page.context().newCDPSession(page);
  await session.send('Emulation.setPageScaleFactor', {pageScaleFactor: 2});
  await settleLayout(page);
  const viewport = await page.evaluate(() => ({left: visualViewport.offsetLeft, width: visualViewport.width}));
  const magnified = await popup.boundingBox();
  assert.ok(viewport.width < 200, 'the mobile viewport is zoomed in');
  assert.ok(magnified.x >= viewport.left && magnified.x + magnified.width <= viewport.left + viewport.width,
    'the entire description fits the magnified viewport');
  await session.send('Emulation.setPageScaleFactor', {pageScaleFactor: 1});
  await settleLayout(page);
  await button.tap();
  await check(false);
  await button.tap();
  await panel(page).getByRole('heading').tap();
  await check(false);
});

test('graph description follows its trigger when a shorter viewport leaves more room above', async t => {
  const page = await dashboard(t, {refresh: 'off'});
  const {button, popup} = description(page, 'Queries');
  await button.click();
  const anchor = await button.boundingBox();
  const edge = async () => {
    const rect = await popup.boundingBox();
    return {top: rect.y, bottom: rect.y + rect.height};
  };
  assert.ok(Math.abs((await edge()).top - (anchor.y + anchor.height)) <= 1);
  await page.setViewportSize({width: 1280, height: Math.ceil(anchor.y + anchor.height + 45)});
  await settleLayout(page);
  assert.ok(Math.abs((await edge()).bottom - (await button.boundingBox()).y) <= 1);
  await page.evaluate(() => window.scrollBy(0, 24));
  await settleLayout(page);
  assert.ok(Math.abs((await edge()).bottom - (await button.boundingBox()).y) <= 1);
});

test('pinned graph description disappears offscreen and returns with its trigger unless dismissed', async t => {
  const page = await dashboard(t, {refresh: 'off'});
  const {button, content, check} = description(page, 'Queries');
  const scrollTo = async y => {
    await page.evaluate(y => window.scrollTo(0, y), y);
    await settleLayout(page);
  };
  await button.click();
  await page.mouse.move(0, 0);
  await check(true);
  await content.focus();
  assert.equal(await content.evaluate(el => el === document.activeElement), true);
  const anchor = await button.boundingBox();
  const beyondTrigger = Math.ceil(anchor.y + anchor.height + 40);
  await scrollTo(beyondTrigger);
  assert.ok(await button.evaluate(el => el.getBoundingClientRect().bottom < 0));
  await check(false);
  assert.equal(await button.evaluate(el => el === document.activeElement), true, 'hidden text returns focus to its trigger');
  await scrollTo(0);
  await check(true);
  await scrollTo(beyondTrigger);
  await page.keyboard.press('Escape');
  await scrollTo(0);
  await check(false);
});

async function chartGeometry(page) {
  await settleLayout(page);
  return page.locator('svg.chart').evaluate(svg => {
    const bounds = element => element.getBoundingClientRect().toJSON();
    const label = text => {
      const matrix = text.getScreenCTM();
      const style = getComputedStyle(text);
      return {text: text.textContent, exact: text.getAttribute('aria-label'), ...bounds(text), visible: style.visibility === 'visible',
        pixels: parseFloat(style.fontSize) * Math.hypot(matrix.c, matrix.d), time: text.dataset.time};
    };
    const grid = svg.querySelector('line.grid');
    const screen = grid.getScreenCTM();
    const first = new DOMPoint(grid.x1.baseVal.value, Number(svg.dataset.plotTop)).matrixTransform(screen);
    const last = new DOMPoint(grid.x2.baseVal.value, Number(svg.dataset.plotBottom)).matrixTransform(screen);
    return {
      svg: bounds(svg), panel: bounds(svg.closest('.panel')), legend: bounds(svg.nextElementSibling),
      canvas: [svg.viewBox.baseVal.width, svg.viewBox.baseVal.height],
      left: first.x, right: last.x, top: first.y, bottom: last.y,
      width: document.documentElement.clientWidth, scrollWidth: document.documentElement.scrollWidth,
      height: document.documentElement.clientHeight, scrollHeight: document.documentElement.scrollHeight,
      labelsX: [...svg.querySelectorAll('.label-x')].map(label),
      labelsY: [...svg.querySelectorAll('.label-y')].map(label),
      coverage: [...svg.querySelectorAll('.coverage-note')].map(label),
      strokes: [...svg.querySelectorAll('.grid, .line, .crosshair')].map(node => getComputedStyle(node).vectorEffect),
    };
  });
}

const desktopViewports = [[1280, 720], [1366, 768], [1920, 900]];

test('both views load the accessible logo, align the controls and fit a narrow screen', async t => {
  const name = 'YAMA — Yet Another Monitoring Agent';
  for (const [route, title, dashboard] of [
    ['/agents/default/?refresh=off', 'YAMA Dashboard', true], ['/agents/default/chart?panel=Queries&refresh=off', 'Queries — YAMA', false],
  ]) {
    await t.test(title, async t => {
      const page = await (await newContext(t)).newPage();
      await page.goto(origin + route);
      assert.equal(await page.title(), title);
      const heading = page.getByRole('heading', {level: 1, name, exact: true});
      const logo = heading.getByRole('img', {name, exact: true});
      const range = page.getByRole('combobox', {name: 'Dashboard range'});
      const cadence = page.getByRole('combobox', {name: 'Auto-refresh'});
      const refresh = page.getByRole('button', {name: 'Refresh', exact: true});
      const bulk = page.getByRole('button', {name: 'Show All', exact: true});
      const agents = page.getByRole('link', {name: 'Agents', exact: true});
      const info = page.getByRole('button', {name: 'Connection details'});
      const source = page.locator('#metrics-source');
      const updated = page.locator('#last-updated');
      assert.equal(await agents.count(), 1);
      assert.equal(await agents.getAttribute('href'), '/');
      assert.equal(await page.locator('#metrics-source svg').count(), 0);
      assert.equal(await page.locator('#connection-details').isVisible(), false);
      assert.equal(await logo.count(), 1, 'the shared heading has one accessible logo');
      assert.equal(await logo.getAttribute('alt'), name);
      assert.deepEqual(await logo.evaluate(el => [el.naturalWidth, el.naturalHeight]), [101, 26]);
      const controls = [range, cadence, updated];
      assert.equal(await bulk.count(), dashboard ? 1 : 0);
      if (dashboard) controls.push(bulk);
      controls.push(refresh);

      for (const width of [1280, 768, 540, 320, 1920]) {
        await page.setViewportSize({width, height: 800});
        await settleLayout(page);
        const header = await page.locator('.dashboard-header').boundingBox();
        assert.equal((await page.locator('main').boundingBox()).y, header.y + header.height);
        let right = 0;
        for (const element of [logo, agents, page.locator('.agent-id'), source, info, ...controls]) {
          const box = await element.boundingBox();
          assert.ok(box && box.x >= 0 && box.x + box.width <= width, 'header contents fit at ' + width);
          if (width >= 1280) {
            assert.equal(header.height, 54);
            assert.ok(box.x >= right && Math.abs(box.y + box.height / 2 - 27) < 1,
              'controls share a row in reading order at ' + width);
            right = box.x + box.width;
          }
        }
        if (width >= 1280) {
          assert.equal(await source.evaluate(el => getComputedStyle(el).fontSize), '14px');
          assert.equal(await page.locator('.agent-id').evaluate(el => getComputedStyle(el).fontSize), '15px');
          assert.equal(await source.evaluate(el => getComputedStyle(el.parentElement).borderLeftWidth), '1px');
        }
        assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      }

      for (const width of [1280, 768, 320]) {
        await page.setViewportSize({width, height: 800});
        await cadence.selectOption('custom');
        const bottom = await refresh.evaluate(node => node.getBoundingClientRect().bottom);
        const editor = await page.locator('#custom-refresh').boundingBox();
        assert.ok(editor && editor.y >= bottom && editor.x + editor.width <= width);
        await page.locator('#custom-refresh button').click();
        const feedback = await page.locator('#refresh-feedback').boundingBox();
        assert.ok(feedback && feedback.width > 0 && feedback.y >= bottom && feedback.x + feedback.width <= width);
        await cadence.selectOption('off');
      }

      await page.setViewportSize({width: 320, height: 640});
      await range.selectOption('custom');
      await settleLayout(page);
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
      const narrowLogo = await logo.boundingBox();
      assert.ok((await range.boundingBox()).y >= narrowLogo.y + narrowLogo.height, 'the range control wraps below the logo');
      for (const element of [logo, ...controls,
        page.getByRole('form', {name: 'Custom period'}).getByRole('button', {name: 'Apply'})]) {
        const rect = await element.boundingBox();
        assert.ok(rect && rect.x >= 0 && rect.x + rect.width <= 320, 'the logo and controls fit the narrow page');
      }

      await page.route(url => url.pathname === '/static/yama.svg', route => route.abort());
      await page.reload();
      assert.equal(await heading.count(), 1, 'the accessible heading survives an unavailable image');
      assert.equal(await logo.evaluate(el => el.naturalWidth), 0, 'the logo request was blocked');
      assert.ok(await heading.getByRole('link', {name, exact: true}).isVisible());
      assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
    });
  }
});

test('the compact logo stays aligned with Refresh when the interval editor and its error wrap', async t => {
  const page = await focusedChart(t, {panel: 'Magnitudes'}, {viewport: {width: 540, height: 640}});
  const bottom = selector => page.locator(selector).evaluate(node => node.getBoundingClientRect().bottom);
  const edges = async () => [await bottom('.dashboard-logo'), await bottom('#refresh-now')];
  const expected = await edges();
  await page.selectOption('#refresh-cadence', 'custom');
  const editing = await edges();
  await page.click('#custom-refresh button');
  assert.ok(await page.locator('#refresh-feedback').isVisible());
  assert.deepEqual([editing, await edges()], [expected, expected]);
});

test('the logo leaves room for the focused plot, twelve legend rows and the custom period controls', async t => {
  for (const [width, height] of [[1280, 720], [1920, 841], [1920, 900]]) {
    await t.test(width + 'x' + height, async t => {
      const page = await focusedChart(t, {
        panel: 'Magnitudes', 'p.Magnitudes.from': hour[0], 'p.Magnitudes.to': hour[1],
      }, {viewport: {width, height}});
      const logo = page.getByRole('img', {name: 'YAMA — Yet Another Monitoring Agent', exact: true});
      const artwork = await logo.boundingBox();
      await withoutRequests(page, () => page.locator('#dashboard-range').selectOption('custom'));
      const refresh = await page.locator('#refresh-now').boundingBox();
      assert.ok(Math.abs(artwork.y + artwork.height / 2 - refresh.y - refresh.height / 2) < 1);
      const picker = await page.locator('#absolute-range').boundingBox();
      assert.ok(picker && picker.y >= refresh.y + refresh.height && picker.x <= artwork.x);
      assert.ok(picker.x + picker.width >= refresh.x + refresh.width);
      assert.equal(await page.locator('.legend-chip').count(), 12);
      const layout = await chartGeometry(page);
      assert.equal(layout.scrollWidth, width);
      assert.equal(layout.scrollHeight, height);
      assert.ok(layout.legend.bottom <= height);
      assert.ok(layout.bottom - layout.top >= 140, 'the calendar leaves a usable plot');
    });
  }
});

test('the focused plot uses the remaining viewport and leaves its complete legend visible', async t => {
  for (const [width, height] of desktopViewports) {
    await t.test(width + 'x' + height, async t => {
      const page = await focusedChart(t, {
        panel: 'Magnitudes', 'p.Magnitudes.from': hour[0], 'p.Magnitudes.to': hour[1],
      }, {viewport: {width, height}});
      const layout = await chartGeometry(page);
      assert.equal(layout.scrollWidth, layout.width);
      assert.equal(layout.scrollHeight, height, 'the chart and legend must fit without vertical scrolling');
      assert.ok(layout.panel.bottom <= height && layout.legend.bottom <= layout.panel.bottom);
      assert.ok(height - layout.panel.bottom <= 40, 'the panel reaches the viewport bottom padding');
      assert.ok(layout.panel.bottom - layout.legend.bottom <= 25, 'the chart and legend fill the panel');
      assert.ok(layout.top - layout.svg.top <= 16 && layout.svg.bottom - layout.bottom <= 28,
        'the plot uses the chart height apart from space for axes');
      assert.ok(layout.right - layout.left > width * 0.80, 'the plot uses the available width');
    });
  }
});

test('focused axis text stays at 13 screen pixels while the SVG changes size', async t => {
  for (const [width, height] of desktopViewports) {
    await t.test(width + 'x' + height, async t => {
      const page = await focusedChart(t, {}, {viewport: {width, height}});
      const layout = await chartGeometry(page);
      for (const {pixels, text} of [...layout.labelsX, ...layout.labelsY]) {
        assert.ok(Math.abs(pixels - 13) < 0.05, text + ' displays at ' + pixels + ' screen pixels');
      }
      assert.ok(layout.strokes.every(effect => effect === 'non-scaling-stroke'));
    });
  }
});

test('focused layout keeps long values, time endpoints and a wrapped legend readable', async t => {
  const page = await focusedChart(t, {
    panel: 'Magnitudes', 'p.Magnitudes.from': '2025-12-31T00:00:00Z', 'p.Magnitudes.to': '2026-01-01T01:00:00Z',
  }, {viewport: {width: 320, height: 800}});
  const narrow = await chartGeometry(page);
  assert.equal(narrow.scrollWidth, narrow.width);
  assert.ok(narrow.labelsY.some(label => label.text.length >= 13), 'fixture has long numeric values');
  for (const label of [...narrow.labelsY, ...narrow.coverage]) {
    assert.ok(label.visible && label.left >= narrow.svg.left - 1 && label.right <= narrow.svg.right + 1,
      label.text + ' fits in the SVG');
  }
  assert.equal(narrow.coverage.length, 1);
  assert.equal(narrow.labelsX[0].text, '12-31 00:00');
  assert.equal(narrow.labelsX.at(-1).text, '01-01 01:00');
  assert.ok(narrow.labelsX[0].visible && narrow.labelsX.at(-1).visible, 'both time endpoints are visible');
  const ticks = narrow.labelsX.filter(label => label.visible);
  for (let index = 1; index < ticks.length; index++) {
    assert.ok(ticks[index].left - ticks[index - 1].right >= 4, 'time labels have room between them');
  }
  const rows = await page.locator('.legend-chip').evaluateAll(chips =>
    new Set(chips.map(chip => chip.getBoundingClientRect().top)).size);
  assert.ok(rows > 1, 'the legend wraps naturally');
  await page.setViewportSize({width: 1280, height: 720});
  const closed = await chartGeometry(page);
  await withoutRequests(page, () => page.locator('#dashboard-range').selectOption('custom'));
  assert.equal(await page.locator('#absolute-range').isVisible(), true);
  const open = await chartGeometry(page);
  assert.ok(open.svg.height < closed.svg.height - 40, 'the chart adapts to the space used by the calendar');
  assert.equal(open.scrollHeight, 720);
  assert.ok(open.legend.bottom <= 720);
  await withoutRequests(page, () => page.locator('#dashboard-range').selectOption('1h'));
  assert.equal(await page.locator('#absolute-range').isVisible(), false);
  assert.ok(Math.abs((await chartGeometry(page)).svg.height - closed.svg.height) < 1);

  await page.setViewportSize({width: 320, height: 230});
  const lastChip = page.locator('.legend-chip').last();
  await lastChip.scrollIntoViewIfNeeded();
  const short = await chartGeometry(page);
  assert.equal(short.scrollWidth, short.width);
  assert.ok(short.scrollHeight > short.height, 'short pages scroll to fit the complete chart');
  assert.ok(short.bottom - short.top >= 140, 'short pages keep a usable plot');
  const chip = await lastChip.boundingBox();
  assert.ok(chip.y >= 0 && chip.y + chip.height <= short.height, 'the last legend entry can be reached by scrolling');
});

async function assertNarrowNumericAxis(page, original) {
  const layout = await chartGeometry(page);
  assert.equal(layout.scrollWidth, layout.width);
  assert.ok(layout.canvas.every((value, index) => Math.abs(value - [layout.svg.width, layout.svg.height][index]) < 0.1),
    'the SVG canvas matches the current CSS dimensions, got ' + layout.canvas.join(' by '));
  const plotWidth = layout.right - layout.left;
  assert.ok(plotWidth >= 96, 'the narrow plot is ' + plotWidth.toFixed(2) + 'px wide and needs at least 96px');
  const values = layout.labelsY.map(label => Number(label.text));
  assert.equal(new Set(values).size, values.length, 'the visible tick values are distinct');
  const compactIndex = layout.labelsY.findIndex(label => label.text.includes('e'));
  assert.ok(compactIndex >= 0, 'long decimals use scientific captions');
  for (const [index, label] of layout.labelsY.entries()) {
    assert.equal(label.exact ?? label.text, original[index].text, 'the original tick is available to assistive technology');
    assert.ok(Math.abs(values[index] - Number(original[index].text)) <= Math.abs(Number(original[index].text)) * 0.005,
      label.text + ' represents the original tick');
    assert.ok(label.visible && Math.abs(label.pixels - 13) < 0.05, 'the tick text stays visible and screen-sized');
    assert.ok(label.left >= layout.svg.left - 1 && label.right <= layout.left - 5, 'the caption fits in the axis gutter');
  }
  const topToBottom = [...layout.labelsY].sort((a, b) => a.top - b.top);
  for (let index = 1; index < topToBottom.length; index++) {
    assert.ok(topToBottom[index].top >= topToBottom[index - 1].bottom, 'the numeric captions do not overlap');
  }
  const accessibleTick = await page.locator('.label-y').nth(compactIndex).ariaSnapshot();
  assert.ok(accessibleTick.includes(original[compactIndex].text), 'the accessibility tree includes the exact tick value');
  return layout;
}

test('extreme numeric ticks leave a usable focused plot on narrow screens', async t => {
  for (const name of ['Tiny values', 'Huge values']) {
    await t.test(name, async t => {
      const query = {panel: name, ['p.' + name + '.from']: hour[0], ['p.' + name + '.to']: hour[1]};
      const desktopViewport = {width: 1280, height: 720}, narrowViewport = {width: 320, height: 800};
      const page = await focusedChart(t, query, {viewport: desktopViewport});
      const desktop = await chartGeometry(page);
      assert.ok(desktop.labelsY.some(label => label.text.length > 32), 'the fixture produces long exact ticks');
      assert.ok(desktop.labelsY.every(label => !label.text.includes('e')), 'desktop displays full decimals');
      const renderedData = target => panel(target, name).locator('.panel-body').evaluate(body => ({
        path: body.querySelector('path.line').getAttribute('d'),
        legend: body.querySelector('.legend').textContent,
        hits: [...body.querySelectorAll('rect.hit')].map(hit => [hit.dataset.time, hit.dataset.value, hit.getAttribute('aria-label')]),
      }));
      const originalData = await renderedData(page);
      const drag = async (target, layout) => {
        const x = fraction => Math.round(layout.left + (layout.right - layout.left) * fraction);
        const y = (layout.top + layout.bottom) / 2;
        await withoutRequests(target, async () => {
          await target.mouse.move(x(0.25), y);
          await target.mouse.down();
          await target.mouse.move(x(0.75), y);
          await target.mouse.up();
        });
        const selected = await bounds(target, name);
        for (const [index, fraction] of [0.25, 0.75].entries()) {
          const offset = Number(nanos(selected[index]) - nanos(hour[0])) / 3600000000000;
          assert.ok(Math.abs(offset - fraction) <= 0.01, 'the mouse drag selected the corresponding time interval');
        }
        const linked = (await linkAddress(target, name)).searchParams;
        assert.deepEqual(selected, [linked.get('p.' + name + '.from'), linked.get('p.' + name + '.to')]);
      };
      await t.test('direct narrow load', async t => {
        const narrow = await focusedChart(t, query, {viewport: narrowViewport});
        const layout = await assertNarrowNumericAxis(narrow, desktop.labelsY);
        assert.deepEqual(await renderedData(narrow), originalData);
        await drag(narrow, layout);
      });
      await t.test('desktop to narrow and back', async () => {
        const url = page.url();
        await withoutRequests(page, async () => {
          await page.setViewportSize(narrowViewport);
          await assertNarrowNumericAxis(page, desktop.labelsY);
          assert.deepEqual(await renderedData(page), originalData);
          await page.setViewportSize(desktopViewport);
          const restored = await chartGeometry(page);
          assert.deepEqual(restored.labelsY.map(label => label.text), desktop.labelsY.map(label => label.text));
          assert.deepEqual(restored.canvas, desktop.canvas);
          assert.deepEqual(await renderedData(page), originalData);
          assert.equal(page.url(), url);
          await page.setViewportSize(narrowViewport);
        });
        await drag(page, await assertNarrowNumericAxis(page, desktop.labelsY));
      });
    });
  }
});

test('a focused drag interrupted by resize leaves the applied investigation alone', async t => {
  const page = await focusedChart(t, {}, {viewport: {width: 1280, height: 720}});
  const layout = await chartGeometry(page);
  const from = page.url();
  const copied = await linkAddress(page);
  const depth = await page.evaluate(() => history.length);
  const x = layout.left + (layout.right - layout.left) * 0.30;
  const y = (layout.top + layout.bottom) / 2;
  await withoutRequests(page, async () => {
    await page.mouse.move(x, y);
    await page.mouse.down();
    assert.equal(await page.locator('.zoom-selection').count(), 1, 'drag was started inside the plot');
    await page.setViewportSize({width: 1366, height: 768});
    await settleLayout(page);
    try {
      assert.equal(await page.locator('.zoom-selection').count(), 0, 'resizing cancels the held selection');
    } finally {
      await page.mouse.move(x + 150, y);
      await page.mouse.up();
    }
  });
  assert.equal(page.url(), from);
  assert.equal((await linkAddress(page)).href, copied.href);
  assert.deepEqual(await bounds(page), hour);
  assert.equal(await page.evaluate(() => history.length), depth);
});

async function assertHoverGuides(page, pointer) {
  const guide = page.locator('.crosshair-horizontal');
  assert.equal(await guide.count(), 1, 'focused inspection draws a horizontal guide');
  const layout = await chartGeometry(page);
  const geometry = await guide.evaluate((horizontal, {x, y}) => {
    const vertical = horizontal.ownerSVGElement.querySelector('.crosshair');
    const hit = document.elementFromPoint(x, y)?.closest('rect.hit');
    const point = (line, x, y) => new DOMPoint(x.baseVal.value, y.baseVal.value)
      .matrixTransform(line.getScreenCTM()).toJSON();
    return {
      start: point(horizontal, horizontal.x1, horizontal.y1), end: point(horizontal, horizontal.x2, horizontal.y2),
      horizontalVisible: getComputedStyle(horizontal).visibility === 'visible',
      verticalVisible: getComputedStyle(vertical).visibility === 'visible',
      verticalX: point(vertical, vertical.x1, vertical.y1).x,
      sampleX: hit && new DOMPoint(Number(hit.dataset.x), 0).matrixTransform(hit.getScreenCTM()).x,
      time: hit?.dataset.time ?? hit?.dataset.intervalStart,
    };
  }, pointer);
  assert.ok(geometry.time, 'the pointer still crosses an inspectable part of the current plot');
  assert.equal(await page.getByRole('tooltip').locator('time').getAttribute('datetime'), geometry.time);
  assert.ok(geometry.verticalVisible && Math.abs(geometry.verticalX - geometry.sampleX) < 0.05,
    'the vertical guide traces the current sample’s screen position');
  assert.ok(geometry.horizontalVisible && Math.abs(geometry.start.y - pointer.y) < 0.05 &&
    Math.abs(geometry.end.y - pointer.y) < 0.05, 'the horizontal guide follows the screen pointer');
  assert.ok(Math.abs(geometry.start.x - layout.left) < 0.05 && Math.abs(geometry.end.x - layout.right) < 0.05,
    'the horizontal guide uses the current transformed plot width');
}

async function assertSample(page, minute) {
  const sample = points[minute];
  const hit = page.locator('rect.hit[data-series="reads"][data-time="' + sample.timestamp + '"]');
  const pointer = await hit.evaluateAll(targets => {
    // Dense series may contain repeated samples and zero-area hit cells.
    const target = targets.find(node => node.getBoundingClientRect().height > 0);
    const rect = target.getBoundingClientRect();
    return {x: Math.round((rect.left + rect.right) / 2), y: Math.round((rect.top + rect.bottom) / 2)};
  });
  await page.mouse.move(pointer.x, pointer.y);
  const tip = page.getByRole('tooltip');
  assert.equal(await tip.locator('.reading').textContent(), 'reads · ' + sample.value.toFixed(2));
  assert.equal(await tip.locator('time').getAttribute('datetime'), sample.timestamp);
  await assertHoverGuides(page, pointer);
  return pointer;
}

test('resized focused charts retain exact samples and zoom state through redraw and refresh', async t => {
  for (const local of [true, false]) {
    await t.test(local ? 'reusable samples' : 'dense server response', async t => {
      denseReads = !local;
      t.after(() => { denseReads = false; });
      const page = await focusedChart(t, {}, {viewport: {width: 1280, height: 720}});
      const contents = () => page.locator('svg.chart').evaluate(svg => ({
        lines: [...svg.querySelectorAll('path.line')].map(node => node.getAttribute('d')),
        hits: [...svg.querySelectorAll('rect.hit')].map(node => [node.dataset.time ?? node.dataset.intervalStart, node.dataset.value]),
      }));
      const assertFullRange = async () => {
        if (local) {
          await assertSample(page, 30);
          return;
        }
        const middle = page.locator('rect.hit[data-series="reads"][data-interval-start="' + points[30].timestamp + '"]');
        assert.equal(await middle.getAttribute('data-interval-end'), '2026-01-01T00:30:02.123456789Z');
        assert.ok(Math.abs(Number(await middle.getAttribute('data-value')) - (30 + 1 / 120)) < 1e-12);
      };
      const initial = {url: page.url(), history: await page.evaluate(() => history.length), contents: await contents()};
      const stationary = local ? await assertSample(page, 30) : undefined;
      await withoutRequests(page, () => page.setViewportSize({width: 1366, height: 768}));
      assert.deepEqual(await contents(), initial.contents, 'reflow preserves the rendered samples and path coordinates');
      assert.equal(page.url(), initial.url);
      assert.equal(await page.evaluate(() => history.length), initial.history);
      if (stationary) await assertHoverGuides(page, stationary);
      await assertFullRange();

      const {left, right, top, bottom} = await chartGeometry(page);
      const x1 = Math.round(left + (right - left) / 4);
      const x2 = Math.round(left + (right - left) / 3);
      const y = Math.round((top + bottom) / 2);
      const gesture = async () => {
        await page.mouse.move(x1, y);
        await page.mouse.down();
        await page.mouse.move(x2, y);
        try {
          const box = await page.locator('.zoom-selection').boundingBox();
          assert.ok(Math.abs(box.x - x1) < 1 && Math.abs(box.x + box.width - x2) < 1,
            'the selection spans the same screen columns as the drag');
          assert.ok(Math.abs(box.y - top) < 1 && Math.abs(box.y + box.height - bottom) < 1,
            'the selection covers the resized plot height');
        } finally {
          await page.mouse.up();
        }
      };
      const mark = observed.length;
      if (local) await withoutRequests(page, gesture);
      else await chartRequest(page, '/agents/default/chart', gesture);
      const selected = await bounds(page);
      [x1, x2].forEach((x, index) => {
        const offset = BigInt(Math.round(3600000000000 * (x - left) / (right - left)));
        const delta = nanos(selected[index]) - nanos(hour[0]) - offset;
        assert.ok(delta > -100000n && delta < 100000n, 'zoom instant follows the actual screen coordinate');
      });
      const linked = (await linkAddress(page)).searchParams;
      assert.deepEqual([linked.get('p.Queries.from'), linked.get('p.Queries.to')], selected);
      assert.equal(linked.get('p.Queries.zoomBack'), new URLSearchParams({from: hour[0], to: hour[1]}).toString());
      const back = (await returnAddress(page)).searchParams;
      assert.deepEqual([back.get('p.Queries.from'), back.get('p.Queries.to')], selected);
      assert.equal(back.get('p.Queries.zoomBack'), new URLSearchParams({from: hour[0], to: hour[1]}).toString());
      assert.equal(linked.get('p.Queries.series'), 'reads');
      assert.equal(linked.get('refresh'), 'off');
      if (!local) metricRequests(mark, 'reads', selected);
      await assertHoverGuides(page, {x: x2, y});
      await withoutRequests(page, () => page.setViewportSize({width: 1920, height: 900}));
      const redraw = await chartGeometry(page);
      assert.ok(Math.abs(redraw.labelsY[0].pixels - 13) < 0.05, 'replacement chart uses screen-sized text');
      const afterZoom = await assertSample(page, 17);

      const zoomedChart = await page.locator('svg.chart').elementHandle();
      const replaceMark = observed.length;
      await chartRequest(page, '/agents/default/chart', () => panel(page).locator('.panel-body')
        .evaluate(body => window.htmx.trigger(body, 'refreshTick')));
      await zoomedChart.waitForElementState('hidden');
      metricRequests(replaceMark, 'reads', selected);
      await assertHoverGuides(page, afterZoom);

      const resetMark = observed.length;
      await chartRequest(page, '/agents/default/chart', () => panel(page).getByRole('button', {name: 'Reset time range for Queries'}).click());
      metricRequests(resetMark, 'reads', hour);
      assert.deepEqual(await bounds(page), hour);
      assert.equal((await returnAddress(page)).searchParams.has('p.Queries.zoomBack'), false);
      const refreshMark = observed.length;
      await chartRequest(page, '/agents/default/chart', () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
      metricRequests(refreshMark, 'reads', hour);
      const refreshed = await chartGeometry(page);
      assert.ok(Math.abs(refreshed.labelsY[0].pixels - 13) < 0.05);
      await assertFullRange();
    });
  }
});

test('Dashboard return keeps a shared zoom local after a second drag in the focused tab', async t => {
  const source = await dashboard(t, {
    range: '3h', refresh: 'off', 'p.Queries.series': 'reads', 'p.Queries.range': '15m',
    'zoom.from': hour[0], 'zoom.to': hour[1],
  });
  const original = source.url();
  assert.equal(await source.locator('#dashboard-link').count(), 0);
  const focus = await openChart(source);
  const {left, right, top, bottom} = await chartGeometry(focus);
  await withoutRequests(focus, async () => {
    await focus.mouse.move(left + (right - left) / 4, (top + bottom) / 2);
    await focus.mouse.down();
    await focus.mouse.move(left + (right - left) / 2, (top + bottom) / 2);
    await focus.mouse.up();
    await focus.locator('.compact-toggle').click();
  });
  const selected = await bounds(focus);
  assert.notDeepEqual(selected, hour);
  const back = await returnAddress(focus);
  assert.deepEqual([...back.searchParams].sort(), [
    ['p.Queries.compact', '1'], ['p.Queries.from', selected[0]], ['p.Queries.series', 'reads'],
    ['p.Queries.to', selected[1]], ['p.Queries.zoomBack', 'range=15m'], ['range', '3h'],
    ['refresh', 'off'], ['source', fixtureSource.source_id],
  ]);
  await focus.locator('#dashboard-link').press('Enter');
  await focus.waitForURL(back.href);
  assert.equal(await focus.locator('details[open]').count(), 0);
  await showGraphs(focus);
  assert.deepEqual(await bounds(focus), selected);
  const other = await bounds(focus, 'Other');
  assert.equal(nanos(other[1]) - nanos(other[0]), 10800000000000n);
  await chartRequest(focus, '/agents/default/panels/Queries', () => panel(focus).locator('.zoom-reset').click());
  assert.equal(await panel(focus).locator('.panel-range').inputValue(), '15m');
  assert.deepEqual(await bounds(focus, 'Other'), other);
  assert.equal(source.url(), original);
  assert.deepEqual(await bounds(source), hour);
});

test('native opening and copied fixed links preserve exact bounds and independent tab state', async t => {
  const fixed = [zoomed[0], '2026-01-01T00:20:00.987654321Z'];
  const query = {
    range: '3h', refresh: 'off', 'p.Queries.series': 'reads',
    'p.Queries.from': fixed[0], 'p.Queries.to': fixed[1], 'p.Queries.zoomBack': 'range=15m',
    'p.Other.range': '5m', 'p.Other.series': 'commits', note: 'dashboard only',
  };
  const source = await dashboard(t, query);
  assert.equal(await panel(source).locator('svg.chart').getAttribute('viewBox'), '0 0 800 260');
  const copied = await linkAddress(source);
  assert.deepEqual([...copied.searchParams].sort(), [
    ['p.Queries.from', fixed[0]], ['p.Queries.series', 'reads'], ['p.Queries.to', fixed[1]],
    ['p.Queries.zoomBack', 'range=15m'], ['panel', 'Queries'], ['range', '3h'], ['refresh', 'off'],
    ['source', fixtureSource.source_id],
  ]);
  let mark = observed.length;
  const focus = await openChart(source);
  metricRequests(mark, 'reads', fixed);
  assert.deepEqual(await bounds(focus), fixed);
  await assertWidth(focus);
  await focus.setViewportSize({width: 320, height: 800});
  await assertWidth(focus);
  await focus.setViewportSize({width: 1280, height: 960});

  mark = observed.length;
  await focus.reload();
  metricRequests(mark, 'reads', fixed);
  mark = observed.length;
  const refresh = await chartRequest(focus, '/agents/default/chart', () => focus.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.equal(refresh.searchParams.get('panel'), 'Queries');
  metricRequests(mark, 'reads', fixed);
  assert.deepEqual(await bounds(focus), fixed);

  const originalState = async () => ({
    url: source.url(), history: await source.evaluate(() => history.length), bounds: await bounds(source),
    cadence: await source.locator('#refresh-cadence').inputValue(),
    range: await panel(source).locator('.panel-range').inputValue(),
    series: await panel(source).locator('button[data-series]').evaluateAll(buttons => buttons.map(button => button.getAttribute('aria-pressed'))),
  });
  const original = await originalState();
  mark = observed.length;
  await chartRequest(focus, '/agents/default/chart', () => panel(focus).locator('.panel-range').selectOption('30m'));
  rollingRequest(mark, 'reads', 30);
  mark = observed.length;
  await chartRequest(focus, '/agents/default/chart', () => panel(focus).locator('button[data-series="writes"]').click());
  rollingRequest(mark, 'writes', 30);
  await focus.locator('#refresh-cadence').selectOption('5m');
  assert.equal((await linkAddress(focus)).searchParams.get('refresh'), '5m');
  assert.deepEqual(await originalState(), original);

  await source.context().close();
  const independent = await (await newContext(t)).newPage();
  mark = observed.length;
  await independent.goto(copied.href);
  metricRequests(mark, 'reads', fixed);
  assert.deepEqual(await bounds(independent), fixed);
  assert.equal(await independent.locator('#refresh-cadence').inputValue(), 'off');
});

test('native links retain rolling overrides and inheritance', async t => {
  const source = await dashboard(t, {range: '3h', refresh: 'off', 'p.Queries.range': '15m', 'p.Queries.series': 'reads'});
  let mark = observed.length;
  const focus = await openChart(source);
  rollingRequest(mark, 'reads', 15);
  assert.equal(await panel(focus).locator('.panel-range').inputValue(), '15m');
  mark = observed.length;
  const other = await openChart(source, 'Other');
  rollingRequest(mark, 'commits', 180);
  assert.equal(await panel(other, 'Other').locator('.panel-range').inputValue(), 'inherit');
  assert.equal(new URL(other.url()).searchParams.has('p.Queries.range'), false);
});

test('an explicit one-hour URL survives refresh, reload and standalone navigation', async t => {
  const dashboardReads = mark => observed.slice(mark).filter(({metric}) => metric === 'reads');
  function assertHour(requests) {
    assert.ok(requests.length > 0, 'the agent received a reads request');
    for (const {from, to} of requests) assert.equal(nanos(to) - nanos(from), 3600000000000n);
  }

  let mark = observed.length;
  const page = await dashboard(t, {range: '1h', refresh: '10s', 'p.Queries.series': 'reads'});
  assert.equal(await page.getByLabel('Dashboard range').inputValue(), '1h');
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), '10s');
  assertHour(dashboardReads(mark));
  const target = await panel(page).locator('.panel-body').getAttribute('hx-get');
  assert.equal(new URL(target, origin).searchParams.get('range'), '1h');

  mark = observed.length;
  const fragment = await chartRequest(page, '/agents/default/panels/Queries', () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.equal(fragment.searchParams.get('range'), '1h');
  assert.equal(fragment.searchParams.get('refresh'), '10s');
  assertHour(dashboardReads(mark));

  mark = observed.length;
  await page.reload();
  await showGraphs(page);
  assert.equal(await page.getByLabel('Dashboard range').inputValue(), '1h');
  assert.equal(new URL(page.url()).searchParams.get('refresh'), '10s');
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), '10s');
  assertHour(dashboardReads(mark));

  mark = observed.length;
  const focus = await openChart(page);
  assert.equal(new URL(focus.url()).searchParams.get('range'), '1h');
  assert.equal(new URL(focus.url()).searchParams.get('refresh'), '10s');
  assert.equal(await focus.getByLabel('Dashboard range').inputValue(), '1h');
  assert.equal(await focus.getByLabel('Auto-refresh').inputValue(), '10s');
  rollingRequest(mark, 'reads', 60);

  mark = observed.length;
  const refresh = await chartRequest(focus, '/agents/default/chart', () => focus.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.equal(refresh.searchParams.get('range'), '1h');
  assert.equal(refresh.searchParams.get('refresh'), '10s');
  rollingRequest(mark, 'reads', 60);
});

test('native links work without scripts and focused refresh stays query-addressed', async t => {
  const noScript = await (await newContext(t, {javaScriptEnabled: false})).newPage();
  await noScript.goto(origin + '/agents/default/?range=3h&refresh=off');
  await noScript.locator('details.category > summary').click();
  for (const [name, metric] of [[punctuation, 'rows'], ['..', 'checks'], ['查询', 'scans']]) {
    const mark = observed.length;
    const opened = await openChart(noScript, name);
    assert.equal(new URL(opened.url()).searchParams.get('panel'), name);
    rollingRequest(mark, metric, 180);
  }

  const page = await (await newContext(t)).newPage();
  for (const [name, metric] of [[punctuation, 'rows'], ['..', 'checks']]) {
    const url = new URL('/agents/default/chart', origin);
    url.search = new URLSearchParams({panel: name, range: '1h', refresh: 'off'});
    await page.goto(url.href);
    const mark = observed.length;
    const refresh = await chartRequest(page, '/agents/default/chart', () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
    assert.equal(refresh.searchParams.get('panel'), name);
    rollingRequest(mark, metric, 60);
  }
});

test('direct views keep existing invalid-state fallback and error rendering', async t => {
  const page = await (await newContext(t)).newPage();
  let mark = observed.length;
  await page.goto(origin + '/agents/default/chart?panel=Queries&refresh=invalid&range=3h&range=24h&p.Queries.range=invalid&p.Queries.series=unknown');
  assert.equal(await page.locator('#dashboard-range option:checked').textContent(), '15m');
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), '10s');
  const requests = observed.slice(mark);
  assert.deepEqual(requests.map(r => r.metric).sort(), ['reads', 'writes']);
  for (const request of requests) assert.equal(nanos(request.to) - nanos(request.from), 900000000000n);
  const copied = (await linkAddress(page)).searchParams;
  assert.deepEqual(copied.getAll('range'), ['3h', '24h']);
  assert.equal(copied.get('p.Queries.range'), 'invalid');
  assert.equal(copied.get('p.Queries.series'), 'unknown');

  mark = observed.length;
  for (const [query, status] of [['', 400], ['panel=', 400], ['panel=Queries&panel=Other', 400], ['panel=Unknown', 404]]) {
    assert.equal((await page.goto(origin + '/agents/default/chart?' + query)).status(), status);
    assert.equal(await page.locator('.panel').count(), 0);
  }
  assert.equal(observed.length, mark);
  assert.equal((await page.goto(origin + '/agents/default/chart?panel=Offline&refresh=off')).status(), 200);
  assert.deepEqual(await page.locator('.panel h2').allTextContents(), ['Offline']);
  assert.equal(await page.locator('.state.error').innerText(), 'Data unavailable');
  assert.equal(await panel(page, 'Offline').locator('.panel-range').inputValue(), 'inherit');
});

test('chart links and panel controls preserve carriage returns in configured names', async t => {
  const prefix = 'p.' + carriageReturnName + '.';
  const source = await dashboard(t, {range: '3h', refresh: 'off', [prefix + 'series']: 'first_reads'});
  const copied = await linkAddress(source, 'First Second');
  assert.equal(copied.searchParams.get('panel'), carriageReturnName, 'the initialized link keeps the configured name');
  assert.equal(copied.searchParams.get(prefix + 'series'), 'first_reads');

  const page = await (await newContext(t)).newPage();
  let mark = observed.length;
  assert.equal((await page.goto(copied.href)).status(), 200);
  rollingRequest(mark, 'first_reads', 180);

  const target = panel(page, 'First Second');
  mark = observed.length;
  const override = await chartRequest(page, '/agents/default/chart', () => target.locator('.panel-range').selectOption('15m'));
  assert.equal(override.searchParams.get('panel'), carriageReturnName);
  assert.equal(override.searchParams.get(prefix + 'range'), '15m');
  rollingRequest(mark, 'first_reads', 15);

  mark = observed.length;
  const selection = await chartRequest(page, '/agents/default/chart', () => target.locator('button[data-series="first_writes"]').click());
  assert.equal(selection.searchParams.get(prefix + 'series'), 'first_writes');
  rollingRequest(mark, 'first_writes', 15);
  const updated = await linkAddress(page, 'First Second');
  const back = (await returnAddress(page)).searchParams;
  assert.equal(back.get(prefix + 'range'), '15m');
  assert.equal(back.get(prefix + 'series'), 'first_writes');
  assert.equal(updated.searchParams.get('panel'), carriageReturnName);
  assert.equal(updated.searchParams.get(prefix + 'range'), '15m');
  assert.equal(updated.searchParams.get(prefix + 'series'), 'first_writes');
});

test('malformed query pairs stay discarded when copying a chart link and changing cadence', async t => {
  const withScripts = await (await newContext(t)).newPage();
  const noScripts = await newContext(t, {javaScriptEnabled: false});
  const serverPage = await noScripts.newPage();
  const copiedPage = await noScripts.newPage();
  for (const {pair, minutes, values} of [
    {pair: 'range=5m;invalid', minutes: 180n, values: ['3h']},
    {pair: 'range=%ZZ', minutes: 180n, values: ['3h']},
    {pair: 'range=%FF', minutes: 15n, values: ['3h', '\uFFFD']},
  ]) {
    await t.test(pair, async () => {
      const address = origin + '/agents/default/?range=3h&' + pair + '&refresh=off&note=%FE';
      await serverPage.goto(address);
      await serverPage.locator('details.category > summary').click();
      const serverLink = await linkAddress(serverPage, 'Other');
      const mark = observed.length;
      await copiedPage.goto(serverLink.href);
      rollingRequest(mark, 'commits', Number(minutes));
      const nativeBack = await returnAddress(copiedPage);
      assert.deepEqual(nativeBack.searchParams.getAll('range'), values);
      if (pair === 'range=%FF') assert.ok(nativeBack.search.includes(pair));

      await withScripts.goto(address);
      await showGraphs(withScripts);
      assert.equal(await withScripts.locator('#dashboard-range').inputValue(), minutes === 180n ? '3h' : '15m');
      const initialized = await linkAddress(withScripts, 'Other');
      await withoutRequests(withScripts, () => withScripts.locator('#refresh-cadence').selectOption('5m'));
      const afterCadence = await linkAddress(withScripts, 'Other');
      const ranges = [];
      for (const copied of [initialized, afterCadence]) {
        const mark = observed.length;
        await copiedPage.goto(copied.href);
        const requests = observed.slice(mark);
        assert.deepEqual(requests.map(r => r.metric), ['commits']);
        ranges.push((nanos(requests[0].to) - nanos(requests[0].from)) / 60000000000n);
      }
      assert.deepEqual(ranges, [minutes, minutes], 'both copied links retain the server-rendered range');
      assert.deepEqual(initialized.searchParams.getAll('range'), values);
      assert.deepEqual(afterCadence.searchParams.getAll('range'), values);
      assert.equal(afterCadence.searchParams.get('refresh'), '5m');
      const current = new URL(withScripts.url());
      assert.deepEqual(current.searchParams.getAll('range'), values);
      if (pair === 'range=%FF') {
        for (const address of [serverLink, initialized, afterCadence, current]) {
          assert.ok(address.search.split('&').includes(pair), 'keep the original escaped value');
        }
      }
      assert.ok(current.search.split('&').includes('note=%FE'), 'preserve unrelated Go-valid fields');
    });
  }
});

async function withoutRequests(page, action) {
  const requests = [];
  const watch = request => {
    if (!isBrowserTabIcon(request, origin)) requests.push(request.url());
  };
  const mark = observed.length;
  page.on('request', watch);
  try {
    await action();
    await delay(250);
    assert.deepEqual(requests, []);
    assert.equal(observed.length, mark);
  } finally {
    page.off('request', watch);
  }
}

test('dashboard preset, cadence, drafts and fixed Apply update links from applied state', async t => {
  const page = await (await newContext(t)).newPage();
  await page.goto(origin + '/agents/default/chart?panel=Queries&range=3h&refresh=off&p.Queries.series=reads');
  const range = page.locator('#dashboard-range'), cadence = page.locator('#refresh-cadence');
  const linked = async key => {
    const value = (await linkAddress(page)).searchParams.get(key);
    assert.equal((await returnAddress(page)).searchParams.get(key), value);
    return value;
  };
  let mark = observed.length;
  await chartRequest(page, '/agents/default/chart', () => range.selectOption('30m'));
  rollingRequest(mark, 'reads', 30);
  assert.equal(await linked('range'), '30m');

  await withoutRequests(page, () => cadence.selectOption('1m'));
  assert.equal(await linked('refresh'), '1m');
  await withoutRequests(page, () => range.selectOption('custom'));
  assert.equal(await linked('refresh'), 'off', 'opening Custom period pauses polling in the link');
  assert.equal(await linked('range'), '30m');
  await withoutRequests(page, async () => {
    await page.locator('#absolute-from').fill('2026-01-01T00:10');
    await page.locator('#absolute-to').fill('2026-01-01T00:30');
  });
  assert.equal(await linked('range'), '30m');
  assert.equal(await linked('from'), null);
  await withoutRequests(page, () => cadence.selectOption('5m'));
  assert.equal(await linked('refresh'), '5m');
  assert.equal(await linked('range'), '30m');

  mark = observed.length;
  await chartRequest(page, '/agents/default/chart', () => page.locator('#absolute-range').getByRole('button', {name: 'Apply'}).click());
  const applied = ['2026-01-01T00:10:00Z', '2026-01-01T00:30:00Z'];
  metricRequests(mark, 'reads', applied);
  assert.equal(await linked('range'), null);
  assert.deepEqual([await linked('from'), await linked('to')], applied);
  await withoutRequests(page, () => page.locator('#absolute-from').fill('2026-01-01T00:11'));
  assert.deepEqual([await linked('from'), await linked('to')], applied);
});

async function drag(page) {
  // Give the one-hour plot exactly 720 screen pixels, five seconds per pixel.
  await panel(page).locator('svg.chart').evaluate(svg => {
    const {plotLeft, plotRight} = svg.dataset;
    svg.setAttribute('viewBox', plotLeft + ' 0 ' + (Number(plotRight) - Number(plotLeft)) + ' 260');
    svg.setAttribute('preserveAspectRatio', 'none');
    svg.style.cssText = 'position:fixed;left:20px;top:300px;width:720px;height:260px;max-width:none;z-index:5';
  });
  await page.mouse.move(200, 400);
  await page.mouse.down();
  await page.mouse.move(260, 400);
  await page.mouse.up();
}

test('dashboard local and fetched zoom and Reset leave copyable exact bounds and reset context', async t => {
  for (const local of [true, false]) {
    await t.test(local ? 'local' : 'fetched', async t => {
      denseReads = !local;
      t.after(() => { denseReads = false; });
      const start = observed.length;
      const page = await dashboard(t, {
        range: '3h', refresh: 'off', 'p.Queries.series': 'reads',
        'p.Queries.from': hour[0], 'p.Queries.to': hour[1],
      });
      const peers = observed.slice(start).map(r => r.metric).filter(name => name !== 'reads');
      const mark = observed.length;
      await chartRequest(page, '/agents/default/panels/Other', () => drag(page));
      await page.waitForFunction(() => !document.querySelector('.htmx-request'));
      const reads = observed.slice(mark);
      assert.deepEqual(reads.map(r => r.metric).sort(), (local ? [...peers] : [...peers, 'reads']).sort());
      for (const {from, to} of reads) assert.deepEqual([from, to], zoomed);
      assert.deepEqual(await bounds(page), zoomed);
      assert.deepEqual(await bounds(page, 'Other'), zoomed);
      const copied = (await linkAddress(page)).searchParams;
      assert.deepEqual([copied.get('p.Queries.from'), copied.get('p.Queries.to')], zoomed);
      assert.equal(copied.get('p.Queries.zoomBack'), new URLSearchParams({from: hour[0], to: hour[1]}).toString());
      assert.equal(copied.get('p.Queries.series'), 'reads');
      assert.equal(copied.get('refresh'), 'off');
      const resetMark = observed.length;
      await chartRequest(page, '/agents/default/panels/Queries', () => panel(page).getByRole('button', {name: 'Reset dashboard zoom'}).click());
      await page.waitForFunction(() => !document.querySelector('.htmx-request'));
      const restored = observed.slice(resetMark);
      assert.deepEqual(restored.map(r => r.metric).sort(), [...peers, 'reads'].sort());
      assert.deepEqual(restored.find(r => r.metric === 'reads'), {metric: 'reads', from: hour[0], to: hour[1]});
      for (const r of restored.filter(r => r.metric !== 'reads')) assert.equal(nanos(r.to) - nanos(r.from), 10800000000000n);
      const reset = (await linkAddress(page)).searchParams;
      assert.deepEqual([reset.get('p.Queries.from'), reset.get('p.Queries.to')], hour);
      assert.equal(reset.has('p.Queries.zoomBack'), false);
    });
  }
});
