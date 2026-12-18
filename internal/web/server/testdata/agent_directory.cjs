#!/usr/bin/env node
const assert = require('node:assert/strict');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rm, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {hostname, tmpdir} = require('node:os');
const path = require('node:path');
const {before, after, test} = require('node:test');
const {setTimeout: delay} = require('node:timers/promises');
const {chromium} = require(process.env.PLAYWRIGHT_MODULE || 'playwright');
const {descriptor, fixtureSource, pointHeaders, serveSource} = require('./source_fixture.cjs');
const {showGraphs} = require('./dashboard_fixture.cjs');

let browser;
before(async () => {
  browser = await chromium.launch({executablePath: process.env.CHROME_PATH, headless: true});
});
after(async () => browser?.close());

const host = '127.0.0.1';
async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

async function backend(t, value) {
  const state = {source: fixtureSource, checks: 0, reads: 0, cancelled: 0};
  const server = http.createServer(async (request, response) => {
    const url = new URL(request.url, 'http://' + host);
    if (url.pathname === '/api/v1/source') {
      state.checks++;
      response.on('close', () => { if (!response.writableEnded) state.cancelled++; });
      if (state.hold) await state.hold;
      return serveSource(url, response, state.source);
    }
    if (url.pathname !== '/api/v1/metrics/reads/data') return response.writeHead(404).end();
    state.reads++;
    if (url.searchParams.get('source') !== state.source?.source_id) return response.writeHead(409).end();
    const points = ['from', 'to'].map(key => ({timestamp: url.searchParams.get(key), value}));
    response.writeHead(200, pointHeaders(state.source)).end(JSON.stringify(points));
  });
  state.port = await listen(server);
  t.after(() => { server.close(); server.closeAllConnections(); });
  return state;
}

async function directory(t, agents, interval = '30s') {
  const dir = await mkdtemp(path.join(tmpdir(), 'yama-directory-'));
  const config = path.join(dir, 'webui.yaml'), graphs = path.join(dir, 'graphs.yaml');
  const reservation = http.createServer(), port = await listen(reservation);
  reservation.close();
  const origin = 'http://' + host + ':' + port;
  await writeFile(config, JSON.stringify({
    agents, ui: {listen: host + ':' + port}, refresh: {agent_healthcheck_interval: interval},
  }));
  await writeFile(graphs, 'graphs:\n  - name: Readings\n    metric: reads\n');
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  const web = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  const context = await browser.newContext();
  context.setDefaultTimeout(8000);
  const errors = [];
  context.on('page', page => page.on('pageerror', error => errors.push(error.message)));
  context.on('request', req => {
    if (new URL(req.url()).origin !== origin) errors.push('off-origin: ' + req.url());
  });
  t.after(async () => {
    await context.close();
    if (web.pid && web.exitCode === null) {
      const stopped = once(web, 'exit');
      web.kill();
      await stopped;
    }
    await rm(dir, {recursive: true, force: true});
    assert.deepEqual(errors, []);
  });
  let output = '';
  web.stderr.on('data', chunk => { output += chunk; });
  const deadline = Date.now() + 5000;
  while (!output.includes('dashboard listening')) {
    if (web.exitCode !== null || Date.now() > deadline) throw Error(output || 'Startup timeout');
    await delay(25);
  }
  const page = await context.newPage();
  return {page, origin};
}

const button = (scope, name) => scope.getByRole('button', {name, exact: typeof name === 'string'});
const row = (page, id) => page.locator('tbody tr').filter({has: page.getByRole('link', {name: id, exact: true})});
const label = (scope, text) => scope.getByText(text, {exact: true}).waitFor();
const ids = page => page.locator('tbody a:visible').allTextContents();

async function expectRefresh(refresh, busy, reducedMotion = false) {
  assert.ok(await refresh.isVisible(), 'Refresh keeps its accessible name');
  const arrows = refresh.locator('svg'), text = refresh.locator('span');
  const visible = part => part.evaluate(el => el.checkVisibility({checkOpacity: true, checkVisibilityCSS: true}));
  assert.equal(await visible(arrows), busy, 'only manual checks show arrows');
  assert.equal(await visible(text), !busy, 'the label and arrows never show together');
  assert.equal(await refresh.getAttribute('aria-busy'), busy ? 'true' : null);
  const box = await refresh.boundingBox(), content = await (busy ? arrows : text).boundingBox();
  assert.ok(Math.abs(content.x + content.width / 2 - box.x - box.width / 2) < 1, 'centered horizontally');
  assert.ok(Math.abs(content.y + content.height / 2 - box.y - box.height / 2) < 1, 'centered vertically');
  if (busy) {
    assert.deepEqual(await arrows.evaluate(el => [getComputedStyle(el).width, getComputedStyle(el).height]), ['16px', '16px']);
    const cycles = await arrows.evaluate(el => el.getAnimations().map(a => a.effect.getTiming().duration));
    assert.deepEqual(cycles, reducedMotion ? [] : [1050]);
  }
}

