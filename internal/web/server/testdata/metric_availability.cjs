const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, to, times, snapshot, view, second} = require('./dynamic_fixture.cjs');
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
  const chart = page.locator('svg.chart'), status = page.locator('.panel-description-popup .family-status');
  const button = page.locator('.panel-description-button');
  assert.equal(await page.locator('.panel-body .family-status').count(), 0);
  assert.equal(await button.getAttribute('aria-label'), 'Error for Checksums');
  assert.ok(await status.isHidden());
  await button.focus();
  assert.ok(await status.isVisible());
  assert.equal(await status.innerText(), 'Poll failed\nLast reported 2026-01-01 09:50:00 UTC+09:00');
  await page.keyboard.press('Enter');
  await page.keyboard.press('Escape');
  assert.ok(await status.isHidden());
  assert.equal(await button.evaluate(node => document.activeElement === node), true);
  const redraw = async action => {
    const previous = await page.locator('.panel-body > div').elementHandle();
    await action();
    await page.waitForFunction(node => !node.isConnected, previous);
    await status.waitFor({state: 'attached'});
  };
  const refresh = () => redraw(() => page.getByRole('button', {name: 'Refresh', exact: true}).click());
  assert.equal(await chart.locator('.hit[data-value="0"]').count(), 2);
  await redraw(() => dragChart(page, chart, 0.1, 0.43));
  assert.match(await status.textContent(), /Partial coverage.*09:20:00 UTC\+09:00/);
  assert.equal(await button.getAttribute('aria-label'), 'Warning for Checksums');
  assert.equal(reads.length, 4);
  assert.equal(reads[3].end, await chart.getAttribute('data-to'));
  assert.equal(reads[3].start, null);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  await redraw(() => page.locator('#dashboard-reset').click());
  assert.match(await status.textContent(), /Poll failed/);
  state = 'empty';
  await refresh();
  assert.match(await status.textContent(), /Successful empty snapshot/);
  assert.equal(await button.getAttribute('aria-label'), 'Information for Checksums');
  await page.goto(link);
  assert.match(await status.textContent(), /Partial coverage/);
  state = 'checksums_disabled';
  empty = true;
  await redraw(() => page.locator('.zoom-reset').click());
  assert.equal(await page.locator('.empty-chart').isVisible(), true);
  assert.match(await status.textContent(), /Checksums disabled/);
  assert.equal(await page.locator('.empty-plot .state').innerText(), 'Checksums disabled');
  assert.equal(await button.getAttribute('aria-label'), 'Information for Checksums');
  await page.route(url => url.pathname === '/agents/default/chart', route => route.fulfill({status: 503}), {times: 1});
  await page.click('#refresh-now');
  await page.locator('.empty-plot .state.error').waitFor();
  assert.equal(await page.locator('.panel-description-popup time').count(), 0);
  assert.doesNotMatch(await page.locator('.panel-description-popup').textContent(), /Checksums disabled/);
  assert.equal(await button.getAttribute('aria-label'), 'Warning for Checksums');
  state = 'missing_extension';
  await refresh();
  assert.match(await status.textContent(), /Required PostgreSQL extension missing.*09:50:00 UTC\+09:00/);
  state = 'SECRET';
  await refresh();
  assert.equal(await status.textContent(), 'No confirmed status');
  assert.equal(await button.getAttribute('aria-label'), 'Warning for Checksums');
  assert.equal(await page.getByText('SECRET').count(), 0);
  assert.ok(reads.every(r => r.source === fixtureSource.source_id));
  assert.deepEqual(errors, []);
});

test('a changed range drops its old diagnosis even when the response cannot replace the plot', async t => {
  let empty = true;
  const origin = await launch(t, [{name: 'Checksums', family: 'checksums', chart: 'line', status_metric: 'state'}], (req, res) => {
    const url = new URL(req.url, 'http://localhost');
    if (serveSource(url, res)) return;
    const timestamp = url.searchParams.get('to');
    const data = url.pathname === '/api/v1/dynamic/snapshots'
      ? {family: 'checksums', snapshots: empty ? [] : [snapshot(timestamp, [['db', 42]])]}
      : {type: 'text', timestamp, value: empty ? 'checksums_disabled' : 'ok'};
    res.writeHead(200, pointHeaders()).end(JSON.stringify(data));
  });
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage();
  page.setDefaultTimeout(5000);
  const panel = page.locator('[data-panel=Checksums]');
  const picker = panel.locator('.panel-range');
  const request = url => url.pathname === '/agents/default/panels/Checksums';
  const response = () => page.waitForResponse(res => request(new URL(res.url())));
  const settle = async pending => {
    await (await pending).finished();
    await page.waitForFunction(() => !document.querySelector('.panel-body.htmx-request'));
  };
  const inspect = () => panel.evaluate(node => ({
    plot: node.querySelector('.empty-plot .state')?.textContent ?? node.querySelector('.hit')?.dataset.value,
    title: node.querySelector('.panel-description-button').getAttribute('aria-label'),
    details: node.querySelector('.chart-diagnostics').textContent,
  }));
  const noContent = {status: 204, headers: pointHeaders()};
  const replies = [
    ['204', noContent],
    ['missing source', {status: 200, body: '<div>unverified</div>'}],
    ['other source', {status: 200, headers: pointHeaders(second), body: '<div>unverified</div>'}],
  ];
  for (empty of [true, false]) {
    for (const [name, reply] of replies) {
      await t.test((empty ? 'empty result' : 'measurements') + ' with ' + name, async t => {
        await page.goto(origin + view);
        await showGraphs(page);
        const original = await inspect();
        assert.equal(original.plot, empty ? 'Checksums disabled' : '42');
        assert.match(original.details, /Last reported/);
        const gate = Promise.withResolvers();
        t.after(() => gate.resolve());
        await page.route(request, async route => {
          await gate.promise;
          await route.fulfill(reply);
        }, {times: 1});
        const replacement = response();
        await picker.selectOption('3h');
        const pending = await inspect();
        gate.resolve();
        await settle(replacement);
        assert.deepEqual([pending, await inspect()], [
          {plot: empty ? 'Loading…' : '42', title: 'Information for Checksums', details: 'Awaiting data'},
          {plot: empty ? 'Data unavailable' : '42', title: 'Warning for Checksums', details: 'Data unavailable'},
        ]);
      });
    }
  }
  await page.goto(origin + view);
  await showGraphs(page);
  const original = await inspect();
  await page.route(request, route => route.fulfill(noContent), {times: 1});
  const refresh = response();
  await page.click('#refresh-now');
  await settle(refresh);
  assert.deepEqual(await inspect(), original, 'a same-range 204 keeps the displayed measurements and report');

  const gate = Promise.withResolvers();
  t.after(() => gate.resolve());
  await page.route(request, async route => {
    await gate.promise;
    await route.fulfill(noContent);
  }, {times: 1});
  const started = page.waitForRequest(req => request(new URL(req.url())));
  await picker.selectOption('3h');
  await started;
  const replacement = response();
  await picker.selectOption('1h');
  await settle(replacement);
  gate.resolve();
  const current = await inspect();
  assert.equal(current.title, 'Information for Checksums');
  assert.match(current.details, /Measurements available.*Last reported/);
});
