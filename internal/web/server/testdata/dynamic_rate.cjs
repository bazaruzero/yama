const assert = require('node:assert/strict');
const {after, before, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {showGraphs, dragChart} = require('./dashboard_fixture.cjs');
const {from, snapshot, launch} = require('./dynamic_fixture.cjs');

const family = 'transactions_by_database', resetFamily = 'database_stats_reset';
const time = second => new Date(Date.parse(from) + second * 1000).toISOString().replace('.000Z', 'Z');
const counter = (second, a, b) => snapshot(time(second), b === undefined ? [['A', a]] : [['A', a], ['B', b]], 'counter');
const frames = [counter(0, 100, 40), counter(5, 125, 40), counter(15, 155), counter(20, 4, 80), counter(25, 14, 85)];
const full = [[5, 'A', 5], [5, 'B', 0], [15, 'A', 3], [25, 'A', 2], [25, 'B', 1]];
const missing = ['—', '—', '—', '—'];
const chart = page => page.locator('svg.chart');
const chip = (page, key) => page.locator('button[data-series=' + key + ']');
const stats = (page, key) => chip(page, key).locator('> *').allTextContents().then(row => row.slice(1));
const hits = page => page.locator('.hit[data-value]').evaluateAll(nodes => nodes.map(({dataset}) =>
  [new Date(dataset.time).getUTCSeconds(), dataset.series, Number(dataset.value)]).sort((a, b) =>
    a[0] - b[0] || a[1].localeCompare(b[1])));
let browser;

before(async () => { browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true}); });
after(async () => { await browser?.close(); });

async function open(t, {kind = 'stacked_area', samples = frames, resets = [], smooth = false, span = 25, corrupt} = {}) {
  const area = kind !== 'stacked_area' || smooth === 'default' ? '' :
    smooth ? 'smoothing_missing: zero\n    smoothing_px: 1000' : 'smoothing_px: 0';
  const engine = await launch(t, family, {resetFamily, graphsYAML: `graphs:
  - name: Transactions
    family: ${family}
    chart: ${kind}
    rate: true
    reset_family: ${resetFamily}
    ${area}
`});
  engine.useSnapshots(samples, resets);
  const page = await browser.newPage({viewport: {width: 1280, height: 920}});
  page.setDefaultTimeout(5000);
  const errors = [];
  page.on('pageerror', error => errors.push(error.message));
  t.after(async () => {
    await page.close();
    assert.deepEqual(errors, []);
  });
  const address = start => engine.origin + '/agents/default/?' + new URLSearchParams({
    from: time(start), to: time(span), refresh: 'off',
  });
  await page.goto(address(0));
  if (corrupt) await page.evaluate(fault => {
    document.addEventListener('htmx:afterSwap', event => {
      const payload = event.detail.target.querySelector('.dynamic-zoom-data');
      const data = JSON.parse(payload.textContent);
      switch (fault) {
        case 'missing projection': delete data.rates; break;
        case 'short row': data.rates[1].pop(); break;
        case 'returning key': data.rates[3][1] = 0; break;
        case 'negative rate': data.rates[2][0] = -1; break;
        case 'wrong type': data.snapshots[0].value_type = 'gauge'; break;
        default: throw new Error('Unknown coverage fault');
      }
      payload.textContent = JSON.stringify(data);
    }, {capture: true, once: true});
  }, corrupt);
  await showGraphs(page);
  await page.locator('.legend-toggle').click();
  return {page, address, reads: () => engine.requests.filter(request => request.kind === 'dynamic').length};
}

