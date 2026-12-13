const assert = require('node:assert/strict');
const {after, before, beforeEach, test: nodeTest} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs} = require('./dashboard_fixture.cjs');
const {family, first, second, from, to, times, view, sample, snapshot, launch} = require('./dynamic_fixture.cjs');

const field = 'p.Wait activity.dynamic_series';
const prefix = 'p.Wait activity.';
const raw = 'keep=a%20b&keep=%2f&bare&p.Total.compact=1';
const token = value => Buffer.from(value).toString('base64url');
const filter = (mode, names, owner = family) => [mode, token(owner), names.map(token).join(',')].join('.');
let browser, fixture;

before(async t => {
  fixture = await launch(t, family, {columns: true});
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => { await browser?.close(); });
beforeEach(() => fixture.reset());

const panel = page => page.locator('.panel[data-panel="Wait activity"][data-family]');
const body = page => panel(page).locator('.panel-body');
const chart = page => body(page).locator('svg.chart');
const chip = (page, name) => body(page).locator(`button[data-series=${JSON.stringify(name)}]`);
const link = page => panel(page).locator('.chart-open');
const params = page => new URL(page.url()).searchParams;
const format = time => time.replace('.000Z', 'Z');
const bounds = page => [params(page).get(prefix + 'from'), params(page).get(prefix + 'to')];
const dynamicRequests = () => fixture.requests.filter(request => request.kind === 'dynamic');
const urlField = (key, value) => new URLSearchParams([[key, value]]).toString();
const selected = page => body(page).locator('button[aria-pressed=true]').evaluateAll(nodes => nodes.map(node => node.dataset.series));
const test = (name, run) => nodeTest(name, {timeout: 15000}, run);

async function open(t, address = view, options = {}, engine = fixture) {
  const context = await browser.newContext({timezoneId: 'Europe/Moscow', viewport: {width: 1280, height: 920}, ...options});
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  t.after(async () => {
    await context.close();
    assert.deepEqual(errors, [], 'uncaught browser errors');
  });
  const page = await context.newPage();
  page.setDefaultTimeout(5000);
  await page.goto(engine.origin + address);
  if (address.startsWith('/agents/default/?') && options.javaScriptEnabled !== false) await showGraphs(page);
  return page;
}

function nextPanel(page, focused = false) {
  return page.waitForResponse(response => {
    const url = new URL(response.url());
    return response.request().headers()['hx-request'] === 'true' && url.pathname === (focused ? '/agents/default/chart' : '/agents/default/panels/Wait%20activity');
  }, {timeout: 5000});
}

async function fetchPanel(page, action) {
  const reply = nextPanel(page, new URL(page.url()).pathname === '/agents/default/chart');
  await action();
  assert.ok((await reply).ok());
  await page.waitForFunction(() => !document.querySelector('.panel[data-family] .htmx-request'));
}

async function followHistory(page, direction) {
  const response = page.waitForResponse(reply => reply.request().isNavigationRequest(), {timeout: 5000});
  const loaded = page.waitForEvent('load', {timeout: 5000});
  await page[direction]();
  await response;
  await loaded;
  await showGraphs(page);
}

function completed(promise, description) {
  return Promise.race([promise, delay(5000, undefined, {ref: false}).then(() => {
    throw new Error('Timed out waiting for ' + description);
  })]);
}

function refresh(page) {
  return page.getByRole('button', {name: 'Refresh', exact: true}).click();
}

async function drag(page, start, end, target = chart(page)) {
  await target.scrollIntoViewIfNeeded();
  const locations = await target.evaluate((svg, fractions) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const surface = (window.YamaChartLayout?.surface(svg) ?? svg).getScreenCTM();
    return fractions.map(fraction => new DOMPoint(Number(plotLeft) + (Number(plotRight) - Number(plotLeft)) * fraction,
      (Number(plotTop) + Number(plotBottom)) / 2).matrixTransform(surface).toJSON());
  }, [start, end]);
  await page.mouse.move(locations[0].x, locations[0].y);
  await page.mouse.down();
  await page.mouse.move(locations[1].x, locations[1].y, {steps: 4});
  await page.mouse.up();
}

const observations = page => chart(page).locator('.hit').evaluateAll(nodes => nodes.map(({dataset}) =>
  [dataset.time.replace('.000Z', 'Z'), dataset.series, Number(dataset.value)]).sort());

const expectedObservations = rows => rows.flatMap(({timestamp, observations}) => observations.map(({key, value}) =>
  [format(timestamp), key, value])).sort();

const headers = ['Series', 'Current', 'Min', 'Max', 'Mean'];
const divider = page => panel(page).locator('.legend-toggle');

test('dashboard entries stay collapsed while scripts load and remain readable without scripting', async t => {
  const page = await browser.newPage();
  t.after(() => page.close());
  let release;
  const ready = new Promise(resolve => { release = resolve; });
  await page.route('**/static/app.js*', async route => {
    await ready;
    await route.continue();
  });
  try {
    await page.goto(fixture.origin + view, {waitUntil: 'commit'});
    await page.waitForFunction(() => document.readyState === 'interactive' && document.querySelector('.category'));
    assert.equal(await page.locator('.category[open], .legend-chip').count(), 0);
    assert.ok(fixture.requests.every(request => request.kind === 'discover'));
  } finally {
    release();
  }
  await page.waitForLoadState();
  // Measure each first fragment before the dashboard installs its legend divider.
  await page.evaluate(() => {
    document.addEventListener('htmx:afterSwap', event => {
      const panel = event.detail.target.closest('.panel');
      panel.dataset.initialHeight = panel.offsetHeight;
      panel.dataset.visibleEntries = panel.querySelector('.legend-chip').offsetHeight;
    }, true);
  });
  await showGraphs(page);
  for (const graph of await page.locator('.panel').all()) {
    assert.equal(await graph.getAttribute('data-visible-entries'), '0');
    assert.ok(await graph.locator('.legend-toggle').isVisible());
    assert.equal(await graph.evaluate(node => node.offsetHeight), Number(await graph.getAttribute('data-initial-height')),
      'the controls replace reserved space without moving later panels');
  }
  assert.equal(await page.locator('.legend-chip:visible').count(), 0);

  const fallback = await open(t, view, {javaScriptEnabled: false});
  await fallback.locator('details.category > summary').click();
  for (const [name, count, summary] of [
    ['Wait activity', 3, /CPU.*min 0.*max 2.*mean 1.00/],
    ['Total', 1, /total.*current 0.*min 0.*max 10.*mean 3.80/],
  ]) {
    const popup = fallback.waitForEvent('popup');
    await fallback.getByRole('link', {name: 'Open chart ' + name + ' in a new tab'}).click();
    const standalone = await popup;
    await standalone.waitForLoadState();
    assert.equal(await standalone.locator('.legend-chip:visible').count(), count);
    assert.match(await standalone.locator('.legend').innerText(), summary);
    await standalone.close();
  }
});

async function checkTable(graph) {
  const heading = graph.locator('.legend-head > span');
  assert.deepEqual(await heading.allTextContents(), headers);
  assert.ok(await heading.first().isVisible());
  assert.ok(await graph.locator('.legend').evaluate(legend => {
    const columns = Array.from(legend.querySelector('.legend-head').children, cell => cell.getBoundingClientRect().right);
    return Array.from(legend.querySelectorAll('.legend-chip')).every(chip => {
      const cells = (chip.querySelector('button') || chip).children;
      return cells.length === 5 && Array.from(cells).every((cell, index) =>
        Math.abs(cell.getBoundingClientRect().right - columns[index]) < 1 &&
        (index < 2 || cell.getBoundingClientRect().left - columns[index - 1] >= 3) &&
        (!index || getComputedStyle(cell).textAlign === 'right') && cell.scrollWidth <= cell.clientWidth + 1);
    });
  }), 'five aligned cells per row with readable, right-aligned statistics');
}

