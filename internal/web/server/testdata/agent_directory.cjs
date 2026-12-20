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
      if (state.self) response.setHeader('Yama-Self-Monitoring', state.self);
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

async function directory(t, agents, interval = '30s', options = {}) {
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
  const context = await browser.newContext(options);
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
const row = (page, id) => page.locator('.agent-row').filter({has: page.getByRole('link', {name: id, exact: true})});
const label = (scope, text) => scope.getByText(text, {exact: true}).waitFor();
const ids = page => page.locator('tbody a:visible').allTextContents();

const waitChecked = page => page.locator('#checked[datetime]').waitFor();
const state = (scope, name) => scope.getByRole('img', {name, exact: true});

async function expectState(scope, name) {
  const icon = state(scope, name);
  await icon.waitFor();
  assert.equal(await icon.getAttribute('title'), name);
  assert.equal(await icon.locator('svg circle').count(), 1);
  assert.equal(await icon.locator('svg path:visible').count(), name === 'Checking' ? 0 : 1);
  const color = {Checking: 'rgb(104, 99, 94)', UP: 'rgb(30, 105, 79)', DOWN: 'rgb(161, 43, 54)'};
  assert.equal(await icon.evaluate(el => getComputedStyle(el).color), color[name]);
  if (name === 'Checking') {
    assert.notEqual(await icon.locator('circle').evaluate(el => getComputedStyle(el).strokeDasharray), 'none');
  }
  assert.equal(await icon.innerText(), '');
}

async function expectRefresh(refresh, busy, reducedMotion = false) {
  assert.ok(await refresh.isVisible(), 'Refresh keeps its accessible name');
  const arrows = refresh.locator('svg');
  assert.equal(await arrows.isVisible(), true, 'Refresh always shows its arrows');
  assert.equal(await refresh.getAttribute('title'), 'Refresh');
  assert.equal((await refresh.innerText()).trim(), '');
  assert.equal(await refresh.getAttribute('aria-busy'), busy ? 'true' : null);
  const box = await refresh.boundingBox(), content = await arrows.boundingBox();
  assert.ok(Math.abs(content.x + content.width / 2 - box.x - box.width / 2) < 1, 'centered horizontally');
  assert.ok(Math.abs(content.y + content.height / 2 - box.y - box.height / 2) < 1, 'centered vertically');
  assert.deepEqual(await arrows.evaluate(el => [getComputedStyle(el).width, getComputedStyle(el).height]), ['18px', '18px']);
  const cycles = await arrows.evaluate(el => el.getAnimations().map(a => a.effect.getTiming().duration));
  assert.deepEqual(cycles, busy && !reducedMotion ? [1050] : []);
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
      assert.equal(await page.locator('h1 a').getAttribute('href'), '/');
      const logo = link.locator('img');
      assert.equal(await logo.count(), 1);
      assert.equal(await logo.evaluate(el => el.currentSrc), origin + '/static/yama.svg?v=4');
      await logo.evaluate(el => el.decode());
      await expectRefresh(button(page, 'Refresh'), false);
      const geometry = () => Promise.all([page.locator('header').first().boundingBox(), logo.boundingBox()]);
      const initial = await geometry(), normal = await logo.screenshot();
      assert.deepEqual([initial[1].width, initial[1].height], [101, 26]);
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
      assert.equal(await icon.evaluate(el => el.href), origin + '/static/favicon.svg?v=2');
      const colors = await icon.evaluate(async el => {
        const image = new Image(16, 16);
        image.src = el.href;
        await image.decode();
        const context = document.createElement('canvas').getContext('2d');
        context.drawImage(image, 0, 0, 16, 16);
        return [1, 4, 10].map(y => [...context.getImageData(13, y, 1, 1).data]);
      });
      assert.deepEqual(colors, [[43, 39, 37, 255], [255, 255, 255, 255], [197, 109, 58, 255]],
        'graphite tile with light and copper chart bands');
    }
  }
});

