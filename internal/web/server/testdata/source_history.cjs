#!/usr/bin/env node
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {hostname, tmpdir} = require('node:os');
const path = require('node:path');
const {after, before, beforeEach, test: nodeTest} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, isBrowserTabIcon} = require('./dashboard_fixture.cjs');
const {descriptor, pointHeaders, serveSource, sourceHeader} = require('./source_fixture.cjs');

const test = (name, fn) => nodeTest(name, {timeout: 12000}, fn);
const host = '127.0.0.1';
const first = descriptor('db-a.test', 5432, 'observations-a');
const second = descriptor('2001:db8:85a3:8d3:1319:8a2e:370:7348', 5542, 'observations_archive_long_name');
const firstLabel = 'db-a.test:5432/observations-a';
const secondLabel = '[2001:db8:85a3:8d3:1319:8a2e:370:7348]:5542/observations_archive_long_name';
const from = '2026-01-01T00:00:00Z', to = '2026-01-01T01:00:00Z';
const fixed = 'from=' + from + '&to=' + to;
const raw = 'keep=a%20b&keep=%2f&bare&p.Queries.series=reads&p.Queries.compact=1';
const discoveries = [], metricRequests = [];
let agent, processWeb, directory, browser, origin, current;

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

before(async () => {
  agent = http.createServer((request, response) => {
    const url = new URL(request.url, 'http://' + host);
    if (url.pathname === '/api/v1/source') discoveries.push(current?.source_id);
    if (serveSource(url, response, current)) return;
    const metric = /^\/api\/v1\/metrics\/([^/]+)\/data$/.exec(url.pathname)?.[1];
    if (!metric) return response.writeHead(404).end();
    const expected = url.searchParams.get('source');
    const from = url.searchParams.get('from'), to = url.searchParams.get('to');
    metricRequests.push({metric, expected, current: current?.source_id, from, to});
    if (!current) return response.writeHead(503).end();
    if (expected !== current.source_id) return response.writeHead(409, {[sourceHeader]: current.source_id}).end();
    const start = Date.parse(from), end = Date.parse(to);
    const base = current === first ? 100 : 900;
    const metricOffset = metric === 'writes' ? 60 : metric === 'commits' ? 40 : 0;
    const points = Array.from({length: 3}, (_, i) => ({
      timestamp: new Date(start + i * (end - start) / 2).toISOString(),
      value: base + metricOffset + i,
    }));
    response.writeHead(200, pointHeaders(current)).end(JSON.stringify(points));
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  directory = await mkdtemp(path.join(tmpdir(), 'yama-source-history-'));
  const config = path.join(directory, 'webui.yaml'), graphs = path.join(directory, 'graphs.yaml');
  try {
    await writeFile(config, 'agent:\n  host: ' + host + '\n  port: ' + agentPort +
      '\nui:\n  listen: ' + host + ':' + port + '\n');
    await writeFile(graphs, 'graphs:\n  - name: Queries\n    metric: [writes, reads]\n' +
      '  - name: Other\n    metric: commits\n');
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

beforeEach(() => {
  current = first;
  discoveries.length = 0;
  metricRequests.length = 0;
});

async function open(t, address, options = {}, setup) {
  const context = await browser.newContext({timezoneId: 'UTC', viewport: {width: 1280, height: 960}, ...options});
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  if (setup) await setup(page);
  await page.goto(origin + address);
  if (address.startsWith('/agents/default/?') && options.javaScriptEnabled !== false) await showGraphs(page);
  return page;
}

const panel = page => page.locator('.panel[data-panel="Queries"]');
const link = page => panel(page).locator('.chart-open');
const source = page => page.locator('#metrics-source');
const live = page => page.locator('#dashboard').getAttribute('data-follow-source');
const pinned = page => new URL(page.url()).searchParams.get('source');
const fragment = request => request.headers()['hx-request'] === 'true';

async function deploymentRows(page, sourceLabel) {
  const rows = page.locator('.deployment-context > div');
  const labels = await rows.locator('dt').allTextContents();
  assert.deepEqual(labels.map(label => label.trim()),
    ['Metrics source', 'Web UI', 'Agent'], 'the Metrics source is first in reading order');
  assert.deepEqual(await rows.locator('dt + dd').allTextContents(),
    [sourceLabel, hostname() + ':' + new URL(origin).port, host + ':' + agent.address().port + ' default']);
  assert.equal(await rows.locator('.agent-id').innerText(), 'default');
  const updated = page.locator('#last-updated');
  assert.equal(await updated.count(), 1);
  assert.equal(await page.locator('.deployment-source > #metrics-source + #last-updated').count(), 1,
    'Last updated follows the address inside Metrics source');
  const endpoint = await source(page).boundingBox(), stamp = await updated.boundingBox();
  assert.equal(stamp.x, endpoint.x);
  assert.ok(stamp.y >= endpoint.y + endpoint.height, 'Last updated sits below the full address');
  return rows;
}

async function assertWideDeploymentContext(page, sourceLabel) {
  const rows = await deploymentRows(page, sourceLabel);
  const [primary, web, api] = await rows.evaluateAll(groups => groups.map(group => {
    const {left, right, top, bottom, width} = group.getBoundingClientRect();
    const label = group.querySelector('dt'), value = group.querySelector('dd');
    return {left, right, top, bottom, width, labelX: label.getBoundingClientRect().left,
      valueX: value.getBoundingClientRect().left, valueSize: parseFloat(getComputedStyle(value).fontSize)};
  }));
  assert.ok(Math.abs(primary.width - web.width) <= 1,
    `the source and service sections are equally wide (${primary.width}px and ${web.width}px)`);
  assert.equal(primary.right, web.left, 'the source meets the service section on its right');
  assert.ok(primary.top <= web.top && primary.bottom >= api.bottom, 'the source sits beside both service rows');
  assert.ok(web.bottom <= api.top, 'Web UI is above Agent');
  assert.equal(web.labelX, api.labelX, 'service labels are aligned');
  assert.equal(web.valueX, api.valueX, 'service addresses are aligned');
  assert.ok(primary.valueSize > web.valueSize, 'the source address has visual priority');
  assert.ok(await rows.first().locator('dt svg[aria-hidden="true"]').isVisible(), 'the source has a decorative icon');
}

async function screenshot(page, name) {
  if (process.env.YAMA_SOURCE_SCREENSHOTS) {
    await page.screenshot({path: path.join(process.env.YAMA_SOURCE_SCREENSHOTS, name)});
  }
}

async function startDrag(page) {
  await panel(page).locator('svg.chart').evaluate(svg => {
    const {plotLeft, plotRight} = svg.dataset;
    svg.setAttribute('viewBox', plotLeft + ' 0 ' + (Number(plotRight) - Number(plotLeft)) + ' 260');
    svg.setAttribute('preserveAspectRatio', 'none');
    svg.style.cssText = 'position:fixed;left:20px;top:300px;width:720px;height:260px;max-width:none;z-index:5';
  });
  await page.mouse.move(140, 400);
  await page.mouse.down();
  await page.mouse.move(500, 400);
  assert.equal(await page.locator('.zoom-selection').count(), 1);
}

function nextFragment(page, pathname) {
  return page.waitForResponse(response => fragment(response.request()) &&
    new URL(response.url()).pathname === pathname, {timeout: 5000});
}

async function expectLabel(page, label) {
  await page.waitForFunction(text => document.getElementById('metrics-source')?.textContent === text, label, {timeout: 5000});
  // The server renders the address before the deferred script binds the URL.
  await page.waitForLoadState('domcontentloaded');
}

function refresh(page) {
  return page.getByRole('button', {name: 'Refresh', exact: true}).evaluate(button => button.click());
}

function hold(t) {
  const ready = Promise.withResolvers(), gate = Promise.withResolvers(), done = Promise.withResolvers();
  t.after(() => gate.resolve());
  return {
    seen: ready.promise, release: gate.resolve, finished: done.promise,
    async intercept(route, response) {
      const reply = response && {status: response.status(), headers: response.headers(), body: await response.body()};
      ready.resolve(route.request());
      await gate.promise;
      try {
        if (reply) await route.fulfill(reply);
        else await route.continue();
      } catch (error) {
        if (!/Route is already handled|Target.*closed/.test(error.message)) throw error;
      } finally { done.resolve(); }
    },
  };
}

for (const [view, route] of [['dashboard', '/agents/default/?'], ['standalone', '/agents/default/chart?panel=Queries&']]) {
  test('the wide ' + view + ' gives Metrics source priority beside aligned service rows', async t => {
    const page = await open(t, route + 'refresh=off&range=1h');
    await assertWideDeploymentContext(page, firstLabel);
    await screenshot(page, 'deployment-context-' + view + '-wide.png');
    const navigations = [];
    page.on('framenavigated', frame => navigations.push(frame.url()));
    for (const width of [768, 1920]) {
      await page.setViewportSize({width, height: 960});
      await assertWideDeploymentContext(page, firstLabel);
      assert.equal(await page.locator('#dashboard-range').inputValue(), '1h');
    }
    assert.deepEqual(navigations, [], 'resizing preserves the current investigation');
  });

  test('long deployment values wrap inside the ' + view + ' header', async t => {
    current = second;
    const page = await open(t, route + 'refresh=off', {timezoneId: 'Asia/Kolkata'});
    const time = page.locator('#last-updated time');
    const before = await time.getAttribute('datetime');
    await refresh(page);
    await page.waitForFunction(previous => {
      const stamp = document.querySelector('#last-updated time[datetime]');
      return stamp && stamp.dateTime !== previous;
    }, before);
    const rows = await deploymentRows(page, secondLabel);
    // Use a long host and ID without depending on the test machine's hostname.
    const web = 'monitoring'.repeat(6) + '.example.test:9081';
    const id = 'production'.repeat(5) + '-west';
    await rows.nth(1).locator('dd').evaluate((dd, host) => dd.textContent = host, web);
    await rows.locator('.agent-id').evaluate((badge, name) => badge.textContent = name, id);
    const values = await selectableValues(page, rows.locator('dt + dd'));
    assert.deepEqual(values.map(value => value.selected), [secondLabel, web, host + ':' + agent.address().port + ' ' + id]);
    const context = await page.locator('.deployment-context').boundingBox();
    assert.equal(context.y, (await page.locator('.dashboard-logo').boundingBox()).y);
    assert.ok(context.height > 68);
    for (const width of [1280, 320]) {
      await page.setViewportSize({width, height: 960});
      const updated = page.locator('#last-updated');
      const [stamp] = await selectableValues(page, updated);
      assert.match(stamp.selected, /^Last updated \d{4}-\d\d-\d\d \d\d:\d\d:\d\d UTC\+05:30$/);
      assert.equal(await updated.innerText(), stamp.selected);
    }
  });
}

test('the dashboard centers the deployment divider as the chart columns reflow', async t => {
  const height = 960;
  const page = await open(t, '/agents/default/?refresh=off&range=1h', {viewport: {width: 1826, height}});
  const cards = () => page.locator('.category > .grid > .panel').evaluateAll(panels =>
    panels.map(panel => panel.getBoundingClientRect().toJSON()));
  const divider = page.locator('.deployment-source');

  for (const width of [1826, 1365, 901, 1024, 1199, 1200, 1280]) {
    if (width !== 1826) await page.setViewportSize({width, height});
    const [leftCard, rightCard] = await cards();
    assert.equal(leftCard.top, rightCard.top, `the cards share a row at ${width}px`);
    assert.ok(leftCard.right < rightCard.left, `the cards have a gap at ${width}px`);
    const panel = await page.locator('.deployment-context').boundingBox();
    const dividerX = await divider.evaluate(source => source.getBoundingClientRect().right);
    assert.ok(Math.abs(dividerX - (panel.x + panel.width / 2)) <= 1,
      `the divider bisects the deployment panel at ${width}px`);
    if (width >= 1200) {
      assert.ok(panel.x > leftCard.left && panel.x + panel.width < rightCard.right,
        `the panel sits inside the header at ${width}px`);
    } else {
      const gapCenter = (leftCard.right + rightCard.left) / 2;
      assert.ok(Math.abs(dividerX - gapCenter) <= 1,
        `the divider aligns with the chart gap at ${width}px`);
    }
  }

  await page.setViewportSize({width: 900, height});
  const [firstCard, secondCard] = await cards();
  assert.equal(firstCard.left, secondCard.left, 'the cards share a column at 900px');
  assert.ok(firstCard.bottom <= secondCard.top, 'the cards stack at 900px');
  await assertWideDeploymentContext(page, firstLabel);
});

test('dashboard defaults to Last 15m and polls after 5s with advanced rolling bounds', async t => {
  const page = await open(t, '/agents/default/', {}, async page => {
    const now = new Date();
    await page.clock.install({time: now});
    await page.clock.pauseAt(new Date(now.getTime() + 60000));
  });
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), '5s');
  assert.equal(await page.locator('#dashboard-range option:checked').innerText(), 'Last 15m');
  function checkRequests(requests) {
    assert.deepEqual(requests.map(request => request.metric).sort(), ['commits', 'reads', 'writes']);
    for (const {from, to, expected} of requests) {
      assert.equal(expected, first.source_id);
      assert.equal(Date.parse(to) - Date.parse(from), 900000);
      assert.equal(to.slice(19), from.slice(19), 'the bounds preserve the same fractional second');
    }
  }
  assert.deepEqual(metricRequests, [], 'no history before expansion');
  await showGraphs(page, {clockPaused: true});
  const initial = metricRequests.slice();
  checkRequests(initial);

  const outgoing = [];
  page.on('request', request => {
    if (fragment(request)) outgoing.push(request.url());
  });
  await page.clock.runFor(4999);
  assert.deepEqual(outgoing, [], 'no scheduled request before five seconds');
  const replies = ['/agents/default/panels/Queries', '/agents/default/panels/Other', '/agents/default/banner'].map(pathname => nextFragment(page, pathname));
  await page.clock.runFor(1);
  for (const reply of await Promise.all(replies)) assert.equal(reply.status(), 200);

  const refreshed = metricRequests.slice(initial.length);
  checkRequests(refreshed);
  for (const request of initial) {
    const later = refreshed.find(candidate => candidate.metric === request.metric);
    assert.ok(Date.parse(later.from) > Date.parse(request.from), 'rolling start advances');
    assert.ok(Date.parse(later.to) > Date.parse(request.to), 'rolling end advances');
  }
});

test('live history and all fragment targets carry the verified source without rewriting raw fields', async t => {
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw + '&source-changed=1');
  assert.equal(await source(page).innerText(), firstLabel);
  assert.equal(await live(page), 'true');
  assert.equal(await page.locator('.banner-notice').innerText(), 'Metrics source changed');
  assert.equal(pinned(page), first.source_id, 'the live document binds its displayed URL');
  assert.equal(await page.evaluate(() => history.length), 2, 'binding did not add a history entry');
  assert.ok(new URL(page.url()).search.includes(fixed + '&' + raw), 'source binding preserves raw view fields');
  assert.equal(new URL(page.url()).searchParams.has('source-changed'), false);
  assert.equal(new URL(await link(page).getAttribute('href'), origin).searchParams.get('source'), first.source_id);
  const replies = ['/agents/default/panels/Queries', '/agents/default/panels/Other', '/agents/default/banner'].map(pathname => nextFragment(page, pathname));
  await refresh(page);
  for (const reply of await Promise.all(replies)) {
    assert.equal(reply.status(), 200);
    assert.equal(new URL(reply.url()).searchParams.get('source'), first.source_id);
    assert.equal(new URL(reply.url()).searchParams.has('source-changed'), false);
  }
  await panel(page).locator('.compact-toggle').click();
  assert.equal(pinned(page), first.source_id);
  assert.ok(new URL(page.url()).search.includes('keep=a%20b&keep=%2f&bare'));
  await screenshot(page, 'task-4-source-desktop.png');
});

test('source conflict invalidates held refresh and zoom synchronously before live navigation', async t => {
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw);
  assert.equal(await panel(page).locator('.hit').first().getAttribute('data-value'), '100.00');
  // Isolate the transition guard from the separate initial URL-binding case.
  await page.evaluate(id => {
    const url = new URL(location.href);
    if (!url.searchParams.has('source')) {
      url.searchParams.set('source', id);
      history.replaceState(history.state, '', url);
    }
  }, first.source_id);
  const late = hold(t), destination = hold(t);
  await page.route(url => url.pathname === '/agents/default/panels/Other', async route => {
    const response = await route.fetch();
    assert.equal(response.status(), 200);
    await late.intercept(route, response);
  }, {times: 1});
  const pending = nextFragment(page, '/agents/default/panels/Queries');
  await refresh(page);
  await late.seen;
  await (await pending).finished();
  await page.waitForFunction(() => !document.querySelector('[data-panel="Queries"] .htmx-request'));
  const interrupted = hold(t);
  await page.route(url => url.pathname === '/agents/default/panels/Queries', route => interrupted.intercept(route), {times: 1});
  await panel(page).locator('.panel-range').selectOption('15m');
  await interrupted.seen;
  await startDrag(page);
  const old = new URL(page.url());
  const requestPaths = [];
  page.on('request', request => { if (fragment(request)) requestPaths.push(new URL(request.url()).pathname); });
  await page.route(url => url.pathname === '/agents/default/' && url.searchParams.has('source-changed'),
    route => destination.intercept(route));
  // A held navigation can block page.evaluate. Record the state after app.js
  // handles the conflict and again when the outgoing document is hidden.
  await page.evaluate(() => {
    let frozen;
    document.addEventListener('htmx:beforeSwap', event => {
      if (event.detail.target.id !== 'banner') return;
      frozen = {
        charts: document.querySelectorAll('svg.chart, .legend, .zoom-selection, .zoom-data').length,
        showingTooltip: document.querySelectorAll('.chart-tooltip:not([hidden])').length,
        successes: document.querySelectorAll('.panel-body[data-last-success]').length,
        stamp: document.querySelector('#last-updated time').getAttribute('datetime'),
        status: document.querySelector('.deployment-source #last-updated').innerText,
        previousSource: document.querySelector('#metrics-source').textContent,
      };
    });
    window.addEventListener('pagehide', () => {
      const lateCharts = document.querySelectorAll('svg.chart, .legend, .zoom-selection').length;
      sessionStorage.sourceTransition = JSON.stringify({frozen, lateCharts});
    });
  });
  current = second;
  const conflict = nextFragment(page, '/agents/default/banner');
  await refresh(page);
  assert.equal((await conflict).status(), 409);
  const target = new URL((await destination.seen).url());
  assert.equal(target.searchParams.has('source'), false);
  assert.equal(target.searchParams.get('source-changed'), '1');
  assert.ok(target.search.includes(fixed + '&' + raw));
  assert.equal(target.searchParams.get('p.Queries.range'), old.searchParams.get('p.Queries.range'));
  interrupted.release();
  late.release();
  await Promise.all([interrupted.finished, late.finished]);
  await page.mouse.up();
  assert.deepEqual(requestPaths, ['/agents/default/banner'], 'cancelling the drag did not resume its interrupted range request');
  destination.release();
  await expectLabel(page, secondLabel);
  const {frozen, lateCharts} = await page.evaluate(() => JSON.parse(sessionStorage.sourceTransition));
  assert.deepEqual(frozen, {charts: 0, showingTooltip: 0, successes: 0, stamp: null,
    status: 'Last updated Awaiting data', previousSource: 'Unavailable'});
  assert.equal(lateCharts, 0, 'late fragments cannot revive A');
  assert.equal(await live(page), 'true');
  assert.equal(pinned(page), second.source_id);
  assert.equal(new URL(page.url()).searchParams.has('source-changed'), false);
  assert.equal(await page.locator('.banner-notice').innerText(), 'Metrics source changed');
  assert.equal(await page.locator('.deployment-source #last-updated').innerText(), 'Last updated —');
  await showGraphs(page);
  const readings = await panel(page).locator('.hit').evaluateAll(hits => hits.map(hit => Number(hit.dataset.value)));
  assert.ok(readings.length && readings.every(value => value >= 900 && value <= 902), 'only B readings survive');
});

test('source-bound history remains pinned on conflict and waits for Use current source', async t => {
  const page = await open(t, '/agents/default/chart?panel=Queries&refresh=5s&' + fixed + '&' + raw + '&source=' + first.source_id,
    {}, page => page.clock.install());
  assert.equal(await live(page), 'false');
  const old = page.url();
  current = second;
  const conflict = nextFragment(page, '/agents/default/chart');
  const mismatch = page.waitForEvent('framenavigated', {predicate: frame => frame === page.mainFrame(), timeout: 5000});
  await refresh(page);
  const reply = await conflict;
  assert.equal(reply.status(), 409);
  assert.equal(new URL(reply.url()).searchParams.get('panel'), 'Queries');
  assert.equal(new URL(reply.url()).searchParams.get('source'), first.source_id);
  await mismatch;
  const useCurrent = page.getByRole('link', {name: 'Use current source'});
  await useCurrent.waitFor({timeout: 5000});
  assert.equal(page.url(), old);
  assert.equal(await source(page).innerText(), 'Unavailable');
  assert.equal(await page.locator('svg.chart').count(), 0);
  assert.equal(await link(page).isHidden(), true);
  assert.equal(new URL(await link(page).getAttribute('href'), origin).searchParams.get('source'), first.source_id);
  assert.equal(await page.locator('#refresh-cadence').inputValue(), '5s');
  const counts = [discoveries.length, metricRequests.length];
  const requests = [];
  page.on('request', request => { if (fragment(request)) requests.push(request.url()); });
  await page.clock.fastForward(30000);
  await refresh(page);
  assert.deepEqual(requests, []);
  assert.deepEqual([discoveries.length, metricRequests.length], counts);
  assert.equal(await useCurrent.getAttribute('href'), '/agents/default/chart?panel=Queries&refresh=5s&' + fixed + '&' + raw);
  await useCurrent.click();
  await expectLabel(page, secondLabel);
  assert.equal(pinned(page), second.source_id);
  assert.equal(await live(page), 'true');
});

test('Back freezes the outgoing live view before a held network conflict can change history', async t => {
  const gates = [];
  t.after(() => gates.forEach(gate => gate.release()));
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw);
  const protocol = await page.context().newCDPSession(page);
  const destinationURL = page.url();
  await panel(page).locator('.compact-toggle').click();
  const conflict = hold(t), reload = hold(t);
  gates.push(conflict, reload);
  const transport = [];
  page.on('requestfailed', request => {
    if (new URL(request.url()).pathname === '/agents/default/banner') transport.push(request.failure()?.errorText);
  });
  await page.evaluate(() => {
    document.addEventListener('htmx:beforeSwap', event => {
      if (event.detail.target.id === 'banner') window.historyConflictStatus = event.detail.xhr.status;
    }, true);
  });
  await page.route(url => url.pathname === '/agents/default/banner', async route => {
    const response = await route.fetch();
    assert.equal(response.status(), 409);
    assert.equal(response.headers()[sourceHeader.toLowerCase()], second.source_id);
    await conflict.intercept(route, response);
  }, {times: 1});
  current = second;
  await page.evaluate(() => htmx.trigger(document.getElementById('banner'), 'refreshTick'));
  await conflict.seen;
  await startDrag(page);
  const navigationURLs = [];
  let destinationHTML;
  page.on('request', request => {
    if (request.isNavigationRequest() && new URL(request.url()).pathname === '/agents/default/') navigationURLs.push(request.url());
  });
  await page.route(url => url.pathname === '/agents/default/', async route => {
    const response = await route.fetch();
    assert.equal(response.status(), 200);
    destinationHTML = await response.text();
    await reload.intercept(route, response);
  }, {times: 1});
  await page.evaluate(() => history.back());
  assert.equal((await reload.seen).url(), destinationURL);
  conflict.release();
  await conflict.finished;
  await delay(100);
  const {result, exceptionDetails} = await protocol.send('Runtime.evaluate', {expression: `({
    conflict: window.historyConflictStatus ?? null,
    charts: document.querySelectorAll('svg.chart, .legend, .zoom-selection, .zoom-data').length,
    url: location.href
  })`, returnByValue: true});
  assert.equal(exceptionDetails, undefined);
  t.diagnostic(JSON.stringify({transport, navigationURLs, outgoing: result.value}));
  try {
    assert.deepEqual(navigationURLs, [destinationURL], 'a pending conflict cannot start an unpinned navigation');
    assert.equal(result.value.charts, 0,
      'the outgoing document is frozen synchronously before the held reload completes');
    assert.equal(result.value.url, destinationURL);
    assert.match(destinationHTML, /data-source-blocked="true"/);
    assert.match(destinationHTML, /class="use-current-source"/);
    assert.match(destinationHTML, /metrics source does not match/);
    assert.equal(metricRequests.filter(request => request.expected === second.source_id).length, 0,
      'the pinned history response offers recovery before any B observations');
  } finally {
    reload.release();
  }
});

