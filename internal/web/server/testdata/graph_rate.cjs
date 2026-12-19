const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, isBrowserTabIcon} = require('./dashboard_fixture.cjs');
const {family, from, launch, second, snapshot} = require('./dynamic_fixture.cjs');

let browser;
before(async () => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });

const stamp = second => new Date(Date.parse(from) + second * 1000).toISOString().replace('.000Z', 'Z');
const sample = [
  [0, 1000, 99], [5, 1050, 104], [10, 1150, 104], [20, 1200, 124],
  [25, 1200, 134], [30, 15, 139], [35, 65, 144],
];
const commits = 'we.CPU';
const rollbacks = 'we.IO';

async function open(t, {columns = false, area = false, multiple = columns, end = 40, dense = false, samples = sample} = {}) {
  const graphsYAML = [
    'graphs:',
    '  - name: Rate',
    '    metric: ' + (multiple ? '[we.CPU, we.IO]' : commits),
    '    rate: true',
    area ? '    chart: stacked_area' : '    column_chart: ' + columns,
    '    thresholds: [{value: 15, label: Limit}]',
  ].join('\n');
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  fixture.useSnapshots(dense
    ? Array.from({length: 3005}, (_, i) => snapshot(stamp(i), [['CPU', 2 * Math.floor(i / 2)]]))
    : samples.map(([at, c, r]) => snapshot(stamp(at), [['CPU', c], ['IO', r]].filter(([, value]) => value != null))));
  const context = await browser.newContext({timezoneId: 'Europe/Moscow', viewport: {width: 960, height: 860}});
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, []);
  });
  const query = new URLSearchParams({from, to: stamp(end), refresh: 'off'});
  if (columns) query.set('panel', 'Rate');
  assert.ok((await page.goto(fixture.origin + (columns ? '/agents/default/chart?' : '/agents/default/?') + query)).ok());
  if (!columns) await showGraphs(page);
  const panel = page.locator('[data-panel="Rate"]');
  return {fixture, page, panel, svg: panel.locator('svg.chart')};
}

async function drag(page, svg, start, end) {
  await svg.scrollIntoViewIfNeeded();
  const points = await svg.evaluate((chart, fractions) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = chart.dataset;
    const matrix = (window.YamaChartLayout?.surface(chart) ?? chart).getScreenCTM();
    return fractions.map(fraction => new DOMPoint(Number(plotLeft) + fraction * (plotRight - plotLeft),
      (Number(plotTop) + Number(plotBottom)) / 2).matrixTransform(matrix).toJSON());
  }, [start, end]);
  await page.mouse.move(points[0].x, points[0].y);
  await page.mouse.down();
  await page.mouse.move(points[1].x, points[1].y, {steps: 4});
  await page.mouse.up();
}

async function plotted(panel) {
  return panel.locator('rect.hit').evaluateAll(hits => hits.map(({dataset}) =>
    [dataset.time, dataset.series, Number(dataset.value)]).sort());
}

function rateRows(panel) {
  return panel.locator('.legend-chip > button').evaluateAll(rows => rows.map(row =>
    Array.from(row.children, cell => cell.textContent)));
}

async function zoomWithoutRequest(page, svg, fixture, start, end) {
  const requests = fixture.requests.length;
  const updated = await svg.getAttribute('data-from');
  const traffic = [];
  const observe = request => {
    if (!isBrowserTabIcon(request, fixture.origin)) traffic.push(request.url());
  };
  page.on('request', observe);
  try {
    await drag(page, svg, start, end);
    await page.waitForFunction(previous => document.querySelector('svg.chart')?.dataset.from !== previous, updated);
    assert.deepEqual(traffic, []);
    assert.equal(fixture.requests.length, requests);
  } finally {
    page.off('request', observe);
  }
}