test('directory header keeps controls beside the logo and results directly below', async t => {
  const agent = await backend(t);
  const agents = Object.fromEntries(Array.from({length: 100}, (_, i) => ['id' + i, {host, port: agent.port}]));
  const {page, origin} = await directory(t, agents);
  await page.goto(origin);
  await waitChecked(page);
  const endpoint = page.locator('#caption code');
  await endpoint.evaluate(el => el.textContent = 'web-monitor-001:18181');
  const controls = ['h2', '#search', '#env', '#group', '.info', '#expand', '#refresh'];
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
  for (const width of [1500, 1920, 1280, 935]) {
    await page.setViewportSize({width, height: 900});
    const box = selector => page.locator(selector).boundingBox();
    const logo = await box('.dashboard-logo');
    const header = await box('header');
    assert.equal(header.height, 54, 'ordinary service address fits on one line at ' + width);
    assert.equal(await page.locator('header').evaluate(el => getComputedStyle(el).backgroundColor), 'rgb(43, 39, 37)');
    const hostBox = await box('#caption'), stamp = await box('.stamp');
    let right = logo.x + logo.width;
    for (const selector of controls) {
      const rect = await box(selector);
      assert.ok(rect.x >= right && rect.x + rect.width <= width, selector + ' in order at ' + width);
      assert.ok(Math.abs(rect.y + rect.height / 2 - logo.y - logo.height / 2) < 1, selector + ' centered');
      if (selector.startsWith('#')) assert.equal(rect.height, 32, selector);
      right = rect.x + rect.width;
    }
    assert.equal(hostBox.x, stamp.x);
    assert.ok(hostBox.y + hostBox.height <= stamp.y);
    assert.ok(await labelsFit(), 'default labels fit at ' + width);
    assert.equal((await box('thead')).y, header.y + header.height);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  }
  assert.equal(await page.locator('[data-state], .status-switch, .tallies').count(), 0);
  assert.doesNotMatch(await page.locator('body').innerText(), /\d+ agents?\s*·\s*\d+ groups?/i);
  await page.setViewportSize({width: 1500, height: 900});
  await page.locator('#group').selectOption('Default');
  assert.ok(await labelsFit(), 'search hint fits with active filters');
  await button(page, 'Clear filters').click();
  await page.locator('#group').selectOption('Default');
  await endpoint.evaluate(el => el.textContent = 'long'.repeat(35) + ':18181');
  await page.getByRole('searchbox').fill('id');
  await button(page, 'Collapse all').click();
  for (const width of [1500, 1024, 880, 390, 320]) {
    await page.setViewportSize({width, height: 900});
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    assert.ok(await page.getByText('Web UI', {exact: true}).isVisible());
    assert.ok(await endpoint.evaluate(el => el.scrollWidth <= el.clientWidth && el.getBoundingClientRect().right <= innerWidth));
    assert.ok(await button(page, 'Clear filters').isVisible());
  }
  await page.getByLabel('Sort agents').selectOption('id:-1');
  await button(page, 'Expand all').click();
  assert.equal((await ids(page))[0], 'id99');
  await button(page, 'Clear filters').click();
  assert.equal(await page.getByRole('searchbox').inputValue(), '');
  assert.deepEqual(await ids(page), []);
});

test('without scripts, closed native groups expose ordinary links and escaped descriptions', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {
    primary: {host, port: agent.port, description: '<script>one</script>'},
    replica: {host, port: agent.port, group: 'West'},
  }, '30s', {javaScriptEnabled: false});
  await page.goto(origin);
  assert.equal(await page.locator('details:not([open])').count(), 2);
  assert.deepEqual(await ids(page), []);
  await page.locator('summary').first().press('Space');
  assert.deepEqual(await ids(page), ['primary']);
  await label(row(page, 'primary'), '<script>one</script>');
  await expectState(row(page, 'primary'), 'Checking');
  assert.equal(agent.checks + agent.reads, 0);
  await row(page, 'primary').getByRole('link').press('Enter');
  await page.waitForURL(origin + '/agents/primary/');
});

