const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart, showGraphs} = require('./dashboard_fixture.cjs');
const {family, first, from, launch, snapshot} = require('./dynamic_fixture.cjs');

let browser;
before(async () => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });

const stamp = seconds => new Date(Date.parse(from) + seconds * 1000).toISOString().replace(/\.?0+Z$/, 'Z');
const rows = [4, 6, 8, 12, 7, 5, 4].map((value, i) =>
  snapshot(stamp(885 + i * 5), [['CPU', value], ['IO', 1]]));
const hit = (panel, key, at = 900) => panel.locator(`rect.hit[data-series="${key}"][data-time="${stamp(at)}"]`);
const paths = panel => panel.locator('path.stack-layer').evaluateAll(nodes =>
  nodes.map(node => [node.dataset.series, node.getAttribute('d'), node.getAttribute('fill')]));
const readings = panel => panel.locator('.reading-row').allTextContents();
const waitLayout = page => page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));

async function open(t, {graphs = '', data = rows, focused = false, script = true, span = 1800, threshold = true} = {}) {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML: `graphs:
  - name: Waits
    family: wait_activity
    stack_order: [CPU]
${threshold ? '    thresholds: [{value: 10, label: Limit}]' : ''}
${graphs}`});
  fixture.useSnapshots(data);
  const page = await browser.newPage({viewport: {width: 1740, height: 900},
    deviceScaleFactor: 2, javaScriptEnabled: script, timezoneId: 'Europe/Moscow'});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  const query = new URLSearchParams({from, to: stamp(span), refresh: 'off'});
  if (focused) query.set('panel', 'Waits');
  const url = fixture.origin + '/agents/default/' + (focused ? 'chart' : '') + '?' + query;
  assert.ok((await page.goto(url)).ok());
  if (!focused) await showGraphs(page);
  return {fixture, page, panel: page.locator('[data-panel="Waits"]')};
}

async function width(panel) {
  return panel.locator('.stack-plot').evaluate(plot => {
    const {plotLeft, plotRight} = plot.ownerSVGElement.dataset;
    return plot.getScreenCTM().a * (plotRight - plotLeft);
  });
}

async function dashboardWidth(page, pixels) {
  await page.locator('svg.chart').evaluateAll((charts, pixels) => {
    for (const chart of charts) {
      const {plotLeft, plotRight} = chart.dataset;
      chart.closest('.panel-body').style.width = pixels * 800 / (plotRight - plotLeft) + 'px';
    }
  }, pixels);
  await waitLayout(page);
}

async function focusedWidth(page, panel, pixels) {
  // The dashboard's responsive padding is a function of viewport width.
  for (let i = 0; i < 5; i++) {
    const difference = pixels - await width(panel);
    if (Math.abs(difference) < 1) break;
    const next = page.viewportSize().width + Math.round(difference);
    await page.setViewportSize({width: next, height: 900});
    await waitLayout(page);
  }
  const actual = await width(panel);
  assert.ok(Math.abs(actual - pixels) < 1, `wanted ${pixels}px, got ${actual}px`);
}

async function refresh(page) {
  const previous = await page.locator('svg.chart').elementHandles();
  await page.locator('#refresh-now').evaluate(button => button.click());
  await Promise.all(previous.map(node => node.waitForElementState('hidden')));
  await waitLayout(page);
}

const zero = '    smoothing_missing: zero';
const estimates = panel => panel.locator('.hit[data-series]:not([data-value])');

