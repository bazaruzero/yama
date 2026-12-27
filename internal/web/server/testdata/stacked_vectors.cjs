const assert = require('node:assert/strict');
const {execFileSync} = require('node:child_process');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const {pathToFileURL} = require('node:url');
const {after, before, test} = require('node:test');

const fixture = require('../../chart/testdata/stacked.json');
const source = 'a'.repeat(64);

function browserVectors(fixture, source) {
  const {family, panel, from, to, snapshots} = fixture;
  const updatedAt = '2026-12-07T10:00:00Z';
  const parseInstant = text => {
    const match = /^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?Z$/.exec(text);
    if (!match) return null;
    const civil = new Date(match[1] + 'Z');
    return Number.isFinite(civil.getTime()) && civil.toISOString().startsWith(match[1])
      ? BigInt(civil.getTime()) * 1000000n + BigInt((match[2] || '').padEnd(9, '0')) : null;
  };
  const helpers = window.YamaStacked;
  const results = {};
  function check(name, run) {
    try { results[name] = run(); } catch (error) { results[name] = {error: String(error)}; }
  }
  const model = {family, panel, from, to, snapshots, parseInstant, updatedAt, compact: false};
  const categoryColors = fixture.legend.map(({key}, index) => [key, fixture.colors[index]]);
  const render = (overrides = {}) => {
    const colors = new Map(categoryColors);
    for (const row of overrides.snapshots ?? []) {
      for (const {key} of row.observations) if (!colors.has(key)) colors.set(key, '#1780c8');
    }
    return helpers?.render({...model, colors, ...overrides});
  };
  const coverage = {version: 1, sourceId: source, panel, family, from, to, snapshots, categoryColors, stackOrder: ['CPU', 'IO', 'Lock']};

  function read(changes = {}, prepare = () => {}, expect = {}) {
    const body = document.createElement('div');
    body.innerHTML = '<div><script class="dynamic-zoom-data" type="application/json"><\/script></div>';
    const root = body.firstElementChild;
    root.dataset.updatedAt = updatedAt;
    root.firstElementChild.textContent = JSON.stringify({...coverage, ...changes});
    prepare(root);
    return helpers?.read(body, expect.panel ?? panel, expect.family ?? family, parseInstant, expect.source ?? source) ?? null;
  }

  check('membership', () => {
    const root = render();
    if (!root) return null;
    const svg = root.querySelector('svg.chart');
    const hits = Array.from(svg.querySelectorAll('.hit[data-series]'), hit => ({...hit.dataset, height: +hit.getAttribute('height')}));
    const ticks = Array.from(svg.querySelectorAll('.label-y'));
    const baseline = +ticks[0].getAttribute('y') - 4;
    const unit = (baseline - (+ticks[1].getAttribute('y') - 4)) / Number(ticks[1].dataset.value);
    const layers = Array.from(svg.querySelectorAll('.stack-layer'));
    const lockBreaks = layers.filter(layer => layer.dataset.series === 'Lock').length;
    const detached = !root.isConnected;
    document.body.append(root);
    const left = Number(svg.dataset.plotLeft), right = Number(svg.dataset.plotRight);
    const start = parseInstant(from), span = Number(parseInstant(to) - start);
    const totals = fixture.totals.map((total, index) => {
      const time = parseInstant(snapshots[index].timestamp);
      const x = Math.max(left + 0.01, left + (right - left) * Number(time - start) / span);
      const filled = value => layers.some(layer => layer.isPointInFill(new DOMPoint(x, baseline - value * unit)));
      if (total === null) return filled(0.5) ? 'filled empty snapshot' : null;
      if (total === 0) return filled(0.1) ? 'painted zero' : 0;
      return filled(total - 0.1) && !filled(total + 0.1) ? total : 'incorrect stack total';
    });
    root.remove();
    const legend = Array.from(root.querySelectorAll('.legend-chip'), chip => ({key: chip.dataset.series,
      ...Object.fromEntries(['latest', 'min', 'max', 'mean'].map(key =>
        [key, chip.querySelector('.legend-' + (key === 'latest' ? 'current' : key))?.textContent ?? null]))}));
    const selected = render({visible: key => key === 'Lock'});
    const exact = render({from: snapshots[1].timestamp, to: snapshots[2].timestamp});
    return {detached, time: [svg.dataset.from, svg.dataset.to], freshness: root.dataset.updatedAt,
      totals, lockBreaks, lockColorStable: selected.querySelector('li[data-series="Lock"]').style.cssText ===
        root.querySelector('li[data-series="Lock"]').style.cssText,
      selected: Array.from(selected.querySelectorAll('.hit[data-series]'), hit => hit.dataset.series),
      empty: Array.from(selected.querySelectorAll('.hit:not([data-series])'), hit => [hit.dataset.time, hit.hasAttribute('data-value')]),
      decorations: svg.querySelectorAll('.stack-mark, .stack-zero').length,
      cpu: svg.querySelector('.stack-layer[data-series="CPU"]')?.getAttribute('d'),
      exact: [...new Set(Array.from(exact.querySelectorAll('.hit'), hit => hit.dataset.time))],
      hitGroup: svg.querySelector(':scope > g')?.contains(svg.querySelector('.hit')),
      legend, colors: Array.from(root.querySelectorAll('.legend-chip'), chip => chip.style.getPropertyValue('--series-color')),
      hits: hits.map(({time, series, value, height}) => [time, series, value, height > 0])};
  });

  check('states', () => {
    if (!helpers) return null;
    const sample = (value, value_type = 'gauge', key = 'A', at = from) => ({timestamp: at, value_type, observations: [{key, value}]});
    const signed = sample(-1);
    const mixed = [sample(1), sample(1, 'counter', 'A', snapshots[1].timestamp)];
    const overflow = sample(Number.MAX_VALUE);
    overflow.observations.push({key: 'B', value: Number.MAX_VALUE});
    const message = options => render(options).querySelector('.state')?.textContent;
    const zeros = sample(0.00001234567, 'counter', 'Å <"&\r\n>😀');
    zeros.observations.push({key: 'B', value: 0}, {key: 'C', value: 0});
    const zero = render({snapshots: [zeros]});
    const zhits = Array.from(zero.querySelectorAll('.hit'), h => [h.dataset.series, h.dataset.value, Number(h.getAttribute('height')) > 0]);
    const huge = render({snapshots: [sample(Number.MAX_VALUE)], compact: true});
    const svg = huge.querySelector('svg.chart');
    const unit = 2 ** 971;
    const ranked = sample(0.375 * unit);
    ranked.observations.push({key: 'B', value: 0.375 * unit}, {key: 'C', value: Number.MAX_VALUE - 2 * unit},
      {key: 'D', value: 0.625 * unit}, {key: 'E', value: 0.625 * unit});
    const nearby = new Date(Date.parse(from) + 2).toISOString();
    const later = new Date(Date.parse(from) + 3600000).toISOString();
    const narrow = render({to: later, snapshots: [sample(1), {...sample(0, 'gauge', 'A', nearby), observations: []}]});
    return {empty: message({snapshots: []}), categoryless: message({snapshots: [snapshots[3]]}),
      filtered: message({visible: () => false}), negative: message({snapshots: [signed]}), mixed: message({snapshots: mixed}),
      overflow: message({snapshots: [overflow]}),
      positivePlot: Number(svg.dataset.plotLeft) < Number(svg.dataset.plotRight),
      fullTickValue: svg.querySelector('.label-y[aria-label]')?.getAttribute('aria-label'),
      exactLegendKey: Array.from(zero.querySelectorAll('button')).some(el => el.dataset.series === zeros.observations[0].key),
      singleMarks: zero.querySelectorAll('.stack-mark, .stack-zero, .stack-layer').length,
      narrow: narrow.querySelector('path.stack-layer')?.getAttribute('d'),
      narrowMarks: narrow.querySelectorAll('.stack-mark, .stack-zero').length,
      finiteRankedStack: Boolean(render({snapshots: [ranked], columns: true}).querySelector('svg.chart')),
      zhits};
  });

  check('order', () => {
    const keys = [' A', '__proto__', 'constructor', '\ue000', '😀'];
    const rows = snapshots.slice(0, 3).map(({timestamp}, index) => ({timestamp, value_type: 'gauge',
      observations: keys.map((key, i) => ({key, value: index === 1 ? i + 1 : keys.length - i}))}));
    const order = options => Array.from(render({snapshots: rows, ...options}).querySelectorAll('.hit'),
      hit => hit.dataset.series);
    return {fallback: order(), priority: order({stackOrder: ['constructor', '😀', ' A', '__proto__', '\ue000'],
      visible: key => key !== '😀'})};
  });

  check('dividers', () => {
    const keys = ['__proto__', 'constructor', 'toString'];
    const snapshots = fixture.snapshots.map(({timestamp}, i) => ({timestamp, value_type: 'gauge',
      observations: keys.map((key, index) => ({key, value: index === 1 && i >= 1 ? 0 : 2}))}));
    const colors = new Map([['__proto__', '#713dc7'], ['constructor', '#fac212'], ['toString', '#723cc6']]);
    const valid = read({snapshots, stackOrder: keys, categoryColors: [...colors]});
    const chart = overrides => render({snapshots, colors: valid?.colors ?? colors, ...overrides});
    const edges = root => Array.from(root.querySelectorAll('.stack-divider'), node => node.getAttribute('d')).join(' ');
    const root = chart();
    return {fills: Array.from(root.querySelectorAll('.stack-layer'), n => [n.dataset.series, n.getAttribute('fill')]),
      colors: valid && [...valid.colors], edges: edges(root), hidden: edges(chart({visible: key => key !== 'constructor'})),
      one: edges(chart({visible: key => key === '__proto__'})), lines: edges(chart({familyLines: true})),
      columns: Array.from(chart({columns: true}).querySelectorAll('.stack-column'), c => c.querySelectorAll('.stack-divider').length)};
  });

  check('named', () => {
    const start = parseInstant(from), end = parseInstant(to);
    const series = ['#1478b8', '#1579b9'].map((color, index) => ({
      name: 'x.' + index, color, index, points: [{time: start, value: 3}, {time: end, value: 2}],
    }));
    return [true, false].map(columns => {
      const root = document.createElement('div');
      helpers.drawNamedStack(root, series, from, to, start, end, {columns, thresholds: []});
      return [root.querySelectorAll('.stack-layer').length, root.querySelectorAll('.stack-divider').length];
    });
  });

  check('coverage', () => {
    const good = read({}, root => { const svg = render()?.querySelector('svg.chart'); if (svg) root.append(svg); });
    if (!good) return null;
    const at = time => new Date(Date.parse(from) + time).toISOString();
    const manyTimes = Array.from({length: 3001}, (_, i) => ({timestamp: at(i + 1), value_type: 'gauge', observations: []}));
    const group = Array.from({length: 256}, (_, i) => ({key: 'c' + String(i).padStart(3, '0'), value: 1}));
    const manyRows = manyTimes.slice(0, 188).map((row, index) => ({...row,
      observations: index < 187 ? group : group.slice(0, 129)}));
    const atLimits = manyTimes.slice(0, 3000).map((row, index) => ({...row,
      observations: index < 187 ? group : index === 187 ? group.slice(0, 128) : []}));
    const groupColors = group.map(({key}) => [key, '#abc123']);
    const changes = {
      source: read({sourceId: 'b'.repeat(64)}), panel: read({panel: 'other'}), family: read({family: 'other'}),
      malformedSource: read({sourceId: 'bad'}, undefined, {source: 'bad'}), version: read({version: 2}),
      noOrder: read({stackOrder: undefined}), invalidMode: read({stackOrder: null}),
      malformedOrder: read({stackOrder: 'Lock'}), partialOrder: read({stackOrder: ['Lock']}),
      repeatedOrder: read({stackOrder: ['CPU', 'IO', 'IO']}), unknownOrder: read({stackOrder: ['CPU', 'IO', 'new']}),
      wrongType: read({stackOrder: ['CPU', 'IO', ['Lock']]}),
      missingColors: read({categoryColors: undefined}), truncatedColors: read({categoryColors: categoryColors.slice(1)}),
      repeatedKey: read({categoryColors: [categoryColors[1], ...categoryColors.slice(1)]}),
      unknownKey: read({categoryColors: [['constructor', '#123456'], ...categoryColors.slice(1)]}),
      malformedPair: read({categoryColors: [null, ...categoryColors.slice(1)]}),
      nonString: read({categoryColors: [['CPU', ['#123456']], ...categoryColors.slice(1)]}),
      unsafe: read({categoryColors: [['CPU', '#123456;background:red'], ...categoryColors.slice(1)]}),
      backwards: read({to: from}), outOfBounds: read({to: snapshots[3].timestamp}),
      repeatedTime: read({snapshots: [snapshots[0], snapshots[0]]}),
      repeatedCategory: read({snapshots: [{...snapshots[0], observations: [snapshots[0].observations[0], snapshots[0].observations[0]]}]}),
      invalidType: read({snapshots: [{...snapshots[0], value_type: 'text'}]}),
      nullRows: read({snapshots: [{...snapshots[0], observations: null}]}),
      missingValue: read({snapshots: [{...snapshots[0], observations: [{key: 'CPU'}]}]}),
      invalidKey: read({snapshots: [{...snapshots[0], observations: [{key: '\ud800', value: 1}]}]}),
      keyTooLong: read({snapshots: [{...snapshots[0], observations: [{key: 'é'.repeat(129), value: 1}]}]}),
      tooManyTimes: read({snapshots: manyTimes, stackOrder: [], categoryColors: []}),
      tooManyRows: read({snapshots: manyRows, stackOrder: group.map(row => row.key), categoryColors: groupColors}),
      tooManyCategories: read({stackOrder: [0, 1, 2].flatMap(i => group.map(row => i + row.key)),
        categoryColors: [0, 1, 2].flatMap(i => group.map(row => [i + row.key, '#abc123'])),
        snapshots: manyTimes.slice(0, 3).map((row, index) => ({...row,
          observations: group.map(obs => ({...obs, key: index + obs.key}))}))}),
      chartMismatch: read({}, root => root.insertAdjacentHTML('beforeend', `<svg class="chart" data-family="${family}" data-from="${from}" data-to="${from}"/>`)),
      chartFamilyMismatch: read({}, root => root.insertAdjacentHTML('beforeend', `<svg class="chart" data-family="other" data-from="${from}" data-to="${to}"/>`)),
      noFreshness: read({}, root => delete root.dataset.updatedAt),
      error: read({}, root => root.insertAdjacentHTML('beforeend', '<div class="state error">Unavailable</div>')),
      duplicatePayload: read({}, root => root.append(root.firstElementChild.cloneNode(true))),
      duplicateWrongType: read({}, root => root.insertAdjacentHTML('beforeend', '<script class="dynamic-zoom-data"><\/script>')),
    };
    return {bounds: [String(good.start), String(good.end)], original: good.snapshots,
      empty: read({snapshots: [], stackOrder: [], categoryColors: []})?.snapshots,
      atLimits: read({snapshots: atLimits, stackOrder: group.map(row => row.key), categoryColors: groupColors})?.snapshots.length,
      freshness: good.updatedAt,
      errors: Object.entries(changes).filter(([, value]) => value !== null).map(([name]) => name)};
  });
  document.querySelector('#results').textContent = encodeURIComponent(JSON.stringify(results));
}