// Headless Chromium keeps tabs visible even when a second tab is active.
async function controlVisibility(page, initiallyHidden) {
  await page.addInitScript(hidden => {
    Object.defineProperty(document, 'hidden', {value: hidden, writable: true});
  }, initiallyHidden);
  return hidden => page.evaluate(value => {
    document.hidden = value;
    document.dispatchEvent(new Event('visibilitychange'));
  }, hidden);
}

const views = [
  ['/', 'YAMA Agents'],
  ['/agents/primary/?refresh=off', 'YAMA Dashboard'],
  ['/agents/primary/chart?panel=Readings&refresh=off', 'Readings — YAMA'],
];

test('the home logo responds to hover and keyboard focus without moving the header', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  await page.emulateMedia({reducedMotion: 'reduce'});
  for (const [route, title] of views) {
    await t.test(title, async () => {
      await page.mouse.move(0, 0);
      await page.goto(origin + route);
      const link = page.getByRole('link', {name: 'YAMA — Yet Another Monitoring Agent', exact: true});
      assert.equal(await link.getAttribute('href'), '/');
      const logo = link.locator('img');
      await logo.evaluate(image => image.decode());
      const geometry = () => Promise.all([page.locator('header').first().boundingBox(), logo.boundingBox()]);
      const initial = await geometry(), normal = await logo.screenshot();
      await link.hover();
      assert.ok(!normal.equals(await logo.screenshot()), 'hover changes the artwork');
      assert.deepEqual(await geometry(), initial);
      await page.mouse.move(0, 0);
      assert.ok(normal.equals(await logo.screenshot()), 'leaving restores the artwork');
      await page.keyboard.press('Tab');
      assert.ok(await link.evaluate(el => el.matches(':focus-visible') && parseFloat(getComputedStyle(el).outlineWidth) > 0));
      assert.ok(!normal.equals(await logo.screenshot()), 'keyboard focus changes the artwork');
      assert.deepEqual(await geometry(), initial);
      if (route !== '/') {
        await page.keyboard.press('Enter');
        await page.waitForURL(origin + '/');
      }
    });
  }
});

test('each tab has the same locally decodable SVG icon even during an outage', async t => {
  const agent = await backend(t, 17);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  for (const source of [fixtureSource, null]) {
    agent.source = source;
    for (const [route, title] of views) {
      await page.goto(origin + route);
      assert.equal(await page.title(), title);
      const icon = page.locator('head link[rel="icon"][type="image/svg+xml"]');
      assert.equal(await icon.count(), 1, title);
      assert.equal(await icon.evaluate(el => el.href), origin + '/static/favicon.svg?v=1');
      await icon.evaluate(async el => {
        const image = new Image(16, 16);
        image.src = el.href;
        await image.decode();
      });
    }
  }
});

