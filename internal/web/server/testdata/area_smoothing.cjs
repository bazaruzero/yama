const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const window = {};
vm.runInNewContext(fs.readFileSync(path.join(__dirname, '../assets/area-smoothing.js'), 'utf8'), {window});
const smoothing = window.YamaAreaSmoothing;
const epoch = 1765000000123456789n;
const ns = 1000000000n;

function project(frames, options = {}) {
  return smoothing.project(frames, {spanSeconds: 1800, widthPx: 770, ...options});
}

function framesAt(rows, times = rows.map((_, i) => i * 5), keys = ['A', 'B']) {
  const categories = keys.map((key, order) => ({key, order, color: '#123456'}));
  return rows.map((row, i) => {
    let high = 0;
    const samples = [];
    row.forEach((value, j) => {
      if (value === null) return;
      const low = high;
      high += value;
      samples.push({category: categories[j], value, low, hi: high});
    });
    return {time: epoch + BigInt(times[i]) * ns, stamp: 't' + i, samples};
  });
}

function close(actual, expected) {
  assert.ok(Math.abs(actual - expected) <= Math.abs(expected) * 1e-12,
    `got ${actual}, expected ${expected}`);
}

test('plot width, time span and target pixels select the nearest window, rounding ties down', () => {
  assert.equal(smoothing.windowSeconds(1800, 770), 30);
  assert.equal(smoothing.windowSeconds(1800, 1440), 15);
  assert.equal(smoothing.windowSeconds(1800, 770, 7), 15);
  assert.equal(smoothing.windowSeconds(300, 770), 5);
  for (const seconds of [0.5, 1, 5, 10, 15, 20, 30, 45, 60, 90, 120, 180, 300, 600, 3600]) {
    assert.equal(smoothing.windowSeconds(seconds, 11), seconds);
  }
  assert.equal(smoothing.windowSeconds(25, 11), 20);
  assert.equal(smoothing.windowSeconds(25.01, 11), 30);
  assert.equal(smoothing.windowSeconds(75, 11), 60);
});

test('disabled, unmeasurable, unresolved and cadence-limited windows bypass filtering', () => {
  const frames = framesAt([[4], [12], [7]]);
  for (const options of [{smoothingPx: 0}, {widthPx: 0}, {widthPx: NaN}, {spanSeconds: Infinity},
    {spanSeconds: 300}, {intervalSeconds: 30}, {intervalSeconds: 60}]) {
    assert.equal(project(frames, options), null);
  }
  assert.equal(project([]), null);
  assert.equal(project(frames.slice(0, 1)), null);
  assert.equal(project([frames[0], frames[0]]), null);
});

test('subsecond windows that match the cadence still bypass filtering', () => {
  const frames = framesAt([[1], [3]]);
  frames[1].time = epoch + 300000000n;
  assert.equal(project(frames, {spanSeconds: 30, widthPx: 1100}), null);
});

test('a centered 30-second window turns 12 into 8 and normalizes both partial edges', () => {
  const base = framesAt([[4], [6], [8], [12], [7], [5], [4]]);
  const {frames, windowSeconds, cadenceSeconds} = project(base);
  assert.equal(windowSeconds, 30);
  assert.equal(cadenceSeconds, 5);
  assert.equal(frames[3].samples[0].baseValue, 12);
  assert.equal(frames[3].samples[0].value, 8);
  assert.equal(frames[0].samples[0].value, 94 / 16);
  assert.equal(frames.at(-1).samples[0].value, 86 / 16);
  assert.equal(project(base.slice(0, 4)).frames[3].samples[0].value, 146 / 16);
});

test('median spacing and exact time distances include the half-window boundary only', () => {
  const base = framesAt([[1], [3], [7], [12], [70]], [0, 3, 8, 15, 25]);
  const {frames, cadenceSeconds} = project(base);
  assert.equal(cadenceSeconds, 6);
  close(frames[2].samples[0].value, (20 + 26 * 3 + 36 * 7 + 22 * 12) / 104);
  close(frames[0].samples[0].value, (36 + 30 * 3 + 20 * 7 + 6 * 12) / 92);
  base[3].time++;
  base[4].time++;
  const shifted = project(base);
  assert.equal(shifted.cadenceSeconds, 6.0000000005);
  close(shifted.frames[0].samples[0].value, (36 + 30 * 3 + 20 * 7 + 5.5e-9) / (86 + 1.5e-9));
});

test('an isolated reading outside all neighboring windows retains its exact value', () => {
  const value = 0.09999999999999999;
  const base = framesAt([[1], [2], [3], [value]], [0, 1, 2, 500]);
  assert.equal(project(base).frames[3].samples[0].value, value);
});

