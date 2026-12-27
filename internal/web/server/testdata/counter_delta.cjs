const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart, isBrowserTabIcon} = require('./dashboard_fixture.cjs');
const {from, snapshot, launch} = require('./dynamic_fixture.cjs');

let browser;
before(async () => { browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true}); });
after(async () => { await browser?.close(); });

const stamp = second => new Date(Date.parse(from) + second * 1000).toISOString().replace('.000Z', 'Z');
const counter = (second, value) => snapshot(stamp(second), [['CPU', value]], 'counter');
const frames = [counter(0, 7), counter(5, 8), counter(15, 10), counter(20, 0), counter(25, 0)];
const pairs = [[0, 5, 1], [5, 15, 2], [20, 25, 0]].map(([a, b, count]) => [stamp(a), stamp(b), count]);
const hits = page => page.locator('.hit[data-value]').evaluateAll(nodes => nodes.map(({dataset}) =>
  [dataset.observedStart, dataset.time, Number(dataset.value)]));

async function open(t, selector, samples = frames, end = 25, timezoneId = 'UTC') {
  const fixture = await launch(t, 'events', {namedStack: true, resetFamily: 'resets', graphsYAML:
    'graphs: [{name: Events, delta: true, ' + selector + '}]'});
  fixture.useSnapshots(samples, []);
  const page = await browser.newPage({timezoneId, viewport: {width: 1280, height: 920}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  const address = start => fixture.origin + '/agents/default/?' + new URLSearchParams({
    from: stamp(start), to: stamp(end), refresh: 'off',
  });
  await page.goto(address(0));
  await showGraphs(page);
  return {fixture, page, address};
}

for (const selector of ['metric: we.CPU, column_chart: true', 'metric: we.CPU, chart: stacked_area',
  'family: events, chart: line, reset_family: resets', 'family: events, chart: stacked_area']) {
  test(selector + ' keeps observed intervals across local and fetched zoom', async t => {
    const {fixture, page, address} = await open(t, selector);
    const svg = page.locator('svg.chart');
    assert.deepEqual(await hits(page), pairs);
    await page.locator('.hit[data-value="2"]').hover();
    assert.match(await page.locator('.chart-tooltip time').innerText(), /00:00:05 UTC – .*00:00:15 UTC/);
    assert.doesNotMatch(await page.locator('.chart-tooltip').innerText(), /\/s/);
    const reads = fixture.requests.length;
    const traffic = [];
    const observe = request => {
      if (!isBrowserTabIcon(request, fixture.origin)) traffic.push(request.url());
    };
    page.on('request', observe);
    await dragChart(page, svg, 15 / 25 - 0.0001, 1.01);
    const start = Date.parse(await svg.getAttribute('data-from'));
    assert.ok(start > Date.parse(stamp(14)) && start <= Date.parse(stamp(15)));
    assert.deepEqual(await hits(page), pairs.slice(-1));
    assert.equal(await svg.locator('.coverage-note').textContent(), 'No earlier valid deltas');
    await page.locator('.hit[data-value="0"]').hover();
    assert.match(await page.locator('.chart-tooltip time').innerText(), /00:00:20 UTC – .*00:00:25 UTC/);
    assert.doesNotMatch(await page.locator('.chart-tooltip').innerText(), /\/s/);
    assert.deepEqual(traffic, []);
    assert.equal(fixture.requests.length, reads);
    // Reset reloads named ranges. Only a covered fixed family range stays local.
    await page.locator('#dashboard-reset').click();
    await page.locator('.hit[data-value="2"]').waitFor({state: 'attached'});
    assert.deepEqual(await hits(page), pairs);
    page.off('request', observe);
    if (selector.startsWith('family:')) {
      assert.deepEqual(traffic, []);
      assert.equal(fixture.requests.length, reads);
    } else {
      assert.equal(traffic.length, 1);
      assert.equal(fixture.requests.length, reads + 1);
    }
    const response = page.waitForResponse(r => r.url().includes('/panels/Events'));
    await page.getByRole('button', {name: 'Refresh', exact: true}).click();
    await response;
    await page.locator('script.zoom-data, script.dynamic-zoom-data').waitFor({state: 'attached'});
    assert.deepEqual(await hits(page), pairs);
    await page.goto(address(15));
    await showGraphs(page);
    assert.deepEqual(await hits(page), pairs.slice(-1));
    assert.equal(await svg.locator('.coverage-note').textContent(), 'No earlier valid deltas');
    await page.goto(await page.locator('.chart-open').evaluate(link => link.href));
    assert.deepEqual(await hits(page), pairs.slice(-1));
    assert.equal(await svg.locator('.coverage-note').textContent(), 'No earlier valid deltas');
    assert.equal(await page.locator('.legend-current').textContent(), '0');
  });
}

test('dense inspection identifies partial sums after a decrease', async t => {
  const samples = [counter(0, 7), counter(0.5, 8), counter(1, 10), counter(1.5, 0), counter(2, 0)];
  for (let i = 3; i <= 3001; i++) samples.push(snapshot(stamp(i), [], 'counter'));
  const {page} = await open(t, 'family: events, chart: stacked_area, smoothing_px: 0', samples, 4000, 'Europe/Moscow');
  const first = page.locator('.hit[data-value="3"]');
  const box = await first.boundingBox();
  await first.dispatchEvent('pointermove', {pointerType: 'mouse',
    clientX: box.x + box.width / 2, clientY: box.y + box.height / 2});
  assert.match(await first.getAttribute('aria-label'), /partial sum 3, .*03:00:00 UTC\+03:00/);
  assert.match(await page.locator('.chart-tooltip .reading-row').innerText(), /partial sum 3/);
});

test('duplicate timestamps split both fetched and locally zoomed named deltas', async t => {
  const samples = [counter(5, 1), counter(10, 3), counter(10, 4), counter(15, 7)];
  const {page, fixture} = await open(t, 'metric: we.CPU', samples);
  const expected = [[stamp(5), stamp(10), 2], [stamp(10), stamp(15), 3]];
  const lines = page.locator('svg.chart .line');
  assert.deepEqual(await hits(page), expected);
  assert.equal(await lines.count(), 2);
  const reads = fixture.requests.length;
  const svg = page.locator('svg.chart');
  await dragChart(page, svg, 0.1, 0.8);
  assert.ok(Date.parse(await svg.getAttribute('data-from')) > Date.parse(from));
  assert.deepEqual(await hits(page), expected);
  assert.equal(await lines.count(), 2);
  assert.equal(fixture.requests.length, reads);
});
