const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, snapshot, launch} = require('./dynamic_fixture.cjs');

let browser;
before(async () => { browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true}); });
after(async () => { await browser?.close(); });

const time = s => new Date(Date.parse(from) + s * 1000).toISOString().replace('.000Z', 'Z');
const label = 'db:<img src=x> & "east"';
const member = (s, a, b, key) => snapshot(time(s),
  [...(key ? [[key, a]] : []), ['v1:2::B', b]], 'counter');
const history = [
  member(0, 100, 40, 'v1:1:a:first'), member(5, 130, 42, 'v1:1:a:old'),
  member(10, 135, 42, 'v1:1:a:' + label), member(15, null, 42),
  member(20, 400, 47, 'v1:1:b:' + label), member(25, 405, 52, 'v1:1:b:' + label),
];
const hits = page => page.locator('.hit[data-value]').evaluateAll(nodes => nodes.map(({dataset: d}) =>
  [new Date(d.time).getUTCSeconds(), d.series, Number(d.value), Boolean(d.partial)]));

const reset = (at, reported) => snapshot(time(at), [['v1:1:a:reset', Date.parse(time(reported)) / 1000]]);

async function open(t, graph, samples = history, marker = reset(5, 2), end = 25) {
  const fixture = await launch(t, 'events', {resetFamily: 'resets',
    graphsYAML: 'graphs: [{name: Events, ' + graph + '}]'});
  fixture.useSnapshots(samples, [marker]);
  const page = await browser.newPage({timezoneId: 'UTC', viewport: {width: 1280, height: 920}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  await page.goto(fixture.origin + '/agents/default/?' + new URLSearchParams({from, to: time(end), refresh: 'off'}));
  await showGraphs(page);
  return {page, reads: () => fixture.requests.length};
}

test('legend and selection keep a renamed ID separate from a replacement with the same label', async t => {
  const {page, reads} = await open(t, 'family: events, rate: true, identity_keys: true');
  await page.locator('.legend-toggle').click();
  const first = page.locator('button[data-series="v1:1:a:"]');
  const names = () => page.locator('.legend-name').allTextContents();
  assert.deepEqual(await names(), [label, label, 'B']);
  assert.equal(await page.locator('.legend-name img').count(), 0);
  assert.equal(await first.getAttribute('title'), 'v1:1:a:');
  const color = await first.evaluate(row => getComputedStyle(row).getPropertyValue('--series-color'));
  const before = reads();
  await first.click();
  assert.deepEqual(await hits(page), [[5, 'v1:1:a:', 6, false], [10, 'v1:1:a:', 1, false]]);
  await dragChart(page, page.locator('svg.chart'), 0.32, -0.01);
  assert.deepEqual(await names(), ['old', 'B']);
  assert.equal(await first.getAttribute('title'), 'v1:1:a:');
  assert.equal(await first.evaluate(row => getComputedStyle(row).getPropertyValue('--series-color')), color);
  await page.locator('.hit[data-value="6"]').hover();
  assert.match(await page.locator('.chart-tooltip').innerText(), /old · 6.00\/s/);
  assert.equal(reads(), before);
  await page.goto(await page.locator('.chart-open').evaluate(link => link.href));
  assert.deepEqual(await names(), ['old', 'B']);
  assert.deepEqual(await hits(page), [[5, 'v1:1:a:', 6, false]]);
});

for (const rate of [false, true]) {
  test((rate ? 'rates' : 'deltas') + ' preserve partial totals on zoom, Reset, refresh and standalone', async t => {
    const graph = rate ? 'chart: line, rate: true' : 'chart: stacked_bar, delta: true';
    const {page, reads} = await open(t, 'family: events, identity_keys: true, sum_members: true, reset_family: resets, ' + graph);
    const full = [[5, 2, true], [10, 5, false], [15, 0, true], [20, 5, true], [25, 10, false]]
      .map(([s, value, partial]) => [s, 'Total', rate ? value / 5 : value, partial]);
    const zoom = full.slice(1, 3);
    assert.deepEqual(await hits(page), full);
    const before = reads();
    await dragChart(page, page.locator('svg.chart'), 0.16, 0.65);
    assert.deepEqual(await hits(page), zoom);
    const zero = page.locator('.hit[data-value="0"]');
    await zero.hover();
    assert.match(await page.locator('.chart-tooltip .reading').innerText(), /Total · partial 0/);
    if (!rate) assert.equal(await zero.getAttribute('data-observed-start'), time(10));
    const link = await page.locator('.chart-open').evaluate(node => node.href);
    await page.locator('#dashboard-reset').click();
    assert.deepEqual(await hits(page), full);
    assert.equal(reads(), before);
    const refreshed = page.waitForResponse(response => response.url().includes('/panels/Events'));
    await page.getByRole('button', {name: 'Refresh', exact: true}).click();
    await refreshed;
    await page.locator('script.dynamic-zoom-data').waitFor({state: 'attached'});
    assert.deepEqual(await hits(page), full);
    await page.goto(link);
    assert.deepEqual(await hits(page), zoom);
    await page.goto(new URL('/agents/default/?' + new URLSearchParams({from: time(4), to: time(16), refresh: 'off'}), link).href);
    await showGraphs(page);
    assert.deepEqual(await hits(page), zoom);
  });
}

for (const dense of [false, true]) {
  test((dense ? 'dense' : 'raw and locally zoomed') + ' area smoothing isolates a reset within a partial total', async t => {
    const samples = [0, 100, 130, 230].map((value, i) => member(i, value, i, 'v1:1:a:A'));
    // 3,001 frames in 3,000 seconds give adjacent one-second buckets.
    if (dense) for (let i = 4; i <= 3000; i++) samples.push(snapshot(time(i), [], 'counter'));
    const graph = 'family: events, rate: true, identity_keys: true, sum_members: true, ' +
      'reset_family: resets, chart: stacked_area, smoothing_px: 1000, smoothing_missing: break';
    const {page, reads} = await open(t, graph, samples, reset(2, 1.5), dense ? 3000 : 25);
    const svg = page.locator('svg.chart');
    const totals = () => svg.locator('.hit[data-value]').evaluateAll(nodes => nodes.map(({dataset: d}) =>
      [d.value, Boolean(d.partial), d.smoothed]));
    const expected = [['101', false, '101.00/s'], ['1', true, '1.00/s'], ['101', false, '101.00/s']];
    const fetched = await totals();
    if (dense) {
      assert.equal(await svg.getAttribute('data-resolution'), 'interval');
      assert.deepEqual(fetched, expected);
    } else {
      const before = reads();
      await dragChart(page, svg, 0.2, -0.01);
      assert.ok(Date.parse(await svg.getAttribute('data-to')) < Date.parse(time(6)));
      assert.equal(reads(), before);
      assert.deepEqual([fetched, await totals()], [expected, expected]);
    }
  });
}

test('a non-finite total remains unavailable after a local visibility edit', async t => {
  const {page, reads} = await open(t, 'family: events, sum_members: true, delta: true',
    [member(0, 0, 0, 'a'), member(1, Number.MAX_VALUE, Number.MAX_VALUE, 'a')]);
  const before = reads();
  const message = page.locator('.empty-plot');
  assert.match(await message.innerText(), /non-finite/);
  await page.locator('.legend-toggle').click();
  const row = page.locator('button[data-series=Total]');
  await row.click({modifiers: ['Control']});
  assert.match(await message.innerText(), /No data/);
  await row.click({modifiers: ['Control']});
  assert.match(await message.innerText(), /non-finite/);
  assert.equal(reads(), before);
});

test('stored totals explain hidden membership changes and resets across local zoom', async t => {
  const {page} = await open(t, 'metric: total, rate: true, aggregate_only: true');
  const notice = page.locator('.panel-description-popup .aggregate-notice');
  const details = page.getByRole('button', {name: 'Information for Events'});
  assert.equal(await details.count(), 1);
  assert.ok(await notice.isHidden());
  await details.hover();
  assert.match(await notice.innerText(), /membership changes and individual resets/i);
  await page.keyboard.press('Escape');
  await dragChart(page, page.locator('svg.chart'), 0.16, 0.65);
  await details.click();
  assert.equal(await notice.isVisible(), true);
  await page.goto(await page.locator('.chart-open').evaluate(link => link.href));
  await details.focus();
  assert.equal(await notice.isVisible(), true);
});

test('plain family charts keep raw keys by default', async t => {
  const {page} = await open(t, 'family: events, rate: true');
  assert.equal(await page.locator('.panel-description-button, .aggregate-notice').count(), 0);
  assert.ok((await page.locator('.legend-name').allTextContents()).includes('v1:1:a:old'));
});
