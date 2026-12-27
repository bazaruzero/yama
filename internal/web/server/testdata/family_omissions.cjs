const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {view, from, times, snapshot} = require('./dynamic_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {serveSource, pointHeaders, fixtureSource} = require('./source_fixture.cjs');

test('bounded family verifies omissions on zoom, Reset, refresh and standalone', async t => {
  const reads = [];
  let peak = 1, failed = false;
  const graph = {name: 'Sizes', chart: 'line', family: 'sizes', omitted_metric: 'skipped', status_metric: 'state'};
  const origin = await launch(t, [graph], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const q = url.searchParams, low = Date.parse(q.get('from')), high = Date.parse(q.get('to'));
    let data;
    if (url.pathname === '/api/v1/dynamic/snapshots') {
      data = {family: 'sizes', snapshots: times.filter(time => low <= Date.parse(time) && Date.parse(time) <= high)
        .map(time => snapshot(time, [['db', 42]]))};
    } else if (url.pathname === '/api/v1/metrics/state/latest') {
      data = {type: 'text', timestamp: from, value: 'partial_privileges'};
    } else if (url.pathname === '/api/v1/metrics/skipped/history') {
      reads.push([q.get('from'), q.get('to'), q.get('source')]);
      if (failed) return res.writeHead(502).end('SECRET');
      const history = [{type: 'gauge', timestamp: from, value: peak}, {type: 'gauge', timestamp: times[1], value: 0}];
      data = {
        at_start: history.findLast(p => Date.parse(p.timestamp) <= low),
        at_end: history.findLast(p => Date.parse(p.timestamp) <= high),
        records: history.filter(p => low < Date.parse(p.timestamp) && Date.parse(p.timestamp) <= high).reverse(),
        next: '',
      };
    } else return res.writeHead(404).end();
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage({viewport: {width: 1280, height: 850}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  await page.goto(origin + view);
  assert.equal(reads.length, 0);
  const chart = page.locator('svg.chart'), notice = page.locator('.panel-description-popup .family-omissions');
  const verify = async (action, expected) => {
    const previous = reads.length, node = await chart.count() ? await chart.elementHandle() : null;
    await action();
    if (node) await node.waitForElementState('hidden');
    await chart.waitFor();
    assert.equal(await page.locator('.panel-body .family-omissions').count(), 0);
    assert.equal(await page.getByRole('button', {name: 'Warning for Sizes'}).count(), 1);
    assert.match(await notice.textContent(), expected);
    assert.match(await page.locator('.panel-description-popup .family-status').textContent(), /Partial coverage/);
    assert.equal(await page.locator('.legend-chip').count(), 1);
    assert.ok(await chart.locator('.hit[data-value="42"]').count() > 0);
    assert.equal(reads.length, previous + 1);
    assert.deepEqual(reads.at(-1), [await chart.getAttribute('data-from'), await chart.getAttribute('data-to'), fixtureSource.source_id]);
  };
  const refresh = () => page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await verify(() => showGraphs(page), /per snapshot.*1/);
  await verify(() => dragChart(page, chart, 0.52, 0.94), /per snapshot.*0/);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  await verify(() => page.locator('#dashboard-reset').click(), /per snapshot.*1/);
  peak = 3;
  await verify(refresh, /per snapshot.*3/);
  await page.goto(link);
  assert.match(await notice.textContent(), /per snapshot.*0/);
  await verify(() => page.locator('.zoom-reset').click(), /per snapshot.*3/);
  failed = true;
  await verify(refresh, /Omissions unknown/);
  assert.equal(await page.getByText('SECRET').count(), 0);
  assert.deepEqual(errors, []);
});

test('title diagnostics leave adjacent plots and legends aligned and update pinned details in place', async t => {
  const description = 'Readings <img src=x> & limits\nPer database';
  const graphs = [
    {name: 'Plain', family: 'sizes', chart: 'line'},
    {name: 'Sizes', family: 'sizes', chart: 'line', description, status_metric: 'state', omitted_metric: 'skipped'},
  ];
  const stamp = '2026-01-01T00:30:01.123456789Z';
  let state = 'ok', peak = 0, report = stamp, offline = false, requests = 0;
  const origin = await launch(t, graphs, (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    requests++;
    let data;
    if (url.pathname === '/api/v1/dynamic/snapshots') {
      if (offline) return res.writeHead(503).end();
      data = {family: 'sizes', snapshots: [snapshot(times[1], [['db', 42]])]};
    } else if (url.pathname === '/api/v1/metrics/state/latest') {
      data = {type: 'text', timestamp: report, value: state};
    } else if (url.pathname === '/api/v1/metrics/skipped/history') {
      const count = {type: 'gauge', timestamp: times[0], value: peak};
      data = {at_start: null, at_end: count, records: [count], next: ''};
    } else return res.writeHead(404).end();
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage({timezoneId: 'America/New_York', viewport: {width: 1280, height: 850}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  await page.goto(origin + view);
  const plain = page.locator('[data-panel=Plain]'), panel = page.locator('[data-panel=Sizes]');
  const button = panel.locator('.panel-description-button'), popup = panel.locator('.panel-description-popup');
  const request = url => url.pathname === '/agents/default/panels/Sizes';
  const initial = await button.getAttribute('aria-label');
  const first = Promise.withResolvers();
  t.after(() => first.resolve());
  await page.route(request, async route => {
    await first.promise;
    await route.continue();
  }, {times: 1});
  const opening = showGraphs(page);
  await panel.locator('.loading').waitFor();
  const pending = await button.getAttribute('aria-label');
  first.resolve();
  await opening;
  assert.deepEqual([initial, pending], ['Information for Sizes', 'Information for Sizes']);
  const vertical = card => card.evaluate(node => ['svg.chart', '.legend-toggle'].map(selector =>
    node.querySelector(selector).getBoundingClientRect().y));
  const baseline = await vertical(plain);
  assert.deepEqual(await vertical(panel), baseline);
  assert.equal(await plain.locator('.panel-description-button').count(), 0);
  assert.equal(await button.count(), 1);
  assert.equal(await button.getAttribute('aria-controls'), await popup.getAttribute('id'));
  assert.equal(await button.getAttribute('aria-label'), 'Information for Sizes');
  assert.equal(await button.locator('span:visible').innerText(), 'i');
  assert.ok(await popup.isHidden());
  const size = await button.boundingBox(), pinned = await popup.elementHandle();
  await button.click();
  await page.mouse.move(0, 0);
  assert.ok((await popup.innerText()).includes(description));
  assert.equal(await popup.locator('img').count(), 0);
  assert.match(await popup.innerText(), /^Measurements available\nLast reported 2025-12-31 19:30:01 UTC-05:00\nPeak recorded omissions per snapshot · 0\nOpening count unknown/);
  const time = popup.locator('time');
  assert.equal(await time.getAttribute('datetime'), stamp);
  assert.equal(await time.innerText(), '2025-12-31 19:30:01 UTC-05:00');
  assert.equal(requests, 4);
  const refresh = async severity => {
    const body = panel.locator('.panel-body'), old = await body.locator(':scope > div').elementHandle();
    await body.evaluate(node => htmx.trigger(node, 'refreshTick'));
    await page.waitForFunction(node => !node.isConnected, old);
    assert.equal(await button.getAttribute('aria-label'), severity + ' for Sizes');
    assert.equal(await button.getAttribute('aria-expanded'), 'true');
    assert.equal(await pinned.isVisible(), true);
    assert.deepEqual(await button.boundingBox(), size);
    assert.ok((await popup.innerText()).includes(description));
    if (!offline) {
      assert.deepEqual(await vertical(panel), baseline);
      assert.equal(await panel.locator('.hit[data-value="42"]').count(), 1);
    }
  };
  peak = 7;
  await refresh('Warning');
  const symbol = () => button.locator('svg:visible').evaluate(icon => [icon.innerHTML, getComputedStyle(icon).color]);
  const warning = await symbol();
  state = 'poll_failed';
  await refresh('Error');
  const failure = await symbol();
  assert.notEqual(failure[0], warning[0]);
  assert.notEqual(failure[1], warning[1]);
  assert.match(await popup.innerText(), /^Poll failed\nLast reported [^\n]+\nPeak recorded omissions per snapshot · 7\nOpening count unknown/);
  report = times[4];
  state = 'ok';
  peak = 0;
  await refresh('Information');
  assert.equal(await time.innerText(), '2025-12-31 19:50:00 UTC-05:00');
  assert.doesNotMatch(await popup.innerText(), /Poll failed|per snapshot · 7/);
  assert.equal(await button.locator('svg:visible').count(), 0);
  assert.equal(requests, 13);
  offline = true;
  await refresh('Warning');
  assert.equal(await time.count(), 0);
  assert.doesNotMatch(await popup.innerText(), /Measurements available|per snapshot/);
  assert.match(await popup.innerText(), /No confirmed status/);
  assert.match(await popup.innerText(), /Omissions unknown/);
  assert.equal(requests, 14);
  await button.click();
  assert.ok(await popup.isHidden());
  offline = false;
  state = 'poll_failed';
  await page.click('#refresh-now');
  await panel.locator('svg.chart').waitFor();
  assert.equal(await button.getAttribute('aria-label'), 'Error for Sizes');
  const gate = Promise.withResolvers();
  t.after(() => gate.resolve());
  await page.route(request, async route => {
    await gate.promise;
    await route.fulfill({status: 503});
  }, {times: 1});
  const response = page.waitForResponse(res => request(new URL(res.url())));
  await panel.locator('.panel-range').selectOption('3h');
  const waiting = await button.getAttribute('aria-label');
  const details = await popup.textContent();
  gate.resolve();
  assert.equal((await response).status(), 503);
  assert.equal(waiting, 'Information for Sizes');
  assert.doesNotMatch(details, /Poll failed|per snapshot|Last reported/);
  await page.waitForFunction(() => !document.querySelector('.htmx-request'));
  assert.equal(await time.count(), 0);
  assert.doesNotMatch(await popup.textContent(), /Poll failed|per snapshot/);
  assert.equal(await button.getAttribute('aria-label'), 'Warning for Sizes');
  assert.deepEqual(errors, []);
});