test('zero mode distinguishes a missing Lock estimate from a real zero and restores hits on resize', async t => {
  const data = Array.from({length: 9}, (_, i) => snapshot(stamp(880 + 5 * i),
    i === 4 ? [['CPU', 5], ['Lock', 5]] : [['CPU', 5]]));
  const {page, panel, fixture} = await open(t, {data, graphs: zero, focused: true});
  const center = hit(panel, 'Lock');
  const neighbor = hit(panel, 'Lock', 905);
  const requests = fixture.requests.length;
  await focusedWidth(page, panel, 770);
  assert.equal(await center.getAttribute('aria-label'), 'Lock ' + stamp(900) + ' 5 (1.4)');
  assert.equal(await estimates(panel).count(), 6);
  assert.equal(await neighbor.getAttribute('aria-label'), 'Lock ' + stamp(905) + ' — (1)');
  assert.equal(await neighbor.getAttribute('role'), 'img');
  assert.equal(await neighbor.getAttribute('data-value'), null);
  const real = hit(panel, 'CPU', 905);
  const original = await real.elementHandle();
  const transient = await neighbor.elementHandle();
  for (const attr of ['x', 'width', 'data-x']) {
    assert.equal(await neighbor.getAttribute(attr), await real.getAttribute(attr));
  }
  assert.equal(await real.getAttribute('data-value'), '5');
  await neighbor.hover();
  assert.deepEqual(await readings(panel), ['CPU · 5 (5)', 'Lock · — (1)']);
  assert.equal(await panel.locator('.reading-row[data-hovered]').textContent(), 'Lock · — (1)');
  const lock = panel.locator('.legend-chip[data-series="Lock"]');
  assert.equal(await lock.locator('.legend-current').textContent(), '—');
  assert.equal(await lock.locator('.legend-mean').textContent(), '5.00');
  assert.equal(await lock.locator('.legend-min').textContent(), '5');
  assert.equal(await lock.locator('.legend-max').textContent(), '5');
  const projected = await paths(panel);
  const limit = await panel.locator('.threshold-line').getAttribute('y1');
  // Band centers are 2.5 and 5.5. The hit boundary must be at 4
  // on the same scale as the 10-unit threshold.
  const boundary = Number(await real.getAttribute('y'));
  assert.ok(Math.abs((230 - boundary) / (230 - Number(limit)) - 0.4) < 0.001);
  await focusedWidth(page, panel, 1440);
  assert.equal(await transient.evaluate(node => node.isConnected), false);
  assert.equal(await estimates(panel).count(), 2);
  await focusedWidth(page, panel, 3100);
  assert.equal(await panel.locator('.hit[data-smoothed]').count(), 0);
  assert.equal(await estimates(panel).count(), 0);
  assert.equal(await original.evaluate(node => node.isConnected), true);
  assert.equal(await center.getAttribute('aria-label'), 'Lock ' + stamp(900) + ' 5');
  assert.equal(await panel.locator('.threshold-line').getAttribute('y1'), limit);
  assert.notDeepEqual(await paths(panel), projected);
  await focusedWidth(page, panel, 770);
  assert.deepEqual(await paths(panel), projected);
  assert.equal(fixture.requests.length, requests);
  data[5] = snapshot(stamp(905), [['CPU', 5], ['Lock', 0]]);
  await neighbor.hover();
  fixture.useSnapshots(data);
  await refresh(page);
  assert.deepEqual(await readings(panel), ['CPU · 5 (5)', 'Lock · 0 (1)']);
  assert.equal(await neighbor.getAttribute('aria-label'), 'Lock ' + stamp(905) + ' 0 (1)');
  assert.equal(await neighbor.getAttribute('data-value'), '0');
  assert.equal(await lock.locator('.legend-mean').textContent(), '2.50');
});

test('zero mode keeps successful empty, hidden and all-zero snapshots out of the common window', async t => {
  const data = [
    [['CPU', 5], ['Lock', 5]], [['CPU', 5]], [], [['CPU', 3]], [['CPU', 0]],
    [['CPU', 9]], [['Other', 5]], [['CPU', 2], ['Lock', 10]],
  ].map((row, i) => snapshot(stamp(880 + 5 * i), row));
  const {page, panel} = await open(t, {data, graphs: zero});
  await dashboardWidth(page, 770);
  assert.equal(await hit(panel, 'Lock', 885).count(), 1);
  assert.equal(await hit(panel, 'Lock', 895).count(), 0);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 0 (0)');
  assert.equal(await hit(panel, 'Lock', 905).count(), 1);
  await panel.locator('.legend-toggle').click();
  await panel.locator('button[data-series="Other"]').click({modifiers: ['Control']});
  assert.equal(await panel.locator(`.hit[data-time="${stamp(910)}"]`).count(), 0);
  assert.equal(await hit(panel, 'Lock', 905).count(), 0);
  assert.equal(await panel.locator('.empty-hit').count(), 1);
  await panel.locator('.empty-hit').hover();
  assert.equal(await panel.locator('.reading').innerText(), 'No observations');
});

