const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs} = require('./dashboard_fixture.cjs');
const {family, from, launch, sample, snapshot, times, view} = require('./dynamic_fixture.cjs');

const graphsYAML = `graphs:
  - name: Default columns
    metric: [total, {name: balance, color_hex: "#264CC7"}]
    column_chart: true
  - name: Opaque columns
    metric: [total, {name: balance, color_hex: "#264CC7"}]
    column_chart: true
    transparency: 100
  - name: Stack
    metric: [we.CPU, we.IO, we.Lock]
    column_chart: true
    transparency: 50
  - name: Area
    family: wait_activity
    transparency: 0
  - name: Half-opacity area
    family: wait_activity
    transparency: 50
  - name: Named area
    metric: [we.CPU, we.IO, we.Lock]
    chart: stacked_area
    transparency: 50
  - name: Dynamic columns
    family: wait_activity
    column_chart: true
    transparency: 0
  - name: Lines
    metric: [total, balance]
    transparency: 50
  - name: Opaque line
    metric: total
    transparency: 100
  - name: Family lines
    family: wait_activity
    chart: line
    transparency: 50
`;

let browser, fixture;

before(async t => {
  fixture = await launch(t, family, {graphsYAML, namedStack: true});
  // The last positive layer tapers over a subpixel span.
  const beforeZero = new Date(Date.parse(times[4]) - 2).toISOString();
  fixture.useSnapshots([...sample.slice(0, 4), snapshot(beforeZero, []),
    snapshot(times[4], [['CPU', 0], ['IO', 1]])]);
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });

async function open(t) {
  const context = await browser.newContext({viewport: {width: 1280, height: 920}});
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  assert.ok((await page.goto(fixture.origin + view)).ok());
  await showGraphs(page);
  return page;
}

const panel = (page, name) => page.locator(`.panel[data-panel="${name}"]`);
const chart = graph => graph.locator('svg.chart');
const at = index => `[data-time="${times[index].replace('.000Z', 'Z')}"]`;
const hit = (graph, index, series) => chart(graph).locator(`.hit${at(index)}[data-series="${series}"]`);

function paint(marks, kind) {
  return marks.evaluateAll((nodes, kind) => nodes.map(node => {
    const style = getComputedStyle(node);
    return [style[kind], Number(style.opacity) * Number(style[kind + 'Opacity'])];
  }), kind);
}

async function drag(page, plot, start, end) {
  await plot.scrollIntoViewIfNeeded();
  const locations = await plot.evaluate((svg, fractions) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const surface = (window.YamaChartLayout?.surface(svg) ?? svg).getScreenCTM();
    return fractions.map(fraction => new DOMPoint(Number(plotLeft) + (plotRight - plotLeft) * fraction,
      (Number(plotTop) + Number(plotBottom)) / 2).matrixTransform(surface).toJSON());
  }, [start, end]);
  await page.mouse.move(locations[0].x, locations[0].y);
  await page.mouse.down();
  await page.mouse.move(locations[1].x, locations[1].y, {steps: 4});
  await page.mouse.up();
}

test('adjacent columns keep their colors and honor graph opacity during inspection', {timeout: 15000}, async t => {
  const page = await open(t);
  const colors = ['rgb(217, 125, 69)', 'rgb(38, 76, 199)'];
  for (const [name, idle] of [['Default columns', 0.7], ['Opaque columns', 1]]) {
    const graph = panel(page, name);
    const column = chart(graph).locator(`.chart-column${at(0)}`);
    const bars = column.locator('.metric-bar');
    assert.deepEqual(await paint(bars, 'fill'), colors.map(color => [color, idle]), name + ' at rest');
    await hit(graph, 0, 'balance').hover();
    assert.equal(await column.getAttribute('data-inspected'), '');
    assert.deepEqual(await paint(bars, 'fill'), colors.map(color => [color, 1]), name + ' during inspection');
  }
});