test('dashboard dividers disclose each legend independently without changing the view', async t => {
  const engine = await launch(t, family, {graphsYAML: `graphs:
  - name: Wait activity
    family: wait_activity
  - name: Total
    metric: total
  - name: Totals
    metric: [total, balance]
  - name: Absent
    family: absent
`});
  const page = await open(t, view, {hasTouch: true}, engine);
  const single = page.locator('[data-panel="Total"]'), multi = page.locator('[data-panel="Totals"]');
  const toggle = name => page.getByRole('button', {name: name + ' legend', exact: true});
  const expanded = () => page.locator('.panel:has(.legend:visible)').evaluateAll(nodes => nodes.map(n => n.dataset.panel));
  assert.equal(await page.locator('.legend').count(), 3);
  assert.deepEqual(await expanded(), [], 'all dashboard legends start collapsed');
  assert.equal(await page.locator('[data-panel="Absent"] .legend-toggle').count(), 0);
  for (const name of ['Wait activity', 'Total', 'Totals']) {
    const control = toggle(name);
    assert.equal(await control.getAttribute('aria-expanded'), 'false');
    assert.equal(await control.innerText(), '');
    assert.ok(await control.evaluate(button =>
      document.getElementById(button.getAttribute('aria-controls')) === button.closest('.panel').querySelector('.legend') &&
      button.offsetWidth === button.closest('.panel-body').offsetWidth));
  }
  const state = () => page.evaluate(() => [location.href, history.length, ...Array.from(document.querySelectorAll('.chart-open'), a => a.href)]);
  const before = await state(), plots = await observations(page), requests = [];
  page.on('request', request => requests.push(request.url()));
  const dynamic = toggle('Wait activity');
  const chevron = () => dynamic.locator('span').evaluate(arrow => {
    const box = arrow.getBoundingClientRect(), divider = arrow.parentElement.getBoundingClientRect();
    const style = getComputedStyle(arrow);
    if (!box.width || !box.height || !parseFloat(style.borderBottomWidth) || !parseFloat(style.borderRightWidth) ||
        Math.abs(box.left + box.width / 2 - divider.left - divider.width / 2) > 1) return null;
    // The two painted borders meet at the bottom right before rotation.
    const tip = new DOMPoint(1, 1).matrixTransform(new DOMMatrix(style.transform));
    if (Math.abs(tip.x) > 0.01) return null;
    return tip.y > 0 ? 'down' : 'up';
  });
  assert.equal(await chevron(), 'down');
  await dynamic.press('Enter');
  assert.equal(await dynamic.getAttribute('aria-expanded'), 'true');
  assert.equal(await chevron(), 'up');
  await checkTable(panel(page));
  assert.deepEqual(await chip(page, 'Lock').locator('> *').allTextContents(), ['Lock', '—', '4', '8', '6.00']);
  assert.equal(await chip(page, 'CPU').locator('.legend-current').innerText(), '0');
  assert.equal(await panel(page).getByRole('button', {name: /CPU.*Current 0.*Min 0.*Max 2.*Mean 1.00/i}).count(), 1);
  await toggle('Total').click({position: {x: 4, y: 10}});
  await checkTable(single);
  assert.deepEqual(await single.locator('.legend-chip > *').allTextContents(), ['total', '0', '0', '10', '3.80']);
  assert.deepEqual(await expanded(), ['Wait activity', 'Total']);
  await dynamic.press('Space');
  assert.equal(await chevron(), 'down');
  await chip(page, 'CPU').focus();
  assert.ok(await dynamic.evaluate(button => document.activeElement === button), 'hidden rows cannot receive focus');
  assert.deepEqual(await expanded(), ['Total']);
  await toggle('Totals').tap();
  await checkTable(multi);
  assert.deepEqual(await multi.locator('button[data-series="balance"] > *').allTextContents(), ['balance', '-1.25', '-2', '-1.25', '-1.63']);
  assert.deepEqual(await state(), before);
  assert.deepEqual(await observations(page), plots);
  assert.deepEqual(requests, []);
  await page.reload();
  await showGraphs(page);
  assert.equal(await page.locator('.legend').count(), 3);
  assert.deepEqual(await expanded(), []);
});

test('the standalone table stays open and preserves long names and precision at phone width', async t => {
  const name = '<span>' + 'long_name_'.repeat(10);
  fixture.useSnapshots([snapshot(times[0], [[name, 12345678.12345678]])]);
  const page = await open(t, '/agents/default/chart?panel=Wait+activity&' + view.slice(view.indexOf('?') + 1), {viewport: {width: 320, height: 800}});
  const check = async () => {
    assert.equal(await page.locator('.legend-toggle').count(), 0);
    await checkTable(panel(page));
    assert.equal(await panel(page).locator('.legend-name').innerText(), name);
    assert.equal(await panel(page).locator('.legend-current').innerText(), '12345678.12345678');
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  };
  await check();
  await fetchPanel(page, () => refresh(page));
  await check();
});

test('without columns, the standard charts round mean values in both renderers', async t => {
  const engine = await launch(t);
  engine.useSnapshots([1, 1, 2].map((value, index) => snapshot(times[index], [['CPU', value]])));
  const page = await open(t, view, {}, engine);
  const named = page.locator('[data-panel="Total"]');
  await divider(page).click();
  await named.locator('.legend-toggle').click();
  const checkMeans = async () => {
    await checkTable(named);
    await checkTable(panel(page));
    assert.equal(await chip(page, 'CPU').locator('.legend-mean').innerText(), '1.33');
    assert.equal(await named.locator('.legend-mean').innerText(), '1.33');
    assert.ok(await chart(page).locator('path.stack-layer').count(), 'a dynamic chart defaults to areas');
    assert.equal(await named.locator('svg.chart path.line').count(), 1);
    assert.equal(await page.locator('svg .chart-column').count(), 0);
  };
  await checkMeans();
  const requests = engine.requests.length;
  await drag(page, 0.08, 0.65);
  await drag(page, 0.08, 0.65, named.locator('svg.chart'));
  await checkMeans();
  assert.equal(engine.requests.length, requests, 'local zoom uses the original samples');
});

test('named columns share a timestamp without summing independently sampled series', async t => {
  const engine = await launch(t, family, {namedColumns: true});
  const page = await open(t, view, {}, engine);
  const named = current => current.locator('[data-panel="Total"]');
  const plot = current => named(current).locator('svg.chart');
  const at = (current, index) => plot(current).locator(`.chart-column[data-time="${format(times[index])}"] .metric-bar`);
  await named(page).locator('.legend-toggle').click();
  const checkColumns = async current => {
    await checkTable(named(current));
    assert.deepEqual(await at(current, 0).evaluateAll(bars => bars.map(bar => bar.dataset.series)), ['total', 'balance']);
    assert.deepEqual(await at(current, 1).evaluateAll(bars => bars.map(bar => bar.dataset.series)), ['total']);
    const geometry = await at(current, 0).evaluateAll(bars => bars.map(bar =>
      [bar.x.baseVal.value, bar.width.baseVal.value, bar.y.baseVal.value, bar.height.baseVal.value]));
    const [[x, w, top, h], [otherX, , below]] = geometry;
    assert.ok(Math.abs(x + w - otherX) <= 0.02, 'columns are side by side');
    assert.ok(Math.abs(top + h - below) <= 0.02, 'negative and positive readings share a zero baseline');
    await plot(current).locator(`.hit[data-time="${format(times[0])}"][data-series="balance"]`).hover();
    assert.deepEqual(await named(current).locator('.chart-tooltip .reading-row').allTextContents(), ['total · 10.00', 'balance · -2.00']);
    assert.ok(await plot(current).locator('.chart-column[data-inspected]').count());
    assert.deepEqual(await named(current).locator('button[data-series="balance"] > *').allTextContents(),
      ['balance', '-1.25', '-2', '-1.25', '-1.63']);
  };
  await checkColumns(page);
  assert.ok(await chart(page).locator('path.stack-layer').count(), 'the other panel retains its default');
  const requests = engine.requests.length;
  await drag(page, 0.08, 0.92, plot(page));
  await checkColumns(page);
  assert.equal(engine.requests.length, requests);

  const opened = page.context().waitForEvent('page');
  await named(page).locator('.chart-open').click();
  const focused = await opened;
  await focused.waitForLoadState();
  await checkColumns(focused);
  const refreshed = nextPanel(focused, true);
  await refresh(focused);
  assert.ok((await refreshed).ok());
  await checkColumns(focused);
});

