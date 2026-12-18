const assert = require('node:assert/strict');
const {after, before, beforeEach, test: nodeTest} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {launch, family, first, second, view, from, to} = require('./dynamic_fixture.cjs');

const graphsYAML = `graphs:
  - name: Totals
    category: "Activity & <waits>"
    metric: [total, balance]
  - name: Other
    metric: balance
  - name: Events
    category: "Activity & <waits>"
    family: wait_activity
`;
const selected = view + '&p.Totals.series=balance&p.Totals.compact=1&keep=a%20b';
const activity = 'details:nth-child(2)';
const other = 'details:first-child';
const stamp = page => page.locator('#last-updated time').getAttribute('datetime');
const historyReads = () => fixture.requests.filter(r => r.kind !== 'discover');
const kinds = () => historyReads().map(r => r.kind).sort();
const test = (name, run) => nodeTest(name, {timeout: 15000}, run);
let browser, fixture;

before(async t => {
  fixture = await launch(t, family, {graphsYAML});
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => browser?.close());
beforeEach(() => fixture.reset());

async function newPage(t, options = {}) {
  const page = await browser.newPage(options);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, [], 'browser errors');
  });
  page.setDefaultTimeout(3000);
  return page;
}

async function open(t, path = selected, options) {
  const page = await newPage(t, options);
  await page.goto(fixture.origin + path);
  return page;
}

async function ready(page, count) {
  await page.waitForFunction(n => document.querySelectorAll('details[open] .panel-body > [data-updated-at]').length === n &&
    document.querySelector('#last-updated time[datetime]') && !document.querySelector('.htmx-request'), count);
}

async function refresh(page) {
  const banner = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/banner');
  await page.click('#refresh-now');
  await banner;
  await page.waitForFunction(() => !document.querySelector('.htmx-request'));
}

// Hold one real response after the agent has served it, including across cancellation.
async function hold(t, page, pathname, status) {
  const pending = Promise.withResolvers(), release = Promise.withResolvers(), done = Promise.withResolvers();
  t.after(() => release.resolve());
  await page.route(url => url.pathname === pathname, async route => {
    const response = await route.fetch();
    pending.resolve();
    await release.promise;
    try {
      await route.fulfill({response, status});
    } catch (error) {
      if (!/Route is already handled|Target.*closed/.test(error.message)) throw error;
    } finally {
      done.resolve();
    }
  }, {times: 1});
  return {pending: pending.promise, release() { release.resolve(); return done.promise; }};
}

async function expectLoads(page, ...busy) {
  for (const name of ['Refresh', 'Apply']) {
    const button = page.getByRole('button', {name, exact: true});
    const active = busy.includes(name);
    assert.equal(await button.getAttribute('aria-busy'), active ? 'true' : null, name);
    const visible = await button.evaluate(el => Array.from(el.children)
      .filter(child => child.checkVisibility({checkOpacity: true, checkVisibilityCSS: true}))
      .map(child => child.localName));
    assert.deepEqual(visible, [active ? 'svg' : 'span'], name);
  }
}

