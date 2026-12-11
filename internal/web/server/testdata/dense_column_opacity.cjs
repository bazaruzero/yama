const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {family, from, launch, snapshot} = require('./dynamic_fixture.cjs');

const wait = 'Wait Event Types';
const lockColor = [247, 33, 7];
const panelColor = [255, 253, 250];
const graphsYAML = `graphs:
  - name: ${wait}
    column_chart: true
    transparency: 100
    metric:
      - {name: we.CPU, color_hex: "#3EA31C"}
      - {name: we.IO, color_hex: "#264CC7"}
      - {name: we.Lock, color_hex: "#F72107"}
  - name: Single
    column_chart: true
    transparency: 100
    metric: we.Lock
  - name: Adjacent
    column_chart: true
    transparency: 100
    metric: [total, {name: we.Lock, color_hex: "#F72107"}]
  - name: Dynamic
    column_chart: true
    transparency: 100
    family: wait_activity
`;

let browser;

before(async () => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });

const timestamp = seconds => new Date(Date.parse(from) + seconds * 1000).toISOString();
const view = hours => '?' + new URLSearchParams({from, to: timestamp(hours * 3600), refresh: 'off'});
const graph = (page, name) => page.locator('.panel').filter({has: page.getByRole('heading', {name, exact: true})});
const plot = (page, name = wait) => graph(page, name).locator('svg.chart');

const readings = () => [['CPU', 1], ['IO', 1], ['Lock', 8]];
function useHistory(fixture, hours, values = readings, cadence = 5) {
  fixture.useSnapshots(Array.from({length: hours * 3600 / cadence}, (_, index) =>
    snapshot(timestamp(index * cadence), values(index))));
}

async function open(t, fixture, hours, {deviceScaleFactor = 1, panel, width = 880} = {}) {
  const context = await browser.newContext({viewport: {width, height: 860}, deviceScaleFactor});
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  const route = panel ? 'chart' + view(hours) + '&panel=' + encodeURIComponent(panel) : view(hours);
  assert.ok((await page.goto(fixture.origin + '/' + route)).ok());
  return page;
}

async function pixels(page, points) {
  const image = await page.screenshot({scale: 'device'});
  return page.evaluate(async ({source, points}) => {
    const img = new Image();
    img.src = source;
    await img.decode();
    const canvas = document.createElement('canvas');
    canvas.width = img.width;
    canvas.height = img.height;
    const context = canvas.getContext('2d');
    context.drawImage(img, 0, 0);
    return points.map(({x, y}) => Array.from(context.getImageData(
      Math.floor(x * devicePixelRatio), Math.floor(y * devicePixelRatio), 1, 1
    ).data.slice(0, 3)));
  }, {source: 'data:image/png;base64,' + image.toString('base64'), points});
}

function sameColor(actual, expected, where, tolerance = 6) {
  const mismatch = actual.find(pixel => pixel.some((channel, i) => Math.abs(channel - expected[i]) > tolerance));
  assert.ok(!mismatch, where + ' expected ' + expected + ', found ' + mismatch);
}

async function bandGeometry(svg, barSelector, sharedWith) {
  await svg.scrollIntoViewIfNeeded();
  return svg.evaluate((chart, {barSelector, sharedWith}) => {
    const marks = chart.querySelectorAll(barSelector);
    const middle = Math.floor(marks.length / 2);
    const mark = marks[middle];
    const box = mark.getBoundingClientRect();
    const next = marks[middle + 1]?.getBoundingClientRect();
    const commonTop = sharedWith ? Math.max(box.top,
      mark.parentElement.querySelector(sharedWith).getBoundingClientRect().top) : box.top;
    const grid = Array.from(chart.querySelectorAll('line.grid'), line => line.getBoundingClientRect());
    const inside = grid.find(line => line.y > commonTop + 7 && line.y < box.bottom - 7);
    if (!inside) throw new Error('Fixture needs a horizontal grid line inside the color band');
    return {width: box.width, gap: next ? next.left - box.right : null, plotWidth: inside.width, left: inside.left, y: inside.y,
      top: grid[0].y, x: box.left + box.width / 2, fill: getComputedStyle(mark).fill};
  }, {barSelector, sharedWith});
}

