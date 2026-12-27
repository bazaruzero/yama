#!/usr/bin/env node
const assert = require('node:assert/strict');
const {test} = require('node:test');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm, writeFile} = require('node:fs/promises');
const {tmpdir} = require('node:os');
const path = require('node:path');
const http = require('node:http');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {serveSource, descriptor, fixtureSource} = require('./source_fixture.cjs');
const {dragChart, showGraphs} = require('./dashboard_fixture.cjs');

const host = '127.0.0.1';
async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

async function openDashboard(t, server, errors) {
  const port = await listen(server);
  t.after(() => { server.close(); server.closeAllConnections(); });
  const reservation = http.createServer(), ui = await listen(reservation);
  reservation.close();
  const origin = 'http://' + host + ':' + ui;
  const dir = await mkdtemp(path.join(tmpdir(), 'yama-self-'));
  t.after(() => rm(dir, {recursive: true, force: true}));
  const config = path.join(dir, 'webui.yaml'), graphs = path.join(dir, 'graphs.yaml');
  await writeFile(config, JSON.stringify({agents: {east: {host, port}}, ui: {listen: host + ':' + ui},
    refresh: {interval: '30s'}}));
  await writeFile(graphs, 'graphs:\n  - name: Ordinary\n    metric: reads\n');
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  const web = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  t.after(async () => {
    if (web.pid && web.exitCode === null) {
      const exit = once(web, 'exit');
      web.kill();
      await exit;
    }
  });
  web.stderr.on('data', () => {});
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const context = await browser.newContext({timezoneId: 'Europe/Paris'});
  context.setDefaultTimeout(6000);
  context.on('page', page => page.on('pageerror', err => errors.push(err.message)));
  context.on('request', req => { if (new URL(req.url()).origin !== origin) errors.push(req.url()); });
  const page = await context.newPage();
  await page.goto(origin + '/agents/east/self-monitoring');
  assert.equal(await page.locator('#dashboard-range').inputValue(), '15m');
  assert.equal(await page.locator('#refresh-cadence').inputValue(), '30s');
  await page.locator('#refresh-cadence').selectOption('off');
  return {origin, context, page};
}