test('500 agents share one sticky heading and leave room for data in short windows', async t => {
  const agent = await backend(t);
  const agents = Object.fromEntries(Array.from({length: 500}, (_, n) =>
    ['id' + n, {host, port: agent.port, group: 'Group ' + (n % 66), description: 'Billing'}]));
  const {page, origin} = await directory(t, agents);
  await page.setViewportSize({width: 1440, height: 800});
  await page.goto(origin);
  assert.equal(await page.locator('#results thead:visible').count(), 1);
  assert.equal(await page.locator('.groupbar[aria-expanded=false]').count(), 66);
  await button(page, 'Expand all').click();
  const rows = page.locator('.agent-row:visible');
  assert.equal(await rows.count(), 500);
  const first = rows.first();
  assert.equal((await first.boundingBox()).height, 35);
  assert.ok((await first.locator('.description').boundingBox()).x > (await first.locator('a').boundingBox()).x);
  await waitChecked(page);
  assert.equal(agent.checks, 500);
  assert.equal(agent.reads, 0);
  await rows.last().getByRole('link').focus();
  assert.equal((await page.locator('header').boundingBox()).y, 0);
  assert.equal((await page.locator('thead').boundingBox()).y, 54);
  assert.equal(await page.locator('#results thead:visible').count(), 1);
  await page.setViewportSize({width: 1440, height: 300});
  await page.waitForFunction(() => document.querySelector('header').getBoundingClientRect().bottom <= 0);
  await page.keyboard.press('/');
  await page.locator('#search').fill('GROUP 18 id18');
  assert.ok(await row(page, 'id18').isVisible());
  await button(page, 'Clear search').click();
  assert.equal(await rows.count(), 500);
});

test('multiline descriptions stay inside their row and the Agent column', async t => {
  const agent = await backend(t);
  agent.source = descriptor('db', 5432, 'main');
  const endpoint = {host, port: agent.port, environment: 'QA'};
  const {page, origin} = await directory(t, {
    alpha: endpoint,
    beta: {...endpoint, description: 'Monthly reporting and invoice reconciliation for the billing team. '.repeat(3)},
    gamma: endpoint,
  });
  await page.goto(origin);
  await waitChecked(page);
  await button(page, 'Expand all').click();
  for (const width of [1366, 935, 768, 711]) {
    await t.test(width + 'px', async () => {
      await page.setViewportSize({width, height: 800});
      const labels = await row(page, 'beta').evaluate(tr => {
        const range = document.createRange();
        range.selectNodeContents(tr.querySelector('.description'));
        const lines = [...range.getClientRects()];
        const row = tr.getBoundingClientRect(), cell = tr.cells[0].getBoundingClientRect();
        const boxes = [tr.querySelector('a').getBoundingClientRect(), ...lines];
        return {
          wrapped: lines.length > 1,
          inRow: boxes.every(box => box.top >= row.top && box.bottom <= row.bottom),
          inCell: boxes.every(box => box.left >= cell.left && box.right <= cell.right),
        };
      });
      assert.deepEqual(labels, {wrapped: true, inRow: true, inCell: true});
    });
  }
});

test('hover and keyboard focus highlight an entire row without changing check colors', async t => {
  const good = await backend(t), bad = await backend(t);
  bad.source = null;
  const {page, origin} = await directory(t, {primary: {host, port: good.port}, replica: {host, port: bad.port}});
  await page.goto(origin);
  await button(page, 'Expand all').click();
  await waitChecked(page);
  for (const width of [1280, 360]) {
    await page.setViewportSize({width, height: 800});
    for (const [id, name] of [['primary', 'UP'], ['replica', 'DOWN']]) {
      const entry = row(page, id);
      const color = () => entry.evaluate(el => getComputedStyle(el).backgroundColor);
      await page.mouse.move(1, 1);
      const original = await color();
      assert.notEqual(original, 'rgb(250, 248, 244)');
      await entry.hover();
      assert.equal(await color(), 'rgb(250, 248, 244)');
      await expectState(entry, name);
      await page.mouse.move(1, 1);
      assert.equal(await color(), original);
      const link = entry.locator('a');
      await link.focus();
      await page.keyboard.press('Shift+Tab');
      await page.keyboard.press('Tab');
      assert.ok(await link.evaluate(el => el.matches(':focus-visible') && getComputedStyle(el).outlineStyle !== 'none'));
      assert.equal(await color(), 'rgb(250, 248, 244)');
      await page.locator('#search').focus();
      assert.equal(await color(), original);
    }
  }
});

