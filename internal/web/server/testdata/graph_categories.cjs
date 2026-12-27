const assert = require('node:assert/strict');
const {readFile} = require('node:fs/promises');
const {after, before, beforeEach, test: nodeTest} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart, showGraphs} = require('./dashboard_fixture.cjs');
const {launch, family, first, second, view, from, to} = require('./dynamic_fixture.cjs');

const graphsYAML = `graphs:
  - name: Totals
    category: "Activity & <waits>"
    metric: [{name: total, color_hex: "#3EA31C"}, balance]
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
    assert.deepEqual(visible, [name === 'Refresh' || active ? 'svg' : 'span'], name);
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
    await page.emulateMedia({reducedMotion: 'reduce'});
    // Keep interception enabled when the first one-shot handler finishes,
    // otherwise Chrome can release the second response at the same time.
    await page.route('**/*', route => route.continue());
    const panel = await hold(t, page, endpoint);
    const banner = await hold(t, page, '/agents/default/banner');
    const button = page.locator('#refresh-now');
    const idle = await button.boundingBox();
    const background = () => page.locator('#refresh-now:hover').evaluate(el => getComputedStyle(el).backgroundColor);
    await button.hover();
    const hovered = await background();
    await button.click();
    await Promise.all([panel.pending, banner.pending]);
    assert.equal(await button.getAttribute('aria-busy'), 'true');
    assert.equal(await button.locator('svg').evaluate(el => el.getAnimations().length), 0);
    assert.notEqual(await background(), hovered, 'busy Refresh stays distinct under a stationary pointer');
    await expectLoads(page, 'Refresh');
    assert.deepEqual(await button.boundingBox(), idle);
    await banner.release();
    await page.waitForFunction(() => !document.querySelector('#banner.htmx-request, [data-panel=Events] .htmx-request'));
    assert.equal(await page.locator('.panel-body.htmx-request').count(), 1);
    await expectLoads(page, 'Refresh');
    await panel.release();
    await page.waitForFunction(() => !document.querySelector('.htmx-request'));
    await expectLoads(page);
    assert.equal(await background(), hovered);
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
  assert.equal(await page.locator('#toggle-categories').getAttribute('aria-label'), 'Show All');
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

async function tabThroughHeader(page, buttons) {
  assert.deepEqual(await page.locator('.header-buttons > button').evaluateAll(nodes => nodes.map(n => n.id)), buttons);
  await page.focus('#dashboard-range');
  for (const id of ['refresh-cadence', ...buttons]) {
    await page.keyboard.press('Tab');
    assert.equal(await page.evaluate(() => document.activeElement.id), id);
  }
}

test('empty categories open by keyboard and bulk actions without history reads', async t => {
  const graphsYAML = 'categories: [Activity, Queries]\ngraphs: []\n';
  const fx = await launch(t, family, {graphsYAML});
  const page = await newPage(t);
  await page.goto(fx.origin + view);
  const rows = page.locator('details.category');
  const messages = page.getByText('No graphs configured.', {exact: true});
  assert.deepEqual(await rows.locator('summary').allTextContents(), ['Activity', 'Queries']);
  assert.equal(await page.locator('details[open], [data-panel]').count(), 0);
  const first = rows.first().locator('summary');
  await first.press('Enter');
  assert.ok(await messages.first().isVisible());
  await first.press('Space');
  assert.ok(await messages.first().isHidden());
  await rows.last().locator('summary').click();
  assert.ok(await messages.last().isVisible());
  await page.getByRole('button', {name: 'Show All', exact: true}).click();
  assert.equal(await page.locator('details[open]').count(), 2);
  await page.getByRole('button', {name: 'Hide All', exact: true}).click();
  assert.equal(await page.locator('details[open]').count(), 0);
  assert.deepEqual(fx.requests.filter(r => r.kind !== 'discover'), []);
});

test('export preserves distinct empty categories with carriage returns and newlines', async t => {
  const graphsYAML = 'categories: ["A\\rB", "A\\nB"]\ngraphs: []\n';
  const fx = await launch(t, family, {graphsYAML});
  const page = await newPage(t);
  await page.goto(fx.origin + view);
  const rows = page.locator('details.category');
  await rows.first().locator('summary').click();
  await page.click('#export-html');
  const [download] = await Promise.all([
    page.waitForEvent('download'),
    page.getByRole('button', {name: 'Export', exact: true}).click(),
  ]);
  await page.goto('about:blank');
  await page.setContent(await readFile(await download.path(), 'utf8'));
  await page.locator('#report-status').waitFor({state: 'hidden'});
  assert.deepEqual(await rows.evaluateAll(groups => groups.map(group => group.open)), [true, false]);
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
  await tabThroughHeader(page, ['export-html', 'refresh-now']);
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
  assert.equal(await button.getAttribute('title'), 'Show All');
  assert.ok(await button.locator('svg').isVisible());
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
  assert.equal(await button.getAttribute('aria-label'), 'Hide All');
  assert.equal(await button.getAttribute('title'), 'Hide All');
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point']);
  await page.click(activity + ' summary');
  await page.getByRole('button', {name: 'Show All', exact: true}).waitFor();
  await refresh(page);
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point', 'point']);
  assert.ok(Date.parse(await stamp(page)) > Date.parse(oldest));
  await page.click(activity + ' summary');
  await page.getByRole('button', {name: 'Hide All', exact: true}).waitFor();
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
  await page.getByRole('button', {name: 'Show All', exact: true}).waitFor();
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

test('Custom reveals the calendar below the sticky bar and polling preserves later scrolling', async t => {
  const graphs = Array.from({length: 20}, (_, i) => '  - name: Activity ' + i + '\n    metric: total\n');
  const fx = await launch(t, family, {graphsYAML: 'graphs:\n' + graphs.join('')});
  const page = await newPage(t, {viewport: {width: 1280, height: 640}});
  await page.clock.install();
  await page.goto(fx.origin + '/agents/default/?range=1h&refresh=off');
  await showGraphs(page);
  const scrollDown = () => page.evaluate(() => {
    scrollTo(0, 960);
    return scrollY;
  });
  assert.equal(await scrollDown(), 960);
  const before = fx.requests.length;
  await page.locator('#dashboard-range').click();
  await page.locator('#dashboard-range option[value=custom]').click();
  const bar = await page.locator('.dashboard-header').boundingBox();
  const editor = await page.locator('#absolute-range').boundingBox();
  assert.ok(editor && editor.y >= bar.y + bar.height && editor.y + editor.height <= 640,
    'calendar must be fully visible after choosing Custom, top = ' + editor?.y);
  assert.equal(fx.requests.length, before);
  assert.equal(new URL(page.url()).searchParams.get('range'), '1h');

  await page.selectOption('#refresh-cadence', '5s');
  assert.equal(await scrollDown(), 960);
  const banner = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/banner');
  await page.clock.fastForward(5000);
  await banner;
  await ready(page, graphs.length);
  assert.equal(await page.evaluate(() => scrollY), 960);
});

test('flat category bars open a full-width chart grid and resizing reuses loaded panels', async t => {
  const page = await open(t, view, {viewport: {width: 935, height: 860}});
  const summary = page.locator(activity + ' summary');
  await summary.press('Enter');
  await ready(page, 2);
  const row = await summary.evaluate(el => {
    const rect = el.getBoundingClientRect(), style = getComputedStyle(el);
    return [rect.x, rect.width, rect.height, style.backgroundColor, style.borderRadius];
  });
  assert.deepEqual(row, [0, 935, 33, 'rgb(243, 242, 239)', '0px']);
  for (const width of [935, 800, 750, 375, 1280]) {
    await page.setViewportSize({width, height: 860});
    const [left, right] = await page.locator(activity + ' .panel').evaluateAll(nodes => nodes.map(node => {
      const box = selector => node.querySelector(selector).getBoundingClientRect();
      return {card: node.getBoundingClientRect(), title: box('h2'), controls: box('.panel-controls'),
        plot: box('svg.chart'), radius: getComputedStyle(node).borderRadius};
    }));
    assert.equal(left.card.x, 0);
    assert.equal(right.card.right, width);
    assert.equal(left.radius, '0px');
    assert.equal(left.card.width, right.card.width);
    if (width > 750) {
      assert.equal(right.card.x - left.card.right, 1, 'thin vertical rule');
      assert.equal(left.plot.y, right.plot.y);
      assert.ok(left.title.right < left.controls.left && left.title.top < left.controls.bottom &&
        left.controls.top < left.title.bottom, 'titles and actions share a line');
    } else {
      assert.equal(right.card.y - left.card.bottom, 1, 'thin horizontal rule');
    }
    assert.ok(await summary.evaluate(el => el === document.activeElement));
  }
  assert.deepEqual(kinds(), ['dynamic', 'point', 'point']);
});

for (const width of [935, 320]) {
  test('legend keys and statistics retain their colors on hover, focus and isolation at ' + width, async t => {
    const page = await open(t, view, {viewport: {width, height: 900}});
    await page.click(activity + ' summary');
    await ready(page, 2);
    const panel = page.locator('[data-panel=Totals]');
    const toggle = panel.getByRole('button', {name: 'Totals legend', exact: true});
    const keys = toggle.locator('.legend-key:visible');
    const expected = [['total', 'rgb(62, 163, 28)'], ['balance', 'rgb(63, 114, 175)']];
    const colors = () => keys.evaluateAll(nodes => nodes.map(node =>
      [node.textContent, getComputedStyle(node, '::before').backgroundColor]));
    const background = row => row.evaluate(el => getComputedStyle(el).backgroundColor);
    const highlight = 'rgb(250, 248, 244)';
    assert.deepEqual(await colors(), expected);
    assert.equal(await toggle.locator('button, a, [tabindex]').count(), 0);
    await keys.first().hover();
    assert.equal(await background(toggle), highlight);
    assert.deepEqual(await colors(), expected);
    await page.mouse.move(0, 0);
    assert.notEqual(await background(toggle), highlight);
    await keys.last().click();
    assert.equal(await toggle.getAttribute('aria-expanded'), 'true');
    assert.deepEqual(await colors(), expected, 'the key opens statistics without isolating a series');
    await page.mouse.move(0, 0);
    await toggle.focus();
    assert.equal(await background(toggle), highlight);
    const row = panel.locator('.legend-chip').first();
    const action = row.locator('button');
    await page.keyboard.press('Tab');
    assert.ok(await action.evaluate(el => el === document.activeElement && getComputedStyle(el).outlineStyle !== 'none'));
    assert.equal(await background(row), highlight);
    assert.notEqual(await background(toggle), highlight);
    await page.keyboard.press('Tab');
    assert.notEqual(await background(row), highlight);
    await row.hover();
    assert.equal(await background(row), highlight);
    await page.mouse.move(0, 0);
    assert.notEqual(await background(row), highlight);
    assert.deepEqual(kinds(), ['dynamic', 'point', 'point']);
    await action.press('Enter');
    await panel.locator('button[data-series=balance][aria-pressed=false]').waitFor();
    assert.ok(await action.evaluate(el => el === document.activeElement));
    assert.deepEqual(await colors(), [expected[0]]);
    assert.deepEqual(kinds(), ['dynamic', 'point', 'point', 'point']);
  });
}

test('native keyboard and touch disclosure keeps focus visible, skips hidden charts and adapts to narrow screens', async t => {
  const page = await open(t, '/agents/default/?refresh=off', {hasTouch: true});
  const summary = page.locator(other + ' summary'), next = page.locator(activity + ' summary');
  assert.equal(await next.innerText(), 'Activity & <waits>');
  const row = await summary.boundingBox();
  assert.ok(row.height >= 40, 'larger target for touch');
  assert.equal((await next.boundingBox()).y - row.y - row.height, 0);
  await tabThroughHeader(page, ['export-html', 'toggle-categories', 'refresh-now']);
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
    const download = await page.locator('#export-html').boundingBox();
    assert.ok(download.x + download.width <= bulk.x && bulk.x + bulk.width <= refresh.x);
    assert.equal(download.width, bulk.width);
    assert.equal(download.y, bulk.y);
    assert.equal(refresh.width, bulk.width);
    assert.equal(refresh.y, bulk.y);
  }
});

const zoomStart = '2026-01-01T00:06:42.123456789Z', zoomEnd = '2026-01-01T00:49:17.987654321Z';
const shared = '&' + new URLSearchParams({'zoom.from': zoomStart, 'zoom.to': zoomEnd});
const ranges = page => page.locator('.panel-range').evaluateAll(nodes => nodes.map(n => n.value));
const plot = (page, name) => page.locator('[data-panel=' + name + '] svg.chart');
const axes = chart => chart.evaluate(svg => [svg.dataset.from, svg.dataset.to]);

async function selectWindow(page, name) {
  const before = await page.evaluate(() => history.length);
  await dragChart(page, plot(page, name), 0.12, 0.89);
  assert.equal(await page.evaluate(() => history.length), before + 1);
  const query = new URLSearchParams(await page.evaluate(() => location.search));
  const selected = [query.get('zoom.from'), query.get('zoom.to')];
  assert.deepEqual(await axes(plot(page, name)), selected);
  return selected;
}

test('dashboard zoom replaces one window across neighboring charts and restores all choices after reload and Back', async t => {
  const path = '/agents/default/?range=3h&p.Events.range=15m&p.Totals.from=' + from + '&p.Totals.to=' + to +
    '&p.Totals.series=balance&p.Totals.compact=1&refresh=off&keep=a%20b';
  const page = await open(t, path);
  await showGraphs(page);
  const base = page.url();
  await page.click('[data-panel=Totals] .legend-toggle');
  const firstWindow = await selectWindow(page, 'Totals');
  await ready(page, 3);
  for (const name of ['Events', 'Other']) assert.deepEqual(await axes(plot(page, name)), firstWindow);
  const firstURL = page.url();
  const next = await selectWindow(page, 'Events');
  assert.notDeepEqual(next, firstWindow);
  for (const name of ['Other', 'Totals']) assert.deepEqual(await axes(plot(page, name)), next);
  assert.ok(page.url().startsWith(base + '&'));
  assert.equal(await page.locator('[data-panel=Totals] .compact-toggle').getAttribute('aria-pressed'), 'true');
  assert.ok(await page.locator('[data-panel=Totals] .legend').isVisible());
  assert.equal(await plot(page, 'Totals').locator('.hit[data-series=total]').count(), 0);
  assert.equal(await page.locator('#dashboard-range').inputValue(), 'fixed');
  assert.equal(await page.locator('.panel-range:disabled').count(), 3);
  assert.deepEqual(await ranges(page), ['fixed', 'fixed', 'fixed']);
  assert.equal(await page.getByRole('button', {name: 'Reset dashboard zoom'}).count(), 4);
  const link = new URL(await page.locator('[data-panel=Events] .chart-open').getAttribute('href'), page.url());
  assert.equal(link.searchParams.get('p.Events.zoomBack'), 'range=15m');
  assert.equal(link.searchParams.has('zoom.from'), false);
  const standalone = await newPage(t);
  await standalone.goto(link.href);
  assert.deepEqual(await axes(plot(standalone, 'Events')), next);
  await standalone.click('.zoom-reset');
  assert.equal(await standalone.locator('.panel-range').inputValue(), '15m');
  assert.deepEqual(await axes(plot(page, 'Events')), next);
  await page.reload();
  assert.equal(await page.locator('details[open]').count(), 0);
  await showGraphs(page);
  assert.deepEqual(await axes(plot(page, 'Totals')), next);
  const before = await page.evaluate(() => history.length);
  await page.locator('[data-panel=Other] .zoom-reset').press('Enter');
  await ready(page, 3);
  assert.equal(await page.evaluate(() => history.length), before + 1);
  assert.equal(page.url(), base);
  assert.deepEqual(await ranges(page), ['inherit', 'fixed', '15m']);
  assert.equal(await page.locator('#dashboard-range').inputValue(), '3h');
  assert.equal(await page.locator('.panel-range:disabled').count(), 0);
  assert.deepEqual(await axes(plot(page, 'Totals')), [from, to]);
  assert.deepEqual(historyReads().slice(-3).map(r => Date.parse(r.to) - Date.parse(r.from)).sort((a, b) => a - b),
    [900000, 3600000, 10800000]);
  for (const expected of [next, firstWindow]) {
    await Promise.all([page.waitForEvent('load'), page.goBack()]);
    assert.equal(await page.locator('details[open]').count(), 0);
    await showGraphs(page);
    assert.deepEqual(await axes(plot(page, 'Other')), expected);
  }
  assert.equal(page.url(), firstURL);
  await page.locator('#dashboard-reset').press('Space');
  await ready(page, 3);
  assert.equal(page.url(), base);
  assert.deepEqual(await ranges(page), ['inherit', 'fixed', '15m']);
});

test('dashboard zoom defers closed panels, discards delayed old results and reuses only matching cached periods', async t => {
  const page = await open(t);
  const summary = page.locator(other + ' summary');
  await page.click(activity + ' summary');
  await ready(page, 2);
  const initial = await stamp(page);
  const firstWindow = await selectWindow(page, 'Totals');
  assert.deepEqual(await axes(plot(page, 'Events')), firstWindow);
  assert.equal(await stamp(page), initial);
  assert.deepEqual(kinds(), ['dynamic', 'point']);
  assert.equal(await page.locator('details[open]').count(), 1);
  const link = new URL(await page.locator('[data-panel=Other] .chart-open').getAttribute('href'), page.url());
  assert.deepEqual([link.searchParams.get('p.Other.from'), link.searchParams.get('p.Other.to')], firstWindow);
  assert.equal(link.searchParams.get('p.Other.zoomBack'), '');
  await summary.click();
  await ready(page, 3);
  assert.deepEqual(await axes(plot(page, 'Other')), firstWindow);
  const held = await hold(t, page, '/agents/default/panels/Other');
  await page.click('#refresh-now');
  await held.pending;
  await summary.click();
  await ready(page, 2);
  const count = historyReads().length;
  const next = await selectWindow(page, 'Events');
  assert.equal(historyReads().length, count);
  await page.click('#toggle-categories');
  await ready(page, 3);
  await held.release();
  assert.deepEqual(await axes(plot(page, 'Other')), next);
  assert.deepEqual(historyReads().slice(count).map(r => [r.from, r.to]), [next]);
  const result = await plot(page, 'Other').elementHandle();
  await summary.click();
  await summary.click();
  await ready(page, 3);
  assert.ok(await result.isVisible());
  assert.equal(historyReads().length, count + 1);
});

test('dashboard zoom supersedes the active and queued refresh on a neighboring chart', async t => {
  const page = await open(t);
  await showGraphs(page);
  const held = await hold(t, page, '/agents/default/panels/Events');
  const previous = await page.locator('[data-panel=Events] .panel-body').getAttribute('data-last-success');
  await page.click('#refresh-now');
  await held.pending;
  await page.click('#refresh-now');
  await page.waitForFunction(() => document.querySelectorAll('.htmx-request').length === 1);
  const count = historyReads().length;
  const selected = await selectWindow(page, 'Totals');
  await held.release();
  await ready(page, 3);
  assert.equal(historyReads().length, count, 'the obsolete queued refresh must not fetch the local zoom again');
  assert.deepEqual(await axes(plot(page, 'Events')), selected);
  assert.equal(await page.locator('[data-panel=Events] .panel-body').getAttribute('data-last-success'), previous);
  assert.equal(await page.locator('#refresh-now').getAttribute('aria-busy'), null);
});

test('dashboard zoom seeds the calendar from precise bounds and keeps overrides through rejected and accepted Apply', async t => {
  const page = await open(t, selected + shared + '&p.Other.range=1h', {timezoneId: 'Asia/Kolkata'});
  await showGraphs(page);
  const url = page.url(), count = historyReads().length, before = await page.evaluate(() => history.length);
  await page.selectOption('#dashboard-range', 'custom');
  assert.equal(await page.locator('#absolute-from').inputValue(), '2026-01-01T05:36:42');
  assert.equal(await page.locator('#absolute-to').inputValue(), '2026-01-01T06:19:17');
  await page.fill('#absolute-to', '');
  await page.click('#absolute-range button');
  assert.ok(await page.locator('#absolute-to[aria-invalid=true]').isVisible());
  assert.equal(page.url(), url);
  assert.equal(historyReads().length, count);
  assert.deepEqual(await axes(plot(page, 'Other')), [zoomStart, zoomEnd]);
  await page.fill('#absolute-to', '2026-01-01T06:15');
  await page.click('#absolute-range button');
  await ready(page, 3);
  assert.equal(await page.evaluate(() => history.length), before + 1);
  const params = new URL(page.url()).searchParams;
  assert.equal(params.has('zoom.from'), false);
  assert.equal(params.get('from'), zoomStart);
  assert.equal(params.get('to'), '2026-01-01T00:45:00Z');
  assert.deepEqual(await axes(plot(page, 'Totals')), [zoomStart, '2026-01-01T00:45:00Z']);
  assert.deepEqual(historyReads().slice(count).map(r => r.kind).sort(), ['dynamic', 'point', 'point'],
    'Apply refreshes inheriting charts even inside complete dynamic coverage');
  assert.deepEqual(await ranges(page), ['1h', 'inherit', 'inherit']);
  assert.ok(await page.locator('#dashboard-reset').isHidden());
  assert.ok(await page.locator('[data-panel=Other] .nodata').isVisible());
});

test('dashboard zoom keeps the open draft and its untouched fractional bound through a preset change', async t => {
  const page = await open(t, '/agents/default/?range=3h&refresh=off' + shared, {timezoneId: 'UTC'});
  await showGraphs(page);
  await page.selectOption('#dashboard-range', 'custom');
  await page.fill('#absolute-to', '2026-01-01T00:35:06');
  await page.selectOption('#dashboard-range', '1h');
  await ready(page, 3);
  assert.ok(await page.locator('#absolute-range').isHidden());
  assert.equal(new URL(page.url()).searchParams.get('range'), '1h');
  await page.selectOption('#dashboard-range', 'custom');
  assert.equal(await page.locator('#absolute-from').inputValue(), '2026-01-01T00:06:42');
  assert.equal(await page.locator('#absolute-to').inputValue(), '2026-01-01T00:35:06');
  await page.click('#absolute-range button');
  await ready(page, 3);
  const params = new URL(page.url()).searchParams;
  assert.deepEqual([params.get('from'), params.get('to')], [zoomStart, '2026-01-01T00:35:06Z']);
  assert.deepEqual(await axes(plot(page, 'Events')), [zoomStart, '2026-01-01T00:35:06Z']);
});

test('dashboard zoom restores the original fixed calendar on Reset and exits for the original preset', async t => {
  const page = await open(t, selected, {timezoneId: 'UTC'});
  await showGraphs(page);
  const first = await selectWindow(page, 'Events');
  assert.ok(await page.locator('#absolute-range').isVisible(), 'an open calendar stays in place during zoom');
  assert.deepEqual(await page.locator('#absolute-range input').evaluateAll(inputs => inputs.map(input => input.valueAsNumber)),
    first.map(time => Math.floor(Date.parse(time) / 1000) * 1000));
  await page.selectOption('#dashboard-range', 'custom');
  await page.fill('#absolute-from', '');
  const second = await selectWindow(page, 'Totals');
  assert.notDeepEqual(first, second);
  assert.ok(await page.locator('#absolute-range').isVisible());
  await page.selectOption('#dashboard-range', 'custom');
  assert.ok(await page.locator('#absolute-from').inputValue());
  await page.click('#dashboard-reset');
  await ready(page, 3);
  assert.ok(await page.locator('#absolute-range').isVisible());
  assert.equal(await page.locator('#absolute-from').inputValue(), '2026-01-01T00:00');
  assert.equal(await page.locator('#absolute-to').inputValue(), '2026-01-01T01:00');
  await page.goto(fixture.origin + '/agents/default/?range=3h&p.Events.range=15m&refresh=off' + shared);
  await showGraphs(page);
  assert.ok(await page.locator('#absolute-range').isHidden());
  await page.selectOption('#dashboard-range', '3h');
  await ready(page, 3);
  assert.equal(new URL(page.url()).searchParams.has('zoom.to'), false);
  assert.deepEqual(await ranges(page), ['inherit', 'inherit', '15m']);
  assert.equal(await page.locator('.panel-range:disabled').count(), 0);
  assert.ok(await page.locator('#absolute-range').isHidden());
  await page.selectOption('#dashboard-range', 'custom');
  assert.equal(await page.locator('#absolute-from').inputValue(), '', 'a hidden calendar keeps its pre-zoom draft');
  assert.equal(await page.locator('#absolute-to').inputValue(), '');
});

test('dashboard zoom Reset reopens an unapplied calendar draft over a rolling range after nested drags', async t => {
  const page = await open(t, '/agents/default/?range=3h&refresh=5s&p.Totals.from=' + from + '&p.Totals.to=' + to,
    {timezoneId: 'UTC'});
  await page.selectOption('#dashboard-range', 'custom');
  await page.fill('#absolute-from', '2026-01-01T00:05:06');
  await page.fill('#absolute-to', '2026-01-01T00:45:07');
  const original = page.url();
  await page.click(activity + ' summary');
  await ready(page, 2);
  await selectWindow(page, 'Totals');
  await ready(page, 2);
  await selectWindow(page, 'Events');
  const count = historyReads().length;
  await page.click('#dashboard-reset');
  await ready(page, 2);
  assert.equal(page.url(), original);
  assert.equal(await page.locator('#refresh-cadence').inputValue(), 'off');
  const rolling = historyReads().slice(count).find(r => r.kind === 'dynamic');
  assert.equal(Date.parse(rolling.to) - Date.parse(rolling.from), 10800000);
  assert.equal(await page.locator('#dashboard-range').inputValue(), 'custom');
  assert.ok(await page.locator('#absolute-range').isVisible());
  assert.equal(await page.locator('#absolute-from').inputValue(), '2026-01-01T00:05:06');
  assert.equal(await page.locator('#absolute-to').inputValue(), '2026-01-01T00:45:07');

  await selectWindow(page, 'Totals');
  await page.reload();
  await page.click('#dashboard-reset');
  assert.equal(await page.locator('#dashboard-range').inputValue(), '3h');
  assert.ok(await page.locator('#absolute-range').isHidden());
});

test('dashboard zoom retains scheduled refresh and accessible Reset at narrow widths', async t => {
  const page = await newPage(t);
  await page.clock.install();
  await page.goto(fixture.origin + selected.replace('off', '5s'));
  await page.click(activity + ' summary');
  await ready(page, 2);
  const selectedBounds = await selectWindow(page, 'Events');
  assert.equal(await page.locator('#refresh-cadence').inputValue(), '5s');
  const banner = page.waitForResponse(r => new URL(r.url()).pathname === '/agents/default/banner');
  await page.clock.fastForward(5000);
  await banner;
  await ready(page, 2);
  assert.deepEqual(historyReads().slice(2).map(r => [r.from, r.to]), [selectedBounds, selectedBounds]);
  for (const width of [900, 560, 390, 320]) {
    await page.setViewportSize({width, height: 800});
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth), width);
    for (const id of ['dashboard-range', 'toggle-categories', 'dashboard-reset', 'refresh-cadence', 'export-html', 'refresh-now']) {
      const rect = await page.locator('#' + id).boundingBox();
      assert.ok(rect && rect.x >= 0 && rect.x + rect.width <= width, id + ' at ' + width);
    }
  }
  await page.selectOption('#dashboard-range', 'custom');
  assert.equal(await page.locator('#refresh-cadence').inputValue(), 'off');
  await page.locator('#dashboard-reset').press('Enter');
  await ready(page, 2);
  assert.deepEqual(await axes(plot(page, 'Events')), [from, to]);
});

test('dashboard zoom cannot be revived by dropping a malformed duplicate or refreshing a standalone tab', async t => {
  const page = await open(t, selected + shared + '&zoom%2Efrom=%zz');
  await page.click(activity + ' summary');
  await ready(page, 2);
  assert.equal(await page.locator('.panel-range:disabled').count(), 0);
  assert.deepEqual(await axes(plot(page, 'Totals')), [from, to]);
  await page.goto(fixture.origin + selected.replace('/?', '/chart?panel=Totals&') + shared);
  assert.deepEqual(await axes(plot(page, 'Totals')), [from, to]);
  await refresh(page);
  assert.deepEqual(await axes(plot(page, 'Totals')), [from, to]);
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