test('directory header keeps controls beside the logo and results directly below', async t => {
  const agent = await backend(t);
  const agents = Object.fromEntries(Array.from({length: 100}, (_, i) => ['id' + i, {host, port: agent.port}]));
  const {page, origin} = await directory(t, agents);
  await page.goto(origin);
  await button(page, /UP\s*100/).waitFor();
  const endpoint = page.locator('#caption code');
  await endpoint.evaluate(el => el.textContent = 'web-monitor-001:18181');
  const controls = ['#search', '#env', '#group', '.status-switch', '#expand', '#refresh'];
  const labelsFit = () => page.evaluate(() => {
    const canvas = document.createElement('canvas').getContext('2d');
    return ['search', 'env', 'group'].every(id => {
      const el = document.getElementById(id), style = getComputedStyle(el);
      canvas.font = style.font;
      const text = el.placeholder || el.selectedOptions[0].text;
      const inset = ['paddingLeft', 'paddingRight', 'borderLeftWidth', 'borderRightWidth']
        .reduce((sum, key) => sum + parseFloat(style[key]), 0);
      return canvas.measureText(text).width <= el.getBoundingClientRect().width - inset;
    });
  });
  for (const width of [1500, 1920, 1280]) {
    await page.setViewportSize({width, height: 900});
    const box = selector => page.locator(selector).boundingBox();
    const logo = await box('.dashboard-logo');
    assert.equal(logo.height, 68);
    const hostBox = await box('#caption'), stamp = await box('.stamp');
    let right = hostBox.x + hostBox.width;
    for (const selector of controls) {
      const rect = await box(selector);
      assert.ok(rect.y >= logo.y && rect.y + rect.height <= logo.y + logo.height, selector + ' beside logo at ' + width);
      if (width === 1280) continue;
      assert.ok(rect.x > right && rect.x + rect.width <= width, selector + ' in order at ' + width);
      assert.ok(Math.abs(rect.y + rect.height / 2 - logo.y - logo.height / 2) < 1, selector + ' centered');
      right = rect.x + rect.width;
    }
    assert.equal(hostBox.x, stamp.x);
    assert.ok(hostBox.y + hostBox.height <= stamp.y);
    assert.ok(await labelsFit(), 'default labels fit at ' + width);
    const header = await box('header');
    assert.equal((await box('.groupbar')).y - header.y - header.height, 12);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  }
  assert.doesNotMatch(await page.locator('body').innerText(), /\d+ agents?\s*·\s*\d+ groups?/i);
  await page.setViewportSize({width: 1500, height: 900});
  await button(page, /^UP\b/).click();
  assert.ok(await labelsFit(), 'search hint fits with active filters');
  await button(page, 'Clear filters').click();
  await endpoint.evaluate(el => el.textContent = 'long'.repeat(35) + ':18181');
  await page.getByRole('searchbox').fill('id');
  await button(page, 'Collapse all').click();
  for (const width of [1500, 1024, 880, 390, 320]) {
    await page.setViewportSize({width, height: 900});
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    assert.ok(await page.getByText('Web UI', {exact: true}).isVisible());
    assert.ok(await endpoint.evaluate(el => el.getBoundingClientRect().bottom <= document.querySelector('.stamp').getBoundingClientRect().top));
    assert.ok(await button(page, 'Clear filters').isVisible());
  }
  await page.getByLabel('Sort agents').selectOption('id:-1');
  await button(page, 'Expand all').click();
  assert.equal((await ids(page))[0], 'id99');
  await button(page, 'Clear filters').click();
  assert.equal(await page.getByRole('searchbox').inputValue(), '');
  assert.deepEqual(await ids(page), []);
});

test('the fast result arrives during a slow check, and loss distinguishes a retained source from no history', async t => {
  const fast = await backend(t), slow = await backend(t);
  const gate = Promise.withResolvers();
  slow.hold = gate.promise;
  slow.source = null;
  t.after(gate.resolve);
  const {page, origin} = await directory(t, {fast: {host, port: fast.port}, slow: {host, port: slow.port}});
  await page.emulateMedia({reducedMotion: 'no-preference'});
  await page.goto(origin + '/chart?panel=Readings&x=%2f&x=a');
  await page.locator('.groupbar').click();
  assert.equal(await page.getByRole('table').count(), 1);
  await label(row(page, 'fast'), 'UP');
  await label(row(page, 'slow'), 'Checking');
  const refresh = button(page, 'Refresh');
  assert.ok(await refresh.isDisabled());
  await expectRefresh(refresh, false);
  const checked = page.locator('#checked');
  assert.equal(await checked.innerText(), '—');
  assert.equal(await row(page, 'slow').locator('a').getAttribute('href'), '/agents/slow/chart?panel=Readings&x=%2f&x=a');
  gate.resolve();
  await label(row(page, 'slow'), 'Unavailable');
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  await expectRefresh(refresh, false);
  const idleBox = await refresh.boundingBox();
  assert.match(await checked.innerText(), /^\d\d:\d\d:\d\d$/);
  assert.doesNotMatch(await page.locator('header').innerText(), /Next check/i);
  assert.equal(await page.locator('header .clock').count(), 0);
  const finished = await checked.getAttribute('datetime');
  const next = Promise.withResolvers();
  t.after(next.resolve);
  slow.hold = next.promise;
  fast.source = null;
  await refresh.click();
  await label(row(page, 'fast'), 'DOWN');
  await expectRefresh(refresh, true);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  assert.equal(await checked.getAttribute('datetime'), finished);
  next.resolve();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  await expectRefresh(refresh, false);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  assert.notEqual(await checked.getAttribute('datetime'), finished);
  assert.match(await row(page, 'fast').innerText(), /fixture.postgres:5432\/observations[\s\S]*Last known · \d\d:\d\d:\d\d/);
  fast.source = descriptor('new.test', 5432, 'newDB');
  await button(page, 'Refresh').click();
  await label(row(page, 'fast'), 'new.test:5432/newDB');
  assert.doesNotMatch(await row(page, 'fast').innerText(), /Last known/);
  assert.equal(fast.reads + slow.reads, 0);
  await row(page, 'slow').locator('a').press('Enter');
  await page.waitForURL(origin + '/agents/slow/chart?panel=Readings&x=%2f&x=a');
  await page.locator('h1 a').click();
  await page.waitForURL(origin + '/');
  assert.deepEqual(await ids(page), []);
  await page.locator('.groupbar').click();
  await label(row(page, 'fast'), 'UP');
});