for (const explicit of [false, true]) {
  test('an initially unavailable ' + (explicit ? 'pinned' : 'live') + ' page probes without a wire selector', async t => {
    current = null;
    const selected = explicit ? '&%73ource=' + first.source_id : '';
    const address = '/agents/default/chart?panel=Queries&refresh=off&' + fixed + '&' + raw + selected;
    const page = await open(t, address);
    assert.equal(await source(page).innerText(), 'Unavailable');
    assert.equal(await page.locator('svg.chart').count(), 0, 'no chart precedes verified discovery');
    if (!explicit) {
      await assertWideDeploymentContext(page, 'Unavailable');
      assert.equal((await page.locator('.deployment-context').boundingBox()).y,
        (await page.locator('.dashboard-logo').boundingBox()).y);
      await screenshot(page, 'deployment-context-standalone-unavailable.png');
    }
    assert.equal(await live(page), String(!explicit));
    const hiddenAddress = new URL(await link(page).getAttribute('href'), origin);
    assert.equal(hiddenAddress.searchParams.get('source'), explicit ? first.source_id : null);
    const unavailable = nextFragment(page, '/agents/default/chart');
    await refresh(page);
    const failed = await unavailable;
    assert.equal(failed.status(), 503);
    assert.equal(new URL(failed.url()).searchParams.has('source'), false);
    // Finish both the chart and banner probes before changing the agent.
    await failed.finished();
    await page.waitForFunction(() => !document.querySelector('.htmx-request'));
    assert.equal(page.url(), origin + address);
    assert.equal(metricRequests.length, 0);
    current = second;
    // Either 409 cancels the other probe. Let the chart establish the source
    // first so we can inspect its wire selector and the actual conflict.
    const banner = hold(t);
    await page.route(url => url.pathname === '/agents/default/banner', route => banner.intercept(route), {times: 1});
    const established = nextFragment(page, '/agents/default/chart');
    await refresh(page);
    const reply = await established;
    banner.release();
    assert.equal(reply.status(), 409);
    assert.equal(new URL(reply.url()).searchParams.has('source'), false);
    if (explicit) {
      await page.getByRole('link', {name: 'Use current source'}).waitFor({timeout: 5000});
      assert.equal(page.url(), origin + address, 'the original pin is used for the full load');
      assert.equal(metricRequests.length, 0, 'the unbound probe and blocked destination requested no measurements');
    } else {
      await expectLabel(page, secondLabel);
      await assertWideDeploymentContext(page, secondLabel);
      assert.equal(pinned(page), second.source_id);
      assert.ok(metricRequests.length && metricRequests.every(request => request.expected === second.source_id));
      assert.equal(await page.locator('.banner-notice').count(), 0, 'first discovery is not a source switch');
    }
  });
}

