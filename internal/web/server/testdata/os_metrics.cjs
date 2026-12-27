const assert = require('node:assert/strict');
const {before, beforeEach, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {launch} = require('./web_fixture.cjs');
const {fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');

const first = 'a'.repeat(64), second = 'b'.repeat(64);
const from = '2026-01-01T00:00:00.123456789Z', to = '2026-01-01T01:00:00.987654321Z';
const query = new URLSearchParams({from, to, refresh: 'off'});
const hostFields = ['fqdn', 'ip_addresses', 'os', 'kernel', 'boot_time', 'cpu', 'memory'];
const labels = ['FQDN', 'IP Addresses', 'Operating System', 'Kernel Version', 'System Boot Time', 'CPU', 'Memory'];
const graphs = [
  {name: 'Host Information', format: 'table', metric: hostFields.map((field, i) =>
    ({name: 'host.' + field, display_name: labels[i]}))},
  {name: 'CPU Utilization', metric: ['total', 'user', 'nice', 'system', 'iowait', 'irq', 'softirq', 'steal'].map(
    name => ({name: 'cpu.' + name, ...(name === 'user' && {color_hex: '#367BC0'})}))},
  {name: 'Load Average', metric: ['load.avg1', 'load.avg5', 'load.avg15', 'load.cpu_count']},
  {name: 'Memory Utilization', metric: 'memory.utilization'},
  {name: 'Memory Usage', metric: ['memory.total', 'memory.used', 'memory.available', 'memory.free', 'memory.cached', 'memory.buffers']},
  {name: 'Memory Writeback', metric: ['memory.dirty', 'memory.writeback']},
  {name: 'Swap Usage', metric: ['swap.total', 'swap.used', 'swap.free']},
  {name: 'Swap Activity', metric: ['swap.in', 'swap.out']},
  {name: 'Network Interface Traffic', family: 'network.traffic'},
  {name: 'Network Interface Packets', family: 'network.packets'},
  {name: 'Network Interface Errors/Drops', family: 'network.errors_drops'},
  {name: 'IO Latency', family: 'io.latency'},
  {name: 'IOPS', family: 'io.iops'},
  {name: 'IO Traffic', family: 'io.traffic'},
  {name: 'IO Utilization', family: 'io.utilization'},
].map(g => ({source: 'os', category: 'OS', description: 'Inspect ' + g.name, ...g}));

let origin, browser, hostID, capability, frequentCPU;
const requests = [];
const stamp = minute => new Date(Date.parse('2026-01-01T00:00:00Z') + minute * 60000).toISOString();
function history(url, q) {
  const keys = url.searchParams.getAll('series');
  const net = hostID === first ? 'eth0' : 'bond1';
  const frames = q.family === 'io.iops' ? Array.from({length: 3600}, (_, i) => (i + 1) / 60)
    : frequentCPU && keys.includes('cpu.user') ? Array.from({length: 360}, (_, i) => (i + 1) / 10)
    : [5, 20, 30, 40, 50];
  return frames.map(minute => {
    const values = {
      'network.traffic': {[net + ' IN']: 1024, [net + ' OUT']: minute === 5 ? 2097152 : 2048,
        ...(minute === 50 && {'vpn0 IN': 0})},
      'network.packets': {[net + ' IN']: 0.001, [net + ' OUT']: 30},
      'network.errors_drops': {[net + ' TX Errors']: minute === 30 ? 0 : 0.2},
      'io.latency': {'vg_pg-data (dm-0) Read': minute === 5 ? 2000 : 0.025,
        ...(minute !== 30 && {'vg_pg-data (dm-0) Write': 0})},
      'io.iops': minute === 30 ? {} : {'dm-0 Read': 0},
      'io.traffic': {'dm-0 Write': 1024},
      'io.utilization': {'dm-0': 5},
    }[q.family] ?? Object.fromEntries(keys.filter(k => !(minute === 30 && (k.startsWith('cpu.') || k === 'memory.used')))
      .map(k => [k, {'memory.total': 137438953472, 'memory.used': 1048576, 'load.cpu_count': 32,
        'cpu.total': 12.001, 'cpu.irq': 0.001, 'load.avg1': 0.001}[k] ?? 2]));
    return {timestamp: stamp(minute), values};
  }).filter(p => Date.parse(p.timestamp) >= Date.parse(q.from) && Date.parse(p.timestamp) <= Date.parse(q.to));
}
function info() {
  const values = [hostID === first ? 'old' : 'new.test', undefined, '<img src=x> & Linux', '6.8',
    '2025-12-31T23:05:00Z', 32, 137438953472];
  return Object.fromEntries(hostFields.map((field, i) => ['host.' + field,
    values[i] === undefined ? undefined : {timestamp: to, type: i < 5 ? 'text' : 'gauge', value: values[i]}]));
}

function agentRequest(req, res) {
  const url = new URL(req.url, 'http://127.0.0.1');
  if (capability) res.setHeader('Yama-OS-Metrics', capability);
  if (capability === 'enabled') res.setHeader('Yama-OS-Host-ID', hostID);
  if (serveSource(url, res)) return;
  const q = Object.fromEntries(url.searchParams);
  requests.push({path: url.pathname, ...q});
  const send = (status, body) => res.writeHead(status, pointHeaders()).end(JSON.stringify(body));
  if (q.host_id !== hostID || q.source !== fixtureSource.source_id) return send(409, {});
  if (url.pathname === '/api/v1/os/info') return send(200, info());
  if (url.pathname === '/api/v1/os/history') return send(200, history(url, q));
  const name = /^\/api\/v1\/os\/info\/(host\.\w+)\/history$/.exec(url.pathname)?.[1];
  if (name) {
    const point = info()[name] ?? null;
    return send(200, {at_start: null, at_end: point, records: point ? [point] : [], next: ''});
  }
  return send(404, {});
}

before(async t => {
  origin = await launch(t, graphs, agentRequest);
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
});
beforeEach(() => {
  hostID = first;
  frequentCPU = false;
  capability = 'enabled';
  requests.length = 0;
});

async function open(t, site = origin) {
  const page = await browser.newPage({timezoneId: 'Europe/Moscow', viewport: {width: 1440, height: 920}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  page.on('request', req => { if (new URL(req.url()).origin !== site) errors.push(req.url()); });
  t.after(async () => { await page.close(); assert.deepEqual(errors, []); });
  await page.goto(site + '/agents/default/?' + query);
  assert.equal(requests.length, 0);
  await showGraphs(page);
  return page;
}

test('host table and frozen history preserve boot time, size, no data and escaped text', async t => {
  const page = await open(t);
  assert.deepEqual(await page.locator('.table-label').allTextContents(), labels);
  const values = ['old (short hostname)', '—', '<img src=x> & Linux', '6.8',
    '2026-01-01 02:05:00 UTC+03:00', '32', '128 GiB'];
  assert.deepEqual(await page.locator('.table-value').allTextContents(), values);
  for (const i of [1, 4, 6, 0]) {
    await page.locator('.table-history').nth(i).click();
    await page.locator('.history-page').waitFor();
    assert.equal(await page.locator('#history-label').textContent(), labels[i]);
    assert.deepEqual(await page.locator('dd .history-value').allTextContents(), ['—', values[i]]);
    assert.deepEqual(await page.locator('.history-scroll .history-value').allTextContents(), i === 1 ? [] : [values[i]]);
    assert.deepEqual(requests.at(-1), {path: '/api/v1/os/info/host.' + hostFields[i] + '/history',
      host_id: first, source: fixtureSource.source_id, from, to});
    await page.keyboard.press('Escape');
  }
});

const panel = (page, name) => page.locator('[data-panel="' + name + '"]');
const chip = (p, key) => p.locator('.legend button[data-series="' + key + '"]');
const hit = (p, key) => p.locator('rect.hit[data-series="' + key + '"]');
const traffic = 'Network Interface Traffic';
const unit = p => p.locator('.chart-unit').textContent();
const loaded = page => page.waitForFunction(() => !document.querySelector('.htmx-request, .htmx-settling, .loading'));

test('all OS panels load on expansion, expose help and fit wide and narrow layouts', async t => {
  const page = await open(t);
  assert.equal(requests.length, 15);
  assert.equal(await page.locator('svg.chart').count(), 14);
  assert.equal(await page.locator('.state.error').count(), 0);
  for (const width of [1440, 390]) {
    await page.setViewportSize({width, height: 900});
    for (const g of graphs) {
      const p = panel(page, g.name);
      await p.locator('.panel-description-button').click();
      assert.ok((await p.locator('.panel-description-popup:visible').textContent()).includes('Inspect ' + g.name));
      await page.keyboard.press('Escape');
    }
    assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  }
  assert.equal(await unit(panel(page, 'Memory Usage')), 'GiB');
  assert.equal(await unit(panel(page, 'IO Traffic')), 'KiB/s');
  assert.equal(await hit(panel(page, 'Network Interface Packets'), 'eth0 OUT').first().getAttribute('data-value'), '30');
  assert.equal(await hit(panel(page, 'Network Interface Errors/Drops'), 'eth0 TX Errors').first().getAttribute('data-value'), '0.2');
  assert.equal(await hit(panel(page, 'Swap Activity'), 'swap.out').first().getAttribute('data-value'), '2');
});

test('traffic keeps both directions nonnegative, visible scale, colors and filters through local redraw and standalone', async t => {
  const page = await open(t);
  const p = panel(page, traffic);
  const color = () => chip(p, 'eth0 OUT').evaluate(el => el.parentElement.style.getPropertyValue('--series-color'));
  const original = await color();
  assert.equal(await unit(p), 'MiB/s');
  assert.equal(await hit(p, 'eth0 OUT').first().getAttribute('data-value'), '2');
  await hit(p, 'eth0 OUT').first().hover();
  assert.match(await p.locator('.chart-tooltip:visible').textContent(), /eth0 OUT · 2 MiB\/s/);
  await p.locator('.legend-toggle').click();
  assert.equal(await chip(p, 'eth0 IN').locator('.legend-mean').textContent(), '0.000977');
  assert.equal(await chip(p, 'eth0 OUT').locator('.legend-max').textContent(), '2');
  await chip(p, 'eth0 IN').click();
  assert.equal(await unit(p), 'KiB/s');
  assert.equal(await hit(p, 'eth0 OUT').count(), 0);
  await chip(p, 'eth0 IN').click();
  assert.equal(await unit(p), 'MiB/s');
  await dragChart(page, p.locator('svg.chart'), .2, .75);
  await loaded(page);
  assert.equal(await unit(p), 'KiB/s');
  assert.equal(await hit(p, 'eth0 OUT').first().getAttribute('data-value'), '2');
  assert.equal(await chip(p, 'eth0 OUT').locator('.legend-current').textContent(), '2');
  assert.equal(await chip(p, 'eth0 OUT').locator('.legend-mean').textContent(), '2');
  assert.equal(await chip(p, 'vpn0 IN').count(), 0);
  assert.equal(await color(), original);
  assert.equal(requests.filter(q => q.family === 'network.traffic').length, 1);
  await chip(p, 'eth0 OUT').click();
  const link = new URL(await p.locator('.chart-open').getAttribute('href'), page.url());
  assert.equal(link.searchParams.get('host_id'), first);
  await page.goto(link.href);
  assert.equal(await hit(p, 'eth0 IN').count(), 0);
  assert.equal(await hit(p, 'eth0 OUT').first().getAttribute('data-value'), '2');
  assert.equal(await unit(p), 'KiB/s');
  await page.reload();
  assert.equal(await hit(p, 'eth0 OUT').first().getAttribute('data-value'), '2');
});

test('small OS readings and positive packet rates survive smoothing and local zoom', async t => {
  frequentCPU = true;
  const custom = graphs.map(g => g.name === 'CPU Utilization'
    ? {...g, chart: 'stacked_area', metric: g.metric.slice(1)} : g);
  const page = await open(t, await launch(t, custom, agentRequest));
  const cpu = panel(page, 'CPU Utilization'), load = panel(page, 'Load Average');
  const packets = panel(page, 'Network Interface Packets');
  async function inspect() {
    const irq = hit(cpu, 'cpu.irq').first();
    assert.equal(await irq.getAttribute('data-smoothed'), '0.001');
    for (const [p, key] of [[cpu, 'cpu.irq'], [load, 'load.avg1'], [packets, 'eth0 IN']]) {
      assert.equal(await hit(p, key).first().getAttribute('data-value'), '0.001');
      assert.equal(await chip(p, key).locator('.legend-mean').textContent(), '0.001');
    }
    assert.equal(await hit(packets, 'eth0 OUT').first().getAttribute('data-value'), '30');
    assert.equal(Number(await chip(packets, 'eth0 OUT').locator('.legend-mean').textContent()), 30);
  }
  await inspect();
  await dragChart(page, load.locator('svg.chart'), .2, .75);
  await loaded(page);
  await inspect();
  assert.equal(requests.filter(q => q.family === 'network.packets').length, 1);
  await packets.locator('.legend-toggle').click();
  await chip(packets, 'eth0 OUT').click();
  assert.equal(await hit(packets, 'eth0 IN').count(), 0);
  assert.equal(await hit(packets, 'eth0 OUT').first().getAttribute('data-value'), '30');
});

test('CPU lines and optional load reference survive selection, zoom and reload', async t => {
  const page = await open(t);
  const cpu = panel(page, 'CPU Utilization'), load = panel(page, 'Load Average');
  const total = chip(cpu, 'cpu.total');
  assert.equal(await cpu.locator('path.line').count(), 16);
  assert.equal(await cpu.locator('.stack-layer').count(), 0);
  assert.equal(await cpu.locator('.legend button[data-series]').first().getAttribute('data-series'), 'cpu.total');
  assert.equal(await total.getAttribute('aria-pressed'), 'true');
  await hit(cpu, 'cpu.total').first().hover();
  assert.match(await cpu.locator('.chart-tooltip:visible').textContent(), /Total · 12\.001\s*%/);
  await cpu.locator('.legend-toggle').click();
  await total.click();
  assert.equal(await hit(cpu, 'cpu.user').count(), 0);
  assert.equal(await hit(cpu, 'cpu.total').count(), 4);
  const count = chip(load, 'load.cpu_count');
  assert.equal(await count.getAttribute('aria-pressed'), 'false');
  assert.equal(await hit(load, 'load.cpu_count').count(), 0);
  await load.locator('.legend-toggle').click();
  await count.click({modifiers: ['Control']});
  await loaded(page);
  assert.equal(await hit(load, 'load.cpu_count').count(), 5);
  await page.reload();
  await showGraphs(page);
  assert.equal(await count.getAttribute('aria-pressed'), 'true');
  await dragChart(page, cpu.locator('svg.chart'), .2, .75);
  await loaded(page);
  assert.equal(await hit(cpu, 'cpu.total').count(), 2);
  assert.equal(await hit(cpu, 'cpu.user').count(), 0);
  await cpu.locator('.legend-toggle').click();
  await total.click();
  assert.equal(await hit(cpu, 'cpu.user').count(), 2);
  assert.equal(await hit(cpu, 'cpu.total').first().getAttribute('data-value'), '12.001');
  assert.equal(await hit(load, 'load.cpu_count').count(), 3);
  assert.equal(await panel(page, 'Memory Usage').locator('path.line').count(), 7);
  await dragChart(page, load.locator('svg.chart'), .05, .65);
  await loaded(page);
  assert.equal(await chip(panel(page, 'Memory Usage'), 'memory.used').locator('.legend-current').textContent(), '—');
});

test('dense zoom refetches originals, sparse latency zoom rescales and preserves zeros', async t => {
  const page = await open(t);
  const iops = panel(page, 'IOPS'), latency = panel(page, 'IO Latency');
  assert.equal(await iops.locator('svg.chart').getAttribute('data-resolution'), 'interval');
  assert.equal(await unit(latency), 's');
  await dragChart(page, iops.locator('svg.chart'), .2, .75);
  await loaded(page);
  assert.equal(requests.filter(q => q.family === 'io.iops').length, 2);
  assert.equal(requests.filter(q => q.family === 'io.latency').length, 1);
  assert.equal(await unit(latency), 'µs');
  assert.equal(await panel(page, 'Network Interface Errors/Drops').locator('.label-y[data-value="0.15"]').count(), 1);
  assert.equal(await latency.locator('path.line').count(), 3);
  assert.equal(await hit(latency, 'vg_pg-data (dm-0) Write').count(), 2);
  assert.equal(await latency.locator('.hit[data-value="0"]').count(), 2);
  assert.equal(await iops.locator('path.line').count(), 2);
  assert.equal(await iops.locator('rect.hit[data-value="0"]').count() > 1000, true);
});

test('successful host switch dismisses history and invalidates samples before another zoom', async t => {
  const page = await open(t);
  const p = panel(page, traffic);
  await page.locator('.table-history').first().click();
  await page.locator('.history-page').waitFor();
  hostID = second;
  await page.locator('#banner').evaluate(el => htmx.trigger(el, 'refreshTick'));
  await chip(p, 'bond1 IN').waitFor({state: 'attached'});
  await loaded(page);
  assert.equal(await page.locator('#metric-history').isVisible(), false);
  assert.equal(await page.locator('.table-value').first().textContent(), 'new.test');
  await dragChart(page, p.locator('svg.chart'), .2, .75);
  await loaded(page);
  assert.equal(await hit(p, 'eth0 IN').count(), 0);
  assert.equal(await hit(p, 'bond1 IN').count(), 3);
});

for (const state of ['disabled', '']) {
  test('local panel state on ' + (state || 'older') + ' agent', async t => {
    capability = state;
    const page = await open(t);
    assert.equal(requests.length, 0);
    assert.equal(await page.getByText('OS metrics ' + (state || 'unsupported'), {exact: false}).count(), 15);
    assert.equal(await page.getByText('Backend unreachable').count(), 0);
  });
}
