const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs} = require('./dashboard_fixture.cjs');
const {family, from, launch, snapshot, times, to, view} = require('./dynamic_fixture.cjs');

const warningMarkup = 'Warning </script> <em>&</em>';
const configuredWarning = warningMarkup + '\0';
const warning = warningMarkup + '\uFFFD';
const coincident = 'Second limit ' + 'withoutBreaks'.repeat(14);
const crossingTime = '2026-01-01T00:37:00Z';
const graphsYAML = `graphs:
  - name: Limits
    metric: total
    thresholds:
      - {value: 80, label: ${JSON.stringify(configuredWarning)}, color_hex: "#DF9200", line_style: solid}
      - {value: 95}
      - {value: 80, label: '${coincident}'}
  - name: Adjacent
    metric: [total, balance]
    column_chart: true
    thresholds: [{value: -2.5}]
  - name: Single
    metric: total
    column_chart: true
    thresholds: [{value: -2.5}]
  - name: Named stack
    metric: [we.CPU, we.IO, we.Lock]
    column_chart: true
    thresholds: [{value: 80}]
  - name: Dynamic area
    family: wait_activity
    transparency: 0
    thresholds: [{value: -2.5, color_hex: "#654CDD"}, {value: 38}]
  - name: Dynamic columns
    family: wait_activity
    column_chart: true
    transparency: 0
    thresholds: [{value: -2.5, color_hex: "#654CDD"}, {value: 38}]
  - name: Ordinary
    metric: total
    thresholds: []
  - name: Long ticks
    metric: total
    thresholds: [{value: 1.0e+80}]
  - name: Long description
    metric: total
    thresholds: [{value: 80, label: '${'LongDescription'.repeat(100)}'}]
  - name: Tiny level
    family: wait_activity
    column_chart: true
    thresholds: [{value: 0.001}]
`;

let browser, fixture;
const observations = [
  snapshot(times[0], [['CPU', 60], ['IO', 31]]),
  snapshot(times[1], [['CPU', 20], ['IO', 16]]),
  snapshot(times[2], [['CPU', 20], ['IO', 22]]),
  snapshot(crossingTime, [['CPU', 60], ['IO', 20]]),
  snapshot(times[4], [['CPU', 0]]),
];

before(async t => {
  fixture = await launch(t, family, {graphsYAML, namedStack: true});
  fixture.useSnapshots(observations);
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });

const panel = (page, name) => page.locator(`.panel[data-panel="${name}"]`);
const chart = graph => graph.locator('svg.chart');

async function open(t, url = view, options) {
  const context = await browser.newContext({viewport: {width: 1280, height: 920}, ...options});
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  assert.ok((await page.goto(fixture.origin + url)).ok());
  if (url.startsWith('/agents/default/?')) await showGraphs(page);
  return page;
}

function standalone(name, lower = from, upper = to) {
  return '/agents/default/chart?' + new URLSearchParams({panel: name, from: lower, to: upper, refresh: 'off'});
}

async function drag(page, plot, start, end) {
  await plot.scrollIntoViewIfNeeded();
  const locations = await plot.evaluate((svg, fractions) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const matrix = (window.YamaChartLayout?.surface(svg) ?? svg).getScreenCTM();
    return fractions.map(fraction => new DOMPoint(Number(plotLeft) + (plotRight - plotLeft) * fraction,
      (Number(plotTop) + Number(plotBottom)) / 2).matrixTransform(matrix).toJSON());
  }, [start, end]);
  await page.mouse.move(locations[0].x, locations[0].y);
  await page.mouse.down();
  await page.mouse.move(locations[1].x, locations[1].y, {steps: 4});
  await page.mouse.up();
}