test('named stacked columns keep half opacity through hover and local zoom', {timeout: 15000}, async t => {
  const page = await open(t);
  const graph = panel(page, 'Stack');
  const column = chart(graph).locator(`.stack-column${at(0)}`);
  const bars = column.locator('.stack-bar');
  const check = async message => {
    assert.deepEqual((await paint(bars, 'fill')).map(([, alpha]) => alpha), [0.5, 0.5, 0.5], message);
  };
  await check('initial stack');
  await hit(graph, 0, 'we.Lock').hover();
  assert.equal(await column.getAttribute('data-inspected'), '');
  await check('inspected stack');
  const requests = fixture.requests.length;
  await drag(page, chart(graph), 0.08, 0.92);
  assert.notEqual(await chart(graph).getAttribute('data-from'), from);
  assert.equal(fixture.requests.length, requests, 'zoom reuses the samples');
  await hit(graph, 0, 'we.Lock').hover();
  assert.equal(await column.getAttribute('data-inspected'), '');
  await check('inspected stack after zoom');
});

test('dynamic stack paint respects graph opacity and leaves recorded zero inspectable', {timeout: 15000}, async t => {
  const page = await open(t);
  const area = panel(page, 'Area');
  const columns = panel(page, 'Dynamic columns');
  const halfOpacity = await paint(chart(panel(page, 'Half-opacity area')).locator('path.stack-layer'), 'fill');
  assert.ok(halfOpacity.length && halfOpacity.every(([, alpha]) => alpha === 0.5), JSON.stringify(halfOpacity));
  async function invisible(marks, kind) {
    const values = await paint(marks, kind);
    assert.ok(values.length, `expected painted ${kind} marks`);
    assert.ok(values.every(([, alpha]) => alpha === 0), JSON.stringify(values));
  }
  async function inspectZero(graph) {
    await hit(graph, 4, 'CPU').hover();
    const crosshair = chart(graph).locator('.crosshair');
    assert.equal(await crosshair.getAttribute('visibility'), 'visible');
    assert.equal((await paint(crosshair, 'stroke'))[0][1], 1);
    const tooltip = graph.locator('.chart-tooltip');
    assert.ok(await tooltip.isVisible());
    assert.deepEqual(await tooltip.locator('.reading-row').allTextContents(), ['CPU · 0', 'IO · 1']);
  }
  await inspectZero(area);
  await invisible(chart(area).locator('.stack-layer'), 'fill');
  assert.equal(await chart(area).locator('.stack-mark, .stack-zero').count(), 0);
  await inspectZero(columns);
  const segments = chart(columns).locator(`.stack-column${at(0)} .stack-bar`);
  await invisible(segments, 'fill');
  await hit(columns, 0, 'Lock').hover();
  assert.equal(await chart(columns).locator(`.stack-column${at(0)}`).getAttribute('data-inspected'), '');
  await invisible(segments, 'fill');

  const requests = fixture.requests.length;
  await columns.locator('.legend-toggle').click();
  await columns.locator('button[data-series="CPU"]').press('Enter');
  assert.equal(fixture.requests.length, requests, 'selection reuses the snapshots');
  assert.deepEqual(await chart(columns).locator('.stack-bar').evaluateAll(bars =>
    [...new Set(bars.map(bar => bar.dataset.series))]), ['CPU']);
  await invisible(segments, 'fill');
  await hit(columns, 4, 'CPU').hover();
  assert.equal(await columns.locator('.chart-tooltip .reading').innerText(), 'CPU · 0');
});

test('partial and zero opacity on areas survive local zoom without sample decorations', async t => {
  const page = await open(t);
  const named = panel(page, 'Named area');
  const check = async () => {
    for (const [name, opacity] of [['Area', 0], ['Half-opacity area', 0.5], ['Named area', 0.5]]) {
      const graph = panel(page, name);
      await hit(graph, 0, name === 'Named area' ? 'we.IO' : 'IO').hover();
      const colors = await paint(chart(graph).locator('path.stack-layer'), 'fill');
      assert.ok(colors.length && colors.every(([, alpha]) => alpha === opacity), name);
      assert.equal(await chart(graph).locator('.stack-mark, .stack-zero').count(), 0);
    }
  };
  await check();
  const requests = fixture.requests.length;
  await drag(page, chart(named), 0.08, 0.92);
  await check();
  assert.equal(fixture.requests.length, requests);
});