test('a canceled manual check restores Refresh before the background check resumes', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  const hide = await controlVisibility(page, false);
  await page.setViewportSize({width: 320, height: 780});
  await page.emulateMedia({reducedMotion: 'reduce'});
  await page.goto(origin);
  await label(page.locator('.groupbar'), '1 UP');
  const refresh = button(page, 'Refresh');
  await expectRefresh(refresh, false);
  const idleBox = await refresh.boundingBox();
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  agent.hold = gate.promise;
  const pending = page.waitForRequest('**/status');
  await refresh.click();
  await pending;
  await expectRefresh(refresh, true, true);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  await hide(true);
  await expectRefresh(refresh, false);
  const resumed = page.waitForRequest('**/status');
  await hide(false);
  await resumed;
  await expectRefresh(refresh, false);
  gate.resolve();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
});

test('one agent starts collapsed on first visit and reload even after a successful check', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  await page.goto(origin);
  await label(page.locator('.groupbar'), '1 UP');
  assert.deepEqual(await ids(page), []);
  await page.locator('.groupbar').press('Enter');
  assert.deepEqual(await ids(page), ['primary']);
  await page.reload();
  await label(page.locator('.groupbar'), '1 UP');
  assert.deepEqual(await ids(page), []);
});

test('failed status requests retain the verified source until the frontend reports no history', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  const status = origin + '/agents/primary/status';
  const first = page.waitForResponse(status);
  await page.goto(origin);
  await page.locator('.groupbar').click();
  const primary = row(page, 'primary');
  const cells = primary.getByRole('cell');
  await label(primary, 'UP');
  const success = new Date((await (await first).json()).last_success).toISOString();
  async function refreshWith(reply) {
    await page.route(status, reply, {times: 1});
    await button(page, 'Refresh').click();
    await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
    await expectRefresh(button(page, 'Refresh'), false);
  }
  for (const failure of [
    route => route.abort(),
    route => route.fulfill({status: 503, json: {status: 'DOWN'}}),
    route => route.fulfill({contentType: 'application/json', body: '{'}),
    route => route.fulfill({json: {status: 'UP', source: 'invalid', last_success: 'bad timestamp'}}),
  ]) {
    await refreshWith(failure);
    assert.equal(await cells.nth(3).innerText(), 'DOWN');
    assert.match(await cells.nth(4).innerText(), /fixture\.postgres:5432\/observations\s+Last known · \d\d:\d\d:\d\d/);
    assert.equal(await primary.locator('time').getAttribute('datetime'), success);
  }
  // After a restart the server has no verified source for this ID.
  await refreshWith(route => route.fulfill({json: {status: 'DOWN'}}));
  await label(cells.nth(4), 'Unavailable');
  await refreshWith(route => route.abort());
  assert.doesNotMatch(await primary.innerText(), /Last known|fixture.postgres/);
});