test('a missing member ends only its own run and isolated observations keep their identities', () => {
  const keys = ['__proto__', 'constructor', ' A', 'A', 'é', 'e\u0301'];
  const base = framesAt([[2, 6], [null, 12, 1, 2, 3, 4], [18, 6]], [0, 5, 10], keys);
  const {frames, high} = project(base);
  assert.deepEqual(frames.map(frame => frame.samples.length), [2, 5, 2]);
  assert.equal(frames[0].samples[0].value, 2);
  assert.equal(frames[2].samples[0].value, 18);
  close(frames[1].samples[0].value, (5 * 6 + 7 * 12 + 5 * 6) / 17);
  assert.deepEqual(frames[1].samples.slice(1).map(s => s.value), [1, 2, 3, 4]);
  for (const [index, frame] of frames.entries()) {
    assert.equal(frame.time, base[index].time);
    assert.equal(frame.stamp, base[index].stamp);
    let total = 0;
    for (const [j, sample] of frame.samples.entries()) {
      assert.equal(sample.category, base[index].samples[j].category);
      assert.equal(sample.low, total);
      total += sample.value;
      assert.equal(sample.hi, total);
    }
  }
  close(high, 18 + (3 * 6 + 5 * 12 + 7 * 6) / 15);
});

test('individual zeros contribute while an all-zero visible frame pins and separates bursts', () => {
  const base = framesAt([[12, 3], [0, 3], [0, 0], [0, 3], [24, 3]]);
  const {frames} = project(base);
  assert.deepEqual(frames.map(f => f.samples[0].value), [7, 5, 0, 10, 14]);
  assert.deepEqual(frames.map(f => f.samples[1].value), [3, 3, 0, 3, 3]);
  assert.equal(frames[2].samples[1].hi, 0);
});

test('successful empty snapshots and filtered snapshots both cut runs and stay distinguishable', () => {
  const base = framesAt([[2], [], [40], [], [180]]);
  base[1].emptySnapshot = true;
  base[3].emptySnapshot = false;
  const {frames} = project(base);
  assert.deepEqual(frames.map(f => f.samples[0]?.value), [2, undefined, 40, undefined, 180]);
  assert.equal(frames[1].emptySnapshot, true);
  assert.equal(frames[3].emptySnapshot, false);
});

test('rate reset cuts keep converted rates separate and leave unbroken peers independent', () => {
  const base = framesAt([[1, 12], [25, 24], [25, 24], [50, 48]]);
  base[1].samples[0].breakBefore = true;
  base[3].breakBefore = true;
  const {frames} = project(base);
  assert.deepEqual(frames.map(f => f.samples[0].value), [1, 25, 25, 50]);
  close(frames[0].samples[1].value, (7 * 12 + 8 * 24) / 15);
  assert.equal(frames[3].samples[1].value, 48);
  assert.equal(frames[3].breakBefore, true);
});

test('dense displayed means use the nominal cadence and keep interval bounds and gaps', () => {
  const base = framesAt([[2], [8], [], [20], [50]], [8, 15, 25, 35, 42]);
  for (const frame of base) frame.interval = {from: frame.time - 5n * ns, to: frame.time + 5n * ns};
  base[0].interval = {from: epoch + 6n * ns, to: epoch + 10n * ns};
  base[4].interval = {from: epoch + 40n * ns, to: epoch + 44n * ns};
  const {frames} = project(base, {intervalSeconds: 10, spanSeconds: 3600});
  assert.deepEqual(frames.map(f => f.samples[0]?.value), [4.5625, 5.4375, undefined, 32.8125, 37.1875]);
  assert.deepEqual(frames.map(f => f.samples[0]?.baseValue), [2, 8, undefined, 20, 50]);
  assert.deepEqual(frames.map(f => f.interval), base.map(f => f.interval));
  assert.equal(project(base, {intervalSeconds: 60}), null);
});

test('resizing always recomputes from immutable base observations', () => {
  const base = framesAt([[1, 5], [13, 20], [4, 8]]);
  const saved = structuredClone(base);
  const wide = project(base, {widthPx: 1440});
  const narrow = project(base);
  assert.notEqual(wide.frames[1].samples[0].value, narrow.frames[1].samples[0].value);
  assert.deepEqual(project(base, {widthPx: 1440}), wide);
  assert.deepEqual(base, saved);
});