test('named multi columns keep one stack through zoom, refresh and focus', async t => {
  const engine = await launch(t, family, {namedStack: true});
  engine.useSnapshots([sample[0], snapshot(times[1], [['CPU', 2], ['IO', 0]]), ...sample.slice(2)]);
  const page = await open(t, view, {}, engine);
  const graph = current => current.locator('[data-panel="Wait Event Types"]');
  const plot = current => graph(current).locator('svg.chart');
  const check = async current => {
    const columns = plot(current).locator('.stack-column');
    assert.deepEqual(await columns.evaluateAll(groups => groups.map(group => group.dataset.time)),
      [times[0], times[1], times[2], times[4]].map(format));
    const axes = await columns.first().locator('.stack-bar').evaluateAll(bars => bars.map(bar => ({
      name: bar.dataset.series, color: bar.getAttribute('fill'),
      x: bar.x.baseVal.value, width: bar.width.baseVal.value,
      y: bar.y.baseVal.value, height: bar.height.baseVal.value,
    })));
    assert.deepEqual(axes.map(bar => [bar.name, bar.color]),
      [['we.CPU', '#3EA31C'], ['we.IO', '#264CC7'], ['we.Lock', '#F72107']]);
    for (let i = 1; i < axes.length; i++) {
      assert.equal(axes[i].x, axes[0].x);
      assert.equal(axes[i].width, axes[0].width);
      assert.ok(Math.abs(axes[i - 1].y - axes[i].y - axes[i].height) < 0.02);
    }
    assert.equal(await columns.nth(1).locator('[data-series="we.Lock"]').count(), 0);
    assert.equal(await columns.nth(1).locator('[data-series="we.IO"]').count(), 0);
    assert.equal(await columns.last().locator('rect, circle, line').count(), 0);
    assert.equal(await plot(current).locator('.stack-zero').count(), 0);
    const zero = plot(current).locator(`.hit[data-time="${format(times[4])}"][data-series="we.CPU"]`);
    await zero.hover();
    assert.equal(await graph(current).locator('.chart-tooltip .reading').innerText(), 'CPU · 0.00');
    assert.equal(await zero.getAttribute('aria-label'), `CPU ${format(times[4])} 0.00`);
    await plot(current).locator(`.hit[data-time="${format(times[0])}"][data-series="we.Lock"]`).hover();
    assert.deepEqual(await graph(current).locator('.chart-tooltip .reading-row').allTextContents(),
      ['CPU · 1.00', 'IO · 1.00', 'Lock · 8.00']);
    for (const [name, ...row] of [
      ['we.CPU', 'CPU', '0', '0', '2', '1.00'],
      ['we.IO', 'IO', '1', '0', '1', '0.67'],
      ['we.Lock', 'Lock', '4', '4', '8', '6.00'],
    ]) {
      const button = graph(current).locator(`button[data-series="${name}"]`);
      assert.deepEqual(await button.locator('> *').allTextContents(), row);
      assert.ok((await button.getAttribute('aria-label')).startsWith(row[0] + ', Current '));
    }
  };
  await check(page);
  const requests = engine.requests.length;
  await drag(page, 0.08, 0.92, plot(page));
  await check(page);
  assert.equal(engine.requests.length, requests, 'complete named stacks zoom locally');

  const opened = page.context().waitForEvent('page');
  await graph(page).locator('.chart-open').click();
  const focused = await opened;
  await focused.waitForLoadState();
  await check(focused);
  const refreshed = nextPanel(focused, true);
  await refresh(focused);
  assert.ok((await refreshed).ok());
  await check(focused);

  await focused.route(url => url.pathname === '/agents/default/chart', async route => {
    const response = await route.fetch();
    const body = (await response.text()).replace('"stackColumns":true', '"stackColumns":false');
    await route.fulfill({response, body});
  }, {times: 1});
  await focused.reload();
  const fallback = nextPanel(focused, true);
  await drag(focused, 0.08, 0.92, plot(focused));
  assert.ok((await fallback).ok());
  await check(focused);

  await graph(page).locator('.legend-toggle').click();
  await graph(page).locator('button[data-series="we.CPU"]').press('Enter');
  const selection = 'p.Wait Event Types.series';
  assert.deepEqual(params(page).getAll(selection), ['we.CPU']);
  const selectedPage = page.context().waitForEvent('page');
  await graph(page).locator('.chart-open').click();
  const isolated = await selectedPage;
  await isolated.waitForLoadState();
  const checkIsolation = async () => {
    assert.deepEqual(params(isolated).getAll(selection), ['we.CPU']);
    const legend = graph(isolated).locator('.legend-chip');
    assert.deepEqual(await legend.locator('.legend-name').allTextContents(), ['CPU', 'IO', 'Lock']);
    const active = legend.locator('button[aria-pressed=true]');
    assert.equal(await active.getAttribute('data-series'), 'we.CPU');
    assert.equal(await plot(isolated).locator('.hit:not([data-series="we.CPU"])').count(), 0);
  };
  await checkIsolation();
  const refreshedSelection = nextPanel(isolated, true);
  await refresh(isolated);
  assert.deepEqual(new URL((await refreshedSelection).url()).searchParams.getAll(selection), ['we.CPU']);
  await checkIsolation();
});

test('opted-in stacked columns rank the visible categories independently at each timestamp', async t => {
  const rows = [
    snapshot(times[0], [['CPU', 3], ['IO', 5], ['Lock', 10]]),
    snapshot(times[1], [['CPU', 11], ['IO', 3], ['Lock', 4]]),
    snapshot(times[2], [['CPU', 5], ['IO', 5], ['Lock', 5]]),
    ...sample.slice(3),
  ];
  fixture.useSnapshots(rows);
  const page = await open(t);
  const columns = viewPage => chart(viewPage).locator('.stack-column').evaluateAll(groups =>
    groups.map(group => [group.dataset.time, Array.from(group.querySelectorAll('.stack-bar'), bar => bar.dataset.series)]));
  const checkLockReading = async viewPage => {
    const bar = chart(viewPage).locator(`.stack-column[data-time="${format(times[0])}"] .stack-bar[data-series=Lock]`);
    const point = await bar.evaluate(rect => new DOMPoint(
      rect.x.baseVal.value + rect.width.baseVal.value / 2,
      rect.y.baseVal.value + rect.height.baseVal.value * 0.1,
    ).matrixTransform(rect.getScreenCTM()).toJSON());
    await viewPage.mouse.move(point.x, point.y);
    assert.equal(await panel(viewPage).locator('.chart-tooltip .reading-row[data-hovered]').innerText(), 'Lock · 10');
    assert.deepEqual(await panel(viewPage).locator('.chart-tooltip .reading-row').allTextContents(),
      ['CPU · 3', 'IO · 5', 'Lock · 10']);
  };
  const expected = [
    [format(times[0]), ['Lock', 'IO', 'CPU']],
    [format(times[1]), ['CPU', 'Lock', 'IO']],
    [format(times[2]), ['CPU', 'IO', 'Lock']],
    [format(times[4]), []],
  ];
  assert.deepEqual(await columns(page), expected);
  assert.deepEqual(await observations(page), expectedObservations(rows));
  assert.equal(await chart(page).locator('.stack-zero').count(), 0);
  await checkLockReading(page);
  const requests = dynamicRequests().length;
  await drag(page, 0.08, 0.92);
  assert.deepEqual(await columns(page), expected);
  assert.equal(await chart(page).locator('.stack-zero').count(), 0);
  assert.equal(dynamicRequests().length, requests);
  await checkLockReading(page);

  const opened = page.context().waitForEvent('page');
  await link(page).click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.deepEqual(await columns(focused), expected);
});

test('dynamic hover highlights all selected readings from one actual sample', async t => {
  const page = await open(t);
  const tip = panel(page).locator('.chart-tooltip');
  const hover = (index, series) => chart(page)
    .locator(`.hit[data-time="${format(times[index])}"][data-series="${series}"]`).hover();
  const readings = () => tip.locator('.reading-row').allTextContents();
  const highlighted = () => panel(page).locator('.legend-chip[data-inspected]')
    .evaluateAll(chips => chips.map(chip => chip.dataset.series));

  await hover(0, 'Lock');
  assert.deepEqual(await readings(), ['CPU · 1', 'IO · 1', 'Lock · 8']);
  assert.deepEqual(await highlighted(), ['CPU', 'IO', 'Lock']);
  assert.equal(await chart(page).locator('.stack-column[data-inspected]').getAttribute('data-time'), format(times[0]));
  fixture.useSnapshots([snapshot(times[0], [['CPU', 1], ['IO', 2], ['Lock', 8]]), ...sample.slice(1)]);
  await fetchPanel(page, () => page.locator('#refresh-now').evaluate(button => button.click()));
  assert.deepEqual(await readings(), ['CPU · 1', 'IO · 2', 'Lock · 8']);
  assert.deepEqual(await highlighted(), ['CPU', 'IO', 'Lock']);
  await divider(page).click();
  await chip(page, 'IO').click({modifiers: ['Control']});
  await hover(0, 'Lock');
  assert.deepEqual(await readings(), ['CPU · 1', 'Lock · 8']);
  assert.deepEqual(await highlighted(), ['CPU', 'Lock']);

  await chip(page, 'CPU').click();
  await hover(0, 'CPU');
  assert.equal(await tip.locator('.reading').innerText(), 'CPU · 1');
  assert.deepEqual(await highlighted(), ['CPU']);
  await chip(page, 'CPU').click();
  await hover(1, 'IO');
  assert.deepEqual(await readings(), ['CPU · 2', 'IO · 1']);
  assert.deepEqual(await highlighted(), ['CPU', 'IO']);

  const empty = await chart(page).evaluate((svg, [before, after]) => {
    const x = stamp => Number(svg.querySelector(`.hit[data-time="${stamp}"]`).dataset.x);
    const y = (Number(svg.dataset.plotTop) + Number(svg.dataset.plotBottom)) / 2;
    return new DOMPoint((x(before) + x(after)) / 2, y).matrixTransform(svg.getScreenCTM()).toJSON();
  }, [format(times[2]), format(times[4])]);
  await page.mouse.move(empty.x, empty.y);
  assert.equal(await tip.isVisible(), false);
  assert.deepEqual(await highlighted(), []);

  await hover(4, 'CPU');
  assert.equal(await tip.locator('.reading').innerText(), 'CPU · 0');
  assert.deepEqual(await highlighted(), ['CPU']);
  assert.equal(await chart(page).locator('.stack-column[data-inspected] :is(rect, circle, line)').count(), 0);
});