let results, directory;
before(() => {
  directory = fs.mkdtempSync(path.join(os.tmpdir(), 'yama-stacked-vectors-'));
  const html = path.join(directory, 'vectors.html');
  const assets = ['axis-labels.js', 'zoom.js', 'area-smoothing.js', 'stacked.js'].map(name => path.join(__dirname, '../assets', name));
  fs.writeFileSync(html, '<!doctype html><meta charset="utf-8"><pre id="results"></pre>' +
    assets.filter(file => fs.existsSync(file)).map(file => `<script>${fs.readFileSync(file, 'utf8')}</script>`).join('\n') +
    `<script>(${browserVectors})(${JSON.stringify(fixture)}, ${JSON.stringify(source)})</script>`);
  const chrome = process.env.CHROME_PATH || (process.platform === 'win32'
    ? path.join(process.env.ProgramFiles, 'Google/Chrome/Application/chrome.exe') : 'chromium');
  const output = execFileSync(chrome, ['--headless', '--disable-gpu', '--disable-background-networking', '--disable-component-update',
    '--disable-sync', '--host-resolver-rules=MAP * ~NOTFOUND', '--no-first-run',
    '--dump-dom', `--user-data-dir=${path.join(directory, 'profile')}`, pathToFileURL(html).href],
  {encoding: 'utf8', timeout: 20000, windowsHide: true, stdio: ['ignore', 'pipe', 'ignore']});
  const text = /<pre id="results">([^<]+)<\/pre>/.exec(output)?.[1];
  assert.ok(text, `Chromium did not return renderer vector results: ${output.slice(0, 150)}`);
  results = JSON.parse(decodeURIComponent(text));
});
after(() => { if (directory) fs.rmSync(directory, {recursive: true, force: true, maxRetries: 5, retryDelay: 100}); });