test('verification time opens with hover, focus and touch without navigating or checking', async t => {
  const agent = await backend(t), replica = await backend(t);
  const {page, origin} = await directory(t, {
    primary: {host, port: agent.port}, replica: {host, port: replica.port},
  }, '30s', {hasTouch: true});
  const first = page.waitForResponse('**/agents/primary/status');
  await page.goto(origin);
  await waitChecked(page);
  await button(page, 'Expand all').tap();
  const primary = row(page, 'primary');
  const color = () => primary.locator('.db').evaluate(el => getComputedStyle(el).color);
  const activeColor = await color();
  const verified = new Date((await (await first).json()).last_success).toISOString();
  agent.source = null;
  await button(page, 'Refresh').click();
  await expectState(primary, 'DOWN');
  assert.notEqual(await color(), activeColor);
  const time = button(primary, /Source last verified/);
  const tip = page.getByRole('tooltip');
  const expectTime = async () => {
    assert.equal(await time.getAttribute('aria-expanded'), 'true');
    const stamp = tip.locator('time');
    assert.ok(await stamp.isVisible());
    assert.equal(await stamp.getAttribute('datetime'), verified);
    const local = await page.evaluate(str => {
      const date = new Date(str);
      return [date.getFullYear(), date.toTimeString().slice(0, 8)];
    }, verified);
    for (const part of local) assert.ok((await stamp.innerText()).includes(part));
    const box = await tip.boundingBox();
    assert.ok(box.x >= 0 && box.x + box.width <= page.viewportSize().width);
  };
  await time.hover();
  await expectTime();
  await page.mouse.move(0, 0);
  assert.ok(await tip.isHidden());
  await primary.locator('a').focus();
  await page.keyboard.press('Tab');
  await expectTime();
  await page.keyboard.press('Enter');
  await page.keyboard.press('Escape');
  assert.ok(await tip.isHidden());
  assert.ok(await time.evaluate(el => el === document.activeElement));
  await page.setViewportSize({width: 320, height: 640});
  await time.tap();
  await expectTime();
  // Use real coordinates so a transparent tooltip would tap the row underneath.
  const stamp = await tip.locator('time').boundingBox();
  await page.touchscreen.tap(stamp.x + stamp.width / 2, stamp.y + stamp.height / 2);
  assert.ok(await tip.isVisible(), 'tapping the timestamp stays inside the hint');
  assert.equal(page.url(), origin + '/');
  await page.locator('h2').first().tap();
  assert.ok(await tip.isHidden());
  assert.equal(page.url(), origin + '/');
  assert.equal(agent.checks + replica.checks, 4);
  assert.equal(agent.reads + replica.reads, 0);
  await primary.locator('.db').tap();
  await page.waitForURL(origin + '/agents/primary/');
});

test('a delayed check moves the pinned verification time with its sorted agent', async t => {
  const alpha = await backend(t), beta = await backend(t);
  const {page, origin} = await directory(t, {alpha: {host, port: alpha.port}, beta: {host, port: beta.port}});
  const first = page.waitForResponse('**/agents/beta/status');
  await page.goto(origin);
  await waitChecked(page);
  const verified = new Date((await (await first).json()).last_success).toISOString();
  await button(page, 'Expand all').click();
  await button(page, 'Agent status').click();
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  alpha.hold = gate.promise;
  alpha.source = beta.source = null;
  await button(page, 'Refresh').click();
  const history = button(row(page, 'beta'), /Source last verified/);
  await history.press('Enter');
  assert.deepEqual(await ids(page), ['beta', 'alpha']);
  const tip = page.getByRole('tooltip');
  const stamp = tip.locator('time');
  assert.equal(await stamp.getAttribute('datetime'), verified);
  const before = await history.boundingBox();
  gate.resolve();
  await state(row(page, 'alpha'), 'DOWN').waitFor();
  assert.deepEqual(await ids(page), ['alpha', 'beta']);
  assert.equal(page.url(), origin + '/');
  assert.ok(await history.evaluate(el => el === document.activeElement));
  assert.equal(await stamp.getAttribute('datetime'), verified);
  const icon = await history.boundingBox(), note = await tip.boundingBox();
  assert.ok(icon.y > before.y, 'beta moved down');
  const gap = note.y - icon.y - icon.height;
  assert.ok(gap >= 0 && gap < 10, 'verification time remains just below beta, gap ' + gap);
  assert.equal(alpha.checks + beta.checks, 4);
  assert.equal(alpha.reads + beta.reads, 0);
});

