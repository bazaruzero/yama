const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {view, from, times, snapshot} = require('./dynamic_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {serveSource, pointHeaders, fixtureSource} = require('./source_fixture.cjs');

test('bounded family verifies omissions on zoom, Reset, refresh and standalone', async t => {
  const reads = [];
  let peak = 1, failed = false;
  const graph = {name: 'Sizes', chart: 'line', family: 'sizes', omitted_metric: 'skipped', status_metric: 'state'};
  const origin = await launch(t, [graph], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const q = url.searchParams, low = Date.parse(q.get('from')), high = Date.parse(q.get('to'));
    let data;
    if (url.pathname === '/api/v1/dynamic/snapshots') {
      data = {family: 'sizes', snapshots: times.filter(time => low <= Date.parse(time) && Date.parse(time) <= high)
        .map(time => snapshot(time, [['db', 42]]))};
    } else if (url.pathname === '/api/v1/metrics/state/latest') {
      data = {type: 'text', timestamp: from, value: 'partial_privileges'};
    } else if (url.pathname === '/api/v1/metrics/skipped/history') {
      reads.push([q.get('from'), q.get('to'), q.get('source')]);
      if (failed) return res.writeHead(502).end('SECRET');
      const history = [{type: 'gauge', timestamp: from, value: peak}, {type: 'gauge', timestamp: times[1], value: 0}];
      data = {
        at_start: history.findLast(p => Date.parse(p.timestamp) <= low),
        at_end: history.findLast(p => Date.parse(p.timestamp) <= high),
        records: history.filter(p => low < Date.parse(p.timestamp) && Date.parse(p.timestamp) <= high).reverse(),
        next: '',
      };
    } else return res.writeHead(404).end();
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage({viewport: {width: 1280, height: 850}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  await page.goto(origin + view);
  assert.equal(reads.length, 0);
  const chart = page.locator('svg.chart'), notice = page.locator('.family-omissions');
  const verify = async (action, expected) => {
    const previous = reads.length, node = await notice.count() ? await notice.elementHandle() : null;
    await action();
    if (node) await node.waitForElementState('hidden');
    await notice.waitFor();
    assert.match(await notice.innerText(), expected);
    assert.match(await page.locator('.family-status').innerText(), /Partial coverage/);
    assert.equal(await page.locator('.legend-chip').count(), 1);
    assert.ok(await chart.locator('.hit[data-value="42"]').count() > 0);
    assert.equal(reads.length, previous + 1);
    assert.deepEqual(reads.at(-1), [await chart.getAttribute('data-from'), await chart.getAttribute('data-to'), fixtureSource.source_id]);
  };
  const refresh = () => page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await verify(() => showGraphs(page), /per snapshot.*1/);
  await verify(() => dragChart(page, chart, 0.52, 0.94), /per snapshot.*0/);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  await verify(() => page.locator('#dashboard-reset').click(), /per snapshot.*1/);
  peak = 3;
  await verify(refresh, /per snapshot.*3/);
  await page.goto(link);
  assert.match(await notice.innerText(), /per snapshot.*0/);
  await verify(() => page.locator('.zoom-reset').click(), /per snapshot.*3/);
  failed = true;
  await verify(refresh, /Omissions unknown/);
  assert.equal(await page.getByText('SECRET').count(), 0);
  assert.deepEqual(errors, []);
});