test('renders the same raw shared membership, geometry, and legend in a detached fragment', () => {
  const model = results.membership;
  assert.ok(model?.detached, JSON.stringify(model) ?? 'Missing stacked renderer');
  assert.deepEqual(model.totals, fixture.totals);
  assert.equal(model.cpu, 'M 48 215.6 L 233 201.2 L 418 215.6 L 603 230 L 603 230 L 418 230 L 233 230 L 48 230 Z');
  assert.equal(model.decorations, 0);
  assert.deepEqual(model.empty, [[fixture.snapshots[3].timestamp, false]], 'filtering leaves only genuine empty times');
  assert.equal(model.lockBreaks, 2);
  assert.equal(model.hitGroup, true);
  assert.deepEqual(model.time, [fixture.from, fixture.to]);
  assert.equal(model.freshness, '2026-12-07T10:00:00Z');
  assert.equal(model.lockColorStable, true);
  assert.deepEqual(model.legend, fixture.legend);
  assert.deepEqual(model.colors, fixture.colors);
  assert.deepEqual(model.selected, ['Lock', 'Lock']);
  assert.deepEqual(model.exact, fixture.snapshots.slice(1, 3).map(row => row.timestamp));
  const order = ([ta, ka], [tb, kb]) => ta.localeCompare(tb) || ka.localeCompare(kb);
  assert.deepEqual(model.hits.sort(order), fixture.snapshots.flatMap(row => row.observations.map(({key, value}) =>
    [row.timestamp, key, String(value), true])).sort(order));
});