async function checkThresholds(graph, expected) {
  const geometry = await chart(graph).evaluate(svg => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const surface = window.YamaChartLayout?.surface(svg) ?? svg;
    const toScreen = (x, y, matrix) => new DOMPoint(x, y).matrixTransform(matrix);
    // Infer the scale from the actual axis tick labels and grid positions.
    const labels = [...svg.querySelectorAll('.label-y')];
    const ticks = [...svg.querySelectorAll('.grid')].slice(0, labels.length);
    const lineNumbers = ticks.map((tick, i) => [Number(labels[i].dataset.value), tick.y1.baseVal.value]);
    const [[min, yMin], [max, yMax]] = [lineNumbers[0], lineNumbers.at(-1)];
    return [...svg.querySelectorAll('g.threshold-lines > line.threshold-line')].map(line => {
      const x1 = line.x1.baseVal.value, x2 = line.x2.baseVal.value;
      const y1 = line.y1.baseVal.value, y2 = line.y2.baseVal.value;
      const matrix = line.getScreenCTM();
      const surfaceMatrix = surface.getScreenCTM();
      const style = getComputedStyle(line);
      return {x1, x2, y1, y2, left: Number(plotLeft), right: Number(plotRight),
        top: Number(plotTop), bottom: Number(plotBottom), min, max, yMin, yMax,
        screenLeft: toScreen(x1, y1, matrix).x, screenRight: toScreen(x2, y2, matrix).x,
        screenY: toScreen(x1, y1, matrix).y, transformedY: toScreen(x1, y1, surfaceMatrix).y,
        transformedLeft: toScreen(Number(plotLeft), y1, surfaceMatrix).x,
        transformedRight: toScreen(Number(plotRight), y1, surfaceMatrix).x,
        caption: line.dataset.thresholdCaption, accessibleName: line.getAttribute('aria-label'),
        tabIndex: line.tabIndex, pointerEvents: style.pointerEvents,
        stroke: style.stroke, alpha: Number(style.strokeOpacity) * Number(style.opacity),
        dash: style.strokeDasharray};
    });
  });
  assert.equal(geometry.length, expected.length, 'number of plotted thresholds');
  for (let i = 0; i < expected.length; i++) {
    const {value, caption = String(value), stroke = 'rgb(107, 114, 128)', dash = '7px, 5px'} = expected[i];
    const line = geometry[i];
    assert.equal(line.x1, line.left);
    assert.equal(line.x2, line.right);
    assert.equal(line.y1, line.y2);
    assert.ok(line.y1 >= line.top && line.y1 <= line.bottom, value + ' lies inside the plot');
    assert.ok(value >= line.min && value <= line.max, value + ' lies inside the tick bounds');
    const expectedY = line.yMin + (value - line.min) / (line.max - line.min) * (line.yMax - line.yMin);
    assert.ok(Math.abs(line.y1 - expectedY) <= 0.6, `level ${value} projects to ${expectedY}, got ${line.y1}`);
    assert.ok(Math.abs(line.screenLeft - line.transformedLeft) < 0.1);
    assert.ok(Math.abs(line.screenRight - line.transformedRight) < 0.1);
    assert.ok(Math.abs(line.screenY - line.transformedY) < 0.1);
    assert.deepEqual([line.caption, line.accessibleName, line.tabIndex, line.pointerEvents],
      [caption, caption, 0, 'none']);
    assert.deepEqual([line.stroke, line.alpha, line.dash], [stroke, 1, dash]);
  }
}

const limits = [{value: 80, caption: warning + ' · 80', stroke: 'rgb(223, 146, 0)', dash: 'none'},
  {value: 95}, {value: 80, caption: coincident + ' · 80'}];
const dynamicLimits = [{value: -2.5, stroke: 'rgb(101, 76, 221)'}, {value: 38}];

