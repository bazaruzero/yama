const assert = require('node:assert/strict');
const {test} = require('node:test');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {launch} = require('./web_fixture.cjs');
const {fixtureSource, descriptor, pointHeaders, serveSource} = require('./source_fixture.cjs');

const from = '2026-01-01T00:00:00.123456789Z';
const to = '2026-01-01T01:00:00.987654321Z';
const stamp = i => '2026-01-01T00:' + String(i).padStart(2, '0') + ':30.000000123Z';
const hostile = '<img src=x onerror="window.compromised=true">\r\n<&>';
const fields = [{name: 'id', type: 'text'}, {name: hostile, type: 'text'}, {name: 'done', type: 'number'}];
const reading = (timestamp, rows, schema = fields) => ({
  timestamp, type: 'text', value: JSON.stringify({format: 'yama.records.v1', key: 'id', fields: schema, rows}),
});
const active = reading(stamp(24), [['P1', hostile, 0], ['P2', '', 1.25]]);
const empty = reading(stamp(25), []);
const earlier = reading(stamp(0), [['scanning', 'P1']], [{name: 'phase', type: 'text'}, fields[0]]);
const atStart = {...earlier, timestamp: from};
const full = Array.from({length: 256}, (_, i) => [String(i).padStart(3, '0'), 'working', i]);
const later = [empty, active, ...Array.from({length: 23}, (_, i) => reading(stamp(23 - i), full))];
const cursor = 'opaque +/%&#=';
const graphs = [{name: 'Work', format: 'records', metric: 'work', category: 'Activity'}];