for (const standalone of [false, true]) {
  const title = standalone ? 'standalone chart' : 'dashboard';
  const endpoint = standalone ? '/agents/default/chart' : '/agents/default/panels/Totals';
  async function openCharts(t) {
    const page = await open(t, standalone ? selected.replace('/?', '/chart?panel=Totals&') : selected);
    if (!standalone) {
      await page.click(activity + ' summary');
      await ready(page, 2);
    }
    return page;
  }

  test(title + ' Refresh follows its panel and banner through the final response', async t => {
    const page = await openCharts(t);
    // Keep interception enabled when the first one-shot handler finishes,
    // otherwise Chrome can release the second response at the same time.
    await page.route('**/*', route => route.continue());
    const panel = await hold(t, page, endpoint);
    const banner = await hold(t, page, '/agents/default/banner');
    const button = page.locator('#refresh-now');
    const idle = await button.boundingBox();
    await button.click();
    await Promise.all([panel.pending, banner.pending]);
    assert.equal(await button.getAttribute('aria-busy'), 'true');
    await expectLoads(page, 'Refresh');
    assert.deepEqual(await button.boundingBox(), idle);
    await banner.release();
    await page.waitForFunction(() => !document.querySelector('#banner.htmx-request, [data-panel=Events] .htmx-request'));
    assert.equal(await page.locator('.panel-body.htmx-request').count(), 1);
    await expectLoads(page, 'Refresh');
    await panel.release();
    await page.waitForFunction(() => !document.querySelector('.htmx-request'));
    await expectLoads(page);
  });

  test(title + ' Apply ends independently of a queued Refresh that fails', async t => {
    const page = await openCharts(t);
    const period = await hold(t, page, endpoint);
    const button = page.locator('#absolute-range button');
    const idle = await button.boundingBox();
    await button.click();
    await period.pending;
    assert.equal(await button.getAttribute('aria-busy'), 'true');
    await expectLoads(page, 'Apply');
    assert.deepEqual(await button.boundingBox(), idle);
    const queued = await hold(t, page, endpoint, 503);
    await page.click('#refresh-now');
    await page.click('#refresh-now');
    await page.waitForFunction(() => !document.querySelector('#banner.htmx-request, [data-panel=Events] .htmx-request'));
    await expectLoads(page, 'Apply', 'Refresh');
    await period.release();
    await queued.pending;
    await expectLoads(page, 'Refresh');
    await queued.release();
    await page.waitForFunction(() => !document.querySelector('.htmx-request'));
    await expectLoads(page);
  });
}

test('closing a category cancels Apply and its queued Refresh while another category loads', async t => {
  const page = await open(t);
  await page.click(other + ' summary');
  await ready(page, 1);
  const apply = await hold(t, page, '/agents/default/panels/Other');
  await page.click('#absolute-range button');
  await apply.pending;
  await page.click('#refresh-now');
  await page.waitForFunction(() => !document.querySelector('#banner.htmx-request'));
  await expectLoads(page, 'Apply', 'Refresh');
  const expansion = await hold(t, page, '/agents/default/panels/Events');
  await page.click(activity + ' summary');
  await expansion.pending;
  await page.click(other + ' summary');
  await page.waitForFunction(() => !document.querySelector('[data-panel=Other] .htmx-request'));
  await expectLoads(page);
  await apply.release();
  await expansion.release();
});

test('rejected periods, closed or overridden panels and cadence edits leave both labels visible', async t => {
  const page = await open(t, selected + '&p.Other.range=1h');
  await page.click(other + ' summary');
  await ready(page, 1);
  await page.click('#absolute-range button');
  await expectLoads(page);
  await page.fill('#absolute-to', '');
  await page.click('#absolute-range button');
  await page.locator('#absolute-to[aria-invalid=true]').waitFor();
  await expectLoads(page);
  await page.selectOption('#refresh-cadence', 'custom');
  await page.fill('#custom-cadence', '2m');
  await page.click('#custom-refresh button');
  await expectLoads(page);
  assert.deepEqual(kinds(), ['point']);
});

test('old dashboard and chart bookmarks resolve to the only agent without changing investigation fields', async t => {
  const page = await newPage(t, {javaScriptEnabled: false});
  for (const route of ['/', '/chart']) {
    const query = '?panel=Totals&range=3h&refresh=off&p.Totals.series=balance&note=%2f&note=two+words&source=' + first.source_id;
    const result = await page.goto(fixture.origin + route + query);
    assert.equal(result.status(), 200);
    assert.equal(page.url(), fixture.origin + '/agents/default' + route + query);
    assert.equal(await page.locator('#dashboard').getAttribute('data-source-id'), first.source_id);
    assert.equal(await page.locator('h1 a').getAttribute('href'), '/');
    const chart = page.locator('[data-panel=Totals] .chart-open');
    assert.equal(new URL(await chart.getAttribute('href'), page.url()).pathname, '/agents/default/chart');
  }
  await page.locator('h1 a').click();
  assert.equal(page.url(), fixture.origin + '/');
  assert.equal(await page.locator('#dashboard').count(), 0);
  const link = page.locator('a[href="/agents/default/"]');
  assert.ok(await link.isHidden());
  await page.locator('.groupbar').press('Space');
  await link.click();
  assert.equal(new URL(page.url()).pathname, '/agents/default/');
});