test('a scrollable shared tooltip can be reached from the chart', async t => {
  const categories = Array.from({length: 60}, (_, i) => [`Series ${String(i).padStart(2, '0')}`, 1]);
  fixture.useSnapshots([snapshot(times[0], categories)]);
  const page = await open(t, view, {viewport: {width: 640, height: 620}});
  const hit = chart(page).locator('.hit[data-series="Series 00"]');
  await hit.hover();
  const tooltip = panel(page).locator('.chart-tooltip[data-scrollable]');
  const list = tooltip.locator('.reading');
  const box = await list.boundingBox();
  assert.ok(box, 'the long tooltip exposes a scrollable reading list');
  const anchor = await hit.boundingBox();
  const x = box.x + box.width / 2;
  const y = Math.max(box.y + 4, Math.min(anchor.y + anchor.height / 2, box.y + box.height - 4));
  await page.mouse.move(x, y, {steps: 30});
  assert.ok(await page.evaluate(([x, y]) => Boolean(document.elementFromPoint(x, y)?.closest('.chart-tooltip .reading')),
    [x, y]), 'the pointer can reach the reading list without chasing it');
  await page.mouse.wheel(0, 300);
  await page.waitForFunction(() => document.querySelector('.chart-tooltip[data-scrollable] .reading')?.scrollTop > 0);
  assert.equal(await list.locator('.reading-row').count(), categories.length);
  assert.equal(await tooltip.locator('time').getAttribute('datetime'), format(times[0]));
});

test('a disappearing lower layer leaves a solid stack and an empty snapshot leaves a gap', async t => {
  const engine = await launch(t, family, {columns: false});
  const rows = [
    snapshot(times[0], [['CPU', 6], ['Lock', 4]]),
    snapshot(times[1], [['Lock', 10]]),
    snapshot(times[2], [['CPU', 6], ['Lock', 4]]),
    ...sample.slice(3),
  ];
  engine.useSnapshots(rows);
  const page = await open(t, view, {}, engine);
  const localRequests = () => engine.requests.filter(request => request.kind === 'dynamic').length;
  const stamps = times.map(format);
  const painted = () => chart(page).evaluate((svg, times) => {
    const x = time => Number(svg.querySelector(`.hit[data-time="${time}"]`).dataset.x);
    const lerp = (left, right, fraction) => left + (right - left) * fraction;
    const [first, second, third, , last] = times;
    const [zero, tick] = svg.querySelectorAll('.label-y');
    const baseline = Number(zero.getAttribute('y')) - 4;
    const scale = (baseline - (Number(tick.getAttribute('y')) - 4)) / Number(tick.dataset.value);
    const layers = Array.from(svg.querySelectorAll('.stack-layer'));
    const at = (x, value) => layers.filter(layer => layer.isPointInFill(new DOMPoint(x, baseline - value * scale)))
      .map(layer => layer.dataset.series);
    return {
      beforeHistory: at(lerp(Number(svg.dataset.plotLeft), x(first), 0.5), 2),
      beforeDrop: at(lerp(x(first), x(second), 0.25), 2),
      afterDrop: at(lerp(x(first), x(second), 0.75), 2),
      atAbsentSample: at(x(second), 2),
      afterReturn: at(lerp(x(second), x(third), 0.75), 2),
      atEmptySample: at(lerp(x(third), x(last), 0.5), 2),
    };
  }, stamps);
  const expected = {beforeHistory: [], beforeDrop: ['CPU'], afterDrop: ['Lock'], atAbsentSample: ['Lock'],
    afterReturn: ['CPU'], atEmptySample: []};
  assert.deepEqual(await painted(), expected, 'the initial server-rendered stack should fill to the baseline');
  const requests = localRequests();
  await drag(page, 0.08, 0.92);
  assert.deepEqual(await painted(), expected, 'local zoom should align the same filled areas');
  assert.deepEqual(await observations(page), expectedObservations(rows));
  assert.equal(localRequests(), requests, 'local coverage should preserve the original readings');
});

test('Client and Lock are distinguishable when LWLock sits between them', async t => {
  fixture.useSnapshots([
    snapshot(times[0], [['IO', 1], ['Lock', 9]]),
    snapshot(times[1], [['CPU', 1], ['Client', 1], ['LWLock', 2], ['Lock', 6]]),
    snapshot(times[2], [['CPU', 2], ['Lock', 8]]),
    sample[3],
    snapshot(times[4], [['CPU', 1], ['Lock', 8], ['Timeout', 1]]),
  ]);
  const page = await open(t);
  const fills = () => chart(page).locator('.stack-layer').evaluateAll(layers =>
    Object.fromEntries(layers.map(layer => [layer.dataset.series, layer.getAttribute('fill')])));
  const colors = await fills();
  assert.notEqual(colors.Client, colors.Lock, 'Client and Lock must look like separate filled bands');
  assert.equal(new Set(Object.values(colors)).size, 6, 'the sample has six distinct wait category colors');
  const legend = await body(page).locator('.legend-chip').evaluateAll(chips =>
    Object.fromEntries(chips.map(chip => [chip.dataset.series, chip.style.getPropertyValue('--series-color')])));
  assert.deepEqual(legend, colors);
  const requests = dynamicRequests().length;
  await drag(page, 0.26, 0.7);
  assert.deepEqual(await fills(), {CPU: colors.CPU, Client: colors.Client, LWLock: colors.LWLock, Lock: colors.Lock});
  assert.equal(dynamicRequests().length, requests, 'zoom used the local renderer');
});

test('dynamic legend keeps the same halfway mean through local zoom and refresh', async t => {
  fixture.useSnapshots([snapshot(times[1], [['CPU', 0.01]]), snapshot(times[2], [['CPU', 0.12]])]);
  const page = await open(t);
  await divider(page).click();
  const mean = chip(page, 'CPU').locator('.legend-mean');
  assert.equal(await mean.innerText(), '0.07');
  const count = dynamicRequests().length;
  await drag(page, 0.24, 0.9);
  assert.equal(dynamicRequests().length, count, 'the zoom reused complete raw coverage');
  assert.equal(await mean.innerText(), '0.07');
  await fetchPanel(page, () => refresh(page));
  assert.equal(await mean.innerText(), '0.07');
});

test('T1–T5 expose original gaps, zero and category readings through local zoom and Reset', async t => {
  const page = await open(t, view + '&' + raw);
  assert.deepEqual(await observations(page), expectedObservations(sample));
  await divider(page).click();
  assert.equal(await body(page).locator('.stack-layer[data-series=Lock]').count(), 2);
  assert.equal(await body(page).locator('.stack-zero[data-series=CPU]').count(), 0);
  assert.equal(await chip(page, 'CPU').locator('.legend-current').innerText(), '0');
  assert.equal(await chip(page, 'IO').locator('.legend-current').innerText(), '—');
  assert.equal(await chip(page, 'Lock').locator('.legend-current').innerText(), '—');
  assert.equal(await chip(page, 'Lock').locator('.legend-mean').innerText(), '6.00');
  assert.equal(await page.locator('.panel[data-panel=Total] svg.chart').count(), 1);
  const zero = chart(page).locator('.hit[data-series=CPU][data-value="0"]');
  await zero.hover();
  assert.equal(await panel(page).locator('.chart-tooltip .reading').innerText(), 'CPU · 0');
  assert.equal(await panel(page).locator('.chart-tooltip time').getAttribute('datetime'), format(times[4]));

  const fresh = await body(page).getAttribute('data-last-success');
  const requests = dynamicRequests().length;
  await drag(page, 0.24, 0.9);
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(1)), 'local redraw restricts geometry immediately');
  assert.equal(await chip(page, 'CPU').locator('.legend-current').innerText(), '0');
  assert.equal(await chip(page, 'IO').locator('.legend-current').innerText(), '—');
  assert.equal(await chip(page, 'Lock').locator('.legend-current').innerText(), '—');
  assert.equal(dynamicRequests().length, requests, 'eligible zoom does not ask the agent');
  assert.equal(await body(page).getAttribute('data-last-success'), fresh);
  assert.deepEqual(await chart(page).evaluate(svg => [svg.dataset.from, svg.dataset.to]), bounds(page));
  const zoomed = page.url();
  await drag(page, 0.48, 0.97);
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(3)));
  assert.equal(dynamicRequests().length, requests, 'nested zoom retains original coverage');
  await panel(page).locator('.zoom-reset').click();
  assert.deepEqual(await observations(page), expectedObservations(sample), 'Reset can return to the complete original fixed coverage');
  assert.equal(dynamicRequests().length, requests);
  assert.deepEqual(bounds(page), [null, null]);
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), 'off');
  assert.ok(new URL(page.url()).search.includes(raw));
  await followHistory(page, 'goBack');
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(3)));
  await followHistory(page, 'goBack');
  assert.equal(page.url(), zoomed);
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(1)));
  await followHistory(page, 'goForward');
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(3)));
  assert.equal(params(page).get('source'), first.source_id);
});