test('a local rate zoom matches a fetched view and retains the reset gap', async t => {
  const {fixture, page, panel, svg} = await open(t);
  assert.deepEqual(await plotted(panel), [[5, 10], [10, 20], [20, 5], [25, 0], [35, 10]]
    .map(([at, rate]) => [stamp(at), commits, rate]));
  assert.equal(await svg.locator('.line').count(), 2);
  await zoomWithoutRequest(page, svg, fixture, 0.11, 0.91);
  const expected = [[10, 20], [20, 5], [25, 0], [35, 10]].map(([at, rate]) => [stamp(at), commits, rate]);
  assert.deepEqual(await plotted(panel), expected);
  assert.equal(await svg.locator('.line').count(), 2);
  assert.equal(await svg.locator('.area').count(), 2);
  assert.equal(await panel.locator('.legend-mean').textContent(), '8.75/s');
  assert.equal(await panel.locator('.threshold-line').getAttribute('data-threshold-caption'), 'Limit · 15/s');
  const zoomedURL = page.url();
  await panel.locator('rect.hit[data-time="' + stamp(25) + '"]').hover();
  assert.equal(await panel.locator('.chart-tooltip .reading-row').textContent(), 'we.CPU · 0.00/s');
  assert.equal(await panel.locator('.legend-name').textContent(), 'we.CPU');

  // This second drag selects only the reading at second 20.
  await zoomWithoutRequest(page, svg, fixture, 0.43, 0.56);
  assert.equal(await svg.count(), 0);
  assert.match(await panel.locator('.state.nodata').textContent(), /No data/);
  assert.ok((await page.goto(zoomedURL)).ok());
  await showGraphs(page);
  assert.deepEqual(await plotted(panel), expected);
  assert.equal(await svg.locator('.line').count(), 2);
});

test('named rate lines show independent range statistics on local zoom and fetch', async t => {
  const {fixture, page, panel, svg} = await open(t, {multiple: true});
  await panel.locator('.legend-toggle').click();
  const initialRows = await rateRows(panel);
  await zoomWithoutRequest(page, svg, fixture, 0.16, 0.91);
  const localRows = await rateRows(panel);
  assert.ok((await page.reload()).ok());
  await showGraphs(page);
  const fetchedRows = await rateRows(panel);
  assert.deepEqual(localRows, [
    ['CPU', '10.00/s', '0.00/s', '10.00/s', '5.00/s'],
    ['IO', '1.00/s', '1.00/s', '2.00/s', '1.50/s'],
  ], 'local zoom excludes the earlier 20/s peak');
  assert.deepEqual(fetchedRows, localRows, 'fetched bounds produce the same per-series statistics');
  assert.deepEqual(initialRows, [
    ['CPU', '10.00/s', '0.00/s', '20.00/s', '9.00/s'],
    ['IO', '1.00/s', '0.00/s', '2.00/s', '1.17/s'],
  ]);
});

test('a local stacked rate zoom omits only the reset series at the ending sample', async t => {
  const {fixture, page, panel, svg} = await open(t, {columns: true});
  await zoomWithoutRequest(page, svg, fixture, 0.11, 0.81);
  const expected = [
    [stamp(10), commits, 20], [stamp(10), rollbacks, 0],
    [stamp(20), commits, 5], [stamp(20), rollbacks, 2],
    [stamp(25), commits, 0], [stamp(25), rollbacks, 2],
    [stamp(30), rollbacks, 1],
  ];
  assert.deepEqual(await plotted(panel), expected);
  const rows = [
    ['CPU', '—', '0.00/s', '20.00/s', '8.33/s'],
    ['IO', '1.00/s', '0.00/s', '2.00/s', '1.25/s'],
  ];
  assert.deepEqual(await rateRows(panel), rows);
  await page.reload();
  assert.deepEqual(await plotted(panel), expected);
  assert.deepEqual(await rateRows(panel), rows);
});