test('collapsed refresh only probes the source, then first expansion uses the complete paused view', async t => {
  const page = await open(t);
  assert.equal(await page.locator('details[open]').count(), 0);
  assert.equal(await stamp(page), null);
  assert.equal(await page.locator('#last-updated').innerText(), 'Last updated —');
  assert.deepEqual(fixture.requests.map(r => r.kind), ['discover']);
  const banner = await hold(t, page, '/agents/default/banner');
  await page.click('#refresh-now');
  await banner.pending;
  await expectLoads(page, 'Refresh');
  await banner.release();
  await page.waitForFunction(() => !document.querySelector('.htmx-request'));
  await expectLoads(page);
  assert.deepEqual(fixture.requests.map(r => r.kind), ['discover', 'discover']);
  const url = page.url(), length = await page.evaluate(() => history.length);
  const fragment = page.waitForRequest(r => new URL(r.url()).pathname === '/agents/default/panels/Totals');
  await page.click(activity + ' summary');
  assert.equal(new URL((await fragment).url()).search, new URL(url).search);
  await ready(page, 2);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
  for (const read of historyReads()) assert.deepEqual([read.source, read.from, read.to], [first.source_id, from, to]);
  assert.equal(await page.locator('[data-panel=Totals] .compact-toggle').getAttribute('aria-pressed'), 'true');
  assert.deepEqual(await page.locator('[data-panel=Totals] .hit').evaluateAll(nodes =>
    nodes.map(n => n.dataset.series)), ['balance', 'balance']);
  assert.equal(await page.locator('#toggle-categories').innerText(), 'Show All');
  assert.equal(page.url(), url);
  assert.equal(await page.evaluate(() => history.length), length);
  await page.reload();
  assert.equal(await page.locator('details[open]').count(), 0);
  assert.equal(await stamp(page), null);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
});

test('dot and slash graph names select the exact chart on expansion and refresh', async t => {
  const names = ['.', '..', '/'];
  const graphsYAML = 'graphs:\n' + names.map(name => `  - name: "${name}"\n    metric: total\n`).join('');
  const fx = await launch(t, family, {graphsYAML});
  const page = await newPage(t);
  await page.goto(fx.origin + view + '&panel=other&pa%6Eel=other');
  const selectors = [];
  page.on('request', request => {
    const url = new URL(request.url());
    if (url.pathname === '/agents/default/chart') selectors.push(...url.searchParams.getAll('panel'));
  });
  for (const button of ['#toggle-categories', '#refresh-now']) {
    await page.click(button);
    await page.waitForFunction(() => !document.querySelector('.htmx-request, .loading') &&
      [...document.querySelectorAll('.panel-body')].every(body => body.firstElementChild));
    assert.deepEqual(selectors.splice(0).sort(), names);
    assert.equal(await page.locator('.category svg.chart').count(), 3);
    assert.equal(fx.requests.filter(r => r.kind === 'point').length, button === '#refresh-now' ? 6 : 3);
  }
});