test('large finite values stay finite and a non-finite projected stack safely bypasses', () => {
  const max = Number.MAX_VALUE;
  const base = framesAt([[max], [max / 2], [max], [1], [2], [3], [4], [5]]);
  const {frames} = project(base);
  close(frames[0].samples[0].value, max / 32 * 25);
  close(frames.at(-1).samples[0].value, (2 + 9 + 20 + 35) / 16);
  for (const frame of frames) assert.ok(Number.isFinite(frame.samples[0].hi));
  assert.equal(project(framesAt([[max], [1, max], [max]])), null);
  assert.equal(project(framesAt([[1], [Infinity]])), null);
});

// Direct convolution is the independent oracle for these small reference vectors.
function reference(base, i, j, seconds, cadence) {
  let sum = 0, total = 0;
  for (const frame of base) {
    const distance = Math.abs(Number(frame.time - base[i].time)) / 1e9;
    if (distance > seconds / 2) continue;
    const weight = seconds + cadence - 2 * distance;
    total += weight;
    sum += weight * frame.samples[j].value;
  }
  return sum / total;
}

test('irregular samples match direct convolution at narrow, wide and full-run windows', () => {
  const base = framesAt(Array.from({length: 143}, (_, i) => [1 + i % 17, (i * 37) % 29]));
  for (const [i, frame] of base.entries()) frame.time += BigInt((i * i * 733) % 3000) * 1000000n;
  for (const seconds of [10, 30, 180, 1800]) {
    const {frames} = project(base, {spanSeconds: seconds, widthPx: 11, intervalSeconds: 5});
    frames.forEach((frame, i) => frame.samples.forEach((sample, j) => {
      close(sample.value, reference(base, i, j, seconds, 5));
    }));
  }
});

test('a full-range filter preserves every reading at both normal display limits', () => {
  const keys = Array.from({length: 16}, (_, j) => 'series.' + j);
  const rows = Array.from({length: 3000}, (_, i) => keys.map((_, j) => 1 + (i + j) % 41));
  const base = framesAt(rows, undefined, keys);
  const {frames, windowSeconds} = project(base, {spanSeconds: 36000, widthPx: 11});
  assert.equal(frames.length, 3000);
  assert.equal(frames.reduce((n, f) => n + f.samples.length, 0), 48000);
  for (const i of [0, 1499, 2999]) {
    for (const j of [0, 15]) close(frames[i].samples[j].value, reference(base, i, j, windowSeconds, 5));
  }
});

test('zero mode uses a shared denominator and keeps missing estimates separate from measured zeros', () => {
  const base = framesAt(Array.from({length: 9}, (_, i) => [5, i === 4 ? 5 : null]), undefined, ['CPU', 'Lock']);
  const saved = structuredClone(base);
  const {frames, high} = project(base, {missing: 'zero'});
  assert.equal(high, 6.4);
  assert.deepEqual(frames.map(f => f.samples[0].value), Array(9).fill(5));
  // At i=1 the truncated window weighs 5+7+5+3+1, even though the
  // frame at i=0 has no Lock band. Both ends use the same normalization.
  assert.deepEqual(frames.map(f => f.samples[1]?.value),
    [undefined, 5 / 21, 15 / 24, 1, 1.4, 1, 15 / 24, 5 / 21, undefined]);
  const lock = frames[5].samples[1];
  assert.equal(lock.category, base[4].samples[1].category);
  assert.equal(Object.hasOwn(lock, 'baseValue'), false);
  assert.equal(lock.low, 5);
  assert.equal(lock.hi, 6);
  assert.equal(frames[4].samples[1].baseValue, 5);
  assert.deepEqual(project(base, {missing: 'break'}), project(base));
  assert.equal(project(base).frames[4].samples[1].value, 5);
  assert.deepEqual(base, saved);
  base[5].samples.push({category: lock.category, value: 0, low: 5, hi: 5});
  const measured = project(base, {missing: 'zero'}).frames[5].samples[1];
  assert.equal(measured.value, 1);
  assert.equal(measured.baseValue, 0);
});

test('zero mode respects empty, hidden, all-zero and reset boundaries and dense holes', () => {
  const base = framesAt([[5, 5], [5], [], [8], [0], [10], [], [12], [14, 3], [18], [], [4, 6], [4]]);
  base[2].emptySnapshot = true;
  base[6].emptySnapshot = false;
  base[8].breakBefore = true;
  base[9].samples[0].breakBefore = true;
  for (const frame of base) frame.interval = {from: frame.time, to: frame.time + ns * 5n};
  const {frames} = project(base, {missing: 'zero', intervalSeconds: 5});
  assert.deepEqual(frames.map(f => f.samples[1]?.value),
    [35 / 12, 25 / 12, undefined, undefined, undefined, undefined, undefined, undefined, 3, undefined, undefined, 3.5, 2.5]);
  assert.deepEqual(frames.map(f => f.samples[0]?.value),
    [5, 5, undefined, 8, 0, 10, undefined, 12, 14, 18, undefined, 4, 4]);
  assert.deepEqual(frames.map(f => f.interval), base.map(f => f.interval));
  assert.equal(frames[2].emptySnapshot, true);
  assert.equal(frames[6].emptySnapshot, false);
});