test('local zoom ending on an empty snapshot shows dashes for all current readings', async t => {
  const page = await open(t);
  const requests = dynamicRequests().length;
  await divider(page).click();
  const checkLegend = async () => {
    await checkTable(panel(page));
    assert.deepEqual(await body(page).locator('.legend-current').allTextContents(), ['—', '—', '—']);
    assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock']);
    const summary = name => chip(page, name).locator('.legend-min, .legend-max, .legend-mean').allTextContents();
    assert.deepEqual(await summary('CPU'), ['1', '2', '1.33']);
    assert.deepEqual(await summary('IO'), ['1', '1', '1.00']);
    assert.deepEqual(await summary('Lock'), ['4', '8', '6.00']);
  };

  await drag(page, 0.08, 0.73);
  await page.waitForURL(url => url.searchParams.has(prefix + 'to'));
  assert.ok(Date.parse(bounds(page)[1]) >= Date.parse(times[3]));
  assert.ok(Date.parse(bounds(page)[1]) < Date.parse(times[4]));
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(0, 4)));
  assert.equal(dynamicRequests().length, requests, 'local zoom uses the original snapshots');
  await checkLegend();

  await fetchPanel(page, () => refresh(page));
  assert.equal(dynamicRequests().length, requests + 1);
  assert.deepEqual([dynamicRequests().at(-1).from, dynamicRequests().at(-1).to], bounds(page));
  await checkLegend();
});

test('isolating a series mutes other names and readings without fading statistics or keyboard focus', async t => {
  fixture.useSnapshots([snapshot(times[0], [['CPU', 3], ['Lock', 7]])]);
  const page = await open(t);
  await divider(page).click();
  await chip(page, 'CPU').press('Enter');
  await chip(page, 'Lock').focus();
  const appearance = name => chip(page, name).evaluate(button => ({
    pressed: button.getAttribute('aria-pressed'),
    opacity: getComputedStyle(button).opacity,
    focus: button.matches(':focus-visible') && getComputedStyle(button).outlineStyle !== 'none',
    swatch: Number(getComputedStyle(button.querySelector('.legend-name'), '::before').opacity),
    colors: Array.from(button.children, cell => getComputedStyle(cell).color),
    opaque: Array.from(button.children).every(cell => getComputedStyle(cell).opacity === '1')
  }));
  const active = await appearance('CPU'), muted = await appearance('Lock');
  assert.equal(active.pressed, 'true');
  assert.equal(muted.pressed, 'false');
  assert.equal(muted.opacity, '1');
  assert.ok(muted.focus && muted.opaque);
  assert.ok(muted.swatch > 0 && muted.swatch < active.swatch);
  assert.notEqual(muted.colors[0], active.colors[0]);
  assert.notEqual(muted.colors[1], active.colors[1]);
  assert.deepEqual(muted.colors, Array(5).fill(active.colors[2]));
});

test('keyboard isolation and modifier toggles preserve exact identities as categories change', async t => {
  const unusual = '\ufeff  I/O,+.東京';
  fixture.useSnapshots([snapshot(times[0], [['CPU', 3], ['Lock', 7], [unusual, 2]]), ...sample.slice(1)]);
  const page = await open(t, view + '&' + raw);
  await divider(page).click();
  const category = chip(page, unusual);
  await category.press('Enter');
  assert.equal(params(page).get(field), filter('include', [unusual]), 'Enter isolates the canonical UTF-8 identity');
  assert.deepEqual(await selected(page), [unusual]);
  assert.equal(await category.locator('.legend-name').textContent(), unusual);
  assert.ok((await category.getAttribute('aria-label')).startsWith(unusual + ', Current '));
  assert.equal(await category.evaluate(button => button === document.activeElement), true);
  assert.ok(new URL(page.url()).search.includes(raw));
  const target = new URL(await link(page).getAttribute('href'), fixture.origin);
  assert.equal(target.searchParams.get(field), filter('include', [unusual]));
  assert.equal(target.searchParams.get('source'), first.source_id);
  assert.equal(target.searchParams.has('p.Total.compact'), false);
  await divider(page).click();
  assert.equal(await divider(page).innerText(), '');
  assert.equal(await category.isVisible(), false);
  const opened = page.context().waitForEvent('page');
  await link(page).click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.deepEqual(await selected(focused), [unusual]);
  await checkTable(panel(focused));
  assert.equal(await divider(focused).count(), 0);
  await chip(focused, unusual).press('Space');
  assert.equal(params(focused).has(field), false);
  assert.equal(params(page).get(field), filter('include', [unusual]));
  await focused.close();

  fixture.useSnapshots(sample);
  await fetchPanel(page, () => refresh(page));
  assert.equal(params(page).get(field), filter('include', [unusual]));
  assert.deepEqual(await selected(page), []);
  assert.match(await body(page).locator('.state').innerText(), /No selected categories/);
  assert.equal(await divider(page).getAttribute('aria-expanded'), 'false');
  assert.equal(await body(page).getByRole('button', {name: 'Show all series'}).isVisible(), true);
  fixture.useSnapshots([...sample.slice(0, 4), snapshot(times[4], [[unusual, 13], ['New', 5]])]);
  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await selected(page), [unusual]);
  await divider(page).click();
  await chip(page, unusual).click();
  await chip(page, 'Lock').click({modifiers: ['Control']});
  assert.equal(params(page).get(field), filter('exclude', ['Lock']));
  await chip(page, 'CPU').click({modifiers: ['Meta']});
  assert.equal(params(page).get(field), filter('exclude', ['Lock', 'CPU']));
  fixture.useSnapshots([snapshot(times[4], [['CPU', 7], ['Later', 4]])]);
  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await selected(page), ['Later']);
  fixture.useSnapshots([snapshot(times[4], [['CPU', 7], ['Lock', 4]])]);
  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await selected(page), []);
  await body(page).getByRole('button', {name: 'Show all series'}).click();
  assert.equal(params(page).has(field), false);
  assert.deepEqual(await selected(page), ['CPU', 'Lock']);
});

test('clicking the only observed category pins its identity until the second click', async t => {
  fixture.useSnapshots([snapshot(times[2], [['CPU', 2]])]);
  const page = await open(t);
  await divider(page).click();
  await chip(page, 'CPU').click();
  assert.equal(params(page).get(field), filter('include', ['CPU']), 'All with one observation still allows explicit isolation');
  fixture.useSnapshots([snapshot(times[2], [['CPU', 2], ['New', 4]])]);
  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await selected(page), ['CPU']);
  await chip(page, 'CPU').click();
  assert.equal(params(page).has(field), false);
  assert.deepEqual(await selected(page), ['CPU', 'New']);
  await chip(page, 'New').click({modifiers: ['Control']});
  await chip(page, 'CPU').click();
  assert.equal(params(page).get(field), filter('include', ['CPU']), 'the lone visible category in an exclusion also allows isolation');
  await chip(page, 'CPU').click({modifiers: ['Control']});
  assert.equal(params(page).has(field), false, 'removing the last included key restores all');
});

test('a family containing NUL retains its exact native link and local coverage', async t => {
  const owner = 'wait\0activity\r<東京>';
  const engine = await launch(t, owner);
  const initial = filter('include', ['Lock'], owner);
  const page = await open(t, view + '&' + urlField(field, initial), {}, engine);
  assert.deepEqual(await selected(page), ['Lock'], 'the server accepts the exact family');
  const initialLink = new URL(await link(page).getAttribute('href'), engine.origin);
  assert.equal(initialLink.searchParams.get(field), initial, 'native links carry the original family bytes');
  const requestCount = engine.requests.length;
  await drag(page, 0.24, 0.9);
  assert.deepEqual(await observations(page), [[format(times[2]), 'Lock', 4]]);
  assert.equal(engine.requests.length, requestCount, 'both section and SVG identify the same complete family coverage');
  await divider(page).click();
  await chip(page, 'CPU').press('Enter');
  assert.equal(params(page).get(field), filter('include', ['CPU'], owner));
  assert.deepEqual(await selected(page), ['CPU']);
});