test('self-monitoring loads on demand, recovers and retains annotations through zoom', async t => {
  const reads = [], errors = [];
  const past = descriptor('previous', 5433, 'orders');
  let pastStart;
  let storageState;
  let connected = false, expanded = false;
  const server = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://' + host);
    res.setHeader('Yama-Self-Monitoring', 'enabled');
    if (serveSource(url, res)) return;
    const send = value => res.writeHead(200, {'Content-Type': 'application/json'}).end(JSON.stringify(value));
    const now = new Date().toISOString();
    if (url.pathname === '/api/v1/self-monitoring') {
      return send({agent: 'laboratory', version: '0.14.0', commit: '123abcd', pid: 142,
        started: now, uptime_seconds: 900, interval_seconds: 5, enabled_metrics: 9,
        connection: connected ? 'Connected' : 'Reconnecting', attempts: 2, down_since: now,
        failures: connected ? [] : [{metric: 'db_size', first_failure: now, cause: 'timeout', consecutive: 4}]});
    }
    if (url.pathname !== '/api/v1/self-monitoring/history') {
      errors.push(req.url);
      return res.writeHead(404).end();
    }
    const q = url.searchParams;
    const names = q.getAll('series');
    reads.push(names);
    const from = Date.parse(q.get('from')), to = Date.parse(q.get('to'));
    const at = fraction => new Date(from + (to - from) * fraction).toISOString();
    const times = [.1, .25, .4, .55, .7, .85].map(at);
    if (names.length === 1 && names[0] === 'storage_by_source') {
      if (storageState) return send({storage_state: storageState, times: [], series: {self_monitoring: []}});
      pastStart ??= Date.parse(times[2]);
      const sources = [fixtureSource];
      const series = {self_monitoring: times.map(() => .5), [fixtureSource.source_id]: times.map(() => 2)};
      if (Date.parse(times.at(-1)) >= pastStart) {
        sources.push(past);
        series[past.source_id] = times.map(t => Date.parse(t) < pastStart ? null : 3072);
      }
      return send({times, sources, series});
    }
    const storage = {lsm: 0, vlog: 4/1024, memtable_wal: 584/1024, badger_other: 16/1024,
      size: 604/1024, growth: -0.25, fs_total: 1024*1024, fs_used: 32768, fs_available: 983040, fs_percent: 3.125,
      query_avg: .05, query_max: .25, disk_read: 0, disk_write: 0, disk_cancel: 0};
    const series = Object.fromEntries(names.map((key, i) => [key, times.map((_, j) =>
      ['hk_limit', 'hk_target'].includes(key) || key.startsWith('iops_') ? null : key.startsWith('host_') ? .01 + .06 * j : storage[key] ?? i + j + .0126)]));
    if (series.host_user) series.host_user.fill(.0625);
    if (expanded) {
      if (series.size) series.size[5] = 3072;
      if (series.lsm) series.lsm[5] = 3072 - storage.size;
    }
    send({times, series, launches: [{started: at(.5), version: '0.14.0', commit: '123abcd'}],
      outages: [{from: at(.3), to: at(.45)}]});
  });
  const {origin, context, page} = await openDashboard(t, server, errors);
  assert.equal(await page.locator('.category:not([open])').count(), 9);
  assert.equal(await page.locator('.panel-description-button').count(), 34);
  assert.deepEqual(reads, []);
  await page.locator('.self-failures summary').click();
  await page.getByText('db_size', {exact: true}).waitFor();
  connected = true;
  await page.locator('#refresh-now').click();
  await page.getByText('No current failures.').waitFor();
  assert.equal(await page.locator('.self-failures[open]').count(), 1);
  await page.locator('.category > summary').first().click();
  const panel = page.locator('[data-panel="Process CPU Usage"]');
  await panel.locator('svg.chart .hit').first().waitFor();
  await page.locator('svg.chart').nth(1).waitFor();
  assert.equal(reads.length, 2);
  const hostCPU = page.locator('[data-panel="Process CPU Share of Host"]');
  assert.ok((await hostCPU.locator('.label-y').allTextContents()).includes('0.3'));
  const userHit = '.hit[data-series="host_user"]';
  assert.equal(await hostCPU.locator(userHit).last().getAttribute('data-value'), '0.062');
  assert.equal(await panel.locator('.self-launch').count(), 1);
  assert.match(await panel.locator('.self-launch').getAttribute('aria-label'), /0\.14\.0.*123abcd/);
  assert.equal(await panel.locator('.self-outage').count(), 1);
  assert.match(await panel.locator('.hit').first().getAttribute('data-value'), /^\d+\.013$/);
  await panel.locator('.hit').first().hover();
  await panel.locator('.chart-tooltip:visible').waitFor();
  assert.match(await panel.locator('.chart-tooltip').innerText(), /\.013/);
  await panel.locator('.panel-description-button').click();
  await panel.getByText(/Linux getrusage measures/).waitFor();
  await page.keyboard.press('Escape');
  const focused = await context.newPage();
  await focused.goto(new URL(await panel.locator('a.chart-open').getAttribute('href'), origin).href);
  const chart = focused.locator('svg.chart');
  await chart.locator('.self-launch').waitFor();
  const before = await chart.getAttribute('data-from');
  const count = reads.length;
  await dragChart(focused, chart, .15, .8);
  await focused.waitForFunction(initial => document.querySelector('svg.chart')?.dataset.from !== initial, before);
  await chart.locator('.self-outage').waitFor();
  assert.equal(await chart.locator('.self-launch').count(), 1);
  assert.match(await chart.locator('.hit').first().getAttribute('data-value'), /\.013$/);
  assert.equal(reads.length, count);
  await focused.goto(new URL(await hostCPU.locator('a.chart-open').getAttribute('href'), origin).href);
  const original = await chart.getAttribute('data-from');
  await dragChart(focused, chart, .15, .93);
  await focused.waitForFunction(initial => document.querySelector('svg.chart')?.dataset.from !== initial, original);
  assert.ok((await chart.locator('.label-y').allTextContents()).includes('0.3'));
  assert.equal(await chart.locator(userHit).last().getAttribute('data-value'), '0.062');
  assert.match(await focused.locator('.legend-chip[data-series="host_user"]').innerText(), /0\.062/);
  await focused.close();
  await page.locator('.category > summary').first().click();
  await showGraphs(page);
  assert.equal(await page.locator('.threshold-line').count(), 2);
  await page.locator('[data-panel="Block IOPS"]').getByText('Unavailable').waitFor();
  assert.equal(await page.locator('svg.chart').count(), 33);
  const bySource = page.locator('[data-panel="Badger Logical Size by Source"]');
  assert.equal(await bySource.locator('.chart-unit').textContent(), 'GiB');
  assert.match(await bySource.locator('.legend').textContent(), /previous:5433\/orders/);
  assert.match(await bySource.locator('.legend').textContent(), /fixture.postgres:5432\/observations/);
  const disk = page.locator('[data-panel="Badger Disk Usage"]');
  assert.equal(await disk.locator('.chart-unit').textContent(), 'KiB');
  for (const [key, value] of Object.entries({lsm: 0, vlog: 4, memtable_wal: 584, badger_other: 16, size: 604})) {
    assert.equal(Number(await disk.locator(`.hit[data-series="${key}"]`).first().getAttribute('data-value')), value);
  }
  await disk.locator('.panel-description-button').click();
  await disk.getByText(/60 seconds/).waitFor();
  await page.keyboard.press('Escape');
  const volume = page.locator('[data-panel="Filesystem Space"]');
  assert.equal(await volume.locator('.chart-unit').textContent(), 'TiB');
  assert.equal(await volume.locator('.hit[data-series="fs_total"]').first().getAttribute('data-value'), '1');
  const growth = page.locator('[data-panel="Badger Storage Growth"]');
  assert.equal(await growth.locator('.chart-unit').textContent(), 'KiB/h');
  assert.equal(await growth.locator('.hit').first().getAttribute('data-value'), '-256');
  assert.equal(await page.locator('[data-panel="Disk Throughput"] .chart-unit').textContent(), 'KiB/s');
  const latency = page.locator('[data-panel="Query Duration"]');
  assert.equal(await latency.locator('.chart-unit').textContent(), 'µs');
  assert.equal(await latency.locator('.hit[data-series="query_max"]').first().getAttribute('data-value'), '250');
  expanded = true;
  await page.locator('#refresh-now').click();
  await disk.locator('.chart-unit[title="GiB"]').waitFor();
  assert.equal(await disk.locator('.legend-chip[data-series="size"] .legend-current').textContent(), '3');
  assert.equal(await disk.locator('.hit[data-series="vlog"]').last().getAttribute('data-value'), '0.00000381');
  const detail = await context.newPage();
  await detail.goto(new URL(await disk.locator('a.chart-open').getAttribute('href'), origin).href);
  const plot = detail.locator('svg.chart');
  await detail.locator('.chart-unit[title="GiB"]').waitFor();
  const diskReads = () => reads.filter(names => names.includes('size')).length;
  const loaded = diskReads();
  await dragChart(detail, plot, .14, .77);
  await detail.locator('.chart-unit[title="KiB"]').waitFor();
  assert.equal(await detail.locator('.chart-unit').textContent(), 'KiB');
  assert.equal(await detail.locator('.legend-chip[data-series="size"] .legend-current').textContent(), '604');
  await plot.locator('.hit[data-series="size"]').first().hover();
  await detail.locator('.chart-tooltip:visible').waitFor();
  assert.match(await detail.locator('.chart-tooltip').innerText(), /Total · 604 KiB/);
  assert.equal(diskReads(), loaded, 'a covered zoom needs no extra agent request');
  await detail.locator('.zoom-reset').click();
  await detail.locator('.chart-unit[title="GiB"]').waitFor();
  await detail.locator('.legend button[data-series="vlog"]').click();
  await detail.locator('.chart-unit[title="KiB"]').waitFor();
  assert.equal(await detail.locator('.legend-chip[data-series="vlog"] .legend-current').textContent(), '4');
  await detail.goto(new URL(await volume.locator('a.chart-open').getAttribute('href'), origin).href);
  const used = detail.locator('.legend-chip[data-series="fs_used"] .legend-current');
  assert.equal(await used.textContent(), '0.0312');
  const start = await plot.getAttribute('data-from');
  await dragChart(detail, plot, .2, .8);
  await detail.waitForFunction(initial => document.querySelector('svg.chart')?.dataset.from !== initial, start);
  assert.equal(await used.textContent(), '0.0312', 'round halfway values consistently after local zoom');
  await detail.goto(new URL(await bySource.locator('a.chart-open').getAttribute('href'), origin).href);
  await detail.locator('.legend button[data-series="self_monitoring"]').click();
  await detail.locator('.chart-unit[title="KiB"]').waitFor();
  assert.equal(await detail.locator('.legend-chip[data-series="self_monitoring"] .legend-current').textContent(), '512');
  await detail.locator(`.legend button[data-series="${past.source_id}"]`).click();
  await detail.locator('.chart-unit[title="GiB"]').waitFor();
  const sourceReads = () => reads.filter(names => names.includes('storage_by_source')).length;
  const sourceCount = sourceReads(), beforeZoom = await plot.getAttribute('data-from');
  await dragChart(detail, plot, .15, .8);
  await detail.waitForFunction(initial => document.querySelector('svg.chart')?.dataset.from !== initial, beforeZoom);
  assert.equal(sourceReads(), sourceCount + 1, 'fetch the selected range across a gap');
  assert.equal(await plot.locator('.hit[data-series="self_monitoring"]').count(), 0);
  const previousPoints = plot.locator(`.hit[data-series="${past.source_id}"]`);
  assert.equal(await previousPoints.count(), 4);
  assert.equal(await previousPoints.first().getAttribute('data-value'), '3');
  await dragChart(detail, plot, .05, .3);
  await detail.getByText(/No data in the selected period/).first().waitFor();
  assert.equal(sourceReads(), sourceCount + 2);
  assert.equal(await detail.locator('.hit').count(), 0);
  assert.deepEqual(new URL(detail.url()).searchParams.getAll('p.Badger Logical Size by Source.series'), [past.source_id]);
  await detail.close();
  for (const [state, text] of [['initializing', 'Initializing'], ['disabled', 'Disabled'], ['unavailable', 'Unavailable']]) {
    storageState = state;
    await page.locator('#refresh-now').click();
    await bySource.locator('.state.nodata').filter({hasText: text}).waitFor();
    assert.equal(await bySource.locator('.hit').count(), 0);
    await disk.locator('svg.chart').waitFor();
  }
  storageState = undefined;
  await page.locator('#refresh-now').click();
  await bySource.locator('svg.chart').waitFor();
  await page.setViewportSize({width: 390, height: 844});
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  assert.deepEqual(errors, []);
});