test('keyboard disclosure, combined filters and counts survive manual checks', async t => {
  const good = await backend(t), bad = await backend(t);
  bad.source = null;
  const {page, origin} = await directory(t, {
    master: {host, port: good.port, group: 'East'},
    replica: {host, port: bad.port, group: 'West', environment: 'QA', description: '<b>Backup</b>'},
    staging: {host, port: good.port, group: 'West', environment: 'Dev'},
  });
  await page.goto(origin);
  assert.deepEqual(await ids(page), []);
  const east = page.locator('.groupbar[data-group="East"]');
  const west = page.locator('.groupbar[data-group="West"]');
  await button(page, /DOWN\s*1/).waitFor();
  await label(east, '1 UP');
  await label(west, '1 DOWN');
  assert.deepEqual(await ids(page), []);
  await button(page, 'Expand all').press('Enter');
  assert.deepEqual(await ids(page), ['master', 'replica', 'staging']);
  await button(page, 'Collapse all').press('Space');
  assert.deepEqual(await ids(page), []);
  await east.press('Enter');
  assert.deepEqual(await ids(page), ['master']);
  await page.keyboard.press('/');
  const search = page.getByRole('searchbox');
  assert.ok(await search.evaluate(el => el === document.activeElement));
  await search.fill('BACKUP ' + bad.port);
  assert.deepEqual(await ids(page), ['replica']);
  await label(page, '<b>Backup</b>');
  for (const [name, selector] of [['Agent status', '.status'], ['Metrics source', '.db']]) {
    const header = await button(page, name).boundingBox();
    const value = await row(page, 'replica').locator(selector).boundingBox();
    assert.ok(Math.abs(header.x - value.x) < 2, name + ' begins under its column header');
  }
  assert.ok(await row(page, 'replica').evaluate(tr => {
    const sheet = getComputedStyle(tr.closest('.sheet'));
    return sheet.overflow === 'clip' || sheet.overflow === 'hidden' ||
      parseFloat(getComputedStyle(tr.cells[0]).borderBottomLeftRadius) > 0;
  }), 'the single visible DOWN row respects the rounded table corners');
  await search.fill('observaTIONS');
  assert.deepEqual(await ids(page), ['master', 'staging']);
  await search.fill('rePLica');
  await page.getByLabel('Group', {exact: true}).selectOption('West');
  await button(page, 'Clear search').click();
  assert.deepEqual(await ids(page), ['replica', 'staging']);
  await search.fill('rePLica');
  await page.getByLabel('Environment', {exact: true}).selectOption('QA');
  await button(page, /DOWN\s*1/).click();
  await west.press('Space');
  await button(page, 'Refresh').click();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  assert.deepEqual(await ids(page), []);
  assert.match(await west.innerText(), /1 DOWN/);
  assert.equal(await search.inputValue(), 'rePLica');
  const status = page.getByRole('status');
  assert.equal(await status.count(), 1, 'empty-results live region is available before filtering');
  assert.equal(await status.textContent(), '');
  const changes = await status.evaluateHandle(el => {
    const messages = [];
    new MutationObserver(() => messages.push(el.textContent))
      .observe(el, {childList: true, subtree: true, characterData: true});
    return messages;
  });
  await search.fill('nowhere');
  assert.ok(await page.getByRole('heading', {name: 'No matching agents', level: 2}).isVisible());
  await button(page, 'Refresh').click();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  assert.deepEqual(await changes.jsonValue(), ['No matching agents']);
  await button(page, 'Clear filters').last().click();
  assert.equal(await status.textContent(), '');
  assert.equal(await search.inputValue(), '');
  assert.deepEqual(await ids(page), ['master']);
  await button(page, 'Expand all').click();
  assert.deepEqual(await ids(page), ['master', 'replica', 'staging']);
});