test('a paused dashboard makes no periodic discovery and reuses the source snapshot locally', async t => {
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw, {}, page => page.clock.install());
  const data = JSON.parse(await panel(page).locator('.zoom-data').textContent());
  assert.equal(data.version, 2);
  assert.equal(data.sourceId, first.source_id);
  const counts = [discoveries.length, metricRequests.length];
  const requests = [];
  page.on('request', request => {
    if (!isBrowserTabIcon(request, origin)) requests.push(request.url());
  });
  await page.clock.fastForward(30000);
  current = second;
  await startDrag(page);
  await page.mouse.up();
  assert.equal(await source(page).innerText(), firstLabel);
  assert.equal(pinned(page), first.source_id);
  const query = new URL(page.url()).searchParams;
  assert.ok(query.has('zoom.from') && query.has('zoom.to'));
  assert.equal(query.has('p.Queries.zoomBack'), false);
  assert.deepEqual(requests, []);
  assert.deepEqual([discoveries.length, metricRequests.length], counts);
});

for (const badSource of [undefined, second.source_id]) {
  test('a ' + (badSource ? 'different-source' : 'source-less') + ' snapshot requires a scoped zoom request', async t => {
    const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw, {}, page =>
      page.route(url => url.pathname === '/agents/default/panels/Queries', async route => {
        const response = await route.fetch();
        const body = (await response.text()).replace(/(<script class="zoom-data" type="application\/json">)(.*?)(<\/script>)/gs,
          (_, start, data, end) => start + JSON.stringify({...JSON.parse(data), sourceId: badSource}) + end);
        await route.fulfill({response, body});
      }, {times: 1}));
    const fetched = nextFragment(page, '/agents/default/panels/Queries');
    // Attach the rejection before the drag to keep a failing RED test contained.
    fetched.catch(() => {});
    await startDrag(page);
    await page.mouse.up();
    assert.equal(new URL((await fetched).url()).searchParams.get('source'), first.source_id);
  });
}