function gradientPaint(plot) {
  return plot.locator('path.area').evaluateAll(areas => areas.map(area => {
    const style = getComputedStyle(area);
    const reference = style.fill.match(/^url\("?(.*?)"?\)$/)?.[1];
    if (!reference) return [];
    const id = new URL(reference, document.baseURI).hash.slice(1);
    const stops = document.getElementById(id).querySelectorAll('stop');
    const opacity = Number(style.opacity) * Number(style.fillOpacity);
    return Array.from(stops, stop => opacity * Number(getComputedStyle(stop).stopOpacity));
  }));
}

test('family line gradients match named lines through local redraws', {timeout: 15000}, async t => {
  const page = await open(t);
  const lines = panel(page, 'Family lines');
  const plot = chart(lines);
  const check = async (chartPlot, runs, peak) => {
    assert.equal(await chartPlot.locator('path.line').count(), runs);
    assert.deepEqual(await gradientPaint(chartPlot), Array.from({length: runs}, () => [peak, 0]));
  };
  await check(plot, 6, 0.045);
  const requests = () => fixture.requests.filter(request => request.kind === 'dynamic').length;
  const before = requests();
  await drag(page, plot, 0.08, 0.92);
  assert.equal(requests(), before, 'complete raw history should zoom without a request');
  await check(plot, 6, 0.045);

  await lines.locator('.legend-toggle').click();
  await lines.locator('button[data-series="CPU"]').press('Enter');
  assert.equal(requests(), before, 'legend isolation should reuse verified history');
  await check(plot, 2, 0.09);

  const opened = page.context().waitForEvent('page');
  await lines.locator('.chart-open').click();
  const focused = await opened;
  await focused.waitForLoadState();
  await check(chart(panel(focused, 'Family lines')), 2, 0.09);
});

test('line gradients stay light through selection, local zoom and standalone body refresh', {timeout: 15000}, async t => {
  const page = await open(t);
  const lines = panel(page, 'Lines');
  const plot = chart(lines);
  async function check(graph, stroke, gradients) {
    assert.deepEqual((await paint(chart(graph).locator('path.line'), 'stroke')).map(([, alpha]) => alpha), stroke);
    assert.deepEqual(await gradientPaint(chart(graph)), gradients);
  }
  await check(lines, [0.5, 0.5], [[0.045, 0], [0.045, 0]]);
  await check(panel(page, 'Opaque line'), [1], [[0.18, 0]]);
  const beforeSelection = await plot.elementHandle();
  const selection = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/panels/Lines' && response.request().headers()['hx-request'] === 'true');
  await lines.locator('.legend-toggle').click();
  await lines.locator('button[data-series="total"]').press('Enter');
  assert.ok((await selection).ok());
  await beforeSelection.waitForElementState('hidden');
  await check(lines, [0.5], [[0.09, 0]]);

  const previousFrom = await plot.getAttribute('data-from');
  const previousTo = await plot.getAttribute('data-to');
  const requests = fixture.requests.length;
  await drag(page, plot, 0.08, 0.92);
  assert.notEqual(await plot.getAttribute('data-from'), previousFrom);
  assert.notEqual(await plot.getAttribute('data-to'), previousTo);
  assert.equal(fixture.requests.length, requests, 'line zoom reuses the samples');
  await check(lines, [0.5], [[0.09, 0]]);

  const opened = page.context().waitForEvent('page');
  await lines.locator('.chart-open').click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.equal(new URL(focused.url()).pathname, '/agents/default/chart');
  const graph = panel(focused, 'Lines');
  await check(graph, [0.5], [[0.09, 0]]);
  const originalBody = await chart(graph).elementHandle();
  const reply = focused.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/chart' && response.request().headers()['hx-request'] === 'true');
  await focused.getByRole('button', {name: 'Refresh', exact: true}).click();
  assert.ok((await reply).ok());
  await originalBody.waitForElementState('hidden');
  await check(graph, [0.5], [[0.09, 0]]);
});
