const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, to, times, snapshot} = require('./dynamic_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {serveSource, pointHeaders, fixtureSource} = require('./source_fixture.cjs');

let browser;
before(async () => { browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true}); });
after(async () => { await browser?.close(); });

const early = 'Freeze · 200000000', late = 'Freeze · 400000000';
const optional = 'Failsafe · 200000000', boundary = 'Wraparound · 2147483647';
const gauge = (timestamp, value) => ({timestamp, value, type: 'gauge'});
const limits = [
  {metric: 'freeze', label: 'Freeze', line_style: 'solid', color_hex: '#AB6800'},
  {metric: 'failsafe', label: 'Failsafe'},
  {value: 2147483647, label: 'Wraparound'},
];

async function open(t, fields, members = () => [['db', 100000000], ['other', 25000000]]) {
  const reads = [];
  const settings = {
    freeze: [gauge('2025-12-31T22:00:00Z', 200000000), gauge(times[2], 400000000)],
    failsafe: [gauge(times[4], 200000000)],
  };
  const origin = await launch(t, [{name: 'Ages', unit: 'XIDs', thresholds: limits, ...fields}], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const q = url.searchParams, start = q.get('from'), end = q.get('to');
    reads.push({path: url.pathname, start, end, source: q.get('source')});
    const low = Date.parse(start), high = Date.parse(end);
    const stamps = times.filter(at => Date.parse(at) >= low && Date.parse(at) <= high);
    let data;
    if (url.pathname === '/api/v1/dynamic/snapshots') {
      data = {family: 'ages', snapshots: stamps.map(at => snapshot(at, members(at)))};
    } else if (url.pathname === '/api/v1/metrics/db/data') {
      data = stamps.map(timestamp => ({timestamp, value: 100000000}));
    } else {
      const records = settings[/^\/api\/v1\/metrics\/(freeze|failsafe)\/history$/.exec(url.pathname)?.[1]];
      if (!records) return res.writeHead(404).end();
      const at = bound => records.findLast(p => Date.parse(p.timestamp) <= bound) ?? null;
      data = {at_start: at(low), at_end: at(high), next: '',
        records: records.filter(p => Date.parse(p.timestamp) > low && Date.parse(p.timestamp) <= high).reverse()};
    }
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const page = await browser.newPage({viewport: {width: 1280, height: 850}, hasTouch: true});
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  page.setDefaultTimeout(5000);
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
    assert.ok(reads.every(r => r.source === fixtureSource.source_id), 'every read is source-bound');
  });
  await page.goto(origin + '/agents/default/?' + new URLSearchParams({from, to, refresh: 'off'}));
  assert.equal(reads.length, 0, 'closed panels do not read settings');
  await showGraphs(page);
  return {page, reads, settings};
}

const lines = page => page.locator('svg.chart .threshold-line');
const captions = page => lines(page).evaluateAll(nodes => nodes.map(node => node.dataset.thresholdCaption));
const position = (page, index, fraction) => lines(page).nth(index).evaluate((line, fraction) => {
  const {plotLeft, plotRight} = line.ownerSVGElement.dataset;
  const x = Number(plotLeft) + fraction * (plotRight - plotLeft);
  return new DOMPoint(x, line.y1.baseVal.value).matrixTransform(line.getScreenCTM()).toJSON();
}, fraction);

async function redraw(page, change) {
  const previous = await page.locator('svg.chart').elementHandle();
  await change();
  await previous.waitForElementState('hidden');
  await page.locator('svg.chart').waitFor();
}