test('the five approved columns sort their own data and reordering keeps a focused link', async t => {
  const a = await backend(t), b = await backend(t);
  a.source = descriptor('zed.test', 5432, 'db');
  b.source = descriptor('alpha.test', 5432, 'db');
  const {page, origin} = await directory(t, {
    alpha: {host, port: a.port, environment: 'Test'},
    beta: {host, port: b.port, environment: 'Production'},
  });
  await page.goto(origin);
  await page.locator('.groupbar').click();
  const headers = page.locator('thead button');
  assert.deepEqual(await headers.allTextContents(), ['Agent', 'Environment', 'Agent endpoint', 'Agent status', 'Metrics source']);
  await button(page, /UP\s*2/).waitFor();
  const cells = row(page, 'alpha').getByRole('cell');
  assert.deepEqual(await cells.allInnerTexts(), ['alpha', 'Test', host + ':' + a.port, 'UP', 'zed.test:5432/db']);
  assert.ok((await cells.nth(4).boundingBox()).width > (await cells.nth(3).boundingBox()).width,
    'the database address has more room than the status badge');
  const forward = ['alpha', 'beta'], reverse = ['beta', 'alpha'];
  for (const [column, expected] of [[0, reverse], [1, reverse], [2, a.port < b.port ? forward : reverse], [4, reverse]]) {
    await headers.nth(column).click();
    assert.deepEqual(await ids(page), expected);
  }
  const status = headers.nth(3);
  await status.press('Enter');
  assert.deepEqual(await ids(page), forward);
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  b.source = null;
  b.hold = gate.promise;
  await button(page, 'Refresh').click();
  const link = row(page, 'beta').locator('a');
  await link.focus();
  gate.resolve();
  const betaCells = row(page, 'beta').getByRole('cell');
  await label(betaCells.nth(3), 'DOWN');
  await label(betaCells.nth(4), 'alpha.test:5432/db');
  assert.deepEqual(await ids(page), reverse);
  assert.ok(await link.evaluate(el => el === document.activeElement));
  await status.press('Space');
  assert.deepEqual(await ids(page), forward);

  const up = button(page, /^UP\b/);
  await up.click();
  const loss = Promise.withResolvers();
  t.after(loss.resolve);
  a.hold = loss.promise;
  a.source = null;
  await button(page, 'Refresh').click();
  await row(page, 'alpha').locator('a').focus();
  loss.resolve();
  await page.getByRole('heading', {name: 'No matching agents', level: 2}).waitFor();
  assert.ok(await up.evaluate(el => el === document.activeElement), 'focus returns to UP when its last row disappears');

  const recovery = Promise.withResolvers();
  t.after(recovery.resolve);
  a.hold = recovery.promise;
  a.source = fixtureSource;
  await button(page, 'Refresh').click();
  await button(page, 'Clear filters').last().focus();
  recovery.resolve();
  await label(row(page, 'alpha'), 'UP');
  assert.ok(await up.evaluate(el => el === document.activeElement), 'focus leaves the empty state when results return');
});

test('phone group totals stay visible when collapsed before and after checks', async t => {
  const good = await backend(t), bad = await backend(t), group = 'Region'.repeat(23);
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  good.hold = bad.hold = gate.promise;
  bad.source = null;
  const {page, origin} = await directory(t, {
    primary: {host, port: good.port, group},
    replica: {host, port: bad.port, group},
  });
  await page.setViewportSize({width: 320, height: 780});
  await page.goto(origin);
  const bar = page.locator('.groupbar');
  assert.equal(await bar.locator('.tally:visible').count(), 0);
  for (const width of [320, 390]) {
    await page.setViewportSize({width, height: 780});
    assert.deepEqual(await ids(page), []);
    const total = bar.getByText('2 agents', {exact: true});
    assert.ok(await total.isVisible());
    assert.equal(await total.evaluate(el => getComputedStyle(el).clipPath), 'none');
  }
  gate.resolve();
  await label(bar, '1 UP');
  await label(bar, '1 DOWN');
  await page.setViewportSize({width: 320, height: 780});
  assert.deepEqual(await ids(page), []);
  const name = await bar.getByText(group, {exact: true}).boundingBox();
  const total = await bar.getByText('2 agents', {exact: true}).boundingBox();
  const tallies = await bar.locator('.tallies').boundingBox();
  assert.ok(name.y + name.height <= total.y, 'total wraps below the long name');
  assert.ok(Math.max(name.x + name.width, total.x + total.width) <= tallies.x);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
});