test('a named rate area breaks only when the reset series contributes at both ends', async t => {
  const samples = [[2, 100, 0], [5, 124, 3], [10, 164, 8], [15, 4, null],
    [20, 44, 18], [25, 84, 23], [30, 5, null], [35, null, 33]];
  const {fixture, page, panel, svg} = await open(t, {area: true, multiple: true, samples});
  const check = async () => {
    const paths = await svg.locator('path.stack-layer').evaluateAll(layers =>
      layers.map(layer => [layer.dataset.series, layer.getAttribute('d')]));
    assert.deepEqual(paths.map(([key]) => key), [commits, commits, rollbacks, rollbacks]);
    assert.deepEqual(await plotted(panel), [
      ...[5, 10, 20, 25].flatMap(i => [[stamp(i), commits, 8], [stamp(i), rollbacks, 1]]),
      [stamp(35), rollbacks, 1],
    ]);
    const xs = await svg.locator('.hit[data-series="we.IO"]').evaluateAll(nodes => nodes.map(n => n.dataset.x));
    const edges = path => path.slice(2, -2).split(' L ').map(pair => pair.split(' ')[0]);
    assert.deepEqual(edges(paths[2][1]), [xs[0], xs[1], xs[1], xs[0]]);
    assert.deepEqual(edges(paths[3][1]), [xs[2], xs[3], xs[4], xs[4], xs[3], xs[2]]);
    assert.equal(await svg.locator('.threshold-line').getAttribute('data-threshold-caption'), 'Limit · 15/s');
    await svg.locator(`.hit[data-time="${stamp(20)}"][data-series="we.CPU"]`).hover();
    assert.deepEqual(await panel.locator('.reading-row').allTextContents(), ['CPU · 8.00/s', 'IO · 1.00/s']);
    assert.deepEqual(await rateRows(panel), [
      ['CPU', '—', '8.00/s', '8.00/s', '8.00/s'],
      ['IO', '1.00/s', '1.00/s', '1.00/s', '1.00/s'],
    ]);
    return paths;
  };
  await check();
  await zoomWithoutRequest(page, svg, fixture, 0.03, 0.94);
  const local = await check();
  await page.reload();
  await showGraphs(page);
  assert.deepEqual(await check(), local);
});

test('area smoothing uses valid rates and respects a reset through local and fetched redraws', async t => {
  const samples = [[880, 10], [885, 30], [890, 70], [895, 5], [900, 105], [905, 205]];
  const {fixture, page, panel, svg} = await open(t, {area: true, end: 1800, samples});
  const check = async () => {
    const after = svg.locator(`.hit[data-time="${stamp(900)}"]`);
    await after.hover();
    assert.equal(await panel.locator('.reading-row').textContent(), 'we.CPU · 20.00/s (20.00/s)');
    assert.equal(await after.getAttribute('aria-label'), 'we.CPU ' + stamp(900) + ' 20.00/s (20.00/s)');
    assert.equal(await svg.locator('path.stack-layer').count(), 2);
    assert.equal(await panel.locator('.legend-min').textContent(), '4.00/s');
    assert.equal(await panel.locator('.threshold-line').getAttribute('data-threshold-caption'), 'Limit · 15/s');
    return svg.locator('path.stack-layer').evaluateAll(nodes => nodes.map(node => node.getAttribute('d')));
  };
  await check();
  await zoomWithoutRequest(page, svg, fixture, 0.2, 0.8);
  const local = await check();
  await page.reload();
  await showGraphs(page);
  assert.deepEqual(await check(), local);
});

test('fractional rates display two decimals on initial render, local zoom and refresh', async t => {
  const samples = [[0, 0, 0], [5, 0, 0], [10, 5.025, 0], [20, 35.01898685050719, 0]];
  const {fixture, page, panel, svg} = await open(t, {samples});
  const latest = panel.locator('rect.hit[data-time="' + stamp(20) + '"]');
  await panel.locator('.legend-toggle').click();
  const current = panel.locator('.legend-current');
  const assertLatest = async () => {
    assert.equal(await current.textContent(), '3.00/s');
    assert.ok(Number(await latest.getAttribute('data-value')) < 3);
    await latest.hover();
    assert.equal(await panel.locator('.chart-tooltip .reading-row').textContent(), commits + ' · 3.00/s');
  };
  await assertLatest();

  await zoomWithoutRequest(page, svg, fixture, 0.11, 0.8);
  assert.equal(await panel.locator('.legend-min').textContent(), '1.01/s');
  assert.equal(await panel.locator('.legend-max').textContent(), '3.00/s');
  assert.equal(await panel.locator('.legend-mean').textContent(), '2.00/s');
  await assertLatest();

  const refreshed = page.waitForResponse(response => new URL(response.url()).pathname === '/agents/default/panels/Rate');
  await page.getByRole('button', {name: 'Refresh', exact: true}).click();
  assert.ok((await refreshed).ok());
  await assertLatest();
});