test('a very long valid family reports a share limit without changing the selection', async t => {
  const engine = await launch(t, 'w'.repeat(150000));
  const page = await open(t, view, {}, engine);
  assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock']);
  const initial = page.url();
  await divider(page).click();
  await chip(page, 'Lock').press('Enter');
  assert.deepEqual(await body(page).getByRole('status').allTextContents(), ['Selection is too large to share']);
  assert.equal(page.url(), initial);
  assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock']);
});

test('malformed and wrong-family filters fall back to all in local redraws and native links', async t => {
  const page = await open(t, view + '&' + urlField(field, filter('include', ['Lock'])) +
    '&p%2EWait%20activity.dynamic_series=%ZZ&' + raw);
  assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock']);
  assert.equal(new URL(await link(page).getAttribute('href'), fixture.origin).searchParams.has(field), false,
    'a malformed duplicate must not leak its otherwise valid peer into a native link');
  await drag(page, 0.24, 0.9);
  assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock']);
  assert.ok(new URL(page.url()).search.includes(raw));
  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await selected(page), ['CPU', 'IO', 'Lock'], 'the malformed duplicate must keep its fallback across requests');
  await page.goto(fixture.origin + view + '&' + urlField(field, filter('include', ['CPU'], 'other')));
  await showGraphs(page);
  assert.equal(new URL(await link(page).getAttribute('href'), fixture.origin).searchParams.has(field), false);
  await divider(page).click();
  await chip(page, 'Lock').press('Enter');
  assert.equal(params(page).get(field), filter('include', ['Lock']));
  assert.deepEqual(await selected(page), ['Lock']);
});

test('a URL overflow keeps the old view and native link and offers a keyboard reset', async t => {
  const keys = Array.from({length: 28}, (_, i) => `${String(i).padStart(2, '0')}${'長'.repeat(84)}`);
  fixture.useSnapshots([snapshot(times[2], keys.map(name => [name, 1]))]);
  const accepted = filter('exclude', keys.slice(0, 23));
  const page = await open(t, view + '&' + urlField(field, accepted) + '&extra=' + 'x'.repeat(50));
  const oldURL = page.url(), oldLink = await link(page).getAttribute('href');
  assert.deepEqual(await selected(page), keys.slice(23));
  await divider(page).click();
  await chip(page, keys[23]).click({modifiers: ['Control']});
  assert.ok(page.url() === oldURL, 'the rejected edit must leave the current URL unchanged');
  assert.ok(await link(page).getAttribute('href') === oldLink, 'the rejected edit must leave the native link unchanged');
  await divider(page).click();
  assert.ok(await body(page).getByRole('status').isVisible());
  assert.equal(await body(page).getByRole('status').innerText(), 'Selection is too large to share');
  assert.deepEqual(await selected(page), keys.slice(23));
  const both = page.locator('.panel');
  for (const width of [1280, 901]) {
    await page.setViewportSize({width, height: 920});
    await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
    const [left, right] = await both.evaluateAll(cards => cards.map(card => [
      card.querySelector('svg.chart').getBoundingClientRect().top,
      card.querySelector('.label-x').getBoundingClientRect().bottom,
      card.querySelector('.legend-toggle').getBoundingClientRect().top,
      card.getBoundingClientRect().bottom,
    ]));
    left.forEach((value, i) => assert.ok(Math.abs(value - right[i]) <= 1, `misaligned warning at ${width}: ${left} vs ${right}`));
  }
  await body(page).getByRole('button', {name: 'Show all series'}).press('Enter');
  assert.ok(await divider(page).evaluate(button => document.activeElement === button));
  assert.equal(params(page).has(field), false);
  assert.deepEqual(await selected(page), keys);
});

test('a native chart link over the limit blocks an edit that fits in the dashboard URL', async t => {
  const keys = Array.from({length: 25}, (_, i) => `${i.toString().padStart(2, '0')}${'長'.repeat(84)}`);
  fixture.useSnapshots([snapshot(times[2], keys.map(name => [name, 1]))]);
  const common = view + '&source=' + first.source_id + '&' + urlField(prefix + 'zoomBack', '');
  const attempted = '&' + urlField(field, filter('exclude', keys.slice(0, 23)));
  const padding = 'x'.repeat(8190 - common.length - attempted.length);
  const accepted = filter('exclude', keys.slice(0, 22));
  const page = await open(t, common + padding + '&' + urlField(field, accepted));
  await divider(page).click();
  await chip(page, keys[22]).click({modifiers: ['Control']});
  assert.equal(await body(page).getByRole('status').innerText(), 'Selection is too large to share');
  assert.ok(params(page).get(field) === accepted, 'a native-link overflow keeps the exact original filter');
});

test('calendar bounds retain an included category until its observations return', async t => {
  const lock = filter('include', ['Lock']);
  const page = await open(t, view + '&' + urlField(field, lock));
  await divider(page).click();
  const calendar = page.getByRole('form', {name: 'Custom period'});
  await page.locator('#dashboard-range').selectOption('custom');
  await calendar.getByLabel('Start', {exact: true}).fill('2026-01-01T03:18');
  await calendar.getByLabel('End', {exact: true}).fill('2026-01-01T03:28');
  await fetchPanel(page, () => calendar.getByRole('button', {name: 'Apply'}).click());
  await checkTable(panel(page));
  assert.deepEqual(await selected(page), []);
  assert.equal(await body(page).getByRole('button', {name: 'Show all series'}).isVisible(), true);
  assert.equal(params(page).get(field), lock);
  const request = dynamicRequests().at(-1);
  assert.deepEqual([request.from, request.to, request.source], ['2026-01-01T00:18:00Z', '2026-01-01T00:28:00Z', first.source_id]);
  await followHistory(page, 'goBack');
  assert.deepEqual(await selected(page), ['Lock']);
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), 'off');
});

