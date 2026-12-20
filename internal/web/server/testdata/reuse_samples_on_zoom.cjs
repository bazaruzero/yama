#!/usr/bin/env node
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {after, before, test} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, isBrowserTabIcon} = require('./dashboard_fixture.cjs');

const {fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');

const host = '127.0.0.1';
const hour = ['2026-01-01T00:00:00.123456789Z', '2026-01-01T01:00:00.123456789Z'];
const five = ['2026-01-01T00:15:00.123456789Z', '2026-01-01T00:20:00.123456789Z'];
const points = Array.from({length: 61}, (_, minute) => ({
  timestamp: new Date(Date.parse(hour[0]) + minute * 60000).toISOString().replace('.123Z', '.123456789Z'),
  value: minute,
}));
const stored = {reads: points, writes: points, commits: points};

function denseSeries(count, step, offset = 0) {
  return Array.from({length: count}, (_, i) => ({
    timestamp: new Date(Date.parse(hour[0]) + (offset + i * step) * 1000).toISOString().replace('.123Z', '.123456789Z'),
    value: i % 6,
  }));
}
const observed = [];
let agent, processWeb, directory, browser, origin, hold;

function nanos(time) {
  const [second, fraction] = time.slice(0, -1).split('.');
  return BigInt(Date.parse(second + 'Z')) * 1000000n + BigInt((fraction || '').padEnd(9, '0'));
}

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

before(async () => {
  agent = http.createServer(async (request, response) => {
    const url = new URL(request.url, 'http://' + host);
    if (serveSource(url, response)) return;
    assert.equal(url.searchParams.get('source'), fixtureSource.source_id);
    const metric = /^\/api\/v1\/metrics\/([^/]+)\/data$/.exec(url.pathname)?.[1];
    if (!stored[metric]) return response.writeHead(404).end();
    const from = url.searchParams.get('from'), to = url.searchParams.get('to');
    observed.push({metric, from, to});
    if (hold?.metric === metric) {
      const gate = hold;
      hold = undefined;
      gate.started();
      await gate.release;
    }
    const samples = stored[metric].filter(p => nanos(p.timestamp) >= nanos(from) && nanos(p.timestamp) <= nanos(to));
    const json = JSON.stringify(samples, (_, value) => Object.is(value, -0) ? 'negative-zero' : value);
    response.writeHead(200, pointHeaders()).end(json.replaceAll('"negative-zero"', '-0'));
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  directory = await mkdtemp(path.join(tmpdir(), 'yama-zoom-'));
  const config = path.join(directory, 'webui.yaml'), graphs = path.join(directory, 'graphs.yaml');
  try {
    await writeFile(config, 'agent:\n  host: '+host+'\n  port: '+agentPort+'\nui:\n  listen: '+host+':'+port+'\nrefresh:\n  interval: 10s\n');
    await writeFile(graphs, `graphs:
  - name: Metrics
    metric:
      - name: writes
        color_hex: "#3EA31C"
      - reads
  - name: Other
    metric: commits
    color_hex: "#E53935"
    column_chart: true
`);
  } finally {
    await new Promise(resolve => reservation.close(resolve));
  }
  origin = 'http://' + host + ':' + port;
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  processWeb = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  let output = '', error;
  processWeb.on('error', e => { error = e; });
  processWeb.stderr.on('data', chunk => { output += chunk; });
  const deadline = Date.now() + 5000;
  while (!output.includes('dashboard listening')) {
    if (error) throw error;
    if (processWeb.exitCode !== null || Date.now() > deadline) throw Error(output || 'Startup timeout');
    await delay(25);
  }
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});

after(async () => {
  await browser?.close();
  if (processWeb?.pid && processWeb.exitCode === null) {
    const stopped = once(processWeb, 'exit');
    processWeb.kill();
    await stopped;
  }
  if (agent?.listening) await new Promise(resolve => agent.close(resolve));
  if (directory) await rm(directory, {recursive: true, force: true});
});

const fixed = {from: hour[0], to: hour[1], refresh: 'off', 'p.Metrics.series': 'reads',
  'p.Other.from': five[0], 'p.Other.to': five[1], note: 'keep'};
async function dashboard(t, query = fixed, setup, timezoneId = 'Europe/Moscow') {
  const context = await browser.newContext({timezoneId, viewport: {width: 1280, height: 960}});
  t.after(() => context.close());
  const page = await context.newPage();
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(() => assert.deepEqual(errors, [], 'uncaught browser errors'));
  if (setup) await setup(page);
  await page.goto(origin + '/agents/default/?' + new URLSearchParams(query));
  await showGraphs(page);
  return page;
}

const panel = page => page.locator('[data-panel="Metrics"]');
async function startDrag(page, start = 180, end = 240, target = panel(page), startY = 400) {
  // Give the plot 720 screen pixels (five seconds each in the one-hour fixture)
  // so real mouse gestures select independently known, exact time bounds.
  const chart = target.locator('svg.chart');
  await chart.evaluate(async svg => {
    svg.style.cssText = 'position:fixed;left:20px;top:300px;width:720px;height:260px;max-width:none;z-index:5';
    const surface = window.YamaChartLayout?.surface(svg);
    if (surface && surface !== svg) {
      // Set the same exact test coordinate system after the focused view reflows.
      await new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)));
      surface.removeAttribute('transform');
    }
    const {plotLeft, plotRight} = svg.dataset;
    svg.setAttribute('viewBox', plotLeft + ' 0 ' + (Number(plotRight) - Number(plotLeft)) + ' 260');
    svg.setAttribute('preserveAspectRatio', 'none');
  });
  await page.mouse.move(20 + start, startY);
  await page.mouse.down();
  await page.mouse.move(20 + end, 400);
}

async function drag(page, start, end) {
  await startDrag(page, start, end);
  await page.mouse.up();
}

async function traffic(page, action) {
  const browser = [], mark = observed.length;
  const watch = request => {
    if (!isBrowserTabIcon(request, origin)) browser.push(new URL(request.url()).pathname);
  };
  page.on('request', watch);
  try {
    await action();
    await delay(350); // Start a new observation window after every action.
    return {browser, agent: observed.slice(mark)};
  } finally { page.off('request', watch); }
}
const quiet = {browser: [], agent: []};