for (const fields of [{metric: 'db'}, {family: 'ages', chart: 'line'}]) {
  test((fields.family || fields.metric) + ' steps follow the selected time on zoom, Reset, refresh and standalone', async t => {
    const {page, reads, settings} = await open(t, fields);
    const chart = page.locator('svg.chart');
    assert.deepEqual(await captions(page), [early, late, optional, boundary]);
    assert.equal(await page.locator('.legend-chip').count(), fields.family ? 2 : 1);
    assert.equal(await page.locator('.unit-plot .chart-unit').innerText(), 'XIDs');
    const details = page.locator('.threshold-details');
    const first = await position(page, 0, 0.25);
    await page.mouse.move(first.x, first.y);
    assert.equal(await details.innerText(), early);
    const gap = await position(page, 0, 0.7);
    await page.mouse.move(gap.x, gap.y);
    assert.equal(await details.isVisible(), false, 'no reading extends into the gap at this level');
    await page.touchscreen.tap(first.x, first.y);
    assert.equal(await details.innerText(), early, 'a later setting at the same height is absent on touch');
    await page.touchscreen.tap(1, 1);
    await lines(page).nth(1).focus();
    assert.equal(await details.innerText(), late);
    await page.keyboard.press('Escape');
    assert.equal(await details.isVisible(), false);

    const before = reads.length;
    await redraw(page, () => dragChart(page, chart, 0.6, 0.77));
    assert.deepEqual(await captions(page), [late, boundary], 'sparse opening spans the zoom');
    const zoomReads = reads.slice(before);
    assert.equal(zoomReads.length, 3);
    const lower = await chart.getAttribute('data-from'), upper = await chart.getAttribute('data-to');
    assert.ok(zoomReads.every(r => r.start === lower && r.end === upper), 'all sources use the exact zoom');
    const link = await page.locator('.chart-open').evaluate(a => a.href);
    await redraw(page, () => page.locator('#dashboard-reset').click());
    assert.deepEqual(await captions(page), [early, late, optional, boundary]);
    settings.failsafe = [];
    await redraw(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
    assert.deepEqual(await captions(page), [early, late, boundary], 'stale spans are discarded');
    await page.goto(link);
    assert.deepEqual(await captions(page), [late, boundary]);
    await redraw(page, () => page.locator('.zoom-reset').click());
    await page.setViewportSize({width: 680, height: 720});
    assert.deepEqual(await captions(page), [early, late, boundary]);
    const changed = await position(page, 1, 0.75);
    await page.mouse.move(changed.x, changed.y);
    assert.equal(await details.innerText(), late);
  });
}

test('integer pointer and touch coordinates reach a setting first recorded at the right edge', async t => {
  const {page, settings} = await open(t, {metric: 'db'});
  settings.freeze = [gauge(to, 400000000)];
  settings.failsafe = [gauge(from, 100000000), gauge(to, 200000000)];
  await redraw(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  const details = page.locator('.threshold-details');
  const endpoint = await position(page, 0, 1);
  // Place the right edge between CSS pixels even on an integer-width layout.
  await page.locator('svg.chart').evaluate((svg, x) => {
    svg.style.transform = 'translateX(' + (Math.floor(x) + 0.75 - x) + 'px)';
  }, endpoint.x);
  const edge = await position(page, 0, 1);
  const x = Math.round(edge.x), y = Math.round(edge.y);
  assert.ok(x > edge.x, 'the nearest integer pixel falls just beyond the mark');
  await page.mouse.move(x, y);
  assert.equal(await details.isVisible(), true, 'hover reaches the terminal reading');
  assert.equal(await details.innerText(), late);
  await page.mouse.move(x - 5, y);
  assert.equal(await details.isVisible(), false, 'there is no opening value');
  const old = await position(page, 1, 1);
  await page.mouse.move(x, Math.round(old.y));
  assert.equal(await details.isVisible(), false, 'the earlier span excludes the change instant');
  const changed = await position(page, 2, 1);
  await page.touchscreen.tap(x, Math.round(changed.y));
  assert.equal(await details.isVisible(), true, 'touch reaches the changed value');
  assert.equal(await details.innerText(), optional);
  await page.touchscreen.tap(1, 1);
  await lines(page).first().focus();
  assert.equal(await details.innerText(), late);
});

test('smoothed area rescaling moves both ends of a step with the ticks', async t => {
  const {page} = await open(t, {family: 'ages', chart: 'stacked_area', smoothing_px: 1000,
    thresholds: limits.slice(0, 2)}, at =>
    at === times[2] ? [['db', 1000000], ['other', 799000000]] : [['db', 800000000]]);
  const axis = await page.locator('svg.chart').evaluate(svg => {
    const high = Number(Array.from(svg.querySelectorAll('.label-y')).at(-1).dataset.value);
    const heights = Array.from(svg.querySelectorAll('.threshold-line'), line => line.y1.baseVal.value);
    const step = svg.querySelector('.threshold-step');
    return {high, heights, ends: [step.y1.baseVal.value, step.y2.baseVal.value]};
  });
  assert.ok(axis.high > 1000000000, 'the changing stack expands the axis');
  const expected = [200000000, 400000000, 200000000].map(value => 230 - value / axis.high * 216);
  assert.ok(axis.heights.every((value, i) => Math.abs(value - expected[i]) < 0.01));
  assert.deepEqual(axis.ends, axis.heights.slice(0, 2));
});

test('losing a setting on refresh dismisses its inspection without jumping to the next line', async t => {
  const {page, settings} = await open(t, {metric: 'db'});
  const refresh = () => redraw(page, () => page.locator('.panel-body').evaluate(body => window.htmx.trigger(body, 'refreshTick')));
  const details = page.locator('.threshold-details');
  const saved = settings.failsafe;
  for (const mode of ['keyboard', 'touch']) {
    settings.failsafe = saved;
    await refresh();
    if (mode === 'keyboard') await lines(page).nth(2).focus();
    else {
      const point = await position(page, 2, 0.9);
      await page.touchscreen.tap(point.x, point.y);
    }
    assert.equal(await details.innerText(), optional);
    settings.failsafe = [];
    await refresh();
    assert.equal(await details.isVisible(), false, mode + ' must not jump to the wraparound boundary');
  }
});