test('unproven coverage and stale refresh responses force exact source-bound zoom and fetched Reset', async t => {
  const page = await open(t, view + '&' + urlField(field, filter('exclude', ['IO'])));
  await divider(page).click();
  for (const status of [204, 503]) {
    await page.route(url => url.pathname === '/agents/default/panels/Wait%20activity', route => route.fulfill({status}), {times: 1});
    const stale = nextPanel(page);
    await refresh(page);
    assert.equal((await stale).status(), status);
    await page.waitForFunction(() => !document.querySelector('.panel[data-family] .htmx-request'));
    const before = dynamicRequests().length;
    await fetchPanel(page, () => drag(page, 0.24, 0.9));
    const request = dynamicRequests().at(-1);
    assert.equal(dynamicRequests().length, before + 1);
    assert.deepEqual([request.from, request.to], bounds(page));
    assert.equal(request.source, first.source_id);
    assert.equal(request.family, family);
    assert.deepEqual(await observations(page), expectedObservations(sample.slice(1)).filter(row => row[1] !== 'IO'));
    await checkTable(panel(page));
    await fetchPanel(page, () => panel(page).locator('.zoom-reset').click());
    await checkTable(panel(page));
    assert.deepEqual([dynamicRequests().at(-1).from, dynamicRequests().at(-1).to], [from, to]);
  }
  assert.equal(await page.getByLabel('Auto-refresh').inputValue(), 'off');
  assert.equal(params(page).get(field), filter('exclude', ['IO']));
  await page.route(url => url.pathname === '/agents/default/panels/Wait%20activity', async route => {
    const response = await route.fetch();
    const body = (await response.text()).replace(/("sourceId":")[0-9a-f]{64}/,
      (_, start) => start + second.source_id);
    assert.ok(body.includes('"sourceId":"' + second.source_id));
    await route.fulfill({response, body});
  }, {times: 1});
  await fetchPanel(page, () => refresh(page));
  await fetchPanel(page, () => drag(page, 0.24, 0.9));
  assert.deepEqual([dynamicRequests().at(-1).from, dynamicRequests().at(-1).to], bounds(page));
  assert.equal(dynamicRequests().at(-1).source, first.source_id);
});

test('source transition freezes dynamic and ordinary panels before a late old-source fragment', async t => {
  const page = await open(t, view + '&' + urlField(field, filter('exclude', ['IO'])));
  await page.evaluate(() => {
    // Record synchronous state in the old document. Playwright evaluations can
    // wait for navigation while the replacement request is deliberately held.
    new MutationObserver(() => {
      if (document.getElementById('metrics-source').textContent !== 'Unavailable') return;
      const counts = JSON.parse(sessionStorage.getItem('source-transition-counts') ?? '[]');
      counts.push(document.querySelectorAll('svg.chart, .legend, .dynamic-zoom-data').length);
      sessionStorage.setItem('source-transition-counts', JSON.stringify(counts));
    }).observe(document.getElementById('dashboard'), {childList: true, subtree: true});
  });
  const oldReady = Promise.withResolvers(), oldGate = Promise.withResolvers(), oldDone = Promise.withResolvers();
  const navigationReady = Promise.withResolvers(), navigationGate = Promise.withResolvers();
  t.after(() => { oldGate.resolve(); navigationGate.resolve(); });
  await page.route(url => url.pathname === '/agents/default/panels/Wait%20activity', async route => {
    const response = await route.fetch();
    assert.equal(response.status(), 200);
    const reply = {status: response.status(), headers: response.headers(), body: await response.body()};
    oldReady.resolve();
    await oldGate.promise;
    try { await route.fulfill(reply); }
    catch (error) { if (!/already handled|closed/.test(error.message)) throw error; }
    finally { oldDone.resolve(); }
  }, {times: 1});
  await refresh(page);
  await completed(oldReady.promise, 'the held A fragment');
  const requestCount = dynamicRequests().length;
  await drag(page, 0.24, 0.9);
  assert.equal(dynamicRequests().length, requestCount, 'zoom should redraw complete A coverage while cancelling the held refresh');
  assert.deepEqual(await observations(page), expectedObservations(sample.slice(1)).filter(row => row[1] !== 'IO'));
  const zoomed = page.url();
  assert.equal(await body(page).locator('.htmx-request').count(), 0);
  await page.route(url => url.pathname === '/agents/default/' && url.searchParams.has('source-changed'), async route => {
    navigationReady.resolve();
    await navigationGate.promise;
    await route.continue();
  }, {times: 1});
  fixture.useSource(second);
  // Dispatch before awaiting the deliberately held navigation.
  await page.getByRole('button', {name: 'Refresh', exact: true}).evaluate(button => button.click());
  await completed(navigationReady.promise, 'navigation to the replacement source');
  oldGate.resolve();
  await completed(oldDone.promise, 'delivery of the cancelled A fragment');
  navigationGate.resolve();
  await page.waitForFunction(id => document.querySelector('#dashboard')?.dataset.sourceId === id, second.source_id);
  // The replacement dashboard can render before deferred app.js updates the URL.
  await page.waitForLoadState('domcontentloaded');
  const frozen = await page.evaluate(() => JSON.parse(sessionStorage.getItem('source-transition-counts') ?? '[]'));
  assert.ok(frozen.length && frozen.every(count => count === 0), 'the old document clears both charts and stays empty');
  assert.equal(params(page).get('source'), second.source_id);
  await showGraphs(page);
  assert.deepEqual(await selected(page), ['CPU', 'Timeout']);
  assert.deepEqual(bounds(page), [new URL(zoomed).searchParams.get(prefix + 'from'), new URL(zoomed).searchParams.get(prefix + 'to')]);
  assert.deepEqual(new Set((await observations(page)).map(row => row[2])), new Set([9, 3]));
  await followHistory(page, 'goBack');
  assert.equal(params(page).get('source'), first.source_id);
  assert.equal(await chart(page).count(), 0, 'a historical A pin cannot display B');
});

test('compact axis retains actual readings and focused layout fits a narrow viewport', async t => {
  fixture.useSnapshots(sample.map(row => snapshot(row.timestamp, row.observations.map(({key, value}) => [key, value * 10000]))));
  const page = await open(t, view, {viewport: {width: 380, height: 900}});
  const reading = chart(page).locator('.hit[data-series=Lock][data-value="80000"]');
  const initial = await reading.getAttribute('aria-label');
  await panel(page).locator('.compact-toggle').click();
  assert.equal(await reading.getAttribute('aria-label'), initial);
  assert.ok(await chart(page).locator('.label-y').evaluateAll(nodes => nodes.some(node =>
    /K$/.test(node.textContent) && node.dataset.value === node.getAttribute('aria-label'))));
  const opened = page.context().waitForEvent('page');
  await link(page).click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.equal(await panel(focused).locator('.compact-toggle').getAttribute('aria-pressed'), 'true');
  await chip(focused, 'Lock').press('Enter');
  assert.deepEqual(await selected(focused), ['Lock']);
  await chart(focused).locator('.hit[data-value="80000"]').hover();
  assert.equal(await panel(focused).locator('.chart-tooltip .reading').innerText(), 'Lock · 80000');
  assert.match(await panel(focused).locator('.chart-tooltip time').innerText(), /03:10:00 UTC\+03:00/);
  assert.equal(await focused.evaluate(() => document.documentElement.scrollWidth), 380);
  assert.ok((await chart(focused).boundingBox()).width > 260);
  const before = dynamicRequests().length;
  await drag(focused, 0.24, 0.9);
  assert.deepEqual(await observations(focused), [[format(times[2]), 'Lock', 40000]]);
  await delay(100);
  assert.equal(dynamicRequests().length, before);
});

const sessionFamily = 'su';
const lineGraphs = `graphs:
  - name: Wait activity
    family: su
    chart: line
    transparency: 50
    thresholds: [{value: 30, label: Capacity}]
  - name: Sessions total
    family: su
    chart: stacked_bar
`;
const sessionRows = stamps => stamps.map((stamp, i) => snapshot(stamp, [
  [['postgres', 10], ['application', 7], ['monitoring', 3]],
  [['postgres', 8], ['application', 12]],
  [['postgres', 8], ['application', 0], ['monitoring', 3]],
  [],
  [['monitoring', 0], ['reporting', 2]],
][i]));

const linePaths = target => chart(target).locator('path.line[data-series]');
const lineColors = target => linePaths(target).evaluateAll(paths =>
  Object.fromEntries(paths.map(path => [path.dataset.series, getComputedStyle(path).stroke])));

async function lineGeometry(page) {
  return chart(page).evaluate(svg => {
    const grid = svg.querySelectorAll('.grid');
    const ticks = Array.from(svg.querySelectorAll('.label-y'), (label, i) =>
      [Number(label.dataset.value), grid[i].y1.baseVal.value]);
    const [min, yMin] = ticks[0], [max, yMax] = ticks.at(-1);
    const valueAt = y => min + (y - yMin) * (max - min) / (yMax - yMin);
    const hits = Array.from(svg.querySelectorAll('.hit'));
    const runs = Array.from(svg.querySelectorAll('path.line[data-series]'), path => {
      const [move, curve] = path.getAttribute('d').split(' C ');
      // Each cubic ends at an observed vertex. The singleton's short
      // stroke begins at its only vertex.
      const points = [move.split(' ').slice(1, 3).map(Number)];
      if (curve) {
        const coordinates = curve.trim().split(/\s+/).map(Number);
        for (let i = 4; i < coordinates.length; i += 6) points.push(coordinates.slice(i, i + 2));
      }
      return [path.dataset.series, points.map(([x, y]) => {
        const hit = hits.find(node => node.dataset.series === path.dataset.series && Number(node.dataset.x) === x);
        return [hit?.dataset.time, Math.round(valueAt(y)) || 0];
      }), path.getTotalLength() > 0, getComputedStyle(path).opacity];
    });
    const threshold = svg.querySelector('.threshold-line');
    return {runs, threshold: [Math.round(valueAt(threshold.y1.baseVal.value)), getComputedStyle(threshold).opacity]};
  });
}

test('family lines retain recorded values and gaps after a local zoom', async t => {
  const engine = await launch(t, sessionFamily, {graphsYAML: lineGraphs});
  const rows = sessionRows(times);
  engine.useSnapshots(rows);
  const page = await open(t, view, {}, engine);
  await divider(page).click();
  const requests = () => engine.requests.filter(r => r.kind === 'dynamic').length;
  const stamps = times.map(format);
  const expected = {
    runs: [
      ['application', [[stamps[0], 7], [stamps[1], 12], [stamps[2], 0]], true, '0.5'],
      ['monitoring', [[stamps[0], 3]], true, '0.5'],
      ['monitoring', [[stamps[2], 3]], true, '0.5'],
      ['monitoring', [[stamps[4], 0]], true, '0.5'],
      ['postgres', [[stamps[0], 10], [stamps[1], 8], [stamps[2], 8]], true, '0.5'],
      ['reporting', [[stamps[4], 2]], true, '0.5'],
    ],
    threshold: [30, '1'],
  };
  assert.deepEqual(await lineGeometry(page), expected, 'initial line geometry and threshold');
  const stack = page.locator('.panel[data-panel="Sessions total"] svg.chart');
  const firstTotal = await stack.evaluate((svg, stamp) => {
    const labels = svg.querySelectorAll('.label-y');
    const zero = labels[0], tick = labels[labels.length - 1];
    const units = (Number(zero.getAttribute('y')) - Number(tick.getAttribute('y'))) / Number(tick.dataset.value);
    const bars = svg.querySelectorAll(`[data-time="${stamp}"].stack-column .stack-bar`);
    return Array.from(bars).reduce((sum, bar) => sum + bar.height.baseVal.value, 0) / units;
  }, stamps[0]);
  assert.ok(Math.abs(firstTotal - 20) < 0.1, 'first column total is ' + firstTotal);
  const colors = await lineColors(page);
  const before = requests();
  await drag(page, 0.08, 0.92);
  assert.equal(requests(), before, 'complete raw coverage should zoom without a request');
  assert.deepEqual(await lineGeometry(page), expected, 'local zoom should preserve every line vertex and gap');
  assert.deepEqual(await observations(page), expectedObservations(rows));
  assert.deepEqual(await lineColors(page), colors);

  const readings = panel(page).locator('.chart-tooltip .reading');
  await chart(page).locator(`.hit[data-time="${stamps[1]}"][data-series="application"]`).hover();
  assert.deepEqual(await readings.locator('.reading-row').allTextContents(), ['application · 12', 'postgres · 8']);
  await chart(page).locator(`.hit[data-time="${stamps[2]}"][data-series="application"]`).hover();
  assert.deepEqual(await readings.locator('.reading-row').allTextContents(),
    ['application · 0', 'monitoring · 3', 'postgres · 8']);
  assert.deepEqual(await body(page).locator('.legend-current').allTextContents(), ['—', '0', '—', '2']);

  await fetchPanel(page, () => refresh(page));
  assert.deepEqual(await lineGeometry(page), expected, 'the same raw window survives a fetched redraw');
  assert.deepEqual(await lineColors(page), colors);
  const afterRefresh = requests();
  await chip(page, 'monitoring').click();
  const isolated = {...expected, runs: expected.runs.filter(([series]) => series === 'monitoring')};
  assert.deepEqual(await lineGeometry(page), isolated);
  assert.deepEqual(await selected(page), ['monitoring']);
  assert.deepEqual(await lineColors(page), {monitoring: colors.monitoring});
  assert.equal(requests(), afterRefresh, 'legend isolation should use verified local coverage');

  const opened = page.context().waitForEvent('page');
  await link(page).click();
  const focused = await opened;
  await focused.waitForLoadState();
  assert.deepEqual(bounds(focused), bounds(page));
  assert.equal(params(focused).get(field), filter('include', ['monitoring'], sessionFamily));
  assert.deepEqual(await lineGeometry(focused), isolated);
  assert.deepEqual(await lineColors(focused), {monitoring: colors.monitoring});
  const afterOpen = requests();
  await drag(focused, 0.08, 0.92);
  assert.equal(requests(), afterOpen, 'focused local zoom should reuse verified coverage');
  assert.deepEqual(await lineGeometry(focused), isolated);
  await fetchPanel(page, () => panel(page).locator('.zoom-reset').click());
  assert.deepEqual(bounds(page), [null, null]);
  assert.deepEqual(await lineGeometry(page), isolated);
  await chip(page, 'monitoring').click();
  assert.deepEqual(await lineGeometry(page), expected);
});

test('dense family lines fetch original readings on close zoom', async t => {
  const engine = await launch(t, sessionFamily, {graphsYAML: lineGraphs});
  const at = ms => new Date(Date.parse(from) + ms).toISOString();
  const originals = sessionRows([1000, 1005, 1010, 5000, 6000].map(at));
  const byStamp = new Map(originals.map(row => [row.timestamp, row]));
  engine.useSnapshots(Array.from({length: 3001}, (_, i) => {
    const stamp = at(i * 5);
    return byStamp.get(stamp) ?? snapshot(stamp, []);
  }));
  const page = await open(t, '/agents/default/?' + new URLSearchParams({from, to: at(40000), refresh: 'off'}), {}, engine);
  assert.equal(await chart(page).getAttribute('data-resolution'), 'interval');
  const interval = chart(page).locator(`.hit[data-interval-start="${format(at(1000))}"]`);
  const means = await interval.evaluateAll(nodes => Object.fromEntries(nodes.map(hit =>
    [hit.dataset.series, [Number(hit.dataset.value), hit.dataset.intervalEnd]])));
  assert.deepEqual(means, {application: [19 / 3, '2026-01-01T00:00:01.02Z'],
    monitoring: [3, '2026-01-01T00:00:01.02Z'], postgres: [26 / 3, '2026-01-01T00:00:01.02Z']});
  assert.equal(await chart(page).locator('path.line[data-series="monitoring"]').count(), 2);
  const colors = await lineColors(page);
  const requests = () => engine.requests.filter(r => r.kind === 'dynamic');
  const before = requests().length;
  await fetchPanel(page, () => drag(page, 0.01, 0.22));
  assert.equal(requests().length, before + 1);
  assert.deepEqual([requests().at(-1).from, requests().at(-1).to], bounds(page));
  assert.notEqual(await chart(page).getAttribute('data-resolution'), 'interval');
  const readings = (await observations(page)).map(([stamp, ...values]) => [Date.parse(stamp), ...values]);
  assert.deepEqual(readings, expectedObservations(originals).map(([stamp, ...values]) => [Date.parse(stamp), ...values]));
  assert.equal(await chart(page).locator('path.line[data-series="monitoring"]').count(), 3);
  assert.deepEqual(await lineColors(page), colors);

  await divider(page).click();
  await chip(page, 'monitoring').click();
  assert.equal(requests().length, before + 1);
  assert.deepEqual(await selected(page), ['monitoring']);
  assert.equal(await linePaths(page).count(), 3, 'local isolation should keep the three individual monitoring marks');
  assert.deepEqual(await lineColors(page), {monitoring: colors.monitoring});
  await fetchPanel(page, () => panel(page).locator('.zoom-reset').click());
  assert.equal(await chart(page).getAttribute('data-resolution'), 'interval');
  assert.deepEqual(await lineColors(page), {monitoring: colors.monitoring});
});


test('family lines preserve signed readings and separate coincident hit targets', async t => {
  const engine = await launch(t, sessionFamily, {graphsYAML: lineGraphs});
  const [firstStamp, secondStamp, thirdStamp] = times.map(format);
  const rows = [
    snapshot(times[0], [['application', -4], ['monitoring', 4], ['postgres', 4]]),
    snapshot(times[1], [['application', 3]]),
    snapshot(times[2], [['application', 0]]),
  ];
  engine.useSnapshots(rows);
  const page = await open(t, view, {}, engine);
  const expected = {
    runs: [
      ['application', [[firstStamp, -4], [secondStamp, 3], [thirdStamp, 0]], true, '0.5'],
      ['monitoring', [[firstStamp, 4]], true, '0.5'],
      ['postgres', [[firstStamp, 4]], true, '0.5'],
    ],
    threshold: [30, '1'],
  };
  const hits = () => chart(page).locator(`.hit[data-time="${firstStamp}"]`).evaluateAll(nodes =>
    nodes.map(node => [node.dataset.series, Number(node.dataset.value), node.y.baseVal.value, node.height.baseVal.value]));
  assert.deepEqual(await lineGeometry(page), expected);
  const serverHits = await hits();
  assert.deepEqual(serverHits.map(([name, value]) => [name, value]),
    [['monitoring', 4], ['postgres', 4], ['application', -4]]);
  assert.equal(serverHits[0][3], serverHits[1][3]);
  await drag(page, 0.08, 0.92);
  assert.deepEqual(await lineGeometry(page), expected);
  assert.deepEqual(await hits(), serverHits, 'the local hit bands use the same midpoint and tie order');
});

test('family lines keep separate marks when wide-window timestamps project to the same position', async t => {
  const engine = await launch(t, sessionFamily, {graphsYAML: lineGraphs});
  const wideFrom = '1773-01-01T00:00:00.987654321Z';
  const wideTo = '2026-07-06T14:13:20.222000002Z';
  const firstStamp = '2026-06-26T14:13:19.000000176Z';
  const secondStamp = '2026-06-26T14:13:19.000000177Z';
  engine.useSnapshots([
    snapshot(firstStamp, [['application', 2], ['reporting', 4]]),
    snapshot(secondStamp, [['application', 8]]),
  ]);
  const page = await open(t, '/agents/default/?' + new URLSearchParams({from: wideFrom, to: wideTo, refresh: 'off'}), {}, engine);
  const marks = () => chart(page).locator('path.line[data-series="application"]').evaluateAll(paths =>
    paths.map(path => {
      const length = path.getTotalLength();
      return length > 0 && length < 1;
    }));
  const hits = [[firstStamp, 'application', 2], [secondStamp, 'application', 8]];
  assert.deepEqual(await marks(), [true, true], 'the server should paint two short marks');
  assert.deepEqual(await observations(page), [hits[0], [firstStamp, 'reporting', 4], hits[1]]);
  const before = engine.requests.length;
  await divider(page).click();
  await chip(page, 'application').click();
  assert.deepEqual(await selected(page), ['application']);
  assert.deepEqual(await observations(page), hits);
  assert.equal(engine.requests.length, before, 'isolation should reuse the verified window');
  assert.deepEqual(await marks(), [true, true], 'local redraw should keep both marks without a vertical connector');
});