test('configured line color survives local zoom and refresh', async t => {
  const page = await dashboard(t, {...fixed, 'p.Metrics.series': 'writes'});
  const graph = panel(page);
  async function checkColors() {
    assert.equal(await graph.locator('path.line').getAttribute('style'), 'stroke:#3EA31C');
    assert.deepEqual(await graph.locator('linearGradient stop').evaluateAll(stops =>
      stops.map(stop => stop.getAttribute('stop-color'))), ['#3EA31C', '#3EA31C']);
    assert.equal(await graph.locator('.legend-chip[data-series="writes"]').getAttribute('style'), '--series-color:#3EA31C');
    assert.equal(await graph.locator('.legend-chip[data-series="reads"]').getAttribute('style'), '--series-color:#3f72af');
    await graph.locator('.hit').nth(1).hover();
    assert.equal(await graph.locator('.chart-tooltip .reading-row').evaluate(row =>
      row.style.getPropertyValue('--series-color')), '#3EA31C');
  }
  await checkColors();
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  await checkColors();
  const refresh = await traffic(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.deepEqual(refresh.agent.filter(r => r.metric === 'writes'), expectedAgent(['writes'], five));
  await checkColors();
});

test('configured column fill survives local zoom', async t => {
  const query = {...fixed};
  delete query['p.Other.from'];
  delete query['p.Other.to'];
  const page = await dashboard(t, query);
  const graph = page.locator('[data-panel="Other"]');
  const fills = () => graph.locator('.metric-bar').evaluateAll(bars =>
    [...new Set(bars.map(bar => bar.getAttribute('fill')))]);
  assert.deepEqual(await fills(), ['#E53935']);
  assert.deepEqual(await traffic(page, async () => {
    await startDrag(page, 180, 240, graph);
    await page.mouse.up();
  }), quiet);
  assert.deepEqual(await fills(), ['#E53935']);
  assert.equal(await graph.locator('.legend-chip').getAttribute('style'), '--series-color:#E53935');
});

test('paused five-minute zoom reuses original readings without a request', async t => {
  const page = await dashboard(t);
  const target = panel(page);
  const sibling = page.locator('[data-panel="Other"]');
  const otherStamp = await sibling.locator('[data-updated-at]').getAttribute('data-updated-at');
  const previous = await page.evaluate(() => history.length);
  const stamp = await target.locator('[data-updated-at]').getAttribute('data-updated-at');
  await target.locator('.legend-toggle').click();
  const focusedSeries = target.locator('button[data-series="writes"]');
  await focusedSeries.focus();
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.equal(await focusedSeries.evaluate(button => button === document.activeElement), true,
    'local redraw should restore the focused legend series');
  const expected = new URLSearchParams({...fixed, 'zoom.from': five[0], 'zoom.to': five[1], source: fixtureSource.source_id});
  assert.deepEqual([...new URL(page.url()).searchParams].sort(), [...expected].sort());
  assert.equal(await page.evaluate(() => history.length), previous + 1);
  assert.deepEqual(await sibling.locator('svg.chart').evaluate(svg => [svg.dataset.from, svg.dataset.to]), five);
  assert.equal(await sibling.locator('[data-updated-at]').getAttribute('data-updated-at'), otherStamp);
  assert.ok(await sibling.locator('.panel-range').isDisabled());
  assert.equal(await target.locator('[data-updated-at]').getAttribute('data-updated-at'), stamp);
  assert.equal(await target.locator('button[data-series="reads"] .legend-current').innerText(), '20');
  assert.equal(await target.locator('button[data-series="reads"] .legend-mean').innerText(), '17.50');
  assert.equal(await target.locator('.hit').count(), 6);
  await target.locator('.hit').first().hover();
  assert.equal(await target.locator('.chart-tooltip time').innerText(), '2026-01-01 03:15:00.123456789 UTC+03:00');
  assert.equal(await target.locator('.chart-tooltip .reading').innerText(), 'reads · 15.00');
});

function originalData(t, metric, samples) {
  const before = stored[metric];
  stored[metric] = samples;
  t.after(() => { stored[metric] = before; });
}

async function assertHorizontalGuide(graph, pointerY) {
  const guide = graph.locator('.crosshair-horizontal');
  assert.equal(await guide.count(), 1, 'inspection draws one horizontal guide');
  const geometry = await guide.evaluate(line => {
    const chart = line.ownerSVGElement;
    const matrix = line.getScreenCTM();
    const start = new DOMPoint(line.x1.baseVal.value, line.y1.baseVal.value).matrixTransform(matrix).toJSON();
    const end = new DOMPoint(line.x2.baseVal.value, line.y2.baseVal.value).matrixTransform(matrix).toJSON();
    const grid = chart.querySelector('line.grid');
    const edges = [grid.x1.baseVal.value, grid.x2.baseVal.value].map(x =>
      new DOMPoint(x, grid.y1.baseVal.value).matrixTransform(grid.getScreenCTM()).x);
    const paint = node => {
      const style = getComputedStyle(node);
      return [style.stroke, style.strokeWidth, style.strokeDasharray];
    };
    return {visibility: getComputedStyle(line).visibility, start, end, edges,
      horizontal: paint(line), vertical: paint(chart.querySelector('.crosshair'))};
  });
  assert.equal(geometry.visibility, 'visible');
  assert.ok(Math.abs(geometry.start.y - pointerY) < 0.05 && Math.abs(geometry.end.y - pointerY) < 0.05,
    'the horizontal guide tracks screen height at both ends');
  assert.ok(Math.abs(geometry.start.x - geometry.edges[0]) < 0.05 &&
    Math.abs(geometry.end.x - geometry.edges[1]) < 0.05, 'the guide ends at both plot edges');
  assert.deepEqual(geometry.horizontal, geometry.vertical, 'the guide shares the vertical stroke and dashes');
}

async function assertGuidesCleared(graph) {
  assert.equal(await graph.locator('.crosshair, .crosshair-horizontal').evaluateAll(lines =>
    lines.some(line => getComputedStyle(line).visibility === 'visible')), false);
}

test('named-series hover shows the readings at the same timestamp', async t => {
  const query = {...fixed};
  delete query['p.Metrics.series'];
  originalData(t, 'writes', points.map((point, minute) => ({
    timestamp: minute === 16 ? '2026-01-01T00:16:01.123456789Z' : point.timestamp,
    value: point.value + 100,
  })));
  const page = await dashboard(t, query);
  const graph = panel(page);
  const tip = graph.locator('.chart-tooltip');
  const hover = minute => graph.locator(`.hit[data-series="reads"][data-time="${points[minute].timestamp}"]`).hover();

  const hit = graph.locator(`.hit[data-series="reads"][data-time="${points[15].timestamp}"]`);
  const box = await hit.boundingBox();
  assert.ok(box);
  const x = Math.round(box.x + box.width / 2);
  const vertical = graph.locator('.crosshair');
  let sampleX;
  for (const fraction of [0.25, 0.75]) {
    const y = Math.round(box.y + box.height * fraction);
    assert.equal(await hit.evaluate((node, {x, y}) => document.elementFromPoint(x, y) === node, {x, y}), true);
    await page.mouse.move(x, y);
    assert.deepEqual(await tip.locator('.reading-row').allTextContents(), ['writes · 115.00', 'reads · 15.00']);
    assert.equal(await tip.locator('time').getAttribute('datetime'), points[15].timestamp);
    const inspectedX = await vertical.getAttribute('x1');
    sampleX ??= inspectedX;
    assert.equal(inspectedX, sampleX, 'the vertical guide stays on the inspected sample');
    assert.equal(await vertical.getAttribute('visibility'), 'visible');
    await assertHorizontalGuide(graph, y);
  }
  await graph.locator('.label-x').first().hover();
  await assertGuidesCleared(graph);
  assert.equal(await tip.isVisible(), false);

  await hover(16);
  assert.equal(await tip.locator('.reading').innerText(), 'reads · 16.00');

  const single = page.locator('[data-panel="Other"]');
  await single.locator('.hit').first().hover();
  assert.equal(await single.locator('.chart-tooltip .reading').innerText(), 'commits · 15.00');
});

test('interval hover traces the midpoint and clears both guides in an empty interval', async t => {
  const sampleStart = Date.parse(hour[0]);
  const gapStart = sampleStart + 3 * 3600000;
  const gapEnd = gapStart + 120000;
  const end = '2026-01-01T06:00:00.123456789Z';
  const samples = denseSeries(4320, 5).filter(({timestamp}) =>
    Date.parse(timestamp) < gapStart || Date.parse(timestamp) >= gapEnd);
  originalData(t, 'reads', samples.map(sample => ({...sample, value: 42})));
  const page = await dashboard(t, {...fixed, to: end});
  const graph = panel(page);
  const svg = graph.locator('svg.chart');
  const gapFraction = ((gapStart + gapEnd) / 2 - sampleStart) / (Date.parse(end) - sampleStart);
  const {occupied, gap, left, right} = await svg.evaluate((svg, gapFraction) => {
    const grid = svg.querySelector('line.grid');
    const screen = grid.getScreenCTM();
    const {plotTop, plotBottom} = svg.dataset;
    const plotY = (Number(plotTop) + Number(plotBottom)) / 2;
    const start = new DOMPoint(grid.x1.baseVal.value, plotY).matrixTransform(screen);
    const end = new DOMPoint(grid.x2.baseVal.value, plotY).matrixTransform(screen);
    // Chrome can hit a subpixel cell just outside the plot after rounding.
    // Keep the integer mouse location inside the actual plot as well.
    const y = Math.round(start.y);
    const occupied = [...svg.querySelectorAll('.hit[data-interval-start]')].slice(0, 20).map(hit => {
      const box = hit.getBoundingClientRect();
      return {x: Math.round(box.x + box.width / 2), y, start: hit.dataset.intervalStart, end: hit.dataset.intervalEnd};
    }).find(point => point.x > start.x && point.x < end.x &&
      document.elementFromPoint(point.x, point.y)?.dataset.intervalStart === point.start);
    return {occupied, left: start.x, right: end.x, gap: {x: Math.round(start.x + (end.x - start.x) * gapFraction), y}};
  }, gapFraction);
  assert.ok(occupied, 'the dense fixture has a native hit in an occupied interval');
  await page.mouse.move(occupied.x, occupied.y);
  const tip = graph.locator('.chart-tooltip');
  assert.equal(await tip.locator('.reading').innerText(), 'reads · mean 42');
  assert.equal(await tip.locator('time').getAttribute('datetime'), occupied.start);
  const vertical = graph.locator('.crosshair');
  const midpoint = (Date.parse(occupied.start) + Date.parse(occupied.end)) / 2;
  const expectedX = left + (right - left) * (midpoint - sampleStart) / (Date.parse(end) - sampleStart);
  const positionedX = await vertical.evaluate(line =>
    new DOMPoint(line.x1.baseVal.value, line.y1.baseVal.value).matrixTransform(line.getScreenCTM()).x);
  assert.equal(await vertical.getAttribute('visibility'), 'visible');
  assert.ok(Math.abs(positionedX - expectedX) < 0.05, 'the vertical guide traces the occupied interval midpoint');
  await assertHorizontalGuide(graph, occupied.y);

  await page.mouse.move(gap.x, gap.y);
  assert.equal(await tip.isVisible(), false, 'an empty interval offers no readings');
  await assertGuidesCleared(graph);
});

// Compare the actual browser and Go renderers before timezone localization.
// This also exercises magnitudes whose very wide decimal labels leave no room
// for a mouse gesture in the server's fixed viewBox.
test('detached renderer agrees with Go on identical selected observations', async t => {
  for (const [name, values] of [
    ['large decimals and duplicate instants', [10000000000001.25, 10000000000001.375, 10000000000003.125]],
    ['negative half mean', [-2, -3]], ['flat negative zero', [-0, -0]],
    ['small mean from signed readings', [1e20, 3, -1e20]],
    ['subnormal', [Number.MIN_VALUE, Number.MIN_VALUE * 2]], ['large magnitude', [1e300, -1e300]],
    ['exact binary ties', [0.125, 0.375, -0.625]], ['isolated observation', [2.5]],
  ]) {
    await t.test(name, async t => {
      const samples = values.map((value, i) => ({timestamp: i === 0 ? five[0] : five[1], value}));
      originalData(t, 'reads', [{timestamp: five[0].replace('789Z', '788Z'), value: 10},
        ...samples, {timestamp: five[1].replace('789Z', '790Z'), value: 12}]);
      const page = await dashboard(t);
      const selected = new URLSearchParams({...fixed, 'p.Metrics.from': five[0], 'p.Metrics.to': five[1], source: fixtureSource.source_id});
      const reference = await fetch(origin + '/agents/default/panels/Metrics?' + selected).then(r => r.text());
      const result = await page.evaluate(({reference, five}) => {
        const parse = text => {
          const [second, fraction] = text.slice(0, -1).split('.');
          return BigInt(Date.parse(second+'Z'))*1000000n + BigInt((fraction || '').padEnd(9,'0'));
        };
        const server = new DOMParser().parseFromString(reference, 'text/html').body.firstElementChild;
        const source = document.querySelector('[data-panel="Metrics"] .panel-body');
        const snapshot = window.YamaZoom?.read(source, 'Metrics', parse, document.getElementById('dashboard').dataset.sourceId);
        const local = snapshot && window.YamaZoom.render(snapshot, ...five, new Set(['reads']), parse);
        function describe(node) {
          return [node.localName, Object.fromEntries(Array.from(node.attributes, a => [a.name,a.value])),
            node.children.length ? Array.from(node.children, describe) : node.textContent];
        }
        const content = root => Array.from(root.children).filter(el => !el.matches('.zoom-data')).map(describe);
        return {local: local && content(local), server: content(server), connected: local?.isConnected};
      }, {reference, five});
      assert.ok(result.local, 'eligible samples should yield a detached chart');
      assert.equal(result.connected, false);
      assert.deepEqual(result.local, result.server);
    });
  }
});

function bounds(page) {
  const url = new URL(page.url());
  const scope = url.pathname.endsWith('/chart') ? 'p.Metrics.' : 'zoom.';
  return [url.searchParams.get(scope + 'from'), url.searchParams.get(scope + 'to')];
}

function expectedAgent(metrics, [from, to]) {
  return metrics.map(metric => ({metric, from, to})).sort((a,b) => a.metric.localeCompare(b.metric));
}

async function expectFetch(page, action, metrics, endpoint = '/agents/default/panels/Metrics') {
  const actual = await traffic(page, async () => {
    const [response] = await Promise.all([page.waitForResponse(r => new URL(r.url()).pathname === endpoint), action()]);
    assert.ok(response.ok());
    await page.waitForFunction(() => !document.querySelector('.panel-body.htmx-request'));
  });
  assert.deepEqual(actual.browser, [endpoint]);
  assert.deepEqual(actual.agent.sort((a,b) => a.metric.localeCompare(b.metric)), expectedAgent(metrics, bounds(page)));
}

function withMetadata(original, change) {
  return original.replace(/<script class="zoom-data" type="application\/json">(.*?)<\/script>/, (_, json) => {
    const data = JSON.parse(json);
    const replacement = change(data);
    if (replacement === null) return '';
    return '<script class="zoom-data" type="application/json">' + (replacement ?? JSON.stringify(data)) + '</script>';
  });
}

function modifyInitialPanel(change) {
  return page => page.route(url => url.pathname === '/agents/default/panels/Metrics', async route => {
    const response = await route.fetch();
    await route.fulfill({response, body: withMetadata(await response.text(), change)});
  }, {times: 1});
}

test('fallback requests exact bounds for missing, partial and malformed coverage', async t => {
  for (const [name, change] of [
    ['missing', () => null], ['malformed', () => '{'], ['version', d => { d.version++; }],
    ['partial', d => { d.to = '2026-01-01T00:18:00Z'; d.series[1].points = []; }],
    ['wrong panel', d => { d.panel = 'Other'; }], ['wrong time budget', d => { d.maxPoints++; }],
    ['wrong value budget', d => { d.maxValues++; }],
    ['missing area mode', d => { delete d.stackedArea; }],
    ['invalid area mode', d => { d.stackedArea = 'false'; }],
    ['area on a line plot', d => { d.stackedArea = true; }],
    ['area and columns', d => { d.stackedArea = d.stackColumns = true; }],
    ['duplicate index', d => { d.series[0].index = 1; }], ['wrong name', d => { d.series[1].name = 'unknown'; }],
    ['duplicate name', d => { d.series[1].name = 'writes'; }],
    ['omitted series', d => { d.series.shift(); d.series[0].index = 0; }],
    ['invalid flag', d => { d.series[1].complete = 'true'; }],
    ['hidden claims complete', d => { d.series[0].complete = true; d.series[0].points = []; }],
    ['wrong hidden flag', d => { d.series[0].hidden = false; }],
    ['missing color', d => { delete d.series[1].color; }],
    ['invalid color', d => { d.series[1].color = 'red'; }],
    ['invalid date', d => { d.series[1].points[0].timestamp = '2026-02-30T00:00:00Z'; }],
    ['unordered', d => { d.series[1].points.reverse(); }],
    ['out of bounds', d => { d.series[1].points[0].timestamp = '1970-01-01T00:00:00Z'; }],
    ['nonfinite', d => JSON.stringify(d).replace('"value":0', '"value":1e999')],
    ['over budget', d => { d.series[1].points = denseSeries(3001, 1); }],
  ]) {
    await t.test(name, async t => {
      const page = await dashboard(t, fixed, modifyInitialPanel(change));
      await expectFetch(page, () => drag(page), ['reads']);
      // The fallback's valid response becomes this panel's new source.
      assert.deepEqual(await traffic(page, () => drag(page, 120, 600)), quiet);
    });
  }
});

test('mixed complete and dense visible series fetch, hidden dense series does not', async t => {
  const dense = denseSeries(3001, 1);
  originalData(t, 'writes', dense);
  const query = {...fixed};
  delete query['p.Metrics.series'];
  const page = await dashboard(t, query);
  await expectFetch(page, () => drag(page), ['writes', 'reads']);
  // Invalid or duplicate URL selections resolve to all configured series.
  for (const selection of [['bogus'], ['reads', 'reads']]) {
    const params = new URLSearchParams(query);
    selection.forEach(name => params.append('p.Metrics.series', name));
    await page.goto(origin + '/agents/default/?' + params);
    await showGraphs(page);
    await expectFetch(page, () => drag(page), ['writes', 'reads']);
  }
  const mark = observed.length;
  await page.goto(origin + '/agents/default/?' + new URLSearchParams(fixed));
  await showGraphs(page);
  assert.deepEqual(observed.slice(mark).map(r => r.metric).sort(), ['commits', 'reads']);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.equal(await panel(page).locator('[data-series-index="1"]').getAttribute('style'), '--series-color:#3f72af');
});

test('1000 original observations remain eligible, including duplicate instants', async t => {
  originalData(t, 'reads', Array.from({length: 1000}, (_, value) => ({timestamp: five[0], value})));
  const page = await dashboard(t);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.equal(await panel(page).locator('.hit').count(), 1000);
  await panel(page).locator('.legend-toggle').click();
  assert.equal(await panel(page).locator('button[data-series="reads"] .legend-mean').innerText(), '499.50');
});

test('three thousand distinct positions still support local zoom', async t => {
  originalData(t, 'reads', denseSeries(3000, 1));
  const page = await dashboard(t);
  assert.equal(await panel(page).locator('.hit[data-time]').count(), 3000);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.equal(await panel(page).locator('.hit[data-time]').count(), 301);
});

test('wide chart shows interval means, zooms to raw and restores its original interval grid', async t => {
  originalData(t, 'reads', denseSeries(17280, 5, 2));
  const end = '2026-01-02T00:00:00.123456789Z';
  for (const view of ['dashboard', 'standalone']) await t.test(view, async t => {
    const page = await dashboard(t, {...fixed, to: end, 'p.Other.from': hour[0], 'p.Other.to': end});
    const endpoint = view === 'standalone' ? '/agents/default/chart' : '/agents/default/panels/Metrics';
    if (view === 'standalone') {
      const href = await panel(page).locator('.chart-open').getAttribute('href');
      await page.goto(new URL(href, origin).href);
    }
    const current = panel(page);
    const intervals = current.locator('.hit[data-interval-start]');
    if (view === 'dashboard') await current.locator('.legend-toggle').click();
    const checkLegend = async () => {
      assert.ok(await current.locator('.legend-head').isVisible());
      assert.equal(await current.locator('.legend-toggle').count(), view === 'dashboard' ? 1 : 0);
    };
    await checkLegend();
    assert.equal(await intervals.count(), 1728);
    assert.equal(await current.locator('script.zoom-data').count(), 0);

    await expectFetch(page, () => drag(page, 90, 270), ['reads'], endpoint);
    assert.deepEqual(bounds(page), ['2026-01-01T03:00:00.123456789Z', '2026-01-01T09:00:00.123456789Z']);
    assert.equal(await intervals.count(), 2160);
    await checkLegend();
    const first = intervals.first();
    assert.equal(await first.getAttribute('data-interval-start'), '2026-01-01T03:00:00.123456789Z');
    assert.equal(await first.getAttribute('data-interval-end'), '2026-01-01T03:00:10.123456789Z');
    assert.equal(await first.getAttribute('data-value'), '0.5');

    const hitBox = await first.boundingBox();
    assert.ok(hitBox);
    await first.dispatchEvent('pointermove', {pointerType: 'mouse',
      clientX: hitBox.x + hitBox.width / 2, clientY: hitBox.y + hitBox.height / 2});
    const tip = current.locator('.chart-tooltip');
    assert.equal(await tip.locator('time').innerText(), '2026-01-01 06:00:00.123456789 UTC+03:00 – 2026-01-01 06:00:10.123456789 UTC+03:00');
    assert.equal(await tip.locator('.reading-row').innerText(), 'reads · mean 0.5');

    await expectFetch(page, () => drag(page, 30, 60), ['reads'], endpoint);
    assert.equal(await intervals.count(), 0);
    const originals = current.locator('.hit[data-time]');
    assert.equal(await originals.count(), 180);
    assert.equal(await originals.first().getAttribute('data-time'), '2026-01-01T03:15:02.123456789Z');
    assert.deepEqual(await traffic(page, () => drag(page, 120, 480)), quiet);
    await checkLegend();
    const reset = await traffic(page, () => current.locator('.zoom-reset').click());
    assert.deepEqual(reset.browser.sort(), view === 'standalone' ? [endpoint] : [endpoint, '/agents/default/panels/Other']);
    assert.deepEqual(reset.agent.sort((a, b) => a.metric.localeCompare(b.metric)),
      expectedAgent(view === 'standalone' ? ['reads'] : ['reads', 'commits'], [hour[0], end]));
    await intervals.first().waitFor({state: 'attached', timeout: 5000});
    assert.equal(await intervals.count(), 1728);
    await checkLegend();
    assert.equal(new URL(page.url()).searchParams.get('refresh'), 'off');
  });
});

test('interval accessibility uses the local offset at each endpoint', async t => {
  const from = '2026-10-25T00:59:55Z', to = '2026-10-25T06:59:55Z';
  originalData(t, 'reads', Array.from({length: 4320}, (_, i) => ({
    timestamp: new Date(Date.parse(from) + i * 5000).toISOString().replace('.000Z', 'Z'),
    value: i % 2,
  })));
  const page = await dashboard(t, {...fixed, from, to}, undefined, 'Europe/Berlin');
  const first = panel(page).locator('.hit[data-interval-start]').first();
  assert.equal(await first.getAttribute('data-interval-end'), '2026-10-25T01:00:05Z');
  assert.equal(await first.getAttribute('aria-label'),
    'reads mean 0.5, 2026-10-25 02:59:55 UTC+02:00 – 2026-10-25 02:00:05 UTC+01:00');
});

test('nested local zoom uses original coverage and shows a covered empty period', async t => {
  const page = await dashboard(t);
  await panel(page).locator('.legend-toggle').click();
  const body = panel(page).locator('.panel-body');
  const stamp = await body.getAttribute('data-last-success');
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.deepEqual(await traffic(page, () => drag(page, 144, 432)), quiet);
  assert.deepEqual(await panel(page).locator('.hit').evaluateAll(hits => hits.map(h => h.dataset.time)), points.slice(16,19).map(p => p.timestamp));
  assert.deepEqual(await traffic(page, () => drag(page, 120, 240)), quiet);
  assert.equal(await body.locator('.state.nodata').innerText(), 'No data in the selected period');
  assert.equal(await body.locator('[data-updated-at]').getAttribute('data-updated-at'), stamp);
  assert.equal(await body.getAttribute('data-last-success'), stamp);
  assert.equal(await body.locator('[data-series="writes"] button').getAttribute('aria-pressed'), 'false');
  assert.equal(await body.locator('button[data-series="reads"] .legend-current').innerText(), '—');
});

function holdNext(t, metric) {
  let started, resolve;
  const seen = new Promise((ok, fail) => {
    const timeout = setTimeout(() => fail(Error('Expected an in-flight ' + metric + ' request')), 5000);
    started = () => { clearTimeout(timeout); ok(); };
  });
  const release = new Promise(ok => { resolve = ok; });
  hold = {metric, started, release};
  t.after(() => { hold = undefined; resolve(); });
  return {seen, release: resolve};
}

test('visibility change finds no coverage for the newly requested series', async t => {
  const page = await dashboard(t);
  const gate = holdNext(t, 'writes');
  await panel(page).locator('.legend-toggle').click();
  await panel(page).locator('button[data-series="writes"]').click();
  await gate.seen;
  await expectFetch(page, () => drag(page), ['writes']);
  gate.release();
  assert.equal(await panel(page).locator('button[data-series="reads"]').getAttribute('aria-pressed'), 'false');
  assert.deepEqual(await traffic(page, () => drag(page, 120, 600)), quiet);
});

test('a later incomplete response replaces the old coverage', async t => {
  const page = await dashboard(t);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  originalData(t, 'reads', Array.from({length: 3001}, (_, value) => ({
    timestamp: '2026-01-01T00:17:00.' + String(value).padStart(9, '0') + 'Z', value,
  })));
  const refresh = await traffic(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.deepEqual(refresh.agent.filter(r => r.metric === 'reads'), expectedAgent(['reads'], five));
  await expectFetch(page, () => drag(page, 120, 600), ['reads']);
});

test('a refreshed fragment with missing coverage clears local eligibility', async t => {
  const page = await dashboard(t);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  await page.route('**/panels/Metrics?**', async route => {
    const response = await route.fetch();
    await route.fulfill({response, body: withMetadata(await response.text(), () => null)});
  }, {times: 1});
  await traffic(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  await expectFetch(page, () => drag(page, 120, 600), ['reads']);
});

test('local zoom interrupts a pending request and its release cannot overwrite the view', async t => {
  const page = await dashboard(t);
  const target = panel(page);
  const initial = await target.locator('[data-updated-at]').getAttribute('data-updated-at');
  const gate = holdNext(t, 'reads');
  await page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await gate.seen;
  assert.deepEqual(await traffic(page, async () => {
    await drag(page);
    gate.release();
  }), quiet);
  assert.deepEqual(bounds(page), five);
  assert.equal(await target.locator('svg.chart').getAttribute('data-from'), five[0]);
  assert.equal(await target.locator('.hit').count(), 6);
  assert.equal(await target.locator('[data-updated-at]').getAttribute('data-updated-at'), initial);
});

test('a legend request started during a drag cannot overwrite the completed local zoom', async t => {
  const query = {...fixed};
  delete query['p.Metrics.series'];
  const page = await dashboard(t, query);
  const target = panel(page);
  const stamp = await target.locator('[data-updated-at]').getAttribute('data-updated-at');
  await target.locator('.legend-toggle').click();
  await target.locator('button[data-series="reads"]').focus();
  await startDrag(page);
  const gate = holdNext(t, 'reads');
  const selection = await traffic(page, async () => {
    await page.keyboard.press('Enter');
    await gate.seen;
  });
  assert.deepEqual(selection, {browser: ['/agents/default/panels/Metrics'], agent: expectedAgent(['reads'], hour)});

  async function assertSelectedView() {
    assert.deepEqual(bounds(page), five);
    assert.deepEqual(new URL(page.url()).searchParams.getAll('p.Metrics.series'), ['reads']);
    const chart = target.locator('svg.chart');
    assert.deepEqual(await chart.evaluate(svg => [svg.dataset.from, svg.dataset.to]), five);
    assert.equal(await target.locator('button[data-series="reads"]').getAttribute('aria-pressed'), 'true');
    assert.equal(await target.locator('button[data-series="writes"]').getAttribute('aria-pressed'), 'false');
    assert.deepEqual(await chart.locator('.hit').evaluateAll(hits => hits.map(h => h.dataset.series)), Array(6).fill('reads'));
    assert.equal(await target.locator('[data-updated-at]').getAttribute('data-updated-at'), stamp);
    assert.equal(await target.locator('.panel-body').getAttribute('data-last-success'), stamp);
  }
  assert.deepEqual(await traffic(page, () => page.mouse.up()), quiet);
  await assertSelectedView();
  assert.deepEqual(await traffic(page, () => gate.release()), quiet);
  await assertSelectedView();
  assert.deepEqual(await traffic(page, () => drag(page, 120, 600)), quiet);
});

test('manual and scheduled refresh advance freshness at the selected fixed bounds', async t => {
  const page = await dashboard(t);
  const body = panel(page).locator('.panel-body');
  const toggle = body.locator('.legend-toggle');
  await toggle.click();
  const source = await body.getAttribute('data-last-success');
  const globalTime = page.locator('#last-updated time');
  const initialGlobal = await globalTime.getAttribute('datetime');
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  assert.equal(await body.getAttribute('data-last-success'), source);
  assert.equal(await globalTime.getAttribute('datetime'), initialGlobal);
  originalData(t, 'reads', points.map(p => ({...p, value: p.value + 100})));
  const refresh = await traffic(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.deepEqual(refresh.browser.sort(), ['/agents/default/banner','/agents/default/panels/Metrics','/agents/default/panels/Other']);
  assert.deepEqual(refresh.agent.sort((a,b) => a.metric.localeCompare(b.metric)), expectedAgent(['reads','commits'], five));
  const manual = await body.getAttribute('data-last-success');
  assert.ok(nanos(manual) > nanos(source));
  assert.equal(await body.locator('button[data-series="reads"] .legend-current').innerText(), '120');
  const scheduled = await traffic(page, async () => {
    const next = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/panels/Metrics', {timeout: 10000});
    await page.getByLabel('Auto-refresh').selectOption('5s');
    await toggle.focus();
    const original = await toggle.elementHandle();
    await next;
    await original.waitForElementState('hidden');
    assert.ok(await toggle.evaluate(button => button === document.activeElement), 'poll restores divider focus');
    await page.getByLabel('Auto-refresh').selectOption('off');
  });
  assert.deepEqual(scheduled.browser.sort(), ['/agents/default/banner','/agents/default/panels/Metrics','/agents/default/panels/Other']);
  assert.deepEqual(scheduled.agent.sort((a,b) => a.metric.localeCompare(b.metric)), expectedAgent(['reads','commits'], five));
  assert.ok(nanos(await body.getAttribute('data-last-success')) > nanos(manual));
  assert.deepEqual(bounds(page), five);
  assert.equal(await toggle.getAttribute('aria-expanded'), 'true');
  assert.ok(await body.locator('.legend-head').isVisible());
  assert.equal(await page.locator('[data-panel="Other"] .legend-toggle').getAttribute('aria-expanded'), 'false');
  await body.locator('.hit').first().hover();
  assert.equal(await panel(page).locator('.chart-tooltip .reading').innerText(), 'reads · 115.00');
  assert.match(await panel(page).locator('.chart-tooltip time').innerText(), /03:15:00\.123456789 UTC\+03:00/);
});

test('Reset fetches the original fixed range, Reload and Back restore the selected period', async t => {
  const page = await dashboard(t, {...fixed, 'p.Metrics.from': hour[0], 'p.Metrics.to': hour[1]});
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  const selectedURL = page.url();
  const reload = await traffic(page, async () => {
    await page.reload();
    await showGraphs(page);
  });
  assert.deepEqual(reload.agent.filter(r => r.metric === 'reads'), expectedAgent(['reads'], five));
  const reset = await traffic(page, () => panel(page).locator('.zoom-reset').click());
  assert.deepEqual(reset.browser.sort(), ['/agents/default/panels/Metrics', '/agents/default/panels/Other']);
  assert.deepEqual(reset.agent.sort((a, b) => a.metric.localeCompare(b.metric)),
    [...expectedAgent(['commits'], five), ...expectedAgent(['reads'], hour)]);
  assert.deepEqual(bounds(page), [null, null]);
  assert.deepEqual(await panel(page).locator('svg.chart').evaluate(svg => [svg.dataset.from, svg.dataset.to]), hour);
  const back = await traffic(page, async () => {
    const loaded = page.waitForResponse(r => r.url() === selectedURL && r.request().isNavigationRequest());
    await page.goBack();
    await loaded;
    await page.waitForLoadState('load');
    await showGraphs(page);
  });
  assert.equal(page.url(), selectedURL);
  assert.equal(await panel(page).locator('svg.chart').getAttribute('data-from'), five[0]);
  assert.deepEqual(back.agent.filter(r => r.metric === 'reads'), expectedAgent(['reads'], five));
});

test('Reset reevaluates the inherited rolling hour', async t => {
  const now = Date.now();
  for (const metric of ['reads', 'commits']) {
    originalData(t, metric, points.map((p,i) => ({value: p.value, timestamp: new Date(now - (60-i)*60000).toISOString()})));
  }
  const mark = observed.length;
  const page = await dashboard(t, {range: '1h', refresh: 'off', 'p.Metrics.series': 'reads'});
  const source = observed.slice(mark);
  assert.deepEqual(await traffic(page, () => drag(page)), quiet);
  const reset = await traffic(page, () => panel(page).locator('.zoom-reset').click());
  assert.deepEqual(reset.browser.sort(), ['/agents/default/panels/Metrics', '/agents/default/panels/Other']);
  assert.deepEqual(reset.agent.map(r => r.metric).sort(), ['commits', 'reads']);
  for (const fresh of reset.agent) {
    assert.ok(nanos(fresh.from) > nanos(source.find(r => r.metric === fresh.metric).from));
    assert.equal(nanos(fresh.to) - nanos(fresh.from), 3600000000000n);
  }
  assert.deepEqual(bounds(page), [null,null]);
});

test('dashboard measures the visible drag after a resize', async t => {
  const page = await dashboard(t);
  const graph = panel(page), original = page.url(), length = await page.evaluate(() => history.length);
  assert.deepEqual(await traffic(page, async () => {
    await startDrag(page, 713, 713);
    await graph.locator('svg.chart').evaluate(svg => { svg.style.width = '740px'; });
    await page.mouse.move(810, 400);
    const width = await graph.locator('.zoom-selection').evaluate(rect => rect.getBoundingClientRect().width);
    assert.ok(width > 7 && width < 8, 'the resized band is narrower than eight screen pixels');
    await page.mouse.up();
  }), quiet);
  assert.equal(page.url(), original);
  assert.equal(await page.evaluate(() => history.length), length);
  assert.equal(await graph.locator('.zoom-selection').count(), 0);
});

test('standalone drag follows the reflowed plot through its right edge', async t => {
  const page = await dashboard(t);
  const graph = panel(page);
  await page.goto(new URL(await graph.locator('.chart-open').getAttribute('href'), origin).href);
  const grid = graph.locator('svg.chart .grid').nth(1);
  await grid.scrollIntoViewIfNeeded();
  const {x, y, width, right} = await grid.evaluate(line => line.getBoundingClientRect().toJSON());
  const start = Math.round(x + width / 4), middle = Math.round(x + width / 2);
  const bandRight = () => graph.locator('.zoom-selection').evaluate(rect => rect.getBoundingClientRect().right);
  await page.mouse.move(start, y);
  await page.mouse.down();
  await page.mouse.move(middle, y);
  assert.ok(Math.abs(await bandRight() - middle) < 1, 'band follows the mouse on the transformed surface');
  await page.mouse.move(Math.ceil(right) + 5, y);
  assert.ok(Math.abs(await bandRight() - right) < 1, 'band reaches the visible grid edge');
  await page.mouse.up();
  assert.equal(bounds(page)[1], hour[1]);
  assert.equal(await graph.locator('svg.chart').getAttribute('data-to'), hour[1]);
});

for (const view of ['dashboard', 'standalone']) {
  test(view + ' chart edge gestures', async t => {
    const cases = [
      {name: 'release past left', end: -15, edge: 0, expected: [hour[0], five[0]]},
      {name: 'release past right', end: 810, edge: 720, expected: [five[0], hour[1]]},
      {name: 'return above', end: -15, edge: 0, returnY: 280, expected: five},
      {name: 'return below', end: 810, edge: 720, returnY: 580, expected: five},
      {name: 'seven pixels inside', end: 187, edge: 187},
      {name: 'Escape inside', end: 240, edge: 240, cancel: true},
      {name: 'seven visible pixels', start: 713, end: 810, edge: 720},
      {name: 'eight visible pixels', start: 8, end: -15, edge: 0,
        expected: [hour[0], '2026-01-01T00:00:40.123456789Z']},
      {name: 'outside start', startY: 301, end: 240},
      {name: 'Escape past edge', end: 810, edge: 720, cancel: true},
    ];
    for (const {name, start = 180, startY, end, edge, returnY, cancel, expected} of cases) {
      await t.test(name, async t => {
        const page = await dashboard(t, {...fixed, 'p.Other.from': hour[0], 'p.Other.to': hour[1]});
        if (view === 'standalone') {
          const href = await panel(page).locator('.chart-open').getAttribute('href');
          await page.goto(new URL(href, origin).href);
        }
        const original = page.url(), length = await page.evaluate(() => history.length);
        const graph = panel(page), selection = graph.locator('.zoom-selection');
        const chartBounds = () => graph.locator('svg.chart').evaluate(svg => [svg.dataset.from, svg.dataset.to]);
        async function checkBand(at) {
          const box = await selection.evaluate(rect => rect.getBoundingClientRect().toJSON());
          assert.ok(box.height > 0, 'selection is visible');
          assert.ok(Math.abs(box.x - (20 + Math.min(start, at))) < 0.01, `selection left at ${box.x}, expected ${20 + Math.min(start, at)}`);
          assert.ok(Math.abs(box.width - Math.abs(start - at)) < 0.01, `selection width ${box.width}, expected ${Math.abs(start - at)}`);
        }
        assert.deepEqual(await traffic(page, async () => {
          await startDrag(page, start, end, graph, startY);
          if (edge === undefined) assert.equal(await selection.count(), 0);
          else await checkBand(edge);
          if (returnY) {
            await page.mouse.move(20 + 240, returnY);
            await checkBand(240);
          }
          if (cancel) {
            await page.keyboard.press('Escape');
            assert.equal(await selection.count(), 0);
          }
          assert.equal(page.url(), original);
          assert.deepEqual(await chartBounds(), hour);
          await page.mouse.up();
        }), quiet);
        assert.equal(await selection.count(), 0);
        assert.equal(await page.evaluate(() => history.length), length + (expected ? 1 : 0));
        if (expected) assert.deepEqual(bounds(page), expected);
        else assert.equal(page.url(), original);
        assert.deepEqual(await chartBounds(), expected || hour);
      });
    }
  });
}

for (const status of [503, 204]) {
  test('panel HTTP ' + status + ' clears eligibility while the previous plot is visible', async t => {
    const page = await dashboard(t);
    await page.route('**/panels/Metrics?**', route => route.fulfill({status}), {times: 1});
    const completed = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/panels/Metrics');
    await traffic(page, () => page.getByRole('button', {name: 'Refresh', exact: true}).click());
    assert.equal((await completed).status(), status);
    await panel(page).locator('.legend-toggle').click();
    const focusedSeries = panel(page).locator('button[data-series="reads"]');
    await focusedSeries.focus();
    await expectFetch(page, () => drag(page), ['reads']);
    assert.equal(await focusedSeries.evaluate(button => button === document.activeElement), true,
      'fetched redraw should restore the focused legend series');
  });
}

test('local multi-series curves, shared-time hit areas and date-time ticks agree with Go', async t => {
  const query = {...fixed, from: '2025-12-30T00:00:00Z', to: '2026-01-03T00:00:00Z'};
  delete query['p.Metrics.series'];
  delete query['p.Other.from'];
  delete query['p.Other.to'];
  const times = ['2026-01-01T01:00:00Z', '2026-01-01T02:00:00Z', '2026-01-01T03:00:00Z',
    '2026-01-01T04:00:00Z', '2026-01-01T05:00:00Z'];
  originalData(t, 'reads', times.map((timestamp,i) => ({timestamp, value: [-2,1,5,-1,-2][i]})));
  originalData(t, 'writes', times.map((timestamp,i) => ({timestamp, value: [2,-1,3,3,4][i]})));
  const local = await dashboard(t, query);
  assert.deepEqual(await traffic(local, () => drag(local, 180, 540)), quiet);
  const reference = await dashboard(t, new URL(local.url()).searchParams);
  const chartState = page => panel(page).evaluate(panel => {
    const svg = panel.querySelector('svg.chart').cloneNode(true);
    // Hover position depends on where the last gesture ended.
    svg.querySelector('.crosshair-horizontal')?.remove();
    const cross = svg.querySelector('.crosshair');
    for (const key of ['x1','x2','visibility']) cross.removeAttribute(key);
    function describe(node) {
      const attrs = Array.from(node.attributes).filter(a => a.name !== 'data-inspected');
      return [node.localName, Object.fromEntries(attrs.map(a => [a.name, a.value])),
        node.children.length ? Array.from(node.children, describe) : node.textContent];
    }
    return [describe(svg), describe(panel.querySelector('.legend'))];
  });
  assert.deepEqual(await chartState(local), await chartState(reference));
  assert.equal(await panel(local).locator('.coverage-note').textContent(), 'No earlier samples');
  assert.equal(await panel(local).locator('.label-x').first().textContent(), '12-31 03:00');
});