test('thresholds at 80 and 95 survive a quiet local zoom and a fetched chart refresh', {timeout: 20000}, async t => {
  const page = await open(t);
  const graph = panel(page, 'Limits');
  const metadata = graph.locator(':scope > script.graph-thresholds[type="application/json"]');
  await checkThresholds(graph, limits);
  assert.equal(JSON.parse(await metadata.textContent())[0].label, configuredWarning);
  assert.equal(await panel(page, 'Ordinary').locator('.threshold-lines, .graph-thresholds').count(), 0);
  const stable = await metadata.elementHandle();
  const requestCount = fixture.requests.length;
  await drag(page, chart(graph), 0.25, 0.58);
  assert.notEqual(await chart(graph).getAttribute('data-from'), from);
  assert.equal(fixture.requests.length, requestCount, 'quiet zoom is rendered locally');
  assert.equal(await stable.evaluate(node => node.isConnected), true);
  assert.deepEqual(await graph.locator('.legend-current, .legend-min, .legend-max, .legend-mean').allTextContents(),
    ['42', '36', '42', '39.00']);
  await checkThresholds(graph, limits);

  const initial = await chart(graph).elementHandle();
  const refreshed = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/panels/Limits' && response.request().headers()['hx-request'] === 'true');
  await page.getByRole('button', {name: 'Refresh', exact: true}).click();
  assert.ok((await refreshed).ok());
  await initial.waitForElementState('hidden');
  await checkThresholds(graph, limits);

  const opened = page.context().waitForEvent('page');
  await graph.locator('.chart-open').click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.equal(new URL(focused.url()).pathname, '/agents/default/chart');
  const standalonePanel = panel(focused, 'Limits');
  await checkThresholds(standalonePanel, limits);
  const original = await chart(standalonePanel).elementHandle();
  const reply = focused.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/chart' && response.request().headers()['hx-request'] === 'true');
  await focused.getByRole('button', {name: 'Refresh', exact: true}).click();
  assert.ok((await reply).ok());
  await original.waitForElementState('hidden');
  await focused.setViewportSize({width: 820, height: 700});
  await checkThresholds(standalonePanel, limits);
});

test('column charts preserve zero baselines and stack totals with thresholds', {timeout: 20000}, async t => {
  const page = await open(t);
  for (const name of ['Adjacent', 'Single']) {
    const graph = panel(page, name);
    await checkThresholds(graph, [{value: -2.5}]);
    const [threshold, baseline] = await chart(graph).evaluate(svg => {
      const firstBar = svg.querySelector('.metric-bar[data-series="total"]');
      return [svg.querySelector('.threshold-line').y1.baseVal.value,
        firstBar.y.baseVal.value + firstBar.height.baseVal.value];
    });
    assert.ok(threshold > baseline, 'negative threshold is below the measured column baseline');
    const requestCount = fixture.requests.length;
    await drag(page, chart(graph), 0.08, 0.92);
    assert.notEqual(await chart(graph).getAttribute('data-from'), from);
    assert.equal(fixture.requests.length, requestCount, 'column zoom is rendered locally');
    await checkThresholds(graph, [{value: -2.5}]);
  }

  const named = panel(page, 'Named stack');
  await checkThresholds(named, [{value: 80}]);
  const requestCount = fixture.requests.length;
  await drag(page, chart(named), 0.08, 0.92);
  assert.notEqual(await chart(named).getAttribute('data-from'), from);
  assert.equal(fixture.requests.length, requestCount, 'named stack zoom is rendered locally');
  await checkThresholds(named, [{value: 80}]);
});

test('transparent dynamic area and columns preserve threshold paint after local selection', {timeout: 20000}, async t => {
  const dashboard = await open(t);
  const focused = await open(t, standalone('Dynamic columns'));
  for (const [page, name, layer] of [[dashboard, 'Dynamic area', '.stack-layer'], [focused, 'Dynamic columns', '.stack-bar']]) {
    const graph = panel(page, name);
    await checkThresholds(graph, dynamicLimits);
    const requestCount = fixture.requests.length;
    if (page === dashboard) await graph.locator('.legend-toggle').click();
    await graph.locator('button[data-series="CPU"]').press('Enter');
    assert.equal(fixture.requests.length, requestCount, 'selection is rendered locally');
    assert.deepEqual(await chart(graph).locator(layer).evaluateAll(nodes =>
      [...new Set(nodes.map(node => [node.dataset.series, getComputedStyle(node).fillOpacity].join(':')))]),
    ['CPU:0']);
    await checkThresholds(graph, dynamicLimits);
  }
});