test('preserves escaped exact keys, coincident zeros, and large finite axis coordinates', () => {
  const model = results.states;
  assert.ok(model?.positivePlot, JSON.stringify(model) ?? 'Missing stacked renderer');
  assert.ok(Number.isFinite(Number(model.fullTickValue)) && Number(model.fullTickValue) > 1e300);
  assert.ok(model.exactLegendKey);
  assert.equal(model.singleMarks, 0, 'a single raw position has no duration');
  assert.equal(model.narrowMarks, 0);
  const tip = Number(/^M 48 [\d.]+ L ([\d.]+) 230 /.exec(model.narrow)?.[1]);
  assert.ok(tip > 48 && tip < 48.005, 'keep the two endpoints of a subpixel taper');
  assert.equal(model.finiteRankedStack, true, 'the ranked total near the numeric limit fits');
  assert.deepEqual(model.zhits.sort(), [['Å <"&\r\n>😀', '0.00001234567', true], ['B', '0', true], ['C', '0', true]].sort());
  for (const [state, pattern] of Object.entries({empty: /No data/, categoryless: /No categories observed/,
    filtered: /No selected categories/, negative: /negative/, mixed: /mixed value types/, overflow: /non-finite/})) {
    assert.match(model[state], pattern);
    assert.ok(model[state].includes(fixture.from) && model[state].includes(fixture.to));
  }
});

