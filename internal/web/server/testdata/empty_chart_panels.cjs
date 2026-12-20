const assert = require('node:assert/strict');
const {before, beforeEach, after, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {launch, family, view, from, to, sample} = require('./dynamic_fixture.cjs');
const {showGraphs} = require('./dashboard_fixture.cjs');

const graphsYAML = `graphs:
  - name: Database activity grouped by transaction state and application across production and reporting databases
    metric: total
  - name: Quiet
    metric: balance
  - name: Rate
    metric: total
    rate: true
  - name: Events
    family: wait_activity
`;
let browser, fixture;
before(async t => {
  fixture = await launch(t, family, {graphsYAML});
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => browser?.close());
beforeEach(() => fixture.reset());

async function open(t, path = view) {
  const page = await browser.newPage({timezoneId: 'Asia/Kolkata', viewport: {width: 1340, height: 950}});
  const errors = [];
  page.on('pageerror', e => errors.push(e.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  page.setDefaultTimeout(4000);
  await page.goto(fixture.origin + path);
  return page;
}

const reads = () => fixture.requests.filter(r => r.kind !== 'discover').length;
const stamp = page => page.locator('#last-updated time').getAttribute('datetime');
const close = (a, b, name) => assert.ok(Math.abs(a - b) <= 1, `${name}: ${a} vs ${b}`);
const panel = (page, name) => page.locator(`[data-panel="${name}"]`);
const plot = card => card.locator('.panel-body svg');

async function resize(page, width, height) {
  await page.setViewportSize({width, height});
  // Allow ResizeObserver to balance wrapped headers before taking measurements.
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
}

async function measure(card) {
  return card.evaluate(node => {
    const rect = selector => node.querySelector(selector)?.getBoundingClientRect();
    const svg = rect('.panel-body svg');
    return {top: node.getBoundingClientRect().top, bottom: node.getBoundingClientRect().bottom,
      plot: svg?.top, height: svg?.height, width: svg?.width,
      tick: rect('.label-x')?.bottom, divider: rect('.legend-toggle')?.top};
  });
}

async function aligned(a, b) {
  const left = await measure(a), right = await measure(b);
  for (const key of Object.keys(left)) {
    if (key === 'divider' && !right.divider) continue;
    close(left[key], right[key], key);
  }
  return left;
}

async function empty(card, state = 'nodata') {
  assert.equal(await card.locator('.empty-plot > svg.empty-chart .grid').count(), 5);
  assert.equal(await card.locator('svg.chart, .label-y, .hit, .threshold-line, .crosshair, .line, .area').count(), 0);
  const message = card.locator('.empty-plot > .state.' + state);
  assert.ok(await message.isVisible());
  const [grid, text, action, tick] = await Promise.all([plot(card).locator('.grid').nth(2), message,
    card.locator('.dynamic-show-all'), plot(card).locator('.label-x').first()].map(async locator =>
    await locator.count() ? locator.boundingBox() : null));
  close(text.x + text.width / 2, grid.x + grid.width / 2, 'message center');
  close((text.y + (action ?? text).y + (action ?? text).height) / 2, grid.y, 'notice vertical center');
  if (action) assert.ok(action.y >= text.y + text.height);
  assert.ok((action ?? text).y + (action ?? text).height <= tick.y, 'notice clears the axis');
}

async function endpoints(card) {
  const ticks = await plot(card).locator('.label-x').evaluateAll(nodes =>
    nodes.map(n => [n.dataset.time, n.textContent]));
  return [ticks[0], ticks.at(-1)];
}

test('a real zero, a missing reading and an unpaired rate share geometry across wrapped headers', async t => {
  fixture.useSnapshots([sample.at(-1)]);
  const page = await open(t), total = page.locator('.panel').first(), quiet = panel(page, 'Quiet');
  const rate = panel(page, 'Rate'), events = panel(page, 'Events');
  await showGraphs(page);
  assert.equal(await total.locator('.legend-current').textContent(), '0');
  assert.equal(await total.locator('.hit').count(), 1);
  for (const card of [quiet, rate]) {
    assert.deepEqual(await card.locator('.legend-chip .missing').allTextContents(), ['—', '—', '—', '—']);
    assert.deepEqual(await endpoints(card), [[from, '05:30'], [to, '06:30']]);
    await empty(card);
  }
  for (const width of [1340, 901, 900, 751, 750, 320, 1200]) {
    await resize(page, width, 950);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    if (width <= 750) {
      const a = await measure(total), b = await measure(quiet);
      assert.ok(a.bottom < b.top);
      assert.ok(a.plot - a.top > b.plot - b.top, 'short header uses its own height');
      await empty(quiet);
      continue;
    }
    const baseline = await aligned(total, quiet);
    await aligned(events, rate);
    for (const [target, adjacent] of [[total, quiet], [quiet, total]]) {
      const toggle = target.locator('.legend-toggle');
      await toggle.click();
      const open = await measure(target);
      assert.ok(open.bottom > baseline.bottom);
      close(open.plot, baseline.plot, 'expanded plot');
      close((await measure(adjacent)).bottom, baseline.bottom, 'adjacent bottom');
      await toggle.click();
      await aligned(total, quiet);
    }
  }
  assert.equal(reads(), 4);
});

test('slow first fetch, transport failure and recovery keep exact overrides and honest freshness', async t => {
  const start = '2026-01-04T01:11:00.123456789Z', end = '2026-06-05T14:45:00.987654321Z';
  const page = await open(t, view + '&p.Quiet.from=' + start + '&p.Quiet.to=' + end + '&p.Events.range=3h');
  const total = page.locator('.panel').first(), quiet = panel(page, 'Quiet'), events = panel(page, 'Events');
  const gate = Promise.withResolvers();
  t.after(() => gate.resolve());
  await page.route(url => ['/agents/default/panels/Quiet', '/agents/default/panels/Events'].includes(url.pathname), async route => {
    await gate.promise;
    await route.fulfill({status: 503});
  }, {times: 2});
  await page.click('#toggle-categories');
  await total.locator('svg.chart').waitFor();
  for (const state of ['loading', 'error']) {
    await quiet.locator('.' + state).waitFor();
    await events.locator('.' + state).waitFor();
    await empty(quiet, state);
    await aligned(total, quiet);
    assert.equal(await quiet.locator('.legend-toggle').count(), 0);
    assert.deepEqual(await endpoints(quiet), [[start, '01-04 06:41'], [end, '06-05 20:15']]);
    const [[a], [b]] = await endpoints(events);
    assert.equal(Date.parse(b) - Date.parse(a), 10800000);
    assert.equal(await stamp(page), null);
    gate.resolve();
  }
  await page.click('#refresh-now');
  await quiet.locator('.nodata').waitFor();
  await page.waitForFunction(() => document.querySelector('#last-updated time[datetime]'));
  await aligned(total, quiet);
  await empty(events);
  assert.equal(await events.locator('.legend, .legend-toggle, .dynamic-show-all').count(), 0);
  await aligned(panel(page, 'Rate'), events);
  assert.equal(reads(), 6);
  await quiet.locator('.zoom-reset').click();
  await quiet.locator('svg.chart .hit').first().waitFor();
  await aligned(total, quiet);
  assert.equal(reads(), 7);
});

test('a failed range change replaces a successful empty period until recovery', async t => {
  fixture.useSnapshots([sample.at(-1)]);
  const page = await open(t), quiet = panel(page, 'Quiet'), total = page.locator('.panel').first();
  await showGraphs(page);
  await empty(quiet);
  assert.deepEqual(await endpoints(quiet), [[from, '05:30'], [to, '06:30']]);
  const body = quiet.locator('.panel-body');
  const previous = await body.getAttribute('data-last-success'), updated = await stamp(page);
  assert.ok(previous && updated);
  const request = url => url.pathname === '/agents/default/panels/Quiet';
  await page.route(request, route => route.fulfill({status: 503}), {times: 1});
  const failed = page.waitForResponse(response => request(new URL(response.url())));
  await quiet.locator('.panel-range').selectOption('3h');
  assert.equal((await failed).status(), 503);
  await page.waitForFunction(() => !document.querySelector('.htmx-request'));
  assert.equal(await quiet.locator('.state').innerText(), 'Data unavailable');
  await empty(quiet, 'error');
  assert.equal(await body.getAttribute('data-last-success'), previous);
  assert.equal(await stamp(page), updated);
  async function checkRange() {
    const [[a], [b]] = await endpoints(quiet);
    assert.equal(Date.parse(b) - Date.parse(a), 10800000);
    await aligned(total, quiet);
  }
  await checkRange();
  await page.click('#refresh-now');
  await quiet.locator('.nodata').waitFor();
  await page.waitForFunction(() => !document.querySelector('.htmx-request'));
  await checkRange();
  const recovered = await body.getAttribute('data-last-success');
  assert.ok(recovered && recovered !== previous);
  assert.equal(reads(), 8);
});

test('an unapplied custom edit leaves the inherited request on the server-selected period', async t => {
  const page = await open(t, '/agents/default/?' + new URLSearchParams({
    from: '2026-01-01T05:30:00,1234567890+05:30', to: '2026-01-01T06:30:00+05:30', refresh: 'off',
    'p.Events.from': '2026-01-01T0:10:00.9876543219Z', 'p.Events.to': to,
  }));
  await page.selectOption('#dashboard-range', 'custom');
  await page.fill('#absolute-from', '2025-12-30T06:00');
  await page.route(url => ['/agents/default/panels/Quiet', '/agents/default/panels/Events'].includes(url.pathname),
    route => route.fulfill({status: 503}));
  await showGraphs(page);
  const quiet = panel(page, 'Quiet');
  assert.deepEqual(await endpoints(quiet), [['2026-01-01T00:00:00.123456789Z', '05:30'], [to, '06:30']]);
  assert.deepEqual(await endpoints(panel(page, 'Events')), [['2026-01-01T00:10:00.987654321Z', '05:40'], [to, '06:30']]);
  await empty(quiet, 'error');
  assert.equal(reads(), 2);
});

test('local empty zoom keeps the named series open and matches a fetched fixed range', async t => {
  const page = await open(t), quiet = panel(page, 'Quiet');
  await showGraphs(page);
  await quiet.locator('.legend-toggle').click();
  const before = await stamp(page);
  const [start, end] = await plot(quiet).evaluate(svg => {
    const left = Number(svg.dataset.plotLeft), right = Number(svg.dataset.plotRight);
    return [0.02, 0.12].map(ratio => {
      const {x, y} = new DOMPoint(left + (right - left) * ratio, 120).matrixTransform(svg.getScreenCTM());
      return {x, y};
    });
  });
  await page.mouse.move(start.x, start.y);
  await page.mouse.down();
  await page.mouse.move(end.x, end.y);
  await page.mouse.up();
  await quiet.locator('.nodata').waitFor();
  await empty(quiet);
  assert.ok(await quiet.locator('.legend').isVisible());
  assert.equal(await quiet.locator('.legend-toggle').innerText(), 'balance');
  assert.equal(await quiet.locator('.legend-chip .missing').count(), 4);
  assert.equal(await stamp(page), before);
  const params = new URL(page.url()).searchParams, ticks = await endpoints(quiet);
  assert.deepEqual(ticks.map(([time]) => time), [params.get('zoom.from'), params.get('zoom.to')]);
  assert.equal(reads(), 4);
  await page.reload();
  await showGraphs(page);
  assert.deepEqual(await endpoints(quiet), ticks);
  await empty(quiet);
});

test('filtered-out series remain recoverable and fit above phone ticks without a fetch', async t => {
  const page = await open(t), events = panel(page, 'Events');
  await showGraphs(page);
  await events.locator('.legend-toggle').click();
  for (const key of ['CPU', 'IO', 'Lock']) {
    await events.locator('button[data-series=' + key + ']').click({modifiers: ['Control']});
  }
  await events.locator('.legend-toggle').click();
  await empty(events);
  assert.equal(await events.locator('.legend-toggle .legend-key:visible').count(), 0);
  await aligned(panel(page, 'Rate'), events);
  await resize(page, 320, 800);
  await empty(events);
  await events.locator('.dynamic-show-all').click();
  assert.ok(await events.locator('svg.chart').isVisible());
  assert.deepEqual(await events.locator('.legend-key:visible').allTextContents(), ['CPU', 'IO', 'Lock']);
  assert.equal(reads(), 4);
});

test('a fetched filtered family with long dates leaves room for recovery on small screens', async t => {
  const token = value => Buffer.from(value).toString('base64url');
  const page = await open(t, '/agents/default/?' + new URLSearchParams({
    from: '2025-12-31T17:58:00.123456789Z', to: '2026-01-01T17:59:00.987654321Z', refresh: 'off',
    'p.Events.dynamic_series': 'include.' + token(family) + '.' + token('Missing'),
  }));
  await showGraphs(page);
  const events = panel(page, 'Events');
  for (const width of [390, 320]) {
    await resize(page, width, 800);
    await empty(events);
  }
  await events.locator('.dynamic-show-all').click();
  assert.ok(await events.locator('svg.chart').isVisible());
  assert.equal(reads(), 4);
});

test('standalone empty frames reflow with local time and a visible named legend', async t => {
  const page = await open(t, '/agents/default/chart?panel=Quiet&range=1h&refresh=off');
  const quiet = panel(page, 'Quiet');
  assert.ok(await quiet.locator('.legend').isVisible());
  assert.equal(await quiet.locator('.legend-toggle').count(), 0);
  for (const width of [1200, 375]) {
    await resize(page, width, 1000);
    await page.waitForFunction(() => {
      const svg = document.querySelector('.empty-chart');
      return svg && Math.abs(svg.viewBox.baseVal.width - svg.clientWidth) < 1;
    });
    await empty(quiet);
    assert.ok((await plot(quiet).boundingBox()).height >= 192);
    const {bottom} = await measure(quiet);
    assert.ok(bottom <= 1000 && bottom >= 950, 'standalone panel fills viewport');
  }
});

test('native standalone links retain legible UTC endpoints on a phone without scripts', async t => {
  fixture.useSnapshots([]);
  const page = await browser.newPage({javaScriptEnabled: false, viewport: {width: 320, height: 800}});
  t.after(() => page.close());
  await page.goto(fixture.origin + view);
  await page.click('summary');
  const url = await panel(page, 'Quiet').locator('.chart-open').getAttribute('href');
  await page.goto(fixture.origin + url);
  const card = panel(page, 'Quiet');
  assert.ok(await card.locator('.legend-chip').isVisible());
  assert.deepEqual(await endpoints(card), [[from, '00:00'], [to, '01:00']]);
  const tick = await plot(card).locator('.label-x').first().boundingBox();
  assert.ok(tick.height >= 11, 'axis captions lost to viewBox scaling');
});
