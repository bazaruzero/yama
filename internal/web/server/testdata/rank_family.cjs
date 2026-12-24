const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {first, launch, snapshot, times, view} = require('./dynamic_fixture.cjs');

test('ranked lines inspect one stable set and refetch every range on both views', async t => {
  const fixture = await launch(t, 'sizes', {graphsYAML: `graphs:
  - name: Sizes
    family: sizes
    identity_keys: true
    chart: line
    rank: {limit: 2, by: max, contains: "App<"}
`});
  const a = 'v1:3::', b = 'v1:2::', c = 'v1:1::';
  const label = 'App<img src=x> & "east"';
  const frames = [
    [[a + 'renamed', 90], [b + 'App<B', 60]],
    [[a + label, 0], [b + 'App<B', 25]],
    [[c + 'App<C', 45], [b + 'App<B', 25], ['other', 500]],
    [[b + 'App<B', 25]],
    [[c + 'App<C', 0], [b + 'App<B', 25]],
  ].map((rows, i) => snapshot(times[i], rows));
  fixture.useSnapshots(frames);
  const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
  t.after(() => browser.close());
  const page = await browser.newPage({viewport: {width: 1280, height: 900}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', err => errors.push(err.message));
  const reads = () => fixture.requests.filter(r => r.kind === 'dynamic');
  const svg = page.locator('svg.chart');
  const row = key => page.locator('button[data-series="' + key + '"]');
  const color = key => row(key).evaluate(el => getComputedStyle(el).getPropertyValue('--series-color'));
  const winners = async expected => {
    assert.deepEqual(await page.locator('.legend-chip').evaluateAll(chips => chips.map(c => c.dataset.series)), expected);
    assert.match(await page.locator('.family-rank').innerText(), /Top 2 by max/);
    assert.equal(await page.locator('.dynamic-zoom-data, .legend-name img').count(), 0);
  };
  const verify = async (action, expected) => {
    const before = reads().length, old = await svg.elementHandle();
    await action();
    await old.waitForElementState('hidden');
    await svg.waitFor();
    await winners(expected);
    const {from, to, source} = reads().at(-1);
    assert.equal(reads().length, before + 1);
    assert.deepEqual([from, to, source], [await svg.getAttribute('data-from'), await svg.getAttribute('data-to'), first.source_id]);
  };
  const refresh = () => page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await page.goto(fixture.origin + view);
  assert.equal(reads().length, 0);
  await showGraphs(page);
  const link = await page.locator('.chart-open').evaluate(a => a.href);
  for (const standalone of [false, true]) {
    fixture.useSnapshots(frames);
    if (standalone) await page.goto(link);
    else await page.locator('.legend-toggle').click();
    await winners([a, b]);
    const kept = await color(b);
    assert.equal(await row(a).locator('.legend-name').innerText(), label);
    await svg.locator('.hit[data-value="90"]').hover();
    const tooltip = await page.locator('.chart-tooltip').innerText();
    assert.ok(tooltip.includes(label) && tooltip.includes('90') && !tooltip.includes('App<C'));
    await verify(() => row(a).click(), [a, b]);
    assert.equal(await svg.locator('.hit[data-value]').count(), 2);
    assert.equal(await row(b).getAttribute('aria-pressed'), 'false');
    await verify(() => row(a).click(), [a, b]);
    await verify(() => row(a).click({modifiers: ['Control']}), [a, b]);
    assert.equal(await svg.locator('.hit[data-value]').count(), 5);
    assert.equal(await color(b), kept);
    await verify(() => row(a).click({modifiers: ['Control']}), [a, b]);
    await verify(() => dragChart(page, svg, 0.43, 0.94), [c, b]);
    assert.deepEqual(await svg.locator('.hit[data-series="' + c + '"]').evaluateAll(hits =>
      hits.map(hit => [new Date(hit.dataset.time).getUTCMinutes(), hit.dataset.value])), [[30, '45'], [50, '0']]);
    assert.equal(await color(b), kept);
    await verify(() => page.locator(standalone ? '.zoom-reset' : '#dashboard-reset').click(), [a, b]);
    fixture.useSnapshots([...frames.slice(0, -1), snapshot(times[4], [[c + 'App<C', 100]])]);
    await verify(refresh, [c, a]);
  }
  assert.deepEqual(errors, []);
});