test('neither panel nor banner swaps a success with missing, duplicate, or different provenance', async t => {
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw);
  for (const header of [undefined, second.source_id, first.source_id + ', ' + first.source_id]) {
    for (const pathname of ['/agents/default/panels/Queries', '/agents/default/banner']) {
      await page.route(url => url.pathname === pathname, route => route.fulfill({
        status: 200, contentType: 'text/html',
        headers: header ? {[sourceHeader]: header} : {},
        body: '<p class="unverified-row">Unverified fragment</p>',
      }), {times: 1});
      const replies = ['/agents/default/panels/Queries', '/agents/default/panels/Other', '/agents/default/banner'].map(endpoint => nextFragment(page, endpoint));
      await refresh(page);
      await Promise.all((await Promise.all(replies)).map(reply => reply.finished()));
      await page.waitForFunction(() => !document.querySelector('.htmx-request'));
      assert.equal(await page.locator('.unverified-row').count(), 0, pathname + ' rejected ' + header);
      assert.equal(await panel(page).locator('.hit').first().getAttribute('data-value'), '100.00');
    }
  }
});

async function assertNarrowDeploymentContext(page, sourceLabel) {
  const rows = await deploymentRows(page, sourceLabel);
  const [primary, web, api] = await rows.evaluateAll(groups => groups.map(group => {
    const {top, bottom} = group.getBoundingClientRect();
    return {top, bottom};
  }));
  assert.ok(primary.bottom <= web.top && web.bottom <= api.top, 'the three groups stack in reading order');
  const values = await selectableValues(page, rows.locator('dt + dd'));
  assert.ok(values[0].lines > 1, 'the IPv6 source wraps across multiple lines');
  assert.equal(values[0].selected, sourceLabel, 'the wrapped source can be selected in full');
}

