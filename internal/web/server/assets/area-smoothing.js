// Project ordered area frames at the measured plot width. Times are BigInt
// nanoseconds. Convert only differences to numbers, never epoch timestamps.
(() => {
  const second = 1e9;
  const {maxTimes, maxObservations} = window.YamaPlot ?? {maxTimes: 3000, maxObservations: 48000};
  const durations = [1, 1.5, 2, 3, 5, 10, 15, 20, 30, 45, 60];
  const hours = [1, 1.5, 2, 3, 5, 6, 8, 12, 18, 24];

  // Unicode scalar order is also UTF-8 byte order for valid category keys.
  function compareKeys(a, b) {
    for (let i = 0; i < a.length && i < b.length;) {
      const ac = a.codePointAt(i), bc = b.codePointAt(i);
      if (ac !== bc) return ac - bc;
      i += ac > 0xffff ? 2 : 1;
    }
    return a.length - b.length;
  }

  function compareStackOrder(a, b) {
    return a.order - b.order || compareKeys(a.key, b.key);
  }

  function windowSeconds(spanSeconds, widthPx, smoothingPx = 11) {
    const target = spanSeconds * smoothingPx / widthPx;
    if (!(target > 0) || !Number.isFinite(target)) return 0;
    // Divide by a whole decimal scale for short windows. Multiplying by
    // e.g. 0.1 can put a 300 ms window just above a 300 ms cadence.
    const scale = target < 1 ? 10 ** -Math.floor(Math.log10(target)) : 1;
    let unit = 1;
    if (target >= 86400) unit = 86400 * 10 ** Math.floor(Math.log10(target / 86400));
    else if (target >= 3600) unit = 3600;
    else if (target >= 60) unit = 60;
    let nearest = unit;
    for (const multiple of unit === 3600 ? hours : durations) {
      const next = multiple * unit;
      if (target * scale <= (nearest + next) / 2) break;
      nearest = next;
    }
    return nearest / scale;
  }

  function medianSpacing(frames) {
    const gaps = [];
    for (let i = 1; i < frames.length; i++) {
      const gap = frames[i].time - frames[i - 1].time;
      if (gap > 0n) gaps.push(Number(gap));
    }
    if (!gaps.length) return 0;
    gaps.sort((a, b) => a - b);
    const mid = Math.floor(gaps.length / 2);
    return gaps.length % 2 ? gaps[mid] : (gaps[mid - 1] + gaps[mid]) / 2;
  }

  function mean(group) {
    return Number.isFinite(group.sum) ? group.sum / group.weight : group.average;
  }

  function include(target, source, scale = 1) {
    const weight = source.weight * scale;
    if (!weight) return;
    const total = target.weight + weight;
    const sum = target.sum + source.sum * scale;
    // Keep exact sums where possible. If large readings overflow one,
    // interpolate between the means starting at the smaller value.
    if (!Number.isFinite(sum)) {
      const b = mean(source), a = target.weight ? mean(target) : b;
      target.average = a < b ? a + (b - a) * (weight / total) : b + (a - b) * (target.weight / total);
    }
    target.weight = total;
    target.sum = sum;
  }

  const distance = (a, b) => a.time >= b.time ? a.time - b.time : b.time - a.time;

  // Each half of the triangle is linear. For a group of neighbors, apply
  // the farthest one's weight to all, plus twice each offset toward the
  // center. Keep both means so even a very wide window costs linear time.
  function addHalf(run, radius, edgeWeight) {
    let first = 0;
    while (first < run.length) {
      const group = {weight: 0, sum: 0}, offsets = {weight: 0, sum: 0};
      function contribute(center, farthest) {
        const weight = edgeWeight + 2 * Number(radius - distance(center, farthest));
        include(center.result, group, weight);
        include(center.result, offsets);
      }

      // Within one radius of the first point, each center sees the whole
      // preceding prefix. The center itself is counted after both halves.
      let end = first;
      while (end < run.length && distance(run[end], run[first]) <= radius) {
        const point = run[end++];
        contribute(point, run[first]);
        include(group, point);
        include(offsets, point, 2 * Number(distance(point, run[first])));
      }

      // Only the next block can still see this block. Walk it backwards
      // so the visible suffix grows without ever subtracting large values.
      group.weight = offsets.weight = group.sum = offsets.sum = 0;
      let next = end;
      while (next < run.length && distance(run[next], run[end - 1]) <= radius) next++;
      let start = end;
      for (let i = next - 1; i >= end; i--) {
        while (start > first && distance(run[i], run[start - 1]) <= radius) {
          const point = run[--start];
          if (group.weight) {
            const shift = 2 * Number(distance(point, run[start + 1]));
            include(offsets, group, shift);
          }
          include(group, point);
        }
        contribute(run[i], run[start]);
      }
      first = end;
    }
  }

  // Isolate a reset on both sides so a continuing peer cannot support an
  // estimate at the reset itself. Ordinary membership gaps still share.
  const sharedCut = (frame, previous) => frame.rateReset || previous?.rateReset ||
    frame.breakBefore || frame.samples.some(sample => sample.breakBefore);

  // Each positive observation covers a contiguous range of target times.
  // Walk each key's union of ranges once, retaining real samples (even
  // zeros) and reserving space only for estimates with positive support.
  function shareWindows(frames, radius, edgeWeight) {
    let count = frames.reduce((n, frame) => n + frame.samples.length, 0);
    if (count > maxObservations) return null;
    const weights = [];
    let i = 0;
    while (i < frames.length) {
      const run = [];
      while (i < frames.length) {
        const frame = frames[i];
        if (!frame.samples.some(sample => sample.value > 0)) break;
        if (run.length && sharedCut(frame, frames[i - 1])) break;
        const keys = new Set(frame.samples.map(sample => sample.category.key));
        run.push({index: i++, time: frame.time, samples: frame.samples, keys,
          weight: 1, sum: 0, result: {weight: 0, sum: 0}});
      }
      if (!run.length) {
        i++;
        continue;
      }

      const covered = new Map();
      let left = 0, end = 0;
      for (const point of run) {
        while (point.time - run[left].time > radius) left++;
        while (end < run.length && run[end].time - point.time <= radius) end++;
        for (const {category, value} of point.samples) {
          if (!value) continue;
          const first = Math.max(left, covered.get(category.key) ?? 0);
          for (let j = first; j < end; j++) {
            if (run[j].keys.has(category.key)) continue;
            if (++count > maxObservations) return null;
            run[j].samples.push({category, value: 0, estimated: true});
          }
          covered.set(category.key, end);
        }
      }

      // Even positions outside a key's support can contribute denominator
      // weight at its edges. Compute both halves once for all categories.
      addHalf(run, radius, edgeWeight);
      addHalf(run.reverse(), radius, edgeWeight);
      for (const point of run) {
        weights[point.index] = point.result.weight;
        if (point.samples.length > point.keys.size) {
          point.samples.sort((a, b) => compareStackOrder(a.category, b.category));
        }
      }
    }
    return weights;
  }

  function smoothRuns(frames, radius, edgeWeight, centerWeight, weights) {
    const byKey = new Map();
    function finish(run) {
      if (run.length < 2) return;
      addHalf(run, radius, edgeWeight);
      addHalf(run.reverse(), radius, edgeWeight);
      for (const point of run) {
        if (!point.result.weight) continue;
        if (weights) {
          const missing = weights[point.index] - point.result.weight;
          if (missing > 0) include(point.result, {weight: missing, sum: 0});
        }
        include(point.result, point, centerWeight);
        point.sample.value = mean(point.result);
      }
    }
    for (const [i, frame] of frames.entries()) {
      // Skipping an entire frame ends every run. A single measured zero
      // still participates whenever another layer is positive.
      if (!frame.samples.some(sample => sample.value > 0)) continue;
      const cut = weights ? sharedCut(frame, frames[i - 1]) : frame.breakBefore;
      for (const sample of frame.samples) {
        const key = sample.category.key;
        let run = byKey.get(key);
        if (!run || cut || sample.breakBefore || (!weights && sample.gapBefore) || run.at(-1).index !== i - 1) {
          if (run) finish(run);
          run = [];
          byKey.set(key, run);
        }
        run.push({index: i, time: frame.time, sample, weight: 1, sum: sample.value, result: {weight: 0, sum: 0}});
      }
    }
    for (const run of byKey.values()) finish(run);
  }

  // Supply dense interval centers and the nominal interval width, keeping
  // gaps as empty frames or explicit cuts. A null projection uses base paint.
  function project(base, {spanSeconds, widthPx, smoothingPx, intervalSeconds, missing = "break"}) {
    if (base.length > maxTimes) return null;
    const seconds = windowSeconds(spanSeconds, widthPx, smoothingPx);
    const duration = seconds * second;
    if (!duration || !Number.isFinite(duration)) return null;
    const cadence = intervalSeconds == null ? medianSpacing(base) : intervalSeconds * second;
    if (!(cadence > 0 && duration > cadence)) return null;

    const frames = base.map(frame => ({...frame, samples: frame.samples.filter(sample => !sample.estimated).map(sample => {
      const value = sample.baseValue ?? sample.value;
      return {...sample, value, baseValue: value};
    })}));
    const radius = BigInt(Math.floor(duration / 2));
    const edgeWeight = cadence + duration % 2;
    const weights = missing === "zero" ? shareWindows(frames, radius, edgeWeight) : undefined;
    if (weights === null) return null;
    smoothRuns(frames, radius, edgeWeight, duration + cadence, weights);
    let high = 0;
    for (const frame of frames) {
      let total = 0;
      if (weights) frame.samples = frame.samples.filter(sample => !sample.estimated || sample.value > 0);
      for (const sample of frame.samples) {
        sample.low = total;
        total += sample.value;
        sample.hi = total;
      }
      if (!Number.isFinite(total)) return null;
      high = Math.max(high, total);
    }
    return {frames, high, windowSeconds: seconds, cadenceSeconds: cadence / second};
  }

  window.YamaAreaSmoothing = {windowSeconds, project, compareKeys, compareStackOrder};
})();
