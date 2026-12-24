const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, to, times, snapshot} = require('./dynamic_fixture.cjs');
const {launch} = require('./web_fixture.cjs');
const {serveSource, pointHeaders, fixtureSource} = require('./source_fixture.cjs');

test('family status follows the cutoff on dashboard, zoom, Reset, refresh and standalone', async t => {
  const reads = [];
  let state = 'poll_failed', empty = false;
  const origin = await launch(t, [{name: 'Checksums', family: 'checksums', chart: 'line', status_metric: 'state'}], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const q = url.searchParams, start = q.get('from'), end = q.get('to');
    reads.push({start, end, source: q.get('source')});
    const low = Date.parse(start), high = Date.parse(end);
    let data;
    if (url.pathname === '/api/v1/dynamic/snapshots') {
      const frames = [snapshot(times[0], [['db', 0], ['other', 1]]), snapshot(times[1], [['db', 0]]), snapshot(times[2], [])];
      data = {family: 'checksums', snapshots: empty ? [] : frames.filter(s => low <= Date.parse(s.timestamp) && Date.parse(s.timestamp) <= high)};
    } else if (url.pathname === '/api/v1/metrics/state/latest') {
      data = high >= Date.parse(times[4]) ? {type: 'text', timestamp: times[4], value: state}
        : {type: 'text', timestamp: times[1], value: 'partial_privileges'};
    } else return res.writeHead(404).end();
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage({timezoneId: 'Asia/Tokyo', viewport: {width: 1280, height: 850}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  await page.goto(origin + '/agents/default/?' + new URLSearchParams({from, to, refresh: 'off'}));
  assert.equal(reads.length, 0);
  await showGraphs(page);
  const chart = page.locator('svg.chart'), status = page.locator('.family-status');
  const redraw = async action => {
    const previous = await status.elementHandle();
    await action();
    await previous.waitForElementState('hidden');
    await status.waitFor();
  };
  const refresh = () => redraw(() => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.match(await status.innerText(), /09:50:00 UTC\+09:00.*Poll failed/);
  assert.equal(await chart.locator('.hit[data-value="0"]').count(), 2);
  await redraw(() => dragChart(page, chart, 0.1, 0.43));
  assert.match(await status.innerText(), /09:20:00 UTC\+09:00.*Partial coverage/);
  assert.equal(reads.length, 4);
  assert.equal(reads[3].end, await chart.getAttribute('data-to'));
  assert.equal(reads[3].start, null);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  await redraw(() => page.locator('#dashboard-reset').click());
  assert.match(await status.innerText(), /Poll failed/);
  state = 'empty';
  await refresh();
  assert.match(await status.innerText(), /Successful empty snapshot/);
  await page.goto(link);
  assert.match(await status.innerText(), /Partial coverage/);
  state = 'checksums_disabled';
  empty = true;
  await redraw(() => page.locator('.zoom-reset').click());
  assert.equal(await page.locator('.empty-chart').isVisible(), true);
  assert.match(await status.innerText(), /Checksums disabled/);
  state = 'missing_extension';
  await refresh();
  assert.match(await status.innerText(), /09:50:00 UTC\+09:00.*Required PostgreSQL extension missing/);
  state = 'SECRET';
  await refresh();
  assert.equal(await status.innerText(), 'No confirmed status');
  assert.equal(await page.getByText('SECRET').count(), 0);
  assert.ok(reads.every(r => r.source === fixtureSource.source_id));
  assert.deepEqual(errors, []);
});
