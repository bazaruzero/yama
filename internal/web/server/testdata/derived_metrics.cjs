const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, snapshot} = require('./dynamic_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {serveSource, pointHeaders, fixtureSource} = require('./source_fixture.cjs');

let browser;
before(async () => { browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true}); });
after(async () => { await browser?.close(); });

const time = s => new Date(Date.parse(from) + 1000 * s).toISOString().replace('.000Z', 'Z');
const times = [0, 5, 10, 15, 20, 25];
const series = (value, type = 'counter', offset = 0) => times.map((s, i) => ({timestamp: time(s + offset), type, value: value(i)}));
const gapped = [0, 10, 15, 20].map((s, i) => ({timestamp: time(s), type: 'gauge', value: (500 + i) * 1e6}));
const metrics = {
  gapped,
  reset: [0, 10, 15, 20].map((s, i) => ({timestamp: time(s), type: 'counter', value: [0, 10e6, 0, 10e6][i]})),
  calls: series(i => i * 10),
  half_mb: series(i => i * 2500000),
  temp_bytes: series(i => 12345 + 5000000 * i),
  burst: series(i => i === 0 ? 0 : 5000000 + 5000 * (i - 1)),
  limit: series(() => 2000000, 'gauge'),
  wait: series(i => i === 0 ? 0 : 5000 + 5 * (i - 1)),
  first: series(i => i ? 3000 + 5 * (i - 1) : 0),
  second: series(i => i ? 3000 + 10 * (i - 1) : 0),
  wait_limit: series(() => 2000, 'gauge'),
  rollbacks: series(i => 2 * i),
  transactions: series(i => 100 * Math.min(i, 4)),
  sizes: [...series(() => 1e10, 'gauge', -7200), ...series(() => 9e9, 'gauge')],
};
const families = {
  gaps: gapped.map(({timestamp, value}) => snapshot(timestamp, [['a', value]], 'gauge')),
  timers: [
    snapshot(time(0), [['a', 0]], 'counter'),
    snapshot(time(5), [['a', 3000], ['b', 0]], 'counter'),
    snapshot(time(10), [['a', 6000], ['b', 3000]], 'counter'),
  ],
  writes: times.map((s, i) => snapshot(time(s), [['db', metrics.burst[i].value]], 'counter')),
  hits: times.map((s, i) => snapshot(time(s), [['v1:1::a', 9 * i], ['v1:2::b', i]], 'counter')),
  reads: times.map((s, i) => snapshot(time(s), [['v1:1::old', i], ['v1:2::b', 89 * i]], 'counter')),
  resets: [snapshot(time(10), [['v1:2::renamed', Date.parse(time(8)) / 1000]])],
};

async function open(t, graph) {
  const reads = [];
  const origin = await launch(t, [graph], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const q = url.searchParams, start = q.get('from'), end = q.get('to');
    reads.push({start, end, source: q.get('source')});
    const low = Date.parse(start), high = Date.parse(end);
    const family = q.get('family');
    const records = metrics[/^\/api\/v1\/metrics\/(\w+)\/history$/.exec(url.pathname)?.[1]];
    const at = bound => records.findLast(p => Date.parse(p.timestamp) <= bound) ?? null;
    if (!records && !families[family]) return res.writeHead(404).end();
    const data = family
      ? {family, snapshots: families[family].filter(p => low <= Date.parse(p.timestamp) && Date.parse(p.timestamp) <= high)}
      : {at_start: at(low), at_end: at(high), next: '',
        records: records.filter(p => low < Date.parse(p.timestamp) && Date.parse(p.timestamp) <= high).reverse()};
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const page = await browser.newPage({viewport: {width: 1280, height: 850}});
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  page.setDefaultTimeout(5000);
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
    assert.ok(reads.every(r => r.source === fixtureSource.source_id), 'every read is source-bound');
  });
  await page.goto(origin + '/agents/default/?' + new URLSearchParams({from, to: time(25), refresh: 'off'}));
  assert.equal(reads.length, 0, 'closed panels do not read inputs');
  await showGraphs(page);
  return {page, reads};
}

const values = page => page.locator('svg.chart .hit[data-value]').evaluateAll(nodes => nodes.map(n => n.dataset.value));

async function redraw(page, action) {
  const previous = await page.locator('svg.chart').elementHandle();
  await action();
  await previous.waitForElementState('hidden');
  await page.locator('svg.chart').waitFor();
}

const byteRate = {convert: {from: 'bytes', to: 'auto_si'}, thresholds: [{value: 1000000}, {metric: 'limit'}]};
for (const fields of [{metric: 'gapped'}, {family: 'gaps'}, {metric: 'reset', rate: true}]) {
  test((fields.metric || fields.family) + ' keeps isolated area readings across resize', async t => {
    const {page} = await open(t, {name: 'Gaps', ...fields, chart: 'stacked_area', smoothing_px: 2000,
      change: fields.rate ? undefined : {lookback: '10s'}, convert: {from: 'bytes', to: 'auto_si'}});
    for (const width of [1280, 800]) {
      await page.setViewportSize({width, height: 850});
      await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
      assert.equal(await page.locator('.chart-unit').textContent(), fields.rate ? 'MB/s' : 'MB');
      assert.deepEqual(await values(page), ['1', '2']);
      assert.deepEqual(await page.locator('.hit[data-smoothed]').evaluateAll(nodes => nodes.map(n => n.dataset.smoothed)), ['1', '2']);
      assert.equal(await page.locator('.stack-layer').count(), 0);
      assert.equal(await page.locator('.stack-mark').count(), 2);
    }
  });
}