test('verification time stays beside the button when Tab scrolls it into view', async t => {
  const agent = await backend(t);
  const endpoint = {host, port: agent.port};
  const {page, origin} = await directory(t, {first: endpoint, second: endpoint, third: endpoint});
  await page.setViewportSize({width: 360, height: 230});
  await page.goto(origin);
  await waitChecked(page);
  await button(page, 'Expand all').click();
  agent.source = null;
  await button(page, 'Refresh').click();
  const first = row(page, 'first');
  const history = button(first, /Source last verified/);
  await history.waitFor();
  await first.locator('a').evaluate(link => {
    link.focus({preventScroll: true});
    scrollBy(0, link.getBoundingClientRect().bottom - innerHeight + 4);
  });
  assert.ok((await history.boundingBox()).y > page.viewportSize().height);
  const before = await page.evaluate(() => scrollY);
  await page.keyboard.press('Tab');
  await page.waitForFunction(y => scrollY > y, before);
  await page.evaluate(() => new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve))));
  assert.ok(await history.evaluate(button => button === document.activeElement));
  assert.ok(await page.getByRole('tooltip').isVisible(), 'Tab and its scroll leave the hint open');
  const note = await page.getByRole('tooltip').boundingBox();
  const icon = await history.boundingBox();
  assert.ok(note && note.y >= 0 && note.y + note.height <= page.viewportSize().height, 'the verification time stays visible');
  assert.ok(Math.min(Math.abs(note.y - icon.y - icon.height), Math.abs(icon.y - note.y - note.height)) < 10);
});

for (const [change, filtered] of [['recovery', false], ['restart', false], ['restart', true]]) {
  test('verification time returns focus after ' + change + (filtered ? ' removes a matching row' : ''), async t => {
    const agent = await backend(t);
    const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
    await page.goto(origin);
    await waitChecked(page);
    const search = page.getByRole('searchbox');
    if (filtered) await search.fill('fixture.postgres');
    else await button(page, 'Expand all').click();
    agent.source = null;
    const refresh = button(page, 'Refresh');
    await refresh.click();
    const primary = row(page, 'primary');
    const history = button(primary, /Source last verified/);
    await history.waitFor();
    const gate = Promise.withResolvers();
    t.after(gate.resolve);
    agent.source = fixtureSource;
    await page.route('**/agents/primary/status', async route => {
      await gate.promise;
      if (change === 'restart') await route.fulfill({json: {status: 'DOWN'}});
      else await route.continue();
    }, {times: 1});
    await refresh.click();
    await history.focus();
    assert.ok(await page.getByRole('tooltip').isVisible());
    gate.resolve();
    await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
    assert.ok(await history.isHidden());
    assert.ok(await page.getByRole('tooltip').isHidden());
    const target = filtered ? search : primary.getByRole('link');
    assert.ok(await target.evaluate(el => el === document.activeElement), 'a visible control receives focus');
  });
}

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
  await expectState(row(page, 'fast'), 'UP');
  await expectState(row(page, 'slow'), 'Checking');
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
  await expectState(row(page, 'fast'), 'DOWN');
  await expectRefresh(refresh, true);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  assert.equal(await checked.getAttribute('datetime'), finished);
  next.resolve();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  await expectRefresh(refresh, false);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  assert.notEqual(await checked.getAttribute('datetime'), finished);
  await label(row(page, 'fast'), 'fixture.postgres:5432/observations');
  assert.ok(await button(row(page, 'fast'), /Source last verified/).isVisible());
  fast.source = descriptor('new.test', 5432, 'newDB');
  await button(page, 'Refresh').click();
  await label(row(page, 'fast'), 'new.test:5432/newDB');
  await expectState(row(page, 'fast'), 'UP');
  assert.ok(await button(row(page, 'fast'), /Source last verified/).isHidden());
  assert.equal(fast.reads + slow.reads, 0);
  await row(page, 'slow').locator('a').press('Enter');
  await page.waitForURL(origin + '/agents/slow/chart?panel=Readings&x=%2f&x=a');
  await page.locator('h1 a').click();
  await page.waitForURL(origin + '/');
  assert.deepEqual(await ids(page), []);
  await page.locator('.groupbar').click();
  await expectState(row(page, 'fast'), 'UP');
});