test('housekeeping shows live state, policy guides, peaks and reclaimed totals', async t => {
  const errors = [], reads = [];
  const checked = '2026-04-02T20:05:10Z';
  let mode = 'enabled', dense = true;
  const server = http.createServer((req, res) => {
    const url = new URL(req.url, 'http://' + host);
    res.setHeader('Yama-Self-Monitoring', 'enabled');
    if (serveSource(url, res)) return;
    const send = body => res.writeHead(200, {'Content-Type': 'application/json'}).end(JSON.stringify(body));
    if (url.pathname === '/api/v1/self-monitoring') {
      const housekeeping = mode === 'legacy' ? undefined : mode === 'disabled' ? {enabled: false} : {
        enabled: true, last_check: checked, last_cleanup: checked, reason: 'age_and_size',
        freed_bytes: 1572864, removed_segments: 2, duration_ms: 12.5,
        last_error: 'removal: permission_denied', last_error_at: checked
      };
      return send({housekeeping, agent: 'laboratory', version: '0.15.0', commit: '123abcd', pid: 142,
        started: checked, uptime_seconds: 900, interval_seconds: 5, connection: 'Connected', failures: []});
    }
    if (url.pathname !== '/api/v1/self-monitoring/history') return res.writeHead(404).end();
    const q = url.searchParams, names = q.getAll('series');
    reads.push(names);
    if (mode === 'legacy' && names.some(k => k.startsWith('hk_'))) return res.writeHead(400).end();
    if (names[0] === 'storage_by_source') return send({times: [], series: {self_monitoring: []}});
    const from = Date.parse(q.get('from')), width = Date.parse(q.get('to')) - from;
    const count = dense && (names.includes('hk_check_ms') || names.includes('hk_freed_age')) ? 3600 : 6;
    // The requested start can have finer precision than a JavaScript date.
    const times = Array.from({length: count}, (_, i) => new Date(from + 1 + width * i / count).toISOString());
    const values = {hk_limit: 800, hk_target: 760, size: 740, hk_active: 1, hk_closed: 5, hk_pending: 0,
      hk_retention_days: 30, hk_history_days: 12, hk_rotation_ms: 1, hk_freed_size: 0, hk_freed_both: 0};
    const series = Object.fromEntries(names.map(k => [k, times.map((_, i) => {
      if (mode === 'disabled' && ['hk_limit', 'hk_target', 'hk_retention_days', 'hk_check_ms', 'hk_rotation_ms'].includes(k)) return null;
      if (k === 'hk_rotation_ms' && i > 0) return null;
      return values[k] ?? (i % 2 ? 6 : 2);
    })]));
    send({times, series});
  });
  const {page, context, origin} = await openDashboard(t, server, errors);
  const status = page.getByRole('region', {name: 'Live housekeeping'});
  await status.getByText('Enabled').waitFor();
  assert.match(await status.innerText(), /1\.5 MiB/);
  assert.match(await status.innerText(), /12\.5 ms/);
  assert.match(await status.innerText(), /Age and size/);
  assert.match(await status.locator('.self-housekeeping-error').innerText(), /removal: permission_denied/);
  assert.match(await status.locator('time').first().innerText(), /22:05:10/);
  assert.deepEqual(reads, []);
  await page.locator('.category > summary').filter({hasText: 'Housekeeping'}).click();
  const panel = name => page.locator('[data-panel="' + name + '"]');
  const duration = panel('Housekeeping Duration'), space = panel('Housekeeping Space Reclaimed');
  await panel('Badger Segments').locator('.hit[data-series="hk_pending"]').first().waitFor();
  const history = panel('Badger Retention Depth').locator('.hit[data-series="hk_history_days"]').first();
  assert.equal(Number(await history.getAttribute('data-value')), 12);
  for (const [p, kind, title, expected] of [[duration, 'max', 'maxima', '6'], [space, 'sum', 'sums', '8']]) {
    const plot = p.locator('svg.chart[data-aggregation="' + kind + '"]');
    await plot.waitFor();
    assert.match(await plot.getAttribute('aria-label'), new RegExp('interval ' + title + ', Europe/Paris'));
    const hit = plot.locator('.hit[data-value="' + expected + '"]').first();
    assert.match(await hit.getAttribute('aria-label'), new RegExp(' ' + kind + ' ' + expected + ','));
    await plot.scrollIntoViewIfNeeded();
    const box = await plot.boundingBox();
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2);
    await p.locator('.chart-tooltip:visible').waitFor();
    assert.match(await p.locator('.chart-tooltip').innerText(), new RegExp(' · ' + kind + ' '));
  }
  assert.equal(reads.length, 4);
  const isolated = duration.locator('path.line[data-isolated]').first();
  assert.ok(await isolated.evaluate(dot => parseFloat(getComputedStyle(dot).strokeWidth) >= 5));
  assert.equal(await space.getAttribute('data-plot-opacity'), '100');
  assert.ok(await space.locator('.metric-bar[data-series="hk_freed_age"]').count() > 0);
  const focused = await context.newPage();
  await focused.goto(new URL(await space.locator('a.chart-open').getAttribute('href'), origin).href);
  await focused.locator('svg.chart[data-aggregation="sum"]').waitFor();
  dense = false;
  await dragChart(focused, focused.locator('svg.chart'), .2, .45);
  await focused.locator('svg.chart:not([data-resolution]) .hit').first().waitFor();
  assert.equal(await focused.locator('.metric-bar[data-series="hk_freed_age"]').count(), 6);
  await focused.close();
  await page.locator('.category > summary').filter({hasText: 'Storage'}).click();
  const disk = panel('Badger Disk Usage');
  // Horizontal SVG paths have zero bounding-box height.
  await disk.locator('path.line[stroke-dasharray]').nth(1).waitFor({state: 'attached'});
  assert.equal(await disk.locator('.hit[data-series="hk_target"]').first().getAttribute('data-value'), '760');
  const diskTab = await context.newPage();
  await diskTab.goto(new URL(await disk.locator('a.chart-open').getAttribute('href'), origin).href);
  const chart = diskTab.locator('svg.chart');
  const start = await chart.getAttribute('data-from');
  const requests = reads.length;
  await dragChart(diskTab, chart, .2, .8);
  await diskTab.waitForFunction(t => document.querySelector('svg.chart')?.dataset.from !== t, start);
  assert.equal(await chart.locator('path.line[stroke-dasharray]').count(), 2);
  assert.equal(await chart.locator('path.area').count(), 5);
  assert.equal(reads.length, requests, 'a local disk zoom preserves both guides without another request');
  await diskTab.close();
  await page.setViewportSize({width: 390, height: 844});
  assert.equal(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), true);
  mode = 'disabled';
  await page.locator('#refresh-now').click();
  await status.getByText('Disabled').waitFor();
  await duration.getByText(/No data/).first().waitFor();
  assert.equal(await status.locator('time').count(), 0);
  mode = 'legacy';
  await page.locator('#refresh-now').click();
  await status.waitFor({state: 'detached'});
  await space.getByText(/update the agent/).waitFor();
  await disk.locator('.hit[data-series="size"]').first().waitFor();
  assert.equal(await disk.locator('path.line[stroke-dasharray]').count(), 0);
  // A shared link can include a guide even if the agent cannot supply it.
  const shared = new URL(await disk.locator('a.chart-open').getAttribute('href'), origin);
  const filter = 'p.Badger Disk Usage.series';
  for (const key of ['size', 'hk_target']) shared.searchParams.append(filter, key);
  await page.goto(shared.href);
  await page.locator('.legend button[data-series="lsm"]').click({modifiers: ['Control']});
  assert.deepEqual(new URL(page.url()).searchParams.getAll(filter), ['lsm', 'size', 'hk_target']);
  assert.deepEqual(errors, []);
});