async function selectableValues(page, locator) {
  const values = await locator.evaluateAll(elements => elements.map(element => {
    const range = document.createRange();
    range.selectNodeContents(element);
    const selection = getSelection();
    selection.removeAllRanges();
    selection.addRange(range);
    const selected = selection.toString();
    selection.removeAllRanges();
    const lines = [...range.getClientRects()];
    const group = element.parentElement.getBoundingClientRect();
    const panel = element.closest('dl').getBoundingClientRect();
    return {selected, lines: lines.length, selectable: getComputedStyle(element).userSelect !== 'none',
      insideGroup: lines.every(rect => rect.left >= Math.max(0, group.left) &&
        rect.right <= Math.min(document.documentElement.clientWidth, group.right) &&
        rect.top >= Math.max(group.top, panel.top) && rect.bottom <= Math.min(group.bottom, panel.bottom))};
  }));
  for (const value of values) {
    assert.ok(value.selectable && value.selected && value.lines && value.insideGroup,
      'each value remains visible and selectable');
  }
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth === document.documentElement.clientWidth),
    'the page has no horizontal overflow');
  return values;
}

test('a native chart link opens pinned without JavaScript and the whole source label fits at 320 px', async t => {
  current = second;
  const page = await open(t, '/agents/default/?refresh=off&' + fixed + '&' + raw, {
    javaScriptEnabled: false, viewport: {width: 320, height: 900},
  });
  await page.locator('details.category > summary').click();
  await assertNarrowDeploymentContext(page, secondLabel);
  assert.equal(await page.locator('#last-updated').innerText(), 'Last updated —');
  const native = new URL(await link(page).getAttribute('href'), origin);
  assert.equal(native.searchParams.get('source'), second.source_id);
  assert.equal(native.searchParams.get('p.Queries.series'), 'reads');
  const popup = page.context().waitForEvent('page', {timeout: 5000});
  await link(page).click();
  const focused = await popup;
  await focused.waitForLoadState();
  assert.equal(pinned(focused), second.source_id);
  assert.equal(await live(focused), 'false');
  assert.deepEqual(await focused.locator('.panel h2').allTextContents(), ['Queries']);
  await assertNarrowDeploymentContext(focused, secondLabel);
  assert.equal(await focused.locator('#last-updated').innerText(), 'Last updated Awaiting data');
  await screenshot(focused, 'task-4-source-320.png');
});