const durationRate = {rate: true, convert: {from: 'milliseconds', to: 'auto_duration'}, thresholds: [{value: 900}]};

test('automatic named area reselects one unit per verified window and visible set', async t => {
  const {page, reads} = await open(t, {name: 'Times', metric: ['first', 'second'], ...durationRate,
    chart: 'stacked_area', smoothing_px: 0});
  const chart = page.locator('svg.chart');
  async function check(unit, threshold, inputs) {
    assert.equal(await page.locator('.chart-unit').textContent(), unit);
    assert.equal(await chart.locator('.threshold-line').getAttribute('data-threshold-caption'), threshold + ' ' + unit);
    assert.equal(await page.locator('.zoom-data').count(), 0);
    assert.equal(reads.length, inputs);
    const start = await chart.getAttribute('data-from'), end = await chart.getAttribute('data-to');
    assert.ok(reads.splice(0).every(r => r.start === start && r.end === end));
  }
  await check('s/s', '0.9', 2);
  await page.locator('.legend-toggle').click();
  const first = page.locator('button[data-series=first]');
  await redraw(page, () => first.click());
  await check('ms/s', '900', 1);
  await redraw(page, () => first.click());
  await check('s/s', '0.9', 2);
  await redraw(page, () => dragChart(page, chart, 0.16, 0.64));
  await check('ms/s', '900', 2);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  await redraw(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  await check('ms/s', '900', 2);
  await redraw(page, () => page.locator('#dashboard-reset').click());
  await check('s/s', '0.9', 2);
  await page.goto(link);
  await check('ms/s', '900', 2);
});

test('automatic family smoothing keeps estimates distinct and one rate basis on resize', async t => {
  const {page} = await open(t, {name: 'Timers', family: 'timers', ...durationRate,
    smoothing_px: 1000, smoothing_missing: 'zero', precision: 4});
  for (const width of [1280, 950]) {
    await page.setViewportSize({width, height: 850});
    await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
    const measured = page.locator('.hit[data-series=a][data-smoothed]').first();
    const estimate = page.locator('.hit[data-series=b][data-smoothed]:not([data-value])');
    await measured.hover();
    const reading = page.locator('.reading-row[data-hovered]');
    assert.equal(await reading.innerText(), 'a · 0.6000 (0.6000) s/s');
    assert.match(await measured.getAttribute('aria-label'), / 0\.6000 \(0\.6000\) s\/s$/);
    await estimate.hover();
    const text = await reading.innerText();
    assert.match(text, /^b · — \(0\.[0-9]{4}\) s\/s$/);
    assert.ok((await estimate.getAttribute('aria-label')).endsWith(text.slice(4)));
    assert.equal(await page.locator('.threshold-line').getAttribute('data-threshold-value'), '0.9');
    assert.equal(await page.locator('.legend-chip[data-series=b] .legend-mean').textContent(), '0.6000 s/s');
  }
});

for (const {fields, fullUnit, zoomUnit} of [
  {fields: {metric: 'burst', ...byteRate}, fullUnit: 'MB/s', zoomUnit: 'kB/s'},
  {fields: {family: 'writes', chart: 'line', ...byteRate}, fullUnit: 'MB/s', zoomUnit: 'kB/s'},
  {fields: {metric: 'wait', convert: {from: 'milliseconds', to: 'auto_duration'},
    thresholds: [{value: 1000}, {metric: 'wait_limit'}]}, fullUnit: 's/s', zoomUnit: 'ms/s'},
]) {
  test((fields.metric || fields.family) + ' rescales rates and thresholds on zoom, Reset, refresh and standalone', async t => {
    const {page} = await open(t, {...fields, name: 'Burst', rate: true});
    const chart = page.locator('svg.chart');
    async function check(zoom) {
      const unit = zoom ? zoomUnit : fullUnit;
      const expected = zoom ? ['1', '1'] : ['1', '0.001', '0.001', '0.001', '0.001'];
      assert.deepEqual(await values(page), expected);
      assert.equal(await page.locator('.chart-unit').textContent(), unit);
      assert.equal(await page.locator('.legend-current').textContent(), expected.at(-1) + ' ' + unit);
      assert.deepEqual(await chart.locator('.threshold-line').evaluateAll(lines => lines.map(line => line.dataset.thresholdCaption)),
        (zoom ? [1000, 2000] : [1, 2]).map(value => value + ' ' + unit));
      await chart.locator('.hit').first().hover();
      assert.equal(await page.locator('.reading-row').innerText(), (fields.metric || 'db') + ' · 1 ' + unit);
    }
    await check(false);
    await redraw(page, () => dragChart(page, chart, 0.16, 0.64));
    await check(true);
    const link = await page.locator('.chart-open').evaluate(a => a.href);
    await redraw(page, () => page.locator('#dashboard-reset').click());
    await check(false);
    await redraw(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
    await check(false);
    await page.goto(link);
    await check(true);
    await redraw(page, () => page.locator('.zoom-reset').click());
    await check(false);
  });
}

for (const {graph, expected} of [
  {graph: {name: 'Calls', metric: 'calls', rate: true, precision: 3, unit: 'calls', thresholds: [{value: 2}]},
    expected: '2.000 calls/s'},
  {graph: {name: 'Half', metric: 'half_mb', rate: true, precision: 0, convert: {from: 'bytes', to: 'MB'},
    thresholds: [{value: 0.5}]}, expected: '1 MB/s'},
]) {
  test(graph.name + ' keeps rounded rates and units consistent in inspection and summaries', async t => {
    const {page} = await open(t, graph);
    assert.equal(await page.locator('.chart-unit').textContent(), expected.split(' ')[1]);
    for (const field of ['current', 'min', 'max', 'mean']) {
      assert.equal(await page.locator('.legend-' + field).textContent(), expected);
    }
    assert.equal(await page.locator('.threshold-line').getAttribute('aria-label'), expected);
    await page.locator('svg.chart .hit').first().hover();
    assert.equal(await page.locator('.reading-row').innerText(), graph.metric + ' · ' + expected);
  });
}

for (const {graph, unit, full, zoom, current, inputs} of [
  {graph: {name: 'Throughput', metric: 'temp_bytes', rate: true, aggregate_only: true, convert: {from: 'bytes', to: 'MB'},
    precision: 3, thresholds: [{value: 1, label: 'Slow'}]}, unit: 'MB/s', full: Array(5).fill('1.000'), zoom: ['1.000', '1.000'], inputs: 1},
  {graph: {name: 'Rollback', metric: 'rollbacks', ratio: {denominator: 'transactions', mode: 'total',
    numerator_unit: 'tx', denominator_unit: 'tx'}, precision: 2}, unit: '%', full: Array(4).fill('2.00'), zoom: ['2.00', '2.00'], current: '—', inputs: 2},
  {graph: {name: 'Cache', family: 'hits', chart: 'line', identity_keys: true, sum_members: true, reset_family: 'resets',
    ratio: {denominator: 'reads', mode: 'sum', numerator_unit: 'blocks', denominator_unit: 'blocks'}, precision: 0},
    unit: '%', full: ['10', '90', '10', '10', '10'], zoom: ['90', '10'], inputs: 3},
  {graph: {name: 'Storage', metric: 'sizes', change: {lookback: '2h', per: '1h'},
    convert: {from: 'bytes', to: 'GB'}, precision: 2}, unit: 'GB/h', full: Array(6).fill('-0.50'), zoom: Array(3).fill('-0.50'), inputs: 1},
]) {
  test(graph.name + ' uses typed evidence on fresh load, zoom, Reset, refresh and standalone', async t => {
    const {page, reads} = await open(t, graph);
    const chart = page.locator('svg.chart');
    assert.deepEqual(await values(page), full);
    assert.equal(await page.locator('.chart-unit').textContent(), unit);
    assert.equal(await page.locator('.legend-current').textContent(), current ?? full.at(-1) + ' ' + unit);
    assert.equal(await page.locator('.zoom-data, .dynamic-zoom-data').count(), 0);
    if (graph.rate) {
      assert.equal(await page.locator('.threshold-line').getAttribute('aria-label'), 'Slow · 1.000 MB/s');
      assert.equal(await page.locator('.aggregate-notice').isVisible(), false);
      await page.getByRole('button', {name: 'Information for Throughput'}).focus();
      assert.ok(await page.locator('.panel-description-popup .aggregate-notice').isVisible());
      await page.keyboard.press('Escape');
    }
    const before = reads.length;
    await redraw(page, () => dragChart(page, chart, 0.16, 0.64));
    assert.deepEqual(await values(page), zoom);
    const start = Date.parse(await chart.getAttribute('data-from')) - (graph.change ? 7200000 : 0);
    const end = await chart.getAttribute('data-to');
    assert.equal(reads.length - before, inputs);
    assert.ok(reads.slice(before).every(r => Date.parse(r.start) === start && r.end === end));
    const inspect = async () => {
      await chart.locator('.hit').first().hover();
      const expected = (graph.family ? 'partial ' : '') + zoom[0] + ' ' + unit;
      assert.equal(await page.locator('.reading-row').innerText(), (graph.family ? 'Total' : graph.metric) + ' · ' + expected);
    };
    await inspect();
    const link = await page.locator('.chart-open').evaluate(a => a.href);
    await redraw(page, () => page.locator('#dashboard-reset').click());
    assert.deepEqual(await values(page), full);
    await redraw(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
    assert.deepEqual(await values(page), full);
    await page.goto(link);
    assert.deepEqual(await values(page), zoom);
    await inspect();
    await redraw(page, () => page.locator('.zoom-reset').click());
    assert.deepEqual(await values(page), full);
  });
}