test('a canceled manual check restores Refresh before the background check resumes', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  const hide = await controlVisibility(page, false);
  await page.setViewportSize({width: 320, height: 780});
  await page.emulateMedia({reducedMotion: 'reduce'});
  await page.goto(origin);
  await waitChecked(page);
  const refresh = button(page, 'Refresh');
  await expectRefresh(refresh, false);
  const idleBox = await refresh.boundingBox();
  const background = () => refresh.evaluate(el => getComputedStyle(el).backgroundColor);
  const idleColor = await background();
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  agent.hold = gate.promise;
  const pending = page.waitForRequest('**/status');
  await refresh.click();
  await pending;
  await expectRefresh(refresh, true, true);
  assert.deepEqual(await refresh.boundingBox(), idleBox);
  assert.notEqual(await background(), idleColor, 'busy state remains visible without motion');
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
  await waitChecked(page);
  assert.deepEqual(await ids(page), []);
  await page.locator('.groupbar').press('Enter');
  assert.deepEqual(await ids(page), ['primary']);
  await page.reload();
  await waitChecked(page);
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
  await expectState(primary, 'UP');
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
    await expectState(cells.nth(3), 'DOWN');
    assert.equal((await cells.nth(4).innerText()).trim(), 'fixture.postgres:5432/observations');
    await button(primary, /Source last verified/).focus();
    assert.equal(await page.getByRole('tooltip').locator('time').getAttribute('datetime'), success);
    await page.keyboard.press('Escape');
  }
  // After a restart the server has no verified source for this ID.
  await refreshWith(route => route.fulfill({json: {status: 'DOWN'}}));
  await label(cells.nth(4), 'Unavailable');
  assert.ok(await button(primary, /Source last verified/).isHidden());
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
  await waitChecked(page);
  await label(east, '(1)');
  await label(west, '(2)');
  assert.equal(await page.locator('#results thead:visible').count(), 1);
  assert.equal(await page.locator('tbody').count(), 2);
  assert.equal(await button(page, 'Expand all').getAttribute('title'), 'Expand all');
  assert.deepEqual(await ids(page), []);
  await button(page, 'Expand all').press('Enter');
  assert.deepEqual(await ids(page), ['master', 'replica', 'staging']);
  assert.equal(await button(page, 'Collapse all').getAttribute('title'), 'Collapse all');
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
  await expectState(row(page, 'replica'), 'DOWN');
  const cols = page.locator('thead th');
  const cells = row(page, 'replica').getByRole('cell');
  for (let index = 0; index < 6; index++) {
    const header = await cols.nth(index).boundingBox();
    const value = await cells.nth(index).boundingBox();
    assert.equal(value.x, header.x);
    assert.equal(value.width, header.width);
  }
  const statusHead = await button(page, 'Agent status').boundingBox();
  const icon = await state(row(page, 'replica'), 'DOWN').boundingBox();
  assert.ok(Math.abs(statusHead.x + statusHead.width / 2 - icon.x - icon.width / 2) < 1);
  await search.fill('observaTIONS');
  assert.deepEqual(await ids(page), ['master', 'staging']);
  await search.fill('rePLica');
  await page.getByLabel('Group', {exact: true}).selectOption('West');
  await button(page, 'Clear search').click();
  assert.deepEqual(await ids(page), ['replica', 'staging']);
  await search.fill('rePLica');
  await page.getByLabel('Environment', {exact: true}).selectOption('QA');
  assert.deepEqual(await ids(page), ['replica']);
  await button(page, 'Agent status').press('Enter');
  await west.press('Space');
  await button(page, 'Refresh').click();
  await page.waitForFunction(() => !document.querySelector('#refresh').disabled);
  assert.deepEqual(await ids(page), []);
  await label(west, '(1)');
  assert.equal(await west.getAttribute('aria-expanded'), 'false');
  assert.equal(await page.locator('[aria-sort] button').innerText(), 'Agent status');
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
  await waitChecked(page);
  const cells = row(page, 'alpha').getByRole('cell');
  assert.deepEqual(await cells.allInnerTexts(), ['alpha', 'Test', host + ':' + a.port, '', 'zed.test:5432/db', '']);
  assert.ok((await cells.nth(4).boundingBox()).width > (await cells.nth(3).boundingBox()).width,
    'the database address has more room than the status badge');
  const forward = ['alpha', 'beta'], reverse = ['beta', 'alpha'];
  for (const [column, expected] of [[0, reverse], [1, reverse], [2, a.port < b.port ? forward : reverse], [4, reverse]]) {
    await headers.nth(column).click();
    assert.equal(await page.locator('thead svg:visible').count(), 1);
    assert.equal(await page.locator('th[aria-sort] button').innerText(), await headers.nth(column).innerText());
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
  await expectState(betaCells.nth(3), 'DOWN');
  await label(betaCells.nth(4), 'alpha.test:5432/db');
  assert.deepEqual(await ids(page), reverse);
  assert.ok(await link.evaluate(el => el === document.activeElement));
  await status.press('Space');
  assert.deepEqual(await ids(page), forward);

  const search = page.getByRole('searchbox');
  await search.fill('zed.test');
  assert.deepEqual(await ids(page), ['alpha']);
  const loss = Promise.withResolvers();
  t.after(loss.resolve);
  a.hold = loss.promise;
  a.source = fixtureSource;
  await button(page, 'Refresh').click();
  await row(page, 'alpha').locator('a').focus();
  loss.resolve();
  await page.getByRole('heading', {name: 'No matching agents', level: 2}).waitFor();
  assert.ok(await search.evaluate(el => el === document.activeElement), 'focus returns to search when its last row disappears');

  const recovery = Promise.withResolvers();
  t.after(recovery.resolve);
  a.hold = recovery.promise;
  a.source = descriptor('zed.test', 5432, 'db');
  await button(page, 'Refresh').click();
  await button(page, 'Clear filters').last().focus();
  recovery.resolve();
  await state(row(page, 'alpha'), 'UP').waitFor();
  assert.ok(await search.evaluate(el => el === document.activeElement), 'focus leaves the empty state when results return');
});