test('zoom drops the first pair locally and matches a fresh inclusive range, Reset and standalone', async t => {
  const {page, reads, address} = await open(t);
  assert.deepEqual(await hits(page), full);
  assert.deepEqual(await stats(page, 'A'), ['2.00/s', '2.00/s', '5.00/s', '3.33/s']);
  const before = reads();
  assert.equal(before, 2);
  // Allow for Chromium rounding mouse coordinates just past a sample.
  await dragChart(page, chart(page), 15 / 25 - 0.0001, 1.01);
  assert.equal(reads(), before, 'covered zoom must reuse the counter and reset results');
  const start = Date.parse(await chart(page).getAttribute('data-from'));
  assert.ok(start > Date.parse(time(14)) && start <= Date.parse(time(15)), 'second 15 is the first included snapshot');
  assert.deepEqual(await hits(page), full.slice(-2));
  assert.deepEqual(await stats(page, 'A'), Array(4).fill('2.00/s'));
  assert.equal(await page.locator('.stack-mark').count(), 2);
  await page.locator('.hit[data-series=A]').hover();
  assert.equal(await page.locator('.chart-tooltip .reading-row[data-hovered]').innerText(), 'A · 2.00/s');
  await page.locator('#dashboard-reset').click();
  assert.deepEqual(await hits(page), full);
  assert.equal(reads(), before);
  assert.equal(await page.locator('.empty-hit').count(), 0);
  assert.equal(await page.locator('.stack-mark').count(), 2);
  await page.locator('.hit[data-series=B][data-value="0"]').hover();
  assert.equal(await page.locator('.chart-tooltip .reading-row[data-hovered]').innerText(), 'B · 0.00/s');
  await chip(page, 'A').click();
  assert.deepEqual(await hits(page), full.filter(row => row[1] === 'A'));
  const hidden = ['1.00/s', '0.00/s', '1.00/s', '0.50/s'];
  assert.deepEqual(await stats(page, 'B'), hidden);
  assert.equal(reads(), before);
  const swapped = page.waitForResponse(response => response.url().includes('/panels/Transactions'));
  await page.getByRole('button', {name: 'Refresh', exact: true}).click();
  await swapped;
  await page.locator('.dynamic-zoom-data').waitFor({state: 'attached'});
  assert.deepEqual(await stats(page, 'B'), hidden);
  assert.equal(reads(), before + 2);
  await page.goto(address(15));
  await showGraphs(page);
  assert.deepEqual(await hits(page), full.slice(-2));
  await page.goto(await page.locator('.chart-open').evaluate(link => link.href));
  assert.deepEqual(await hits(page), full.slice(-2));
  assert.deepEqual(await stats(page, 'A'), Array(4).fill('2.00/s'));
});

for (const kind of ['line', 'stacked_bar']) {
  test(kind + ' clears Current on a rising counter across reset', async t => {
    const start = Date.parse(from) / 1000;
    const {page, reads} = await open(t, {kind, samples: [counter(0, 100, 40), counter(5, 130, 50)],
      resets: [snapshot(time(5), [['A', start + 2], ['B', start - 1]])]});
    assert.deepEqual(await hits(page), [[5, 'B', 2]]);
    assert.deepEqual(await stats(page, 'A'), missing);
    await chip(page, 'A').click();
    assert.equal(reads(), 2);
    assert.match(await page.locator('.empty-plot').innerText(), /No data in the selected period/);
    assert.deepEqual(await stats(page, 'A'), missing);
    assert.deepEqual(await stats(page, 'B'), Array(4).fill('2.00/s'));
    const restore = page.getByRole('button', {name: 'Show all series', exact: true});
    assert.ok(await restore.isVisible(), 'a selected baseline must allow recovery of hidden readings');
    await restore.click();
    assert.deepEqual(await hits(page), [[5, 'B', 2]]);
    assert.equal(reads(), 2);
  });
}

test('a rate gap clears Current but retains earlier valid statistics and an isolated zero', async t => {
  const {page, reads} = await open(t, {samples: frames.slice(0, 4)});
  await chip(page, 'B').click();
  assert.equal(reads(), 2);
  assert.deepEqual(await hits(page), [[5, 'B', 0]]);
  assert.equal(await page.locator('.stack-mark, .stack-zero, .stack-layer').count(), 0);
  assert.deepEqual(await stats(page, 'B'), ['—', '0.00/s', '0.00/s', '0.00/s']);
  assert.deepEqual(await stats(page, 'A'), ['—', '3.00/s', '5.00/s', '4.00/s']);
});

