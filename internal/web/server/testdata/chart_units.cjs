const assert = require('node:assert/strict');
const {before, after, test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {dragChart, showGraphs} = require('./dashboard_fixture.cjs');
const {family, from, launch, sample, to, view} = require('./dynamic_fixture.cjs');

const longUnit = '<b>calls/second & ' + 'measurements per interval '.repeat(24) + '</b>';
const graphsYAML = unit => `graphs:
  - name: Percent
    metric: total
    unit: "%"
  - name: Plain
    metric: total
    unit: "  "
  - name: Family
    family: ${family}
    unit: ${JSON.stringify(unit)}
`;
let browser;
before(async () => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(() => browser?.close());

async function checkUnit(panel, expected) {
  const label = panel.locator('.chart-unit');
  assert.equal(await label.count(), 1, 'one unit beside the plotted values');
  assert.equal(await label.textContent(), expected);
  assert.equal(await label.locator('*').count(), 0);
  assert.equal(await label.getAttribute('title'), expected);
  const bounds = await panel.evaluate(el => {
    const label = el.querySelector('.chart-unit');
    const rect = label.getBoundingClientRect();
    const grids = Array.from(el.querySelectorAll('svg.chart .grid'), line => line.getBoundingClientRect().y);
    const ticks = Array.from(el.querySelectorAll('.label-y'), tick => tick.getBoundingClientRect().left);
    const styles = getComputedStyle(label);
    return {gap: Math.min(...ticks) - rect.right, top: rect.top, bottom: rect.bottom,
      width: rect.width, plotWidth: el.querySelector('.grid').getBoundingClientRect().width,
      plotTop: Math.min(...grids), plotBottom: Math.max(...grids),
      writing: styles.writingMode, orientation: styles.textOrientation,
      rotation: styles.transform, clipped: label.scrollHeight > label.clientHeight};
  });
  assert.ok(bounds.width < 25 && bounds.plotWidth > 150, JSON.stringify(bounds));
  assert.ok(bounds.gap >= 1, JSON.stringify(bounds));
  assert.ok(Math.abs((bounds.top + bounds.bottom - bounds.plotTop - bounds.plotBottom) / 2) < 4, JSON.stringify(bounds));
  assert.equal(bounds.writing, 'vertical-rl');
  assert.equal(bounds.orientation, 'sideways');
  assert.equal(bounds.rotation, 'matrix(-1, 0, 0, -1, 0, 0)');
  if (expected.length > 100) assert.ok(bounds.clipped);
}

test('dashboard unit stays beside numeric ticks through compact mode, local zoom and refresh', async t => {
  const fixture = await launch(t, family, {graphsYAML: graphsYAML(longUnit)});
  const page = await browser.newPage({viewport: {width: 1440, height: 900}});
  t.after(() => page.close());
  await page.goto(fixture.origin + view);
  await showGraphs(page);
  const percent = page.locator('[data-panel="Percent"]');
  const chart = percent.locator('svg.chart');
  const plain = page.locator('[data-panel="Plain"]');
  await checkUnit(percent, '%');
  assert.equal(await plain.locator('.chart-unit').count(), 0);
  const unlabelledBox = await plain.locator('svg.chart').boundingBox();
  const labelledBox = await chart.boundingBox();
  assert.ok(labelledBox.width < unlabelledBox.width);
  assert.ok(Math.abs(labelledBox.height - unlabelledBox.height) < 1);
  assert.ok(Math.abs((await chart.locator('.label-x').first().boundingBox()).y -
    (await plain.locator('.label-x').first().boundingBox()).y) < 1);
  await percent.locator('.compact-toggle').click();
  await checkUnit(percent, '%');
  const mark = fixture.requests.length;
  await dragChart(page, chart, 0.01, 0.92);
  await page.waitForURL(url => url.searchParams.has('zoom.from'));
  assert.equal(fixture.requests.length, mark);
  await checkUnit(percent, '%');

  fixture.useSnapshots([]);
  await page.locator('#refresh-now').click();
  await percent.locator('.empty-plot').waitFor();
  assert.equal(await percent.locator('.chart-unit').count(), 0);
  fixture.useSnapshots(sample);
  await page.locator('#refresh-now').click();
  await chart.waitFor();
  await checkUnit(percent, '%');
});

for (const [kind, unit] of [
  ['long', longUnit], ['multiline', longUnit.replaceAll(' per ', '\nper ')], ['mixed-script', 'CPU \u4ef6/\u79d2'],
]) {
  test(`focused family retains a bounded ${kind} unit on filter and narrow resize`, t => checkFocusedUnit(t, unit));
}

async function checkFocusedUnit(t, unit) {
  const fixture = await launch(t, family, {graphsYAML: graphsYAML(unit)});
  const page = await browser.newPage({viewport: {width: 960, height: 700}});
  t.after(() => page.close());
  await page.goto(fixture.origin + '/agents/default/chart?' + new URLSearchParams({from, to, panel: 'Family', refresh: 'off'}));
  const panel = page.locator('[data-panel="Family"]');
  await panel.locator('.label-y').first().waitFor();
  await checkUnit(panel, unit);
  const series = panel.locator('.legend-chip button').first();
  const requests = fixture.requests.length;
  await series.click({modifiers: ['Control']});
  assert.equal(await series.getAttribute('aria-pressed'), 'false');
  assert.equal(fixture.requests.length, requests);
  await page.setViewportSize({width: 375, height: 640});
  await page.waitForFunction(() => {
    const svg = document.querySelector('svg.chart');
    return svg && Math.abs(svg.viewBox.baseVal.width - svg.getBoundingClientRect().width) < 1;
  });
  await checkUnit(panel, unit);
}