test('recorded zeros keep a threshold plot and an empty window keeps the no-data message', {timeout: 15000}, async t => {
  const zero = await open(t, standalone('Limits', '2026-01-01T00:49:00Z', '2026-01-01T00:51:00Z'));
  await checkThresholds(panel(zero, 'Limits'), limits);
  assert.equal(await panel(zero, 'Limits').locator('.legend-current').innerText(), '0');
  const empty = await open(t, standalone('Limits', '2026-01-01T00:39:00Z', '2026-01-01T00:41:00Z'));
  assert.equal(await chart(panel(empty, 'Limits')).count(), 0);
  assert.match(await panel(empty, 'Limits').locator('.panel-body').innerText(), /No data in the selected period/);
});

test('long threshold axis ticks still fit after toggling compact labels and zooming', {timeout: 15000}, async t => {
  const page = await open(t);
  const graph = panel(page, 'Long ticks');
  const captions = chart(graph).locator('.label-y');
  const original = await captions.allTextContents();
  assert.ok(original.some(caption => caption.includes('e')), 'long axis labels use scientific notation');
  const compact = graph.getByRole('button', {name: 'Compact Y-axis labels'});
  await compact.press('Enter');
  await compact.press('Enter');
  assert.deepEqual(await captions.allTextContents(), original, 'turning compact mode off restores fitted captions');
  await drag(page, chart(graph), 0.25, 0.58);
  assert.notEqual(await chart(graph).getAttribute('data-from'), from);
  assert.ok(Number(await chart(graph).getAttribute('data-plot-left')) < 200);
  assert.deepEqual(await captions.allTextContents(), original);
  await checkThresholds(graph, [{value: 1e80, caption: '1' + '0'.repeat(80)}]);
});

test('a small threshold sets the scale of a zero-only stack', async t => {
  const dashboard = await open(t);
  const graph = panel(dashboard, 'Tiny level');
  const requestCount = fixture.requests.length;
  await drag(dashboard, chart(graph), 0.8, 0.94);
  assert.notEqual(await chart(graph).getAttribute('data-from'), from);
  assert.equal(fixture.requests.length, requestCount, 'the zero-only range is rendered locally');
  const direct = await open(t, standalone('Tiny level', '2026-01-01T00:49:00Z', '2026-01-01T00:51:00Z'));
  for (const current of [graph, panel(direct, 'Tiny level')]) {
    assert.equal(await current.locator('.legend-current').innerText(), '0');
    await checkThresholds(current, [{value: 0.001}]);
    const values = await chart(current).locator('.label-y').evaluateAll(labels => labels.map(label => Number(label.dataset.value)));
    assert.equal(values[0], 0);
    assert.ok(Math.abs(values.at(-1) - 0.0015) < 1e-9, 'the stack scale comes from zero and its threshold');
  }
});

const threshold = (graph, index) => chart(graph).locator('.threshold-lines > .threshold-line').nth(index);
const details = graph => graph.locator('.chart-tooltip .threshold-details');

async function refreshStandalone(page, graph) {
  const original = await chart(graph).elementHandle();
  const reply = page.waitForResponse(response =>
    new URL(response.url()).pathname === '/agents/default/chart' && response.request().headers()['hx-request'] === 'true');
  await graph.locator('.panel-body').evaluate(body => window.htmx.trigger(body, 'refreshTick'));
  assert.ok((await reply).ok());
  await original.waitForElementState('hidden');
}

async function thresholdPoint(line, {fraction = 0.5, leadingPixels, sampleTime} = {}) {
  await line.locator('xpath=ancestor::*[local-name()="svg"]').scrollIntoViewIfNeeded();
  return line.evaluate((element, {fraction, leadingPixels, sampleTime}) => {
    const x1 = element.x1.baseVal.value, x2 = element.x2.baseVal.value, y = element.y1.baseVal.value;
    const matrix = element.getScreenCTM();
    const toScreen = x => new DOMPoint(x, y).matrixTransform(matrix);
    const start = toScreen(x1), end = toScreen(x2);
    const sample = sampleTime && element.ownerSVGElement.querySelector(`rect.hit[data-time="${sampleTime}"]`);
    const x = sample ? Number(sample.dataset.x) : x1 + (x2 - x1) * (leadingPixels === undefined ?
      fraction : leadingPixels / (end.x - start.x));
    const point = toScreen(x);
    const target = document.elementFromPoint(point.x, point.y);
    return {x: point.x, y: point.y, isStroke: element.isPointInStroke(new DOMPoint(x, y)),
      targetValue: target?.closest('rect.hit')?.dataset.value};
  }, {fraction, leadingPixels, sampleTime});
}