test('phone rows wrap untrusted metadata and keep status beside the native dashboard link', async t => {
  const agent = await backend(t), long = 'Record'.repeat(23);
  agent.source = descriptor('db.test', 5432, '<em>' + long + '</em>');
  const {page, origin} = await directory(t, {
    [long]: {host, port: agent.port, group: long, environment: long, description: long},
    replica: {host, port: agent.port, group: long},
  });
  await page.setViewportSize({width: 320, height: 780});
  await page.goto(origin);
  await page.locator('.groupbar').click();
  for (const width of [880, 680, 390, 320]) {
    await page.setViewportSize({width, height: 780});
    const borders = await page.locator('tbody tr').nth(1).evaluate(tr => ({
      row: getComputedStyle(tr).borderTopWidth,
      cells: Array.from(tr.cells, cell => getComputedStyle(cell).borderTopWidth),
    }));
    assert.equal(borders.row, '1px', 'compact rows have one divider at ' + width);
    assert.deepEqual(borders.cells, Array(6).fill('0px'), 'no dividers inside compact rows at ' + width);
  }
  assert.equal(await page.getByRole('combobox', {name: 'Sort agents'}).count(), 1);
  const agentRow = row(page, long);
  await label(agentRow, 'db.test:5432/<em>' + long + '</em>');
  const status = await agentRow.getByText('UP', {exact: true}).boundingBox();
  const name = await agentRow.locator('a').boundingBox();
  assert.ok(Math.abs(status.y - name.y) < 6);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await agentRow.getByText('UP', {exact: true}).click();
  await page.waitForURL(origin + '/agents/' + long + '/');
});

test('one visible check pass uses six slots, pauses while hidden and cancels on navigation', async t => {
  const agent = await backend(t);
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  agent.hold = gate.promise;
  const agents = Object.fromEntries(Array.from({length: 9}, (_, i) => ['id' + i, {host, port: agent.port}]));
  const {page, origin} = await directory(t, agents, '250ms');
  const requests = [];
  page.on('request', request => {
    if (request.url().endsWith('/status')) requests.push(request.url());
  });
  const hide = await controlVisibility(page, true);
  await page.goto(origin);
  await delay(350);
  assert.equal(requests.length, 0);
  await hide(false);
  await delay(450);
  assert.equal(requests.length, 6);
  gate.resolve();
  await button(page, /UP\s*9/).waitFor();
  await hide(true);
  await delay(450);
  assert.equal(requests.length, 9);
  const resumed = page.waitForRequest('**/status');
  await hide(false);
  await resumed;
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  const next = Promise.withResolvers();
  t.after(next.resolve);
  agent.hold = next.promise;
  const scheduled = page.waitForRequest('**/status');
  await scheduled;
  async function expectCount(field, expected) {
    const deadline = Date.now() + 3000;
    while (agent[field] < expected && Date.now() < deadline) await delay(10);
    assert.equal(agent[field], expected, field);
  }
  // Two completed passes, then six stalled requests in the next pass.
  await expectCount('checks', 24);
  await expectRefresh(button(page, 'Refresh'), false);
  await hide(true);
  await expectCount('cancelled', 6);
  assert.equal(requests.length, 24);
  await hide(false);
  await expectCount('checks', 30);
  await page.goto('about:blank');
  await expectCount('cancelled', 12);
  assert.equal(requests.length, 30);
  next.resolve();
  await page.goBack();
  await hide(false);
  await expectCount('checks', 39);
  await button(page, /UP\s*9/).waitFor();
  assert.equal(requests.length, 39);
});

test('two tabs with the same verified PostgreSQL ID retain distinct readings, charts and health', async t => {
  const a = await backend(t, 8117), b = await backend(t, 9321);
  const {page, origin} = await directory(t, {one: {host, port: a.port}, two: {host, port: b.port}});
  await page.goto(origin);
  await page.locator('.groupbar').click();
  assert.equal(await page.getByText(hostname() + ':' + new URL(origin).port, {exact: true}).count(), 1);
  await button(page, /UP\s*2/).waitFor();
  const openTab = async id => {
    const next = page.context().waitForEvent('page');
    await row(page, id).locator('a').click({modifiers: ['ControlOrMeta']});
    const tab = await next;
    await showGraphs(tab);
    return tab;
  };
  const one = await openTab('one'), two = await openTab('two');
  await one.locator('[data-value="8117.00"]').first().waitFor({state: 'attached'});
  await two.locator('[data-value="9321.00"]').first().waitFor({state: 'attached'});
  const next = page.context().waitForEvent('page');
  await two.locator('.chart-open').click();
  const chart = await next;
  await chart.waitForURL(origin + '/agents/two/chart?**');
  a.source = null;
  await one.reload();
  await one.locator('.banner-down').waitFor();
  await chart.reload();
  await chart.locator('[data-value="9321.00"]').first().waitFor({state: 'attached'});
  assert.equal(await chart.locator('.banner-down').count(), 0);
  assert.equal(await chart.locator('.agent-id').innerText(), 'two');
});