test('area order is stable across crossings, UTF-8 keys, priorities and filtering', () => {
  const repeated = keys => [...keys, ...keys, ...keys];
  // Hit regions are emitted top to bottom.
  assert.deepEqual(results.order.fallback, repeated(['😀', '\ue000', 'constructor', '__proto__', ' A']));
  assert.deepEqual(results.order.priority, repeated(['\ue000', '__proto__', ' A', 'constructor']));
});

test('exact hostile keys retain assigned colors and dividers cover low-contrast contacts only', () => {
  const model = results.dividers;
  const assigned = [['__proto__', '#713dc7'], ['constructor', '#fac212'], ['toString', '#723cc6']];
  assert.deepEqual(model.fills, assigned);
  assert.deepEqual(model.colors, assigned);
  assert.equal(model.edges, 'M 233 176 L 418 176 M 418 176 L 603 176 M 603 176 L 788 176');
  assert.match(model.hidden, /^M 48 [\d.]+ L 233 /);
  assert.equal(model.one, '');
  assert.equal(model.lines, '');
  assert.deepEqual(model.columns, [0, 1, 1, 1, 1]);
});

test('similar colors chosen for a named stack render without family dividers', () => {
  assert.deepEqual(results.named, [[4, 0], [2, 0]]);
});

test('reuses only complete original coverage bound to source, panel, family, and inclusive bounds', () => {
  const model = results.coverage;
  assert.ok(model?.original, JSON.stringify(model) ?? 'Missing stacked coverage');
  assert.deepEqual(model.original, fixture.snapshots);
  assert.deepEqual(model.empty, []);
  assert.equal(model.atLimits, 3000);
  assert.deepEqual(model.errors, []);
  assert.deepEqual(model.bounds.map(BigInt), [1796634000123456789n, 1796634040123456789n]);
  assert.equal(model.freshness, '2026-12-07T10:00:00Z');
});