for (const mode of ['line', 'area']) {
  test(`a dense rate ${mode} fetches exact bounds and starts at the zoomed baseline`, t => checkDenseRate(t, mode === 'area'));
}

async function checkDenseRate(t, area) {
  const {fixture, page, panel, svg} = await open(t, {end: 3600, dense: true, multiple: true, area});
  assert.equal(await svg.getAttribute('data-resolution'), 'interval');
  if (area) assert.equal(await svg.locator('path.stack-layer').count(), 1);
  const interval = svg.locator(`rect.hit[data-series="we.CPU"][data-interval-start="${stamp(2)}"]`);
  assert.equal(await interval.getAttribute('data-value'), '1');
  assert.equal(await svg.locator('rect.hit[data-series="we.IO"]').count(), 0);
  // Neighboring subpixel intervals also have a mean of 1/s.
  await interval.hover({force: true});
  assert.equal(await panel.locator('.chart-tooltip .reading-row').textContent(),
    area ? 'CPU · mean 1.00/s (1.00/s)' : 'CPU · mean 1.00/s');
  assert.match(await interval.getAttribute('aria-label'), area
    ? /^CPU mean 1\.00\/s \(1\.00\/s\), .* UTC\+03:00 – .* UTC\+03:00$/
    : /^CPU mean 1, .* UTC\+03:00 – .* UTC\+03:00$/);
  const mark = fixture.requests.length;
  const response = page.waitForResponse(reply => new URL(reply.url()).pathname === '/agents/default/panels/Rate');
  await drag(page, svg, 0.1668, 0.2012);
  assert.ok((await response).ok());
  await panel.locator('svg.chart:not([data-resolution])').waitFor();
  const requested = new URL(page.url()).searchParams;
  const reads = fixture.requests.slice(mark).filter(request => request.kind === 'point');
  assert.equal(reads.length, 2);
  for (const read of reads) {
    assert.equal(read.from, requested.get('zoom.from'));
    assert.equal(read.to, requested.get('zoom.to'));
  }
  const firstRate = Math.ceil((Date.parse(reads[0].from) - Date.parse(from)) / 1000) + 1;
  assert.deepEqual((await plotted(panel)).slice(0, 2),
    [firstRate, firstRate + 1].map(i => [stamp(i), commits, i % 2 === 0 ? 2 : 0]));
  const sample = svg.locator(`rect.hit[data-series="we.CPU"][data-time="${stamp(firstRate)}"]`);
  await sample.hover();
  assert.match(await panel.locator('.chart-tooltip .reading-row').textContent(),
    area ? /^CPU · ([02]\.00\/s) \(\1\)$/ : /^CPU · [02]\.00\/s$/);
  assert.match(await sample.getAttribute('aria-label'), /^CPU /);
  if (area) {
    await zoomWithoutRequest(page, svg, fixture, 0.1, 0.9);
    assert.ok(await svg.locator('path.stack-layer').count());
    assert.equal(await svg.locator('.stack-zero, .stack-mark').count(), 0);
  }
}

test('a rate panel starts from a fresh baseline when the PostgreSQL source changes', async t => {
  const {fixture, page, panel, svg} = await open(t);
  fixture.useSource(second);
  fixture.useSnapshots([snapshot(stamp(35), [['CPU', 10_000]])]);
  await page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await page.waitForURL(url => url.searchParams.get('source') === second.source_id);
  await showGraphs(page);
  await panel.locator('.state.nodata').waitFor();
  assert.equal(await svg.count(), 0);
});