test('an ungrouped-only dashboard loads exact chart names and effective ranges without a bulk button', async t => {
  const graphsYAML = `graphs:
  - {name: ".", metric: total, category: false}
  - {name: "/", metric: balance, category: false}
  - {name: Events, family: wait_activity, category: false}
`;
  const fx = await launch(t, family, {graphsYAML});
  const page = await newPage(t);
  const start = '2026-01-01T00:15:00Z';
  const url = fx.origin + view + '&panel=other&pa%6Eel=other&p.%2F.from=' + start + '&p.%2F.to=' + to;
  await page.goto(url);
  assert.equal(await page.locator('details, #toggle-categories').count(), 0);
  await page.locator('#last-updated time[datetime]').waitFor();
  assert.equal(await page.locator('svg.chart:visible').count(), 3);
  assert.equal(await page.locator('[data-panel="/"] .hit').count(), 1);
  const reads = () => fx.requests.filter(r => r.kind !== 'discover');
  assert.deepEqual(reads().map(r => r.kind).sort(), ['dynamic', 'point', 'point']);
  assert.deepEqual(reads().map(r => r.from).sort(), [from, from, start]);
  assert.ok(reads().every(r => r.to === to && r.source === first.source_id));
  await refresh(page);
  assert.equal(reads().length, 6);
  assert.ok(await stamp(page));
  await page.goto(url + '&source=' + second.source_id);
  await page.locator('.use-current-source').waitFor();
  assert.equal(await page.locator('.panel-body .error:visible').count(), 3);
  assert.equal(reads().length, 6);
});

test('Show All fills only missing histories and a cached investigation keeps its oldest time', async t => {
  const page = await open(t);
  const button = page.locator('#toggle-categories');
  await page.click(activity + ' summary');
  await ready(page, 2);
  const oldest = await stamp(page);
  assert.ok(oldest);
  const panel = page.locator('[data-panel=Events]');
  await panel.locator('.legend-toggle').click();
  await panel.locator('button[data-series=CPU]').click();
  await panel.locator('.compact-toggle').click();
  const chart = await panel.locator('svg.chart').elementHandle();
  await button.click();
  await ready(page, 3);
  assert.equal(await button.innerText(), 'Hide All');
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point']);
  await page.click(activity + ' summary');
  await page.getByText('Show All', {exact: true}).waitFor();
  await refresh(page);
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point', 'point']);
  assert.ok(Date.parse(await stamp(page)) > Date.parse(oldest));
  await page.click(activity + ' summary');
  await page.getByText('Hide All', {exact: true}).waitFor();
  await ready(page, 3);
  assert.equal(await stamp(page), oldest);
  assert.ok(await chart.isVisible());
  assert.ok(await panel.locator('.legend').isVisible());
  assert.equal(await panel.locator('.compact-toggle').getAttribute('aria-pressed'), 'true');
  assert.equal(await panel.locator('button[data-series=IO]').getAttribute('aria-pressed'), 'false');
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point', 'point']);
  await refresh(page);
  assert.deepEqual(kinds(), ['dynamic', 'dynamic', 'point', 'point', 'point', 'point', 'point']);
  await button.click();
  await page.getByText('Show All', {exact: true}).waitFor();
  assert.equal(await stamp(page), null);
  assert.equal(await page.locator('#last-updated').innerText(), 'Last updated —');
  assert.equal(await page.locator('details[open]').count(), 0);
});

test('scheduled ticks always probe the banner and read only open panels', async t => {
  const page = await newPage(t);
  await page.clock.install();
  await page.goto(fixture.origin + view.replace('off', '5s'));
  async function tick() {
    const banner = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/banner');
    await page.clock.fastForward(5000);
    await banner;
    await page.waitForFunction(() => !document.querySelector('.htmx-request'));
  }
  await tick();
  assert.deepEqual(fixture.requests.map(r => r.kind), ['discover', 'discover']);
  await page.click(other + ' summary');
  await ready(page, 1);
  assert.deepEqual(kinds(), ['point']);
  const panel = await hold(t, page, '/agents/default/panels/Other');
  const pending = tick();
  await panel.pending;
  await expectLoads(page);
  await panel.release();
  await pending;
  assert.deepEqual(kinds(), ['point', 'point']);
  await page.selectOption('#refresh-cadence', 'off');
  const count = fixture.requests.length;
  await page.clock.fastForward(15000);
  assert.equal(fixture.requests.length, count);
});