test('zero mode reprojection discards previous estimates and keeps original zeros and cuts', () => {
  const base = framesAt([[5], [5, 0], [5], [5, 5], [5], [5], [5]]);
  base[1].samples[1].breakBefore = true;
  const previous = project(base, {missing: 'zero'});
  const saved = structuredClone(previous);
  for (const options of [{missing: 'zero'}, {missing: 'zero', widthPx: 1440}, {missing: 'break'}]) {
    assert.deepEqual(project(previous.frames, options), project(base, options));
  }
  assert.deepEqual(structuredClone(previous), saved);
});

test('zero mode matches direct convolution of sparse layers and visible totals on irregular timestamps', () => {
  const keys = ['priority', '__proto__', 'constructor', '待機', '\uE000', '😀'];
  const base = framesAt(Array.from({length: 117}, (_, i) =>
    keys.map((_, k) => k && (i * 11 + k) % (k + 3) ? null : (k ? 0 : 1) + (i * 13 + k) % 17)), undefined, keys);
  for (const [i, frame] of base.entries()) {
    frame.time += BigInt((i * i * 733) % 3000) * 1000000n;
    for (const sample of frame.samples) if (sample.category.order) sample.category.order = 1;
  }
  for (const seconds of [15, 30, 180, 1800]) {
    const {frames} = project(base, {missing: 'zero', spanSeconds: seconds, widthPx: 11, intervalSeconds: 5});
    for (const [i, frame] of frames.entries()) {
      const sums = new Map();
      let total = 0, weights = 0;
      for (const source of base) {
        const distance = Math.abs(Number(source.time - frame.time)) / 1e9;
        if (distance > seconds / 2) continue;
        const weight = seconds + 5 - 2 * distance;
        weights += weight;
        total += weight * source.samples.at(-1).hi;
        for (const {category, value} of source.samples) {
          sums.set(category.key, (sums.get(category.key) ?? 0) + value * weight);
        }
      }
      const observed = new Map(base[i].samples.map(sample => [sample.category.key, sample.value]));
      assert.deepEqual(frame.samples.map(s => s.category.key), keys.filter(key => sums.get(key) || observed.has(key)));
      for (const sample of frame.samples) {
        close(sample.value, sums.get(sample.category.key) / weights);
        assert.equal(sample.baseValue, observed.get(sample.category.key));
      }
      close(frame.samples.at(-1).hi, total / weights);
    }
  }
});

test('zero mode limits the whole projection before expanding beyond 48,000 values or 3,000 times', () => {
  const keys = Array.from({length: 17}, (_, j) => 'k' + j);
  const base = framesAt(Array.from({length: 3000}, (_, i) => i === 1 ? Array(16).fill(1) : [1]), undefined, keys);
  const options = {missing: 'zero', spanSeconds: 43200, widthPx: 11};
  const {frames} = project(base, options);
  assert.equal(frames.reduce((n, f) => n + f.samples.length, 0), 48000);
  const extra = {category: {key: 'k16', order: 16}, value: 0};
  base[2].samples.push(extra);
  assert.ok(project(base, options) === null, 'an original zero still counts toward the budget');
  extra.value = 1;
  assert.ok(project(base, options) === null, 'too much positive support must bypass the entire projection');
  assert.equal(base[2].samples.length, 2);
  const sparse = project(base, {missing: 'zero'});
  assert.equal(sparse.frames[0].samples.length, 17);
  assert.equal(sparse.frames[6].samples.length, 1);
  assert.ok(project([...base, {time: epoch + 15000n * ns, samples: []}], {missing: 'zero'}) === null);
});

test('zero mode retains finite shared means when weighted sums overflow', () => {
  const base = framesAt([[1, Number.MAX_VALUE], [1], [1], [1], [1]]);
  const {frames} = project(base, {missing: 'zero'});
  assert.equal(frames[3].samples.length, 2);
  close(frames[3].samples[1].value, Number.MAX_VALUE / 21);
  assert.equal(frames[4].samples.length, 1);
  assert.equal(project(framesAt([[1], [Infinity]]), {missing: 'zero'}), null);
});