test('threshold hover works in a dashed gap and fits a narrow standalone chart', async t => {
  const page = await open(t, standalone('Limits'), {viewport: {width: 360, height: 730}});
  const graph = panel(page, 'Limits');
  assert.equal(await details(graph).isVisible(), false, 'threshold detail is hidden at rest');
  assert.ok(!(await graph.innerText()).includes(warning), 'the resting layout omits the threshold label');

  const gap = await thresholdPoint(threshold(graph, 1), {leadingPixels: 9});
  const dash = await thresholdPoint(threshold(graph, 1), {leadingPixels: 3});
  assert.equal(dash.isStroke, true, 'a neighboring point is on the painted dash');
  assert.equal(gap.isStroke, false, 'the pointer starts in a gap between dashes');
  await page.mouse.move(gap.x, gap.y + 2);
  assert.equal(await details(graph).isVisible(), true, 'a dashed gap reveals its unlabeled value');
  assert.equal(await details(graph).innerText(), '95');

  const right = await thresholdPoint(threshold(graph, 0), {fraction: 0.98});
  await page.mouse.move(right.x, right.y);
  assert.equal(await details(graph).innerText(), [warning + ' · 80', coincident + ' · 80'].join('\n'));
  assert.equal(await details(graph).locator('em, script').count(), 0, 'label markup stays plain text');
  const bounds = await graph.locator('.chart-tooltip').boundingBox();
  assert.ok(bounds.x >= 0 && bounds.x + bounds.width <= 360, 'tooltip fits the narrow viewport');
  assert.ok(bounds.y >= 0 && bounds.y + bounds.height <= 730, 'tooltip fits vertically');
  await page.mouse.move(0, 0);
  assert.equal(await details(graph).isVisible(), false);
});

async function assertGuides(graph, visible) {
  const plot = chart(graph);
  if (visible) assert.equal(await plot.locator('.crosshair-horizontal').count(), 1,
    'inspection draws a horizontal guide');
  // SVG lines can have zero geometric width or height despite a visible stroke.
  const visibleGuides = plot.locator('.crosshair, .crosshair-horizontal');
  assert.equal(await visibleGuides.evaluateAll(lines =>
    lines.filter(line => getComputedStyle(line).visibility === 'visible').length), visible ? 2 : 0);
}

test('threshold and sample details coexist at a crossing and preserve drag zoom', async t => {
  const page = await open(t);
  const graph = panel(page, 'Limits');
  const crossing = await thresholdPoint(threshold(graph, 0), {sampleTime: crossingTime});
  assert.equal(crossing.targetValue, '80.00', 'the crossing receives native hits for that sample');
  await page.mouse.move(crossing.x, crossing.y);
  assert.equal(await details(graph).isVisible(), true, 'the crossing shows threshold details');
  assert.equal(await graph.locator('.chart-tooltip .reading').innerText(), 'total · 80.00');
  await assertGuides(graph, true);
  await page.mouse.move(crossing.x, crossing.y + 16);
  assert.equal(await details(graph).isVisible(), false);
  assert.equal(await graph.locator('.chart-tooltip .reading').innerText(), 'total · 80.00');
  assert.equal(await graph.locator('.chart-tooltip .reading').isVisible(), true);

  const end = await thresholdPoint(threshold(graph, 0), {fraction: 0.17});
  await page.mouse.move(crossing.x, crossing.y);
  await page.mouse.down();
  try {
    await assertGuides(graph, false);
    await page.mouse.move(end.x, end.y, {steps: 4});
    await assertGuides(graph, false);
  } finally {
    await page.mouse.up();
  }
  assert.notEqual(await chart(graph).getAttribute('data-from'), from, 'drag starting on the line zooms');
  await assertGuides(graph, true);
});