test('smoothed estimates omit the measured rate and leave original statistics intact', async t => {
  const {page} = await open(t, {smooth: true, samples: [counter(0, 100), counter(5, 125, 40), counter(10, 140, 50)]});
  const estimate = page.locator('.hit[data-series=B][data-smoothed]:not([data-value])');
  for (let i = 0; i < 2; i++) {
    await estimate.hover();
    assert.match(await page.locator('.chart-tooltip .reading-row[data-hovered]').innerText(), /^B · — \(\d+\.\d\d\/s\)$/);
    assert.deepEqual(await stats(page, 'B'), Array(4).fill('2.00/s'));
    if (!i) {
      await chip(page, 'A').click();
      await chip(page, 'A').click();
    }
  }
});

const smoothed = (page, key) => page.locator('.hit[data-series=' + key + ']').evaluateAll(nodes =>
  nodes.map(({dataset}) => [dataset.value, dataset.smoothed]));

test('dense rate smoothing separates occupied means across a decrease on resize', async t => {
  const samples = [counter(0, 100, 0), counter(0.5, 102.5, 0.5), counter(1, 102.5, 1),
    counter(1.5, 0, 1.5), counter(2, 1, 3)];
  for (let i = 3; i <= 3001; i++) samples.push(snapshot(time(i), [], 'counter'));
  const {page, reads} = await open(t, {samples, smooth: 'default', span: 4000});
  const before = reads();
  for (const width of [1280, 1750]) {
    await page.setViewportSize({width, height: 920});
    await page.evaluate(() => new Promise(done => requestAnimationFrame(() => requestAnimationFrame(done))));
    assert.deepEqual(await smoothed(page, 'A'), [['2.5', '2.50/s'], ['2', '2.00/s']]);
    const peer = await smoothed(page, 'B');
    assert.deepEqual(peer.map(([value]) => value), ['1', '3']);
    assert.notEqual(peer[0][1], '1.00/s', 'the unbroken peer should still be smoothed');
    assert.equal(reads(), before);
  }
});

for (const marker of [false, true]) {
  test('shared rate smoothing isolates a ' + (marker ? 'gauge reset' : 'decrease') + ' after local zoom', async t => {
    const after = marker ? 150 : 1;
    const samples = [counter(5, 100, 1), counter(10, 125, 6), counter(15, after, 16), counter(20, after + 10, 31)];
    const resets = marker ? [snapshot(time(15), [['A', Date.parse(time(12)) / 1000]])] : [];
    const {page, reads} = await open(t, {samples, resets, smooth: true});
    for (const zoom of [false, true]) {
      if (zoom) await dragChart(page, chart(page), 0.1, 0.95);
      assert.equal(reads(), 2);
      assert.deepEqual(await smoothed(page, 'A'), [['5', '5.00/s'], ['2', '2.00/s']]);
      assert.deepEqual(await smoothed(page, 'B'), [['1', '1.00/s'], ['2', '2.00/s'], ['3', '3.00/s']]);
    }
    await chip(page, 'B').click();
    assert.notEqual((await smoothed(page, 'B'))[0][1], '1.00/s', 'a hidden reset must not cut a visible window');
    assert.equal(reads(), 2);
  });
}

for (const corrupt of ['missing projection', 'short row', 'returning key', 'negative rate', 'wrong type']) {
  test('invalid rate coverage forces a verified fetch for ' + corrupt, async t => {
    const {page, reads} = await open(t, {corrupt});
    await chip(page, 'A').click();
    await page.locator('button[data-series=B][aria-pressed=false]').waitFor({state: 'attached'});
    assert.equal(reads(), 4);
    assert.deepEqual(await hits(page), full.filter(row => row[1] === 'A'));
  });
}