test('hidden range changes invalidate only inherited graphs, including cached no-data', async t => {
  const page = await open(t, '/agents/default/?refresh=off&p.Totals.series=balance&p.Totals.from=' + from + '&p.Totals.to=' + to);
  const summary = page.locator(activity + ' summary');
  await summary.click();
  await ready(page, 2);
  const fixed = await page.locator('[data-panel=Totals] svg.chart').elementHandle();
  const empty = await page.locator('[data-panel=Events] .nodata').elementHandle();
  await summary.click();
  await summary.click();
  await ready(page, 2);
  assert.ok(await empty.isVisible());
  await summary.click();
  await page.selectOption('#dashboard-range', '1h');
  await refresh(page);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
  await summary.click();
  await ready(page, 2);
  assert.deepEqual(kinds(), ['dynamic', 'dynamic', 'point']);
  const read = historyReads().at(-1);
  assert.equal(Date.parse(read.to) - Date.parse(read.from), 3600000);
  assert.ok(await fixed.isVisible());
});

test('applying identical fixed bounds while hidden preserves cached results', async t => {
  const page = await open(t);
  const summary = page.locator(activity + ' summary');
  await summary.click();
  await ready(page, 2);
  const previous = await stamp(page);
  await summary.click();
  await page.click('#absolute-range button[type=submit]');
  await summary.click();
  await ready(page, 2);
  assert.equal(await stamp(page), previous);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
});

test('a rapid reopen retries only the interrupted panel and ignores its late response', async t => {
  const page = await open(t);
  const gate = await hold(t, page, '/agents/default/panels/Events');
  const summary = page.locator(activity + ' summary');
  await summary.click();
  await page.locator('[data-panel=Totals] svg.chart').waitFor();
  await gate.pending;
  await summary.click();
  await summary.click();
  await ready(page, 2);
  const result = await page.locator('[data-panel=Events] svg.chart').elementHandle();
  await gate.release();
  assert.ok(await result.isVisible());
  assert.deepEqual(kinds(), ['dynamic', 'dynamic', 'point']);
});

test('interrupted first fetch retries on reopen without stale results or duplicate bulk requests', async t => {
  const page = await open(t);
  const gate = await hold(t, page, '/agents/default/panels/Events');
  await page.click(activity + ' summary');
  await page.locator('[data-panel=Totals] svg.chart').waitFor();
  await gate.pending;
  assert.match(await page.locator('[data-panel=Events] .panel-body').innerText(), /loading/i);
  assert.equal(await stamp(page), null);
  await page.click(activity + ' summary');
  await page.selectOption('#dashboard-range', '1h');
  await page.click('#toggle-categories');
  await ready(page, 3);
  await gate.release();
  assert.equal(await page.locator('[data-panel=Events] svg.chart').count(), 0);
  assert.deepEqual(kinds(), ['dynamic', 'dynamic', 'point', 'point', 'point']);
});

test('a failed first result never reports success and reopens for retry', async t => {
  const page = await open(t);
  await page.route(url => url.pathname === '/agents/default/panels/Events', route => route.fulfill({status: 503}), {times: 1});
  await page.click(activity + ' summary');
  await page.locator('[data-panel=Totals] svg.chart').waitFor();
  await page.locator('[data-panel=Events] .error').waitFor();
  assert.equal(await stamp(page), null);
  await page.click(activity + ' summary');
  await page.click(activity + ' summary');
  await ready(page, 2);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
  const before = await stamp(page);
  assert.ok(before);
  await page.route(url => url.pathname === '/agents/default/panels/Events' || url.pathname === '/agents/default/panels/Totals',
    route => route.fulfill({status: 503}));
  await refresh(page);
  assert.equal(await stamp(page), before);
});