test('zero mode uses observed interval means and localized bounds without crossing a dense hole', async t => {
  const data = Array.from({length: 3601}, (_, i) => {
    const row = [];
    if (i >= 1794 && i <= 1799) row.push(['CPU', 5]);
    if (i === 1798 || i === 1799) row.push(['Lock', i === 1798 ? 8 : 12]);
    if (i === 1802) row.push(['CPU', 50]);
    return snapshot(stamp(i / 2), row);
  });
  const {page, panel} = await open(t, {data, graphs: zero});
  await dashboardWidth(page, 770);
  const interval = at => panel.locator(`.hit[data-interval-start="${stamp(at)}"]`);
  const estimated = interval(898).and(estimates(panel));
  assert.equal(await estimated.count(), 1);
  assert.equal(await estimated.getAttribute('data-series'), 'Lock');
  assert.equal(await estimated.getAttribute('data-interval-end'), stamp(899));
  assert.equal(await estimated.getAttribute('aria-label'),
    'Lock mean — (3.26), 2026-01-01 03:14:58 UTC+03:00 – 2026-01-01 03:14:59 UTC+03:00');
  assert.match(await interval(899).first().getAttribute('aria-label'), /Lock mean 10 \(3\.56\)/);
  assert.equal(await interval(900).count(), 0);
  assert.equal(await interval(901).count(), 1);
  assert.equal(await interval(901).getAttribute('data-value'), '50');
});

test('zero mode drops all estimates when a wider window would exceed the display budget', async t => {
  // At 15s the central frame reaches one neighbor.
  // At 30s it would spread 100 extra keys across all 500 frames.
  const more = Array.from({length: 100}, (_, i) => ['key' + i, 2]);
  const data = Array.from({length: 500}, (_, i) => {
    const time = i < 249 ? 885 + i / 100 : i <= 250 ? 900 + (i - 249) / 100 : 912 + (i - 251) / 100;
    return snapshot(stamp(time), [['CPU', 5], ...(i === 250 ? more : [])]);
  });
  const {page, panel} = await open(t, {data, graphs: zero});
  await dashboardWidth(page, 1440);
  assert.equal(await estimates(panel).count(), 100);
  const projected = await paths(panel);
  await dashboardWidth(page, 770);
  assert.equal(await estimates(panel).count(), 0);
  assert.equal(await panel.locator('.hit[data-smoothed]').count(), 0);
  assert.equal(await panel.locator('.hit[data-value]').count(), 600);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 5');
  await dashboardWidth(page, 1440);
  assert.deepEqual(await paths(panel), projected);
});