test('column inspection shows both guides and clears them while dragging', async t => {
  const page = await open(t, standalone('Single'));
  const graph = panel(page, 'Single');
  const hit = chart(graph).locator(`.hit[data-time="${crossingTime}"]`);
  await hit.hover();
  assert.equal(await graph.locator('.chart-tooltip .reading').innerText(), 'total · 80.00');
  await assertGuides(graph, true);
  await page.mouse.down();
  try {
    await assertGuides(graph, false);
  } finally {
    await page.mouse.up();
  }
  await assertGuides(graph, true);
});

test('long threshold text stays scrollable outside the plot while both guides clear', async t => {
  const page = await open(t, standalone('Long description'), {viewport: {width: 360, height: 520}});
  const graph = panel(page, 'Long description');
  const crossing = await thresholdPoint(threshold(graph, 0), {sampleTime: crossingTime});
  await page.mouse.move(crossing.x, crossing.y);
  const tip = graph.locator('.chart-tooltip');
  const visible = await tip.evaluate(node => {
    const reading = node.querySelector('.reading');
    const time = node.querySelector('time');
    const detail = node.querySelector('.threshold-details');
    const bounds = node.getBoundingClientRect().toJSON();
    return {bounds, sampleHeight: reading.firstElementChild.getBoundingClientRect().height,
      readingHeight: reading.getBoundingClientRect().height, stamp: time.dateTime,
      stampHeight: time.clientHeight, stampScrollHeight: time.scrollHeight,
      detailHeight: detail.clientHeight, detailScrollHeight: detail.scrollHeight};
  });
  assert.ok(visible.readingHeight >= visible.sampleHeight, 'height of the alert leaves the sample line readable');
  assert.equal(visible.stamp, crossingTime);
  assert.ok(visible.stampHeight > 0 && visible.stampHeight >= visible.stampScrollHeight);
  assert.ok(visible.detailHeight > 0 && visible.detailHeight < visible.detailScrollHeight, 'long detail can scroll');
  const {left, right, top, bottom} = visible.bounds;
  assert.ok(left >= 0 && right <= 360 && top >= 0 && bottom <= 520, 'combined tooltip fits the viewport');
  await assertGuides(graph, true);

  const outside = await details(graph).evaluate(detail => {
    const svg = detail.closest('.panel').querySelector('svg.chart');
    const grid = svg.querySelector('line.grid');
    const matrix = grid.getScreenCTM();
    const start = new DOMPoint(grid.x1.baseVal.value, Number(svg.dataset.plotTop)).matrixTransform(matrix);
    const end = new DOMPoint(grid.x2.baseVal.value, Number(svg.dataset.plotBottom)).matrixTransform(matrix);
    const box = detail.getBoundingClientRect();
    const x = Math.round(box.left + box.width / 2);
    return [box.bottom - 4, box.top + 4].map(Math.round).map(y => ({x, y})).find(({x, y}) =>
      (x < start.x || x > end.x || y < start.y || y > end.y) && detail.contains(document.elementFromPoint(x, y)));
  });
  assert.ok(outside, 'the tooltip has a scrollable point outside the plot');
  await page.mouse.move(outside.x, outside.y);
  const assertRetainedTooltip = async () => {
    await assertGuides(graph, false);
    assert.equal(await tip.isVisible(), true);
    assert.equal(await tip.locator('time').getAttribute('datetime'), crossingTime);
    assert.equal(await tip.locator('.reading').innerText(), 'total · 80.00');
    assert.equal(await details(graph).evaluate((detail, {x, y}) =>
      detail.scrollHeight > detail.clientHeight && detail.contains(document.elementFromPoint(x, y)), outside), true,
    'threshold text stays scrollable at the stationary pointer');
  };
  await assertRetainedTooltip();
  await page.mouse.wheel(0, 150);
  await page.waitForFunction(() => document.querySelector('.chart-tooltip .threshold-details').scrollTop > 0);
  await assertRetainedTooltip();
  await refreshStandalone(page, graph);
  await assertRetainedTooltip();

  const refreshed = await thresholdPoint(threshold(graph, 0), {sampleTime: crossingTime});
  await page.mouse.move(refreshed.x, refreshed.y);
  await assertGuides(graph, true);
});