test('a source conflict clears closed and visible panels before late results arrive', async t => {
  const page = await open(t);
  await page.click(other + ' summary');
  await ready(page, 1);
  await page.click(other + ' summary');
  const events = await hold(t, page, '/agents/default/panels/Events');
  const destination = await hold(t, page, '/agents/default/');
  await page.click(activity + ' summary');
  await page.locator('[data-panel=Totals] svg.chart').waitFor();
  await events.pending;
  fixture.useSource(second);
  await page.selectOption('[data-panel=Totals] .panel-range', '1h');
  await destination.pending;
  await events.release();
  assert.equal(await page.locator('svg.chart, .panel-body[data-last-success]').count(), 0);
  assert.equal(await stamp(page), null);
  await destination.release();
  await page.waitForFunction(id => document.querySelector('#dashboard').dataset.sourceId === id, second.source_id);
  assert.equal(await page.locator('details[open]').count(), 0);
  await page.click(other + ' summary');
  await ready(page, 1);
  assert.equal(historyReads().at(-1).source, second.source_id);
});

test('native keyboard and touch disclosure keeps focus visible, skips hidden charts and adapts to narrow screens', async t => {
  const page = await open(t, '/agents/default/?refresh=off', {hasTouch: true});
  const summary = page.locator(other + ' summary'), next = page.locator(activity + ' summary');
  assert.equal(await next.innerText(), 'Activity & <waits>');
  const row = await summary.boundingBox();
  assert.equal(row.height, 48);
  assert.equal((await next.boundingBox()).y - row.y - row.height, 12);
  await page.focus('#dashboard-range');
  for (const id of ['toggle-categories', 'refresh-cadence', 'refresh-now']) {
    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.id), id);
  }
  await page.keyboard.press('Tab');
  assert.ok(await summary.evaluate(node => node === document.activeElement && getComputedStyle(node).outlineStyle !== 'none'));
  await page.keyboard.press('Enter');
  await ready(page, 1);
  await page.keyboard.press('Space');
  await page.keyboard.press('Tab');
  assert.ok(await next.evaluate(node => node === document.activeElement));
  await next.tap();
  await ready(page, 2);
  const rows = () => page.locator(activity + ' .panel').evaluateAll(nodes => nodes.map(node => node.offsetTop));
  const desktop = await rows();
  assert.equal(desktop[0], desktop[1]);
  for (const width of [650, 550, 375, 320]) {
    await page.setViewportSize({width, height: 800});
    const [top, bottom] = await rows();
    assert.ok(top < bottom);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const refresh = await page.locator('#refresh-now').boundingBox();
    const bulk = await page.locator('#toggle-categories').boundingBox();
    assert.equal(refresh.x, bulk.x);
    assert.equal(refresh.width, bulk.width);
    assert.ok(bulk.y + bulk.height < refresh.y);
  }
});

test('a row opened while app.js is pending loads once after initialization', async t => {
  const page = await newPage(t);
  const script = await hold(t, page, '/static/app.js');
  await page.goto(fixture.origin + selected, {waitUntil: 'commit'});
  await script.pending;
  await page.click(activity + ' summary');
  assert.deepEqual(kinds(), []);
  await script.release();
  await page.waitForLoadState('load');
  await ready(page, 2);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
});

test('script-free expansion exposes a compact native link and standalone charts render immediately', async t => {
  const page = await open(t, selected, {javaScriptEnabled: false});
  assert.equal(await page.locator('#last-updated').innerText(), 'Last updated —');
  await page.click(activity + ' summary');
  const panel = page.locator('[data-panel=Totals]');
  assert.equal((await panel.locator('.panel-body').boundingBox())?.height ?? 0, 0);
  await page.setViewportSize({width: 320, height: 800});
  assert.equal(await page.locator('details .panel-range:visible').count(), 0);
  assert.equal(await page.locator('details .chart-open:visible').count(), 2);
  assert.deepEqual(kinds(), []);
  const popup = page.waitForEvent('popup');
  await panel.locator('.chart-open').click();
  const chart = await popup;
  await chart.waitForLoadState();
  assert.equal(await chart.locator('details, #toggle-categories').count(), 0);
  assert.ok(await chart.locator('.legend').isVisible());
  assert.ok(await chart.locator('svg.chart').isVisible());
  assert.deepEqual(kinds(), ['point']);
});