test('dashboard areas measure CSS plot edges and share filtered paint, hits and inspection after zoom and fetch', async t => {
  const {fixture, page, panel} = await open(t, {graphs: `
  - name: Named
    chart: stacked_area
    metric: [{name: we.CPU, color_hex: "#2468AC"}, we.IO]
    transparency: 50
    thresholds: [{value: 10, label: Limit}]
`});
  const named = page.locator('[data-panel="Named"]');
  const requests = fixture.requests.length;
  await dashboardWidth(page, 770);
  for (const [graph, key, label] of [[panel, 'CPU', '12 (8)'], [named, 'we.CPU', '12.00 (8.00)']]) {
    assert.ok(Math.abs(await width(graph) - 770) < 0.1);
    const center = hit(graph, key);
    await center.hover();
    assert.equal((await readings(graph))[0], 'CPU · ' + label);
    assert.equal(await center.getAttribute('aria-label'), 'CPU ' + stamp(900) + ' ' + label);
    assert.equal(await graph.locator('.legend-max').first().textContent(), '12');
    assert.equal(await graph.locator('.threshold-line').getAttribute('data-threshold-caption'), 'Limit · 10');
    // 15-unit axis, center bands [0, 8] and [8, 9]. Their centers fall at
    // 172.4 and 107.6 in plot coordinates, so the hit boundary is 140.
    assert.equal(Number(await center.getAttribute('y')), 140);
    const layers = await paths(graph);
    assert.deepEqual(layers.map(([key]) => key), [key, key.replace('CPU', 'IO')]);
    assert.equal(layers[0][1].split(' L ')[3], (await center.getAttribute('data-x')) + ' 114.8');
    assert.equal(layers[1][1].split(' L ')[10], layers[0][1].split(' L ')[3]);
  }
  assert.equal((await paths(named))[0][2], '#2468AC');
  assert.equal(await named.locator('.stack-layer').first().evaluate(node => getComputedStyle(node).fillOpacity), '0.5');
  for (const [at, text] of [[885, '4 (5.88)'], [915, '4 (5.38)']]) {
    assert.equal(await hit(panel, 'CPU', at).getAttribute('aria-label'), 'CPU ' + stamp(at) + ' ' + text);
  }
  await panel.locator('.legend-toggle').click();
  await panel.locator('button[data-series="CPU"]').click();
  assert.equal(await panel.locator('.hit').count(), 7);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 12 (8)');
  await panel.locator('button[data-series="CPU"]').click();
  await dragChart(page, panel.locator('svg.chart'), 0.15, 0.85);
  assert.notEqual(await panel.locator('svg.chart').getAttribute('data-from'), from);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 12 (8.92)');
  assert.equal(await hit(named, 'we.CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 12.00 (8.92)');
  assert.equal(fixture.requests.length, requests);
  const local = [await paths(panel), await paths(named)];
  await refresh(page);
  assert.deepEqual([await paths(panel), await paths(named)], local);
  await dragChart(page, panel.locator('svg.chart'), 0.4, 0.6);
  await hit(panel, 'CPU').hover();
  assert.deepEqual(await readings(panel), ['CPU · 12', 'IO · 1']);
});

test('standalone initial HTML, incoming data and repeated resize always use the original readings', async t => {
  const {fixture, page, panel} = await open(t, {focused: true, data: rows.slice(0, 4)});
  const center = hit(panel, 'CPU');
  assert.match(await center.getAttribute('aria-label'), / 12 \(/);
  async function resize(pixels, expected) {
    await focusedWidth(page, panel, pixels);
    assert.equal(await center.getAttribute('aria-label'), 'CPU ' + stamp(900) + ' ' + expected);
  }
  await resize(770, '12 (9.13)');
  const requests = fixture.requests.length;
  await resize(3100, '12');
  const original = await paths(panel);
  await resize(770, '12 (9.13)');
  assert.equal(fixture.requests.length, requests);
  // The last hit currently extends to the right edge. Place the pointer at
  // the sample timestamp so incoming readings do not move it to a neighbor.
  const at = await center.evaluate(hit => new DOMPoint(Number(hit.dataset.x),
    hit.y.baseVal.value + hit.height.baseVal.value / 2).matrixTransform(hit.getScreenCTM()).toJSON());
  await page.mouse.move(at.x, at.y);
  assert.equal((await readings(panel))[0], 'CPU · 12 (9.13)');
  fixture.useSnapshots(rows);
  await refresh(page);
  assert.equal((await readings(panel))[0], 'CPU · 12 (8)', 'stationary hover updates after a refresh');
  const narrow = await paths(panel);
  const refreshed = fixture.requests.length;
  await resize(1440, '12 (9.75)');
  await resize(3100, '12');
  assert.ok((await paths(panel))[0][1].includes(original[0][1].split(' L ')[3]));
  await resize(770, '12 (8)');
  assert.deepEqual(await paths(panel), narrow);
  assert.equal(fixture.requests.length, refreshed);
});

test('a focused compact gutter changes the window and Back restores it from the URL', async t => {
  const data = rows.map(row => snapshot(row.timestamp, [['CPU', row.observations[0].value * 1e10]]));
  const {page, panel, fixture} = await open(t, {focused: true, data});
  await focusedWidth(page, panel, 770);
  const describe = () => hit(panel, 'CPU').getAttribute('aria-label');
  const base = await describe();
  assert.match(base, / 120000000000 \(80000000000\)$/);
  const requests = fixture.requests.length;
  await panel.locator('.compact-toggle').click();
  assert.ok(await width(panel) > 792, 'shorter captions change the full window from 30 to 20 seconds');
  assert.match(await describe(), / 120000000000 \(89230769230\.77\)$/);
  assert.equal(fixture.requests.length, requests);
  const reloaded = page.waitForEvent('load');
  await page.goBack();
  await reloaded;
  assert.equal(await describe(), base);
});

test('filtering starts from full precision and tiny family values stay visible', async t => {
  const data = [1.0049, 1.009, 1.0049].map((value, i) => snapshot(stamp(895 + i * 5),
    [['CPU', value], ['IO', i === 1 ? 0.000004 : 0.000001]]));
  const {page, panel} = await open(t, {data, graphs: `
  - name: Named
    chart: stacked_area
    metric: we.CPU
`});
  await dashboardWidth(page, 770);
  const named = page.locator('[data-panel="Named"]');
  // The exact weighted value is 1.00659. Starting from 1.00, 1.01, 1.00
  // instead would give 1.00412 and incorrectly display 1.00.
  assert.match(await hit(named, 'we.CPU').getAttribute('aria-label'), / 1\.01 \(1\.01\)$/);
  assert.match(await hit(panel, 'IO').getAttribute('aria-label'), / 0\.000004 \(0\.00000224\)$/);
  assert.match(await hit(panel, 'CPU').getAttribute('aria-label'), / 1\.009 \(1\.01\)$/);
});

test('an overflowing filtered sum falls back to the finite base profile without a false reading', async t => {
  const max = Number.MAX_VALUE;
  const data = [[['CPU', max]], [['CPU', 1], ['IO', max]], [['CPU', max]]]
    .map((entries, i) => snapshot(stamp(895 + i * 5), entries));
  const {page, panel} = await open(t, {data});
  await dashboardWidth(page, 770);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 1');
  assert.ok((await paths(panel)).length);
  assert.doesNotMatch(await panel.locator('svg.chart').innerHTML(), /NaN|Infinity/);
});

test('explicit zero and no scripting retain the unfiltered readings and original polygons', async t => {
  const {page, panel} = await open(t, {graphs: `
  - name: Disabled
    family: wait_activity
    smoothing_px: 0
    thresholds: [{value: 10, label: Limit}]
`});
  const disabled = page.locator('[data-panel="Disabled"]');
  await hit(disabled, 'CPU').hover();
  assert.deepEqual(await readings(disabled), ['CPU · 12', 'IO · 1']);
  const fallback = await open(t, {focused: true, script: false});
  assert.equal(await hit(fallback.panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 12');
  const base = await paths(fallback.panel);
  assert.deepEqual(await paths(disabled), base);
  assert.notEqual((await paths(panel))[0][1], base[0][1]);
});

test('smoothing respects changing membership, selected zeros, true empty snapshots and hidden positions', async t => {
  const special = '__proto__\r\n</metadata>&';
  const data = [
    [['CPU', 1], [special, 2]], [['CPU', 0], [special, 4]], [['CPU', 1]],
    [['CPU', 0], [special, 0]], [['CPU', 50], [special, 20]], [],
    [['CPU', 9]], [[special, 123]], [['CPU', 60]],
  ].map((values, i) => snapshot(stamp(880 + i * 5), values));
  const {page, panel, fixture} = await open(t, {data});
  await dashboardWidth(page, 770);
  const cpu = at => hit(panel, 'CPU', at).getAttribute('aria-label');
  assert.match(await cpu(885), / 0 \(0\.59\)$/);
  assert.match(await cpu(895), / 0 \(0\)$/);
  assert.match(await cpu(900), / 50 \(50\)$/);
  assert.match(await cpu(910), / 9 \(9\)$/);
  assert.match(await cpu(920), / 60 \(60\)$/);
  assert.equal(await panel.locator('.empty-hit').count(), 1);
  await panel.locator('.empty-hit').hover();
  assert.equal(await panel.locator('.reading').innerText(), 'No observations');
  assert.ok((await paths(panel)).some(([key]) => key === special));
  const baseline = await paths(panel);
  const requests = fixture.requests.length;
  await panel.locator('.legend-toggle').click();
  await panel.locator('button[data-series="CPU"]').click();
  assert.match(await cpu(885), / 0 \(0\)$/);
  assert.equal(await panel.locator(`.hit[data-time="${stamp(915)}"]`).count(), 0);
  assert.equal(await panel.locator('.empty-hit').count(), 1);
  assert.match(await cpu(920), / 60 \(60\)$/);
  await panel.locator('button[data-series="CPU"]').click();
  assert.deepEqual(await paths(panel), baseline);
  assert.equal(fixture.requests.length, requests);
});

test('a growing projected peak fits the vertical scale with its threshold, even after widening and restoring', async t => {
  const data = [[['CPU', 100]], [['CPU', 1], ['IO', 99]], [['CPU', 100]]]
    .map((values, i) => snapshot(stamp(895 + i * 5), values));
  const {page, panel} = await open(t, {data});
  await dashboardWidth(page, 770);
  assert.match(await hit(panel, 'CPU').getAttribute('aria-label'), / 1 \(59\.24\)$/);
  const check = async () => {
    const layers = await paths(panel);
    const ys = layers.flatMap(([, path]) => path.slice(2, -2).split(' L ').map(pair => Number(pair.split(' ')[1])));
    assert.ok(ys.every(y => Number.isFinite(y) && y >= 14 && y <= 230));
    const threshold = Number(await panel.locator('.threshold-line').getAttribute('y1'));
    assert.ok(Math.abs((230 - Math.min(...ys)) / (230 - threshold) - 15.824) < 0.02);
    return layers;
  };
  const narrow = await check();
  await dashboardWidth(page, 3100);
  assert.equal(await hit(panel, 'CPU').getAttribute('aria-label'), 'CPU ' + stamp(900) + ' 1');
  // A 100-unit peak with headroom rounds up to the next 50-unit tick.
  assert.equal(await panel.locator('.threshold-line').getAttribute('y1'), '215.6');
  await dashboardWidth(page, 770);
  assert.deepEqual(await check(), narrow);
});

async function checkAxis(panel, values, peak) {
  const axis = await panel.locator('svg.chart').evaluate(chart => {
    const labels = Array.from(chart.querySelectorAll('.label-y'));
    const grids = Array.from(chart.querySelectorAll('.grid'));
    const bounds = chart.getBoundingClientRect();
    const boxes = labels.map(label => label.getBoundingClientRect());
    const layers = Array.from(chart.querySelectorAll('path.stack-layer'));
    return {
      ticks: labels.map(label => Number(label.dataset.value)),
      fits: boxes.every((box, i) => box.left >= bounds.left && (i === 0 || box.bottom <= boxes[i - 1].top)),
      grid: grids.map(line => line.y1.baseVal.value),
      gutter: grids[0].getBoundingClientRect().left - bounds.left,
      peakY: Math.min(...layers.map(path => path.getBBox().y)),
      thresholdY: chart.querySelector('.threshold-line').y1.baseVal.value,
    };
  });
  const high = values.at(-1);
  assert.ok(axis.peakY > 14, `expected headroom above the peak at ${axis.peakY}`);
  assert.ok(axis.fits, 'captions must fit beside the plot without overlapping');
  assert.deepEqual(axis.ticks, values);
  assert.deepEqual(axis.grid, values.map(value => Math.round(230 - 216 * value / high)));
  assert.ok(Math.abs(axis.peakY - (230 - 216 * peak / high)) < 0.02);
  assert.ok(Math.abs(axis.thresholdY - (230 - 216 * 10 / high)) < 0.01);
  return axis.gutter;
}

test('a filtered sum equal to the top tick keeps normal headroom and restores the base ticks on bypass', async t => {
  const data = [[['CPU', 80]], [['CPU', 46], ['IO', 34]], [['CPU', 80]]]
    .map((values, i) => snapshot(stamp(895 + i * 5), values));
  const {page, panel} = await open(t, {data});
  await dashboardWidth(page, 770);
  assert.match(await hit(panel, 'CPU').getAttribute('aria-label'), / 46 \(66\)$/);
  await checkAxis(panel, [0, 50, 100, 150], 100);
  await dashboardWidth(page, 3100);
  await checkAxis(panel, [0, 20, 40, 60, 80, 100], 80);
  await dashboardWidth(page, 770);
  await checkAxis(panel, [0, 50, 100, 150], 100);
});

test('paired areas project both stacks and thresholds on the same scale through resize', async t => {
  const data = [4000, 6000, 4000].map((value, i) => snapshot(stamp(295 + i * 5), [['CPU', value]]));
  for (const [i, row] of [[['CPU', 80000]], [['CPU', 46000], ['IO', 34000]], [['CPU', 80000]]].entries()) {
    data.push(snapshot(stamp(2695 + i * 5), row));
  }
  const {page, fixture} = await open(t, {data});
  const response = await page.request.post(fixture.origin + '/agents/default/export', {data: {
    source: first.source_id, from, to: stamp(1800), compare_from: stamp(1800), compare_to: stamp(3600),
  }});
  assert.equal(response.status(), 200);
  await page.goto('about:blank');
  await page.setContent(await response.text());
  await page.waitForFunction(() => typeof window.yamaReportPanel === 'function');
  // Exercise the actual embedded renderer and smoothing entry point independently of the report controls.
  const render = start => page.evaluate(({from, to}) => {
    document.querySelector('#pair')?.remove();
    const owner = document.createElement('div');
    owner.className = 'panel';
    owner.id = 'pair';
    owner.dataset.smoothingPx = document.querySelector('[data-panel="Waits"]').dataset.smoothingPx;
    for (const [index, html] of window.yamaReportPanel('Waits', from, to, 'p.Waits.compact=1').entries()) {
      const period = document.createElement('div');
      period.dataset.period = index ? 'B' : 'A';
      period.innerHTML = html;
      owner.append(period);
    }
    document.body.append(owner);
  }, {from: stamp(start), to: stamp(1800)});
  await render(0);
  const a = page.locator('#pair [data-period="A"]'), b = page.locator('#pair [data-period="B"]');
  const resize = (pixels, root) => page.locator('#pair').evaluate((panel, {pixels, root}) => {
    const {plotLeft, plotRight} = panel.querySelector('svg.chart').dataset;
    panel.style.width = pixels * 800 / (plotRight - plotLeft) + 'px';
    const parse = stamp => BigInt(Date.parse(stamp)) * 1000000n;
    window.YamaStacked.refreshArea(panel.children[root], parse, [{value: 10}], () => {});
  }, {pixels, root});
  for (const [root, pixels, ticks, peakA, peakB] of [
    [0, 770, [0, 50000, 100000, 150000], 4823.53, 100000],
    [1, 3100, [0, 20000, 40000, 60000, 80000, 100000], 6000, 80000],
    [0, 770, [0, 50000, 100000, 150000], 4823.53, 100000],
  ]) {
    await resize(pixels, root);
    assert.equal(await checkAxis(a, ticks, peakA), await checkAxis(b, ticks, peakB));
  }
  // A has no observations after the zoom, but its axis still follows B.
  await render(600);
  await resize(515, 1);
  assert.equal(await a.locator('svg.empty-chart').count(), 1);
  for (const period of [a, b]) {
    assert.deepEqual(await period.locator('.label-y').allTextContents(), ['0', '50K', '100K', '150K']);
  }
});

for (const focused of [false, true]) {
  test(`fractional ${focused ? 'focused' : 'dashboard'} ticks fit the base gutter and keep full accessible values through compact and bypass`,
    t => checkFractionalTicks(t, focused));
}

async function checkFractionalTicks(t, focused) {
  const data = [[['CPU', 0.08]], [['CPU', 0.046], ['IO', 0.034]], [['CPU', 0.08]]]
    .map((values, i) => snapshot(stamp(895 + i * 5), values));
  const {page, panel, fixture} = await open(t, {data, focused, threshold: false});
  const resize = pixels => focused ? focusedWidth(page, panel, pixels) : dashboardWidth(page, pixels);
  const requests = fixture.requests.length;
  let focusedGutter;
  async function check(expanded) {
    const {left, gutter, fits, labels, accessible} = await panel.locator('svg.chart').evaluate(chart => {
      const labels = Array.from(chart.querySelectorAll('.label-y'));
      const bounds = chart.getBoundingClientRect();
      const edge = chart.querySelector('.grid').getBoundingClientRect().left;
      return {
        left: Number(chart.dataset.plotLeft),
        gutter: edge - bounds.left,
        fits: labels.every(label => {
          const box = label.getBoundingClientRect();
          return box.left >= bounds.left && box.right < edge;
        }),
        labels: labels.map(label => label.textContent),
        accessible: labels.map(label => label.getAttribute('aria-label') ?? label.textContent),
      };
    });
    assert.equal(left, 58);
    assert.ok(fits, `clipped tick captions: ${labels.join(', ')}`);
    const base = ['0', '0.02', '0.04', '0.06', '0.08', '0.1'];
    assert.deepEqual(labels, expanded ? ['0', '0.05', '0.1', '0.15'] : base);
    assert.deepEqual(accessible, expanded ? ['0', '0.05', '0.1', '0.15000000000000002'] : base);
    if (focused) {
      focusedGutter ??= gutter;
      assert.ok(Math.abs(gutter - focusedGutter) < 0.1, 'fractional captions preserve the focused gutter');
    }
  }
  await resize(770);
  await check(true);
  await panel.locator('.compact-toggle').click();
  await check(true);
  await resize(3100);
  await check(false);
  await resize(770);
  await check(true);
  await panel.locator('.compact-toggle').click();
  await check(true);
  assert.equal(fixture.requests.length, requests);
}

test('a much taller smoothed stack uses fresh readable ticks across its full height', async t => {
  // A key contributes 80 at its own instant, then zero up to the center
  // (or from the center up to its instant). All 121 keys meet at second 4200.
  const data = Array.from({length: 121}, (_, i) => {
    const at = i - 60, values = [];
    for (let k = -60; k <= 60; k++) {
      if (at >= Math.min(0, k) && at <= Math.max(0, k)) values.push(['key' + k, at === k ? 80 : 0]);
    }
    return snapshot(stamp(4200 + at), values);
  });
  const {page, panel} = await open(t, {data, span: 8400});
  await dashboardWidth(page, 770);
  await checkAxis(panel, [0, 200, 400, 600, 800], 566.91);
});

test('a focused expanded scale fits wider tick captions without changing the horizontal gutter', async t => {
  const data = [[['CPU', 60]], [['CPU', 1], ['IO', 59]], [['CPU', 60]]]
    .map((values, i) => snapshot(stamp(895 + i * 5), values));
  const {page, panel} = await open(t, {data, focused: true});
  await focusedWidth(page, panel, 3100);
  const gutter = await checkAxis(panel, [0, 20, 40, 60, 80], 60);
  await focusedWidth(page, panel, 770);
  // At the center CPU averages (5*60 + 7*1 + 5*60)/17 and IO contributes 59.
  const expanded = await checkAxis(panel, [0, 50, 100, 150], 607 / 17 + 59);
  assert.ok(Math.abs(expanded - gutter) < 0.1);
  await focusedWidth(page, panel, 3100);
  await checkAxis(panel, [0, 20, 40, 60, 80], 60);
});

test('compact changes on an expanded focused scale use the same gutter as a direct load', async t => {
  const data = [[['CPU', 6e12]], [['CPU', 1e11], ['IO', 5.9e12]], [['CPU', 6e12]]]
    .map((values, i) => snapshot(stamp(895 + i * 5), values));
  const {page, panel} = await open(t, {data, focused: true});
  await focusedWidth(page, panel, 770);
  await panel.locator('.compact-toggle').click();
  await waitLayout(page);
  const compact = await width(panel);
  const local = await paths(panel);
  await page.reload();
  await waitLayout(page);
  assert.ok(Math.abs(compact - await width(panel)) < 0.1, 'compact plot width changed on reload');
  assert.deepEqual(local, await paths(panel));
  assert.ok(compact > 792, 'base compact captions leave space for a 20-second window');
});

test('dense means retain gaps, full interval cadence, clipped edges and localized inspection without raw coverage', async t => {
  const data = Array.from({length: 3601}, (_, i) => {
    const value = i < 1798 ? 2 : i === 1798 ? 8 : i === 1799 ? 12 : 50;
    return snapshot(stamp(i / 2), i === 1800 || i === 1801 ? [] : [['CPU', value]]);
  });
  const {page, panel, fixture} = await open(t, {data, span: 1800.25});
  const requests = fixture.requests.length;
  await dashboardWidth(page, 770);
  assert.equal(await panel.locator('.dynamic-zoom-data').count(), 0);
  const interval = at => panel.locator(`.hit[data-interval-start="${stamp(at)}"]`);
  assert.equal(await interval(900).count(), 0);
  assert.equal(await interval(899).getAttribute('data-value'), '10');
  // The occupied left edge sees 16 means with weights 31, 29, ..., 1.
  assert.equal(await interval(899).getAttribute('aria-label'),
    'CPU mean 10 (2.97), 2026-01-01 03:14:59 UTC+03:00 – 2026-01-01 03:15:00 UTC+03:00');
  assert.match(await interval(901).getAttribute('aria-label'), /mean 50 \(50\)/);
  assert.equal(await interval(1800).getAttribute('data-interval-end'), stamp(1800.25));
  const layers = await paths(panel);
  assert.equal(layers.length, 2);
  const last = layers[1][1].slice(2, -2).split(' L ');
  assert.equal(last[last.length / 2 - 1].split(' ')[0], '788');
  await dashboardWidth(page, 1440);
  assert.match(await interval(899).getAttribute('aria-label'), /mean 10 \(3\.78\)/);
  await dashboardWidth(page, 770);
  assert.deepEqual(await paths(panel), layers);
  assert.equal(fixture.requests.length, requests);
});