test('status sorting keeps Checking last in both directions on desktop and phone', async t => {
  const slow = await backend(t), good = await backend(t), bad = await backend(t);
  const gate = Promise.withResolvers();
  t.after(gate.resolve);
  slow.hold = gate.promise;
  bad.source = null;
  const {page, origin} = await directory(t, {
    alpha: {host, port: slow.port}, beta: {host, port: good.port}, gamma: {host, port: bad.port},
  });
  await page.goto(origin);
  await button(page, 'Expand all').click();
  await state(row(page, 'beta'), 'UP').waitFor();
  await state(row(page, 'gamma'), 'DOWN').waitFor();
  for (const width of [1280, 390]) {
    await page.setViewportSize({width, height: 800});
    for (const [label, expected] of [['DOWN first', ['gamma', 'beta', 'alpha']], ['UP first', ['beta', 'gamma', 'alpha']]]) {
      await t.test(width + 'px ' + label, async () => {
        if (width === 390) await page.getByLabel('Sort agents').selectOption({label});
        else await button(page, 'Agent status').click();
        assert.ok(await state(row(page, 'alpha'), 'Checking').isVisible());
        assert.deepEqual(await ids(page), expected);
      });
    }
  }
  gate.resolve();
  await waitChecked(page);
  assert.deepEqual(await ids(page), ['alpha', 'beta', 'gamma']);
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
    const total = bar.getByText('(2)', {exact: true});
    assert.ok(await total.isVisible());
    assert.equal(await total.evaluate(el => getComputedStyle(el).clipPath), 'none');
  }
  gate.resolve();
  await waitChecked(page);
  await page.setViewportSize({width: 320, height: 780});
  assert.deepEqual(await ids(page), []);
  assert.ok(await bar.getByText(group, {exact: true}).isVisible());
  await label(bar, '(2)');
  assert.doesNotMatch(await bar.innerText(), /UP|DOWN/);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
});