for (const standalone of [false, true]) {
  test('complete, refresh and inspect records in ' + (standalone ? 'a separate tab' : 'a category'), async t => {
    const requests = [], errors = [];
    let source = fixtureSource, current = active;
    const origin = await launch(t, graphs, (req, res) => {
      const url = new URL(req.url, 'http://127.0.0.1');
      if (serveSource(url, res, source)) return;
      const query = Object.fromEntries(url.searchParams);
      requests.push({path: url.pathname, ...query});
      const send = (code, body) => res.writeHead(code, pointHeaders(source)).end(JSON.stringify(body));
      if (query.source !== source.source_id) return send(409, {error: 'source changed'});
      if (url.pathname === '/api/v1/metrics/work/latest') {
        return current ? send(200, current) : send(404, {error: 'no stored value'});
      }
      if (url.pathname === '/api/v1/metrics/work/history') {
        return send(200, {at_start: atStart, at_end: empty,
          records: query.cursor ? [earlier] : later, next: query.cursor ? '' : cursor});
      }
      send(404, {});
    });
    const browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
    t.after(() => browser.close());
    const page = await browser.newPage({timezoneId: 'Europe/Moscow', viewport: {width: standalone ? 390 : 1320, height: 850}});
    page.setDefaultTimeout(5000);
    page.on('pageerror', e => errors.push(e.message));
    page.on('request', r => { if (new URL(r.url()).origin !== origin) errors.push('off-origin request'); });
    const query = new URLSearchParams({from, to, refresh: 'off'});
    await page.goto(origin + '/agents/default/' + (standalone ? 'chart?panel=Work&' : '?') + query);
    if (!standalone) {
      assert.deepEqual(requests, []);
      await page.locator('summary').first().click();
    }
    const panel = page.locator('[data-panel=Work]');
    const table = panel.locator('.records-table');
    await table.waitFor();
    assert.deepEqual(requests, [{path: '/api/v1/metrics/work/latest', source: source.source_id, to}]);
    assert.deepEqual(await table.locator('th').allTextContents(), ['id', hostile, 'done']);
    assert.deepEqual(await table.locator('td').allTextContents(), ['P1', hostile, '0', 'P2', 'Empty string', '1.25']);
    assert.equal(await panel.locator('.table-updated time').getAttribute('datetime'), active.timestamp);
    assert.equal(await panel.locator('.table-cutoff time').getAttribute('datetime'), to);
    assert.equal(await panel.locator('.chart-tooltip,.legend,.compact-toggle,.zoom-reset,img').count(), 0);
    const refresh = async point => {
      current = point;
      await panel.locator('.panel-body').evaluate(el => htmx.trigger(el, 'refreshTick'));
      await page.waitForFunction(() => !document.querySelector('.htmx-request, .htmx-settling'));
    };
    if (standalone) {
      const wide = [fields[0], ...Array.from({length: 31}, (_, i) => ({name: 'N' + i, type: 'number'}))];
      const values = full.map(([id]) => [id, ...Array.from({length: 31}, (_, i) => i)]);
      const large = reading(stamp(24), values, wide);
      await refresh(large);
      const viewport = panel.locator('.table-scroll');
      const position = () => viewport.evaluate(el => [el.scrollLeft, el.scrollTop]);
      await viewport.evaluate(el => el.scrollTo(el.scrollWidth, el.scrollHeight));
      const corner = await position();
      assert.ok(corner.every(n => n > 0), 'large snapshot scrolls inside the panel');
      const last = table.locator('td').last();
      assert.equal(await last.textContent(), '30');
      assert.ok(await last.evaluate(el => el.getBoundingClientRect().right <= innerWidth));
      assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
      await refresh(large);
      assert.deepEqual(await position(), corner);
    }
    await refresh(empty);
    await panel.getByText('No records', {exact: true}).waitFor();
    assert.equal(await table.locator('tbody tr').count(), 0);
    const drawer = page.locator('#metric-history');
    const detail = drawer.locator('.history-snapshot');
    const history = panel.locator('.table-history');
    await history.click();
    const options = drawer.locator('.history-scroll tbody button');
    await options.first().waitFor();
    assert.equal(await options.count(), 25);
    assert.equal(await drawer.locator('.records-table').count(), 0);
    await options.nth(1).click();
    assert.deepEqual(await detail.locator('td').allTextContents(), ['P1', hostile, '0', 'P2', 'Empty string', '1.25']);
    await options.nth(2).click();
    assert.equal(await drawer.locator('.records-table tbody tr').count(), 256);
    const refreshed = reading(stamp(30), [['P3', 'new operation', 12]]);
    await refresh(refreshed);
    assert.equal(await drawer.locator('.records-table tbody tr').count(), 256);
    await drawer.locator('.history-older').click();
    await drawer.getByText('Records 26–26').waitFor();
    assert.equal(await detail.locator('td').count(), 0);
    await options.first().click();
    assert.deepEqual(await detail.locator('th').allTextContents(), ['phase', 'id']);
    assert.deepEqual(await detail.locator('td').allTextContents(), ['scanning', 'P1']);
    await drawer.locator('.history-bounds button').last().click();
    await detail.getByText('No records', {exact: true}).waitFor();
    await drawer.locator('.history-bounds button').first().click();
    assert.equal(await detail.locator('time').getAttribute('datetime'), from);
    await drawer.locator('.history-newer').click();
    await drawer.getByText('Records 1–25').waitFor();
    const pages = requests.filter(r => r.path.endsWith('/history'));
    assert.deepEqual(pages.map(p => p.cursor), [undefined, cursor, undefined]);
    assert.ok(pages.every(p => p.from === from && p.to === to && p.source === fixtureSource.source_id));
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth && !window.compromised));
    assert.equal(await drawer.locator('img').count(), 0);
    await page.keyboard.press('Escape');
    assert.equal(await history.evaluate(el => el === document.activeElement), true);
    assert.deepEqual(await table.locator('td').allTextContents(), ['P3', 'new operation', '12']);
    await refresh(null);
    await panel.locator('.table-missing').waitFor();
    await refresh({...active, value: 'PRIVATE'});
    await panel.locator('.table-unavailable').waitFor();
    assert.equal(await panel.locator('[data-updated-at]').count(), 0);
    await history.click();
    await options.first().waitFor();
    source = descriptor('second.postgres', 5432, 'other');
    await drawer.locator('.history-older').click();
    await page.waitForURL(url => url.searchParams.get('source') === source.source_id);
    assert.ok(await drawer.isHidden());
    assert.deepEqual(errors, []);
  });
}