test('keyboard focus shows one threshold and survives a live replacement', async t => {
  const page = await open(t, standalone('Limits'));
  const graph = panel(page, 'Limits');
  await threshold(graph, 0).focus();
  await page.keyboard.press('Tab');
  assert.equal(await threshold(graph, 1).evaluate(line => line === document.activeElement), true);
  assert.equal(await details(graph).isVisible(), true, 'Tab opens the focused threshold detail');
  assert.equal(await details(graph).innerText(), '95');
  await page.keyboard.press('Shift+Tab');
  assert.equal(await details(graph).innerText(), warning + ' · 80', 'focus shows only that coincident line');
  assert.equal(await graph.locator('.chart-tooltip .reading').isVisible(), false);
  await page.keyboard.press('Tab');

  await refreshStandalone(page, graph);
  assert.equal(await threshold(graph, 1).evaluate(line => line === document.activeElement), true);
  assert.equal(await details(graph).innerText(), '95');

  const crossing = await thresholdPoint(threshold(graph, 0), {sampleTime: crossingTime});
  await page.mouse.move(crossing.x, crossing.y);
  assert.equal(await details(graph).innerText(), [warning + ' · 80', coincident + ' · 80'].join('\n'),
    'mouse inspection takes over from keyboard focus');
  assert.equal(await graph.locator('.chart-tooltip .reading').innerText(), 'total · 80.00');
  assert.equal(await threshold(graph, 1).evaluate(line => line === document.activeElement), true);
  await page.keyboard.press('Shift+Tab');
  assert.equal(await details(graph).innerText(), warning + ' · 80');
  assert.equal(await graph.locator('.chart-tooltip .reading').isVisible(), false);
  await page.keyboard.press('Tab');

  await page.keyboard.press('Escape');
  assert.equal(await details(graph).isVisible(), false);
  await refreshStandalone(page, graph);
  assert.equal(await threshold(graph, 1).evaluate(line => line === document.activeElement), true);
  assert.equal(await details(graph).isVisible(), false, 'refresh preserves Escape dismissal');
  await page.keyboard.press('Shift+Tab');
  assert.equal(await details(graph).isVisible(), true);

  t.after(() => fixture.useSnapshots(observations));
  fixture.useSnapshots([]);
  await refreshStandalone(page, graph);
  assert.match(await graph.locator('.panel-body').innerText(), /No data in the selected period/);
  assert.equal(await details(graph).isVisible(), false, 'there is no stale detail on the no-data state');
});

test('a tapped threshold survives refresh until another tap or no data', async t => {
  const page = await open(t, standalone('Limits'), {hasTouch: true, viewport: {width: 390, height: 730}});
  const graph = panel(page, 'Limits');
  const point = await thresholdPoint(threshold(graph, 1));
  await page.touchscreen.tap(point.x, point.y);
  assert.equal(await details(graph).isVisible(), true, 'touch opens threshold detail');
  assert.equal(await details(graph).innerText(), '95');

  await refreshStandalone(page, graph);
  assert.equal(await details(graph).isVisible(), true, 'touch detail remains visible after live replacement');
  assert.equal(await details(graph).innerText(), '95');
  await page.setViewportSize({width: 520, height: 900});
  await page.waitForFunction(previousX => {
    const line = document.querySelectorAll('.threshold-line')[1];
    const bounds = line.getBoundingClientRect();
    return Math.abs(bounds.left + bounds.width / 2 - previousX) > 20;
  }, point.x);
  const reflowed = await thresholdPoint(threshold(graph, 1));
  assert.equal(await details(graph).isVisible(), true, 'touch follows the reflowed threshold');
  const anchor = await graph.locator('.chart-tooltip').boundingBox();
  assert.ok(Math.abs(anchor.x - reflowed.x - 12) < 2, 'tooltip follows the same position along the resized line');

  await graph.locator('h2').tap();
  assert.equal(await details(graph).isVisible(), false);
  await page.touchscreen.tap(reflowed.x, reflowed.y);
  assert.equal(await details(graph).isVisible(), true);
  t.after(() => fixture.useSnapshots(observations));
  fixture.useSnapshots([]);
  await refreshStandalone(page, graph);
  assert.equal(await details(graph).isVisible(), false, 'there is no stale touch detail on the no-data state');
});