test('phone rows wrap untrusted metadata and keep status beside the native dashboard link', async t => {
  const agent = await backend(t), long = 'Record'.repeat(23);
  agent.source = descriptor('db.test', 5432, '<em>' + long + '</em>');
  const {page, origin} = await directory(t, {
    [long]: {host, port: agent.port, group: long, environment: long, description: long},
    replica: {host, port: agent.port, group: long},
  });
  await page.setViewportSize({width: 1366, height: 780});
  await page.goto(origin);
  await page.locator('.groupbar').click();
  const description = row(page, long).locator('.description');
  assert.ok(await description.evaluate(el => {
    const range = document.createRange();
    range.selectNodeContents(el);
    const lines = [...range.getClientRects()];
    const start = el.closest('td').querySelector('a').getBoundingClientRect().left;
    return lines.length > 1 && lines.every(line => Math.abs(line.left - start) < 1);
  }), 'a wrapped description aligns with the agent ID from its first line');
  for (const width of [710, 680, 390, 320]) {
    await page.setViewportSize({width, height: 780});
    const borders = await page.locator('.agent-row').nth(1).evaluate(tr => ({
      row: getComputedStyle(tr).borderTopWidth,
      cells: Array.from(tr.cells, cell => getComputedStyle(cell).borderTopWidth),
    }));
    assert.equal(borders.row, '1px', 'compact rows have one divider at ' + width);
    assert.deepEqual(borders.cells, Array(6).fill('0px'), 'no dividers inside compact rows at ' + width);
  }
  assert.equal(await page.getByRole('combobox', {name: 'Sort agents'}).count(), 1);
  const agentRow = row(page, long);
  await label(agentRow, 'db.test:5432/<em>' + long + '</em>');
  for (const field of ['Environment', 'Agent endpoint', 'Metrics source', 'Self monitor']) await label(agentRow, field);
  const status = await state(agentRow, 'UP').boundingBox();
  const name = await agentRow.locator('a').boundingBox();
  assert.ok(Math.abs(status.y - name.y) < 6);
  assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
  await state(agentRow, 'UP').click();
  await page.waitForURL(origin + '/agents/' + long + '/');
  const address = 'db.test:5432/<em>' + long + '</em>';
  for (const width of [320, 1280]) {
    await page.setViewportSize({width, height: 780});
    assert.equal(await page.locator('.agent-id').textContent(), long);
    assert.equal(await page.locator('#metrics-source').innerText(), address);
    await page.getByRole('button', {name: 'Connection details'}).click();
    const values = await page.locator('#connection-details dd').allInnerTexts();
    assert.equal(values[0], long);
    assert.equal(values[2], address);
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    await page.keyboard.press('Escape');
  }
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
  await waitChecked(page);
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
  await waitChecked(page);
  assert.equal(requests.length, 39);
});

test('two tabs with the same verified PostgreSQL ID retain distinct readings, charts and health', async t => {
  const a = await backend(t, 8117), b = await backend(t, 9321);
  const {page, origin} = await directory(t, {one: {host, port: a.port}, two: {host, port: b.port}});
  await page.goto(origin);
  await page.locator('.groupbar').click();
  assert.equal(await page.getByText(hostname() + ':' + new URL(origin).port, {exact: true}).count(), 1);
  await waitChecked(page);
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
  const back = chart.getByRole('link', {name: 'Dashboard', exact: true});
  assert.equal(await back.count(), 1);
  assert.equal(new URL(await back.getAttribute('href'), origin).pathname, '/agents/two/');
  assert.equal(await chart.getByRole('link', {name: 'Agents', exact: true}).getAttribute('href'), '/');
});

test('self-monitoring uses the latest source check and only View navigates', async t => {
  const agent = await backend(t);
  const {page, origin} = await directory(t, {primary: {host, port: agent.port}});
  await page.goto(origin);
  await page.locator('.groupbar').click();
  await waitChecked(page);
  assert.equal(await page.locator('thead th').last().innerText(), 'Self monitor');
  const cell = row(page, 'primary').getByRole('cell').nth(5);
  for (const [header, hint] of [['', 'Unsupported'], ['disabled', 'Disabled'], ['enabled', 'View'],
    ['enabled', 'Unavailable'], ['enabled', 'View']]) {
    if (header) {
      agent.self = header;
      agent.source = hint === 'Unavailable' ? null : fixtureSource;
      await button(page, 'Refresh').click();
    }
    const icon = cell.getByRole(hint === 'View' ? 'link' : 'img', {name: hint, exact: true});
    await icon.waitFor();
    assert.equal(await icon.getAttribute('title'), hint);
    assert.ok(await icon.locator('svg').isVisible());
    if (hint === 'View') {
      assert.equal(await icon.getAttribute('href'), '/agents/primary/self-monitoring');
    } else {
      assert.equal(await cell.getByRole('link').count(), 0);
      await icon.click();
      assert.equal(page.url(), origin + '/');
    }
  }
  assert.equal(agent.checks, 5);
});