async function bandPixels(page, svg, barSelector, {sharedWith, span = 100} = {}) {
  await page.mouse.move(1, 1);
  const geometry = await bandGeometry(svg, barSelector, sharedWith);
  const scale = await page.evaluate(() => devicePixelRatio);
  const crosses = Array.from({length: span * scale}, (_, index) => geometry.x - span / 2 + index / scale);
  const paint = await pixels(page, [
    ...crosses.map(x => ({x, y: geometry.y})),
    ...crosses.map(x => ({x, y: geometry.y + 5})),
    {x: geometry.x, y: geometry.top},
    {x: geometry.x, y: geometry.top + 5},
  ]);
  const grid = paint.slice(-2);
  assert.ok(grid[0].some((channel, i) => Math.abs(channel - grid[1][i]) > 4), 'grid remains visible in open space');
  return {geometry, onGrid: paint.slice(0, crosses.length), besideGrid: paint.slice(crosses.length, -2)};
}

async function dragRange(page, svg, start, end) {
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

async function swapChart(page, svg, action) {
  const original = await svg.elementHandle();
  const response = page.waitForResponse(reply =>
    new URL(reply.url()).pathname === '/chart' && reply.request().headers()['hx-request'] === 'true');
  await action();
  assert.ok((await response).ok());
  await original.waitForElementState('hidden');
}

const lock = '.stack-bar[data-series="we.Lock"]';

for (const [hours, resolution, scale] of [[3, 'raw', 1], [6, 'interval', 2]]) {
  test('the Lock band covers the grid in ' + resolution + ' columns at DPR ' + scale, {timeout: 30000}, async t => {
    const fixture = await launch(t, family, {namedStack: true, graphsYAML});
    useHistory(fixture, hours);
    const page = await open(t, fixture, hours, {deviceScaleFactor: scale, panel: hours === 6 ? wait : undefined});
    const svg = plot(page);
    assert.equal((await svg.getAttribute('data-resolution')) ?? 'raw', resolution);
    assert.equal(await svg.locator(lock).count(), 2160);
    const {geometry, onGrid, besideGrid} = await bandPixels(page, svg, lock);
    assert.ok(geometry.width * scale < 1, 'fixture has subpixel columns');
    sameColor(onGrid, lockColor, 'Lock on the grid');
    sameColor(besideGrid, lockColor, 'Lock beside the grid');
  });
}

test('dense single, adjacent and dynamic columns cover the grid in their occupied bands', {timeout: 30000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  useHistory(fixture, 3);
  const page = await open(t, fixture, 3);
  const single = await bandPixels(page, plot(page, 'Single'), '.metric-bar');
  sameColor(single.onGrid, [217, 125, 69], 'single series on the grid');

  const adjacent = await bandPixels(page, plot(page, 'Adjacent'), '.metric-bar[data-series="we.Lock"]',
    {sharedWith: '.metric-bar[data-series="total"]'});
  for (let i = 0; i < adjacent.onGrid.length; i++) {
    sameColor([adjacent.onGrid[i]], adjacent.besideGrid[i], 'grid below adjacent colors', 2);
    assert.ok(adjacent.onGrid[i][1] < 150, 'covered pixels use the series colors');
  }

  const dynamic = await bandPixels(page, plot(page, 'Dynamic'), '.stack-bar[data-series="Lock"]');
  const color = dynamic.geometry.fill.match(/\d+/g).map(Number);
  sameColor(dynamic.onGrid, color, 'dynamic Lock on the grid');
});

test('close timestamps keep the existing spacing elsewhere in a sparse plot', {timeout: 30000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  const history = Array.from({length: 90}, (_, i) => snapshot(timestamp(i * 40), readings()));
  fixture.useSnapshots(history);
  const page = await open(t, fixture, 1, {panel: wait});
  const svg = plot(page);
  const selected = `.stack-column[data-time="${timestamp(960).replace('.000Z', 'Z')}"] ${lock}`;
  const sparse = await bandPixels(page, svg, selected);
  assert.ok(sparse.besideGrid.some(pixel => pixel[1] > 170), 'sparse fixture shows column gaps');

  fixture.useSnapshots([...history.slice(0, 60), snapshot(timestamp(2361), readings()), ...history.slice(60)]);
  await swapChart(page, svg, () => page.getByRole('button', {name: 'Refresh now'}).click());
  const mixed = await bandPixels(page, svg, selected);
  for (let i = 0; i < mixed.besideGrid.length; i++) {
    sameColor([mixed.besideGrid[i]], sparse.besideGrid[i], 'spacing in the spacious part of the chart', 4);
  }
});

test('columns less than two pixels apart cover unresolved gutters', {timeout: 30000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  fixture.useSnapshots(Array.from({length: 480}, (_, i) => snapshot(timestamp(2.5 + i * 5), readings())));
  const page = await open(t, fixture, 2 / 3, {panel: wait});
  const band = await bandPixels(page, plot(page), lock);
  assert.ok(band.geometry.width > 1 && band.geometry.width < 1.6, 'fixture straddles the one-pixel cutoff');
  sameColor(band.onGrid, lockColor, 'Lock at near-pixel spacing');
});

for (const [within, between, label, scale, width] of [[20, 23, 'wide', 1, 880], [5, 11, 'thin', 1, 880], [5, 11, 'thin', 2, 460]]) {
  test('irregular spacing keeps visible gaps between ' + label + ' dense pairs at DPR ' + scale, {timeout: 30000}, async t => {
    const fixture = await launch(t, family, {namedStack: true, graphsYAML});
    const period = within + between;
    const history = Array.from({length: Math.floor(3600 / period) - 1}, (_, index) => {
      const first = index * period + within;
      return [first, first + within];
    }).flat();
    fixture.useSnapshots(history.map(seconds => snapshot(timestamp(seconds), readings())));
    const page = await open(t, fixture, 1, {panel: wait, deviceScaleFactor: scale, width});
    const svg = plot(page);
    const {y} = await bandGeometry(svg, lock);
    const gaps = await svg.evaluate((chart, selector) => {
      const boxes = Array.from(chart.querySelectorAll(selector), mark => mark.getBoundingClientRect());
      return boxes.slice(12, -12).map((current, index) => [boxes[index + 11].right, current.left]);
    }, lock);
    const center = ([left, right]) => ({x: (left + right) / 2, y: y + 5});
    const subpixel = gaps.filter(([left, right]) => (right - left) * scale < 1).map(center);
    const visible = gaps.filter(([left, right]) =>
      (right - left) * scale >= 1 && Math.ceil(left * scale) + 1 > right * scale).map(center);
    assert.ok(subpixel.length > 30 && visible.length > 10, 'fixture has both narrow gaps and discernible irregular spacing');

    const paint = await pixels(page, [...subpixel, ...visible]);
    sameColor(paint.slice(0, subpixel.length), lockColor, 'subpixel gutters within pairs');
    assert.ok(paint.slice(subpixel.length).every(pixel => pixel[1] > 100), 'background separates densely painted pairs');
  });
}

for (const [hours, zoom] of [[1, 'local'], [3, 'fetched']]) {
  test('subpixel gaps stay solid after ' + zoom + ' drag zoom into a 24-minute raw range', {timeout: 30000}, async t => {
    const fixture = await launch(t, family, {namedStack: true, graphsYAML});
    useHistory(fixture, hours, readings, 2);
    const page = await open(t, fixture, hours, {panel: wait, width: 1850});
    const svg = plot(page);
    const queries = fixture.requests.length;
    const originalFrom = await svg.getAttribute('data-from');
    const drag = () => dragRange(page, svg, 0.25, 0.25 + 24 / (hours * 60));
    if (zoom === 'local') {
      await drag();
      assert.equal(fixture.requests.length, queries, 'local zoom reuses the history');
    } else {
      await swapChart(page, svg, drag);
      assert.ok(fixture.requests.length > queries, 'zoom fetches the original readings');
    }
    assert.notEqual(await svg.getAttribute('data-from'), originalFrom);
    assert.equal(await svg.getAttribute('data-resolution'), null);
    assert.equal(await svg.locator('.zoom-selection').count(), 0);
    assert.ok(Math.abs(await svg.locator(lock).count() - 720) <= 3, 'selection has about 24 minutes of raw observations');

    const {geometry, onGrid, besideGrid} = await bandPixels(page, svg, lock);
    assert.ok(geometry.width > 1 && geometry.width + geometry.gap > 2, 'centers are over two pixels apart');
    assert.ok(geometry.gap > 0 && geometry.gap < 1, 'painted edges are less than a pixel apart');
    sameColor(onGrid, lockColor, 'Lock on the grid after zoom');
    sameColor(besideGrid, lockColor, 'Lock beside the grid after zoom');
  });
}

test('dense painting preserves missing and measured zero segments and an isolated observation', {timeout: 30000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  useHistory(fixture, 3, index => {
    if (index >= 1200 && index < 1400) return [];
    const base = [['CPU', 1 + index % 2], ['IO', 1]];
    if (index >= 600 && index < 800) return [...base, ['Lock', 0]];
    if (index >= 800 && index < 1200 && index !== 1000) return base;
    return [...base, ['Lock', 8]];
  });
  const page = await open(t, fixture, 3);
  const svg = plot(page);
  const geometry = await bandGeometry(svg, lock);
  const at = index => ({x: geometry.left + (index / 2160) * geometry.plotWidth, y: geometry.y + 5});
  const nearIsolated = Array.from({length: 5}, (_, i) => ({...at(1000), x: at(1000).x + i - 2}));
  const paint = await pixels(page, [at(700), at(900), at(1300), ...nearIsolated]);
  sameColor(paint.slice(0, 3), panelColor, 'zero, absent Lock and empty interval');
  assert.ok(paint.slice(3).some(([r, g, b]) => r >= 239 && g <= 60 && b <= 24), 'isolated Lock stays visible');

  const dynamicGeometry = await bandGeometry(plot(page, 'Dynamic'), '.stack-bar[data-series="Lock"]');
  const dynamicGap = await pixels(page, [{x: dynamicGeometry.left + (1300 / 2160) * dynamicGeometry.plotWidth,
    y: dynamicGeometry.y + 5}]);
  sameColor(dynamicGap, panelColor, 'dynamic empty snapshots expose the background');

  await svg.scrollIntoViewIfNeeded();
  const inspection = await bandGeometry(svg, lock);
  const moveTo = index => page.mouse.move(inspection.left + (index / 2160) * inspection.plotWidth, inspection.y + 5);
  const tooltip = graph(page, wait).locator('.chart-tooltip');
  await moveTo(700);
  await tooltip.waitFor({state: 'visible'});
  const zeroReading = tooltip.locator('.reading-row').filter({hasText: /Lock · 0/});
  assert.equal(await zeroReading.textContent(), 'Lock · 0.00');
  await moveTo(900);
  const text = await tooltip.innerText();
  assert.match(text, /^CPU · [12]/m);
  assert.ok(!text.includes('Lock'));
});

test('resizing and local zoom restore individually spaced columns without refetching', {timeout: 30000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  useHistory(fixture, 1, readings, 20);
  const page = await open(t, fixture, 1, {panel: wait});
  const svg = plot(page);
  const queryCount = fixture.requests.length;
  const fromBefore = await svg.getAttribute('data-from');
  const initial = await bandPixels(page, svg, lock);
  assert.ok(initial.geometry.gap > 0 && initial.geometry.gap < 1);
  sameColor(initial.onGrid, lockColor, 'narrow standalone chart');

  await page.setViewportSize({width: 1680, height: 860});
  const wide = await bandPixels(page, svg, lock);
  assert.ok(wide.geometry.gap >= 1);
  assert.ok(wide.besideGrid.some(pixel => pixel[1] > 65), 'spacing is visible when columns fit');

  await page.setViewportSize({width: 880, height: 860});
  sameColor((await bandPixels(page, svg, lock)).onGrid, lockColor, 'resized back to subpixel spacing');
  assert.equal(await svg.getAttribute('data-from'), fromBefore);

  await dragRange(page, svg, 0.25, 0.5);
  assert.notEqual(await svg.getAttribute('data-from'), fromBefore, 'zoom changes the time range');
  assert.equal(fixture.requests.length, queryCount, 'resize and local zoom reuse the loaded history');
  const zoomed = await bandPixels(page, svg, lock);
  assert.ok(zoomed.geometry.gap >= 1);
  assert.ok(zoomed.besideGrid.some(pixel => pixel[1] > 100), 'short raw range exposes column gaps');
  assert.ok(zoomed.onGrid.some(pixel => pixel.every((channel, i) => channel === lockColor[i])),
    'zoomed columns still paint their base color over the grid');

  await swapChart(page, svg, () => graph(page, wait).locator('.zoom-reset').click());
  assert.equal(await svg.getAttribute('data-from'), fromBefore);
  sameColor((await bandPixels(page, svg, lock)).onGrid, lockColor, 'reset restores solid dense columns');
});

test('fetched interval zoom, series selection and refresh preserve paint and interval readings', {timeout: 35000}, async t => {
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  useHistory(fixture, 6);
  const page = await open(t, fixture, 6, {panel: wait});
  const svg = plot(page);
  const queryCount = fixture.requests.length;
  const interval = await bandPixels(page, svg, lock);
  assert.equal(await svg.getAttribute('data-resolution'), 'interval');
  sameColor(interval.onGrid, lockColor, 'averaged standalone chart');
  await page.mouse.move(interval.geometry.x, interval.geometry.y + 10);
  const tooltip = graph(page, wait).locator('.chart-tooltip');
  await tooltip.waitFor({state: 'visible'});
  const intervalReading = tooltip.locator('.reading-row').filter({hasText: /Lock · mean 8/});
  assert.equal(await intervalReading.textContent(), 'Lock · mean 8');
  assert.equal(await svg.locator('.crosshair').getAttribute('visibility'), 'visible');

  await swapChart(page, svg, () => dragRange(page, svg, 0.25, 0.25 + 1 / 24));
  assert.ok(fixture.requests.length > queryCount, 'zoom fetches the raw selection');
  assert.equal(await svg.getAttribute('data-resolution'), null);
  assert.ok(Math.abs(await svg.locator(lock).count() - 180) <= 3, '15-minute zoom shows the original samples');

  await swapChart(page, svg, () => graph(page, wait).locator('.zoom-reset').click());
  assert.equal(await svg.getAttribute('data-resolution'), 'interval');
  await swapChart(page, svg, () => graph(page, wait).locator('button[data-series="we.Lock"]').press('Enter'));
  assert.equal(await svg.locator('.stack-bar[data-series="we.CPU"]').count(), 0);
  sameColor((await bandPixels(page, svg, lock)).onGrid, lockColor, 'selected Lock retains its color');
  await swapChart(page, svg, () => page.getByRole('button', {name: 'Refresh now'}).click());
  sameColor((await bandPixels(page, svg, lock)).onGrid, lockColor, 'refresh keeps the selected band solid');
});

test('omitted and lower opacity settings still let the grid show through dense columns', {timeout: 30000}, async t => {
  const settings = [['Default', undefined], ['Half', 50], ['Clear', 0]];
  const graphsYAML = 'graphs:\n' + settings.map(([name, opacity]) => [
    '  - name: ' + name,
    '    column_chart: true',
    '    metric: we.Lock',
    '    color_hex: "#F72107"',
    ...(opacity === undefined ? [] : ['    transparency: ' + opacity]),
  ].join('\n')).join('\n') + '\n';
  const fixture = await launch(t, family, {namedStack: true, graphsYAML});
  useHistory(fixture, 3);
  const page = await open(t, fixture, 3);
  for (const [name, opacity] of settings) {
    const band = await bandPixels(page, plot(page, name), '.metric-bar');
    const middle = band.besideGrid.length / 2;
    assert.ok(band.onGrid[middle].some((channel, i) => Math.abs(channel - band.besideGrid[middle][i]) > 4),
      name + ' shows the grid');
    if (opacity === 0) sameColor(band.besideGrid, panelColor, 'zero opacity exposes the background');
    else assert.ok(band.besideGrid.every(pixel => pixel[1] > 85), name + ' keeps its fainter color');
  }
});
