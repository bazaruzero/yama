// Complete source-bound snapshots retain original membership during local zoom.
(() => {
  const {top, right, bottom, maxTimes, maxObservations, element, coord, mean, reading,
    columnBounds, thresholdBounds, valueAxis, valueTicks, axes, timestamp, chartElement, emptyPlot, drawThresholds, crosshair,
    linePanelID, addLineGradient, drawLineRun} = window.YamaPlot;
  const {decimal} = window.YamaAxis;
  const {validScale, selectionScale, scaledReading, scaledMean} = window.YamaPlot;
  const {compareKeys, compareStackOrder} = window.YamaAreaSmoothing;
  const areaViews = new WeakMap();
  const maxRows = 256, maxCategories = 512;
  const encoder = new TextEncoder();
  const utc = (text, parseInstant) => typeof text === "string" && text.endsWith("Z") ? parseInstant(text) : null;

  function fields(object, names) {
    return object && typeof object === "object" && Object.keys(object).length === names.length &&
      names.every(name => Object.hasOwn(object, name));
  }

  function validKey(key) {
    return typeof key === "string" && key.length > 0 && encoder.encode(key).length <= 256 &&
      !/[\u0000\uD800-\uDFFF]/u.test(key) && !/^\p{White_Space}+$/u.test(key);
  }

  function validSnapshots(snapshots, start, end, parseInstant, categories) {
    if (!Array.isArray(snapshots) || snapshots.length > maxTimes) return false;
    let previous = null, count = 0;
    for (const row of snapshots) {
      if (!fields(row, ["timestamp", "value_type", "observations"]) ||
          !["gauge", "counter"].includes(row.value_type) || !Array.isArray(row.observations) || row.observations.length > maxRows) return false;
      const time = utc(row.timestamp, parseInstant);
      if (time === null || time < start || time > end || (previous !== null && time <= previous)) return false;
      previous = time;
      count += row.observations.length;
      if (count > maxObservations) return false;
      let key = null;
      for (const observation of row.observations) {
        if (!fields(observation, ["key", "value"]) || !validKey(observation.key) || !Number.isFinite(observation.value) ||
            (key !== null && compareKeys(key, observation.key) >= 0)) return false;
        key = observation.key;
        categories.add(key);
        if (categories.size > maxCategories) return false;
      }
    }
    return true;
  }

  // Decode only after checking the original key order, size and category
  // budget. Preserve row positions so each change still belongs to its key.
  function identifyMembers(snapshots, categories) {
    categories.clear();
    for (const {observations} of snapshots) {
      const seen = new Set();
      for (const observation of observations) {
        const {key} = observation;
        if (key.startsWith("v1:")) {
          const idEnd = key.indexOf(":", 3), generationEnd = key.indexOf(":", idEnd + 1);
          if (idEnd <= 3 || generationEnd < 0) return false;
          observation.key = key.slice(0, generationEnd + 1);
          observation.label = key.slice(generationEnd + 1);
        }
        if (seen.has(observation.key)) return false;
        seen.add(observation.key);
        categories.add(observation.key);
      }
    }
    return true;
  }

  // The server has the reset history. Check that every supplied pair
  // belongs to adjacent counter frames without inferring rejected changes.
  function validChanges(snapshots, changes, delta) {
    if (!Array.isArray(changes) || changes.length !== snapshots.length) return false;
    let previous = new Map();
    for (const [i, {observations, value_type}] of snapshots.entries()) {
      const row = changes[i];
      if (value_type !== "counter" || !Array.isArray(row) || row.length !== observations.length) return false;
      const current = new Map();
      for (const [j, {key, value}] of observations.entries()) {
        const change = row[j];
        if (change !== null && (!Number.isFinite(change) || change < 0 || !previous.has(key) ||
            value < previous.get(key) || delta && change !== value - previous.get(key))) return false;
        current.set(key, value);
      }
      previous = current;
    }
    return true;
  }

  function familyIdentity(node) {
    const {family, familyIdentity: encoded} = node.dataset;
    if (encoded === undefined) return family;
    try {
      const exact = JSON.parse(encoded);
      if (typeof exact === "string" && exact.includes("\0") && exact.replaceAll("\0", "\uFFFD") === family) return exact;
    } catch {
      // Invalid metadata is ineligible for local coverage.
    }
    return null;
  }

  function read(body, panel, family, parseInstant, sourceId) {
    const root = body.firstElementChild;
    const payloads = root?.querySelectorAll(":scope > script.dynamic-zoom-data");
    if (payloads?.length !== 1 || payloads[0].type !== "application/json" ||
        utc(root.dataset.updatedAt, parseInstant) === null || root.querySelector(".state.error")) return null;
    let data;
    try { data = JSON.parse(payloads[0].textContent); } catch { return null; }
    const expected = ["version", "sourceId", "panel", "family", "from", "to", "stackOrder", "categoryColors", "snapshots"];
    const rate = root.hasAttribute("data-rate");
    const delta = root.hasAttribute("data-delta");
    if (rate && delta) return null;
    if (rate || delta) expected.push(rate ? "rates" : "deltas");
    if (body.closest(".panel[data-os]") && root.hasAttribute("data-display-unit")) expected.push("unitScale");
    if (!fields(data, expected) || !validScale(data.unitScale, root) || data.version !== 1 ||
        typeof sourceId !== "string" || !/^[a-f0-9]{64}$/.test(sourceId) || data.sourceId !== sourceId ||
        typeof panel !== "string" || !panel || data.panel !== panel || typeof family !== "string" || !family || data.family !== family) return null;
    const start = utc(data.from, parseInstant), end = utc(data.to, parseInstant);
    const categories = new Set();
    if (start === null || end === null || start >= end || !validSnapshots(data.snapshots, start, end, parseInstant, categories)) return null;
    if (root.hasAttribute("data-identity-keys") && !identifyMembers(data.snapshots, categories)) return null;
    if ((rate || delta) && (body.closest(".panel[data-os]") ||
        !validChanges(data.snapshots, rate ? data.rates : data.deltas, delta))) return null;
    const sumMembers = root.hasAttribute("data-sum-members");
    if (sumMembers && !rate && !delta) return null;
    if (sumMembers && categories.size) {
      categories.clear();
      categories.add("Total");
    }
    const {stackOrder, categoryColors} = data;
    if (!Array.isArray(categoryColors) || categoryColors.length !== categories.size) return null;
    const colors = new Map();
    for (const pair of categoryColors) {
      if (!Array.isArray(pair) || pair.length !== 2) return null;
      const [key, color] = pair;
      if (!categories.has(key) || colors.has(key) || typeof color !== "string" ||
          color.length !== 7 || !/^#[0-9a-fA-F]{6}$/.test(color)) return null;
      colors.set(key, color);
    }
    // An area order must contain every original identity exactly once,
    // including keys hidden by the current selection.
    if (body.closest(".panel[data-column-chart], .panel[data-family-lines]")) {
      if (stackOrder !== null) return null;
    } else if (!Array.isArray(stackOrder) || stackOrder.length !== categories.size ||
        stackOrder.some(key => !categories.delete(key))) return null;
    const charts = root.querySelectorAll("svg.chart");
    if (charts.length > 1) return null;
    const chart = charts[0];
    if (chart && (chart.dataset.resolution === "interval" ||
        familyIdentity(chart) !== family || utc(chart.dataset.from, parseInstant) !== start ||
        utc(chart.dataset.to, parseInstant) !== end)) return null;
    return {sourceId, panel, family, start, end, stackOrder, colors, snapshots: data.snapshots,
      rates: data.rates, deltas: data.deltas, sumMembers, unitScale: data.unitScale, updatedAt: root.dataset.updatedAt};
  }

  // Mirror Go's contact and divider checks. The server supplies every base color.
  function lowContrast(a, b) {
    const x = parseInt(a.slice(1), 16), y = parseInt(b.slice(1), 16);
    const r = (x >> 16) - (y >> 16), g = (x >> 8 & 255) - (y >> 8 & 255), blue = (x & 255) - (y & 255);
    const light = r + 2 * g + blue;
    return r * r + g * g + blue * blue + light * light / 4 < 100 * 100;
  }

  function dividerPath(edges, below, above) {
    if (!edges || !below || !lowContrast(below.color, above.color)) return;
    return lowContrast(below.color, "#ffffff") || lowContrast(above.color, "#ffffff") ? edges.dark : edges.white;
  }

  function drawDividers(plot, edges, opacity) {
    if (!edges) return;
    for (const [path, stroke] of [[edges.white, "#fff"], [edges.dark, "#555"]]) {
      if (path.length) element(plot, "path", {class: "stack-divider", "pointer-events": "none", "aria-hidden": "true",
        fill: "none", stroke, "stroke-width": 0.9, "vector-effect": "non-scaling-stroke",
        style: `stroke-opacity:var(--plot-opacity,${opacity})`, d: path.join(" ")});
    }
  }

  function legend(root, categories, sparse) {
    const scaled = sparse || root.hasAttribute("data-display-unit");
    const rate = root.hasAttribute("data-rate");
    const format = rate ? value => window.YamaPlot.formatTwoDecimals(value) + "/s" : scaled ? scaledReading : decimal;
    const list = element(root, "ul", {class: "legend", "aria-label": "Series"});
    categories.forEach((category, index) => {
      const {key, color, visible, latest, values} = category;
      const chip = element(list, "li", {class: "legend-chip", "data-series": key, "data-series-index": index,
        style: "--series-color:" + color});
      const button = element(chip, "button", {type: "button", "data-series": key, "aria-pressed": visible});
      if (category.label && category.label !== key) button.title = key;
      element(button, "span", {class: "legend-name"}, category.label || key);
      if (!values.length) return;
      if (latest !== undefined) {
        button.append(" ");
        element(button, "strong", {class: "legend-current"}, format(latest));
      }
      for (const [name, text] of [
        ["min", "min " + format(Math.min(...values))],
        ["max", "max " + format(Math.max(...values))],
        ["mean", "mean " + (scaled || rate ? format(scaledMean(values)) : mean(values))],
      ]) {
        button.append(" ");
        element(button, "span", {class: "legend-" + name}, text);
      }
    });
  }

  function drawSegment(plot, {key, color}, points, axis) {
    const upper = points.map(p => p.x + " " + coord(axis.y(p.hi)));
    const lower = points.map(p => p.x + " " + coord(axis.y(p.low)));
    element(plot, "path", {class: "stack-layer", "data-series": key, fill: color, "fill-opacity": 1,
      d: "M " + [...upper, ...lower.reverse()].join(" L ") + " Z"});
  }

  function drawMark(plot, {key, color}, at, low, hi) {
    element(plot, "line", {class: "stack-mark", "data-series": key, x1: coord(at), x2: coord(at),
      y1: coord(low), y2: coord(hi), stroke: color, "stroke-width": 3, "stroke-linecap": "round",
      "vector-effect": "non-scaling-stroke"});
  }

  function drawZero(plot, {key, color}, at, y) {
    element(plot, "circle", {class: "stack-zero", "data-series": key, cx: coord(at), cy: coord(y), r: 2.5, fill: color});
  }

  function drawBars(plot, frames, axis, x, family) {
    frames.forEach((frame, i) => {
      if (!frame.samples.length) return;
      const at = x(frame.time), previous = frames[i - 1], next = frames[i + 1];
      const [left, edge] = columnBounds(at, previous ? x(previous.time) : -Infinity,
        next ? x(next.time) : Infinity, axis.left);
      const collapsed = coord(left) === coord(edge);
      const column = element(plot, "g", {class: "chart-column stack-column", "data-time": frame.stamp});
      const edges = family ? {white: [], dark: []} : null;
      let below;
      for (const sample of frame.samples) {
        if (sample.value === 0) continue;
        const low = axis.y(sample.low), hi = axis.y(sample.hi), category = sample.category;
        if (low === hi) drawZero(column, category, at, hi);
        else if (collapsed) drawMark(column, category, at, low, hi);
        else {
          element(column, "rect", {class: "stack-layer stack-bar", "data-series": category.key,
            x: left, y: hi, width: edge - left, height: low - hi, fill: category.color, "fill-opacity": 0.7});
          dividerPath(edges, below, category)?.push(`M ${left} ${low} L ${edge} ${low}`);
          below = category;
        }
      }
      drawDividers(column, edges, 0.7);
    });
  }

  function hitColumn(plot, frame, axis, left, edge, at, columns, familyLines, format) {
    const time = frame.stamp, records = frame.samples;
    const writeHit = (sample, upper, lower) => {
      const {key, label = key} = sample.category, value = format(sample.value);
      const period = sample.observedStart ? sample.observedStart + " to " + time : time;
      const rect = element(plot, "rect", {class: "hit", fill: "transparent", x: left, y: upper, width: edge - left, height: lower - upper,
        "data-x": coord(at), "data-series": key, "data-time": time, "data-value": value,
        role: "img", "aria-label": [label, period, (sample.partial ? "partial " : "") + value].join(" ")});
      if (sample.observedStart) rect.dataset.observedStart = sample.observedStart;
      if (sample.partial) rect.dataset.partial = "true";
    };
    if (familyLines) {
      writeLineHitRegions(records, axis, writeHit);
      return;
    }
    if (columns) {
      writeBarHitRegions(records, axis, writeHit);
      return;
    }
    writeAreaHitRegions(records, axis, writeHit);
  }

  function writeAreaHitRegions(records, axis, writeHit) {
    let upper = top;
    const minHeight = Math.min(2, (bottom - top) / records.length);
    const center = sample => (axis.y(sample.low) + axis.y(sample.hi)) / 2;
    for (let j = records.length - 1; j >= 0; j--) {
      const sample = records[j];
      const mid = j ? (center(sample) + center(records[j - 1])) / 2 : bottom;
      const lower = j ? Math.max(upper + minHeight, Math.min(bottom - j * minHeight, mid)) : bottom;
      writeHit(sample, upper, lower);
      upper = lower;
    }
  }

  function writeLineHitRegions(records, axis, writeHit) {
    const positions = records.map(sample => Number(coord(axis.y(sample.value))));
    let topEdge = top;
    for (let first = 0; first < records.length;) {
      let next = first + 1;
      while (next < records.length && positions[next] === positions[first]) next++;
      const bottomEdge = next === records.length ? bottom : (positions[first] + positions[next]) / 2;
      // Give observations drawn at the same height equal targets in their band.
      const height = (bottomEdge - topEdge) / (next - first);
      for (let i = first; i < next; i++) {
        writeHit(records[i], topEdge + (i - first) * height, topEdge + (i - first + 1) * height);
      }
      topEdge = bottomEdge;
      first = next;
    }
  }

  function writeBarHitRegions(records, axis, writeHit) {
    const marks = [];
    for (let j = records.length - 1; j >= 0; j--) {
      const sample = records[j];
      const upper = axis.y(sample.hi), lower = axis.y(sample.low);
      if (upper === lower) marks.push(sample);
      else writeHit(sample, j === records.length - 1 ? top : upper, lower);
    }
    // Give coincident markers separate targets in the headroom above the stack.
    const headroom = axis.y(records.at(-1).hi) - top;
    marks.forEach((sample, i) => writeHit(sample,
      top + headroom * i / marks.length, top + headroom * (i + 1) / marks.length));
  }

  // Merge adjacent frames in layer order. An absent endpoint has zero
  // thickness at the current base, without contributing a reading.
  function appendAreaSpan(vertices, left, right, x1, x2, joined, edges, axis) {
    let i = 0, j = 0, low1 = 0, low2 = 0, below;
    while (i < left.length || j < right.length) {
      const a = left[i], b = right[j];
      const category = !b || (a && compareStackOrder(a.category, b.category) <= 0) ? a.category : b.category;
      let hi1 = low1, hi2 = low2;
      if (a?.category === category) { hi1 = a.hi; i++; }
      if (b?.category === category) { hi2 = b.hi; j++; }
      if (hi1 === low1 && hi2 === low2) continue;
      dividerPath(edges, below, category)?.push(`M ${x1} ${coord(axis.y(low1))} L ${x2} ${coord(axis.y(low2))}`);
      below = category;
      if (!vertices.has(category)) vertices.set(category, []);
      const runs = vertices.get(category);
      if (!joined || hi1 === low1) runs.push([{x: x1, low: low1, hi: hi1}]);
      runs.at(-1).push({x: x2, low: low2, hi: hi2});
      low1 = hi1;
      low2 = hi2;
    }
  }

  function areaPositions(frames, x) {
    // Keep one shared coordinate per frame. Neighboring instants which
    // round together need both positions at full precision.
    const positions = [];
    let previous;
    for (const frame of frames) {
      if (frame.interval) {
        let left = x(frame.interval.from);
        const edge = x(frame.interval.to);
        if (left === edge) left = edge - 1e-6;
        const at = (left + edge) / 2;
        const format = coord(left) === coord(at) || coord(at) === coord(edge) ? decimal : coord;
        positions.push({left: format(left), at: format(at), right: format(edge)});
        continue;
      }
      const at = x(frame.time), rounded = coord(at);
      if (previous !== undefined && coord(previous) === rounded) {
        positions.at(-1).at = decimal(previous);
        positions.push({at: decimal(at)});
      } else positions.push({at: rounded});
      previous = at;
    }
    return positions;
  }

  function drawArea(plot, frames, axis, x, family, sparse, markIsolated) {
    const positions = areaPositions(frames, x);
    const vertices = new Map(), edges = family ? {white: [], dark: []} : null;
    // Mirror walkAreaSpans. Raw empties taper to zero. An unobserved
    // interval leaves a gap, including at the clipped end of the chart.
    const occupied = frame => frame && (!frame.interval || frame.samples.length);
    for (const [i, frame] of frames.entries()) {
      if (!occupied(frame)) continue;
      const prior = occupied(frames[i - 1]) && !frame.breakBefore;
      const next = occupied(frames[i + 1]) && !frames[i + 1].breakBefore;
      const {left, at, right} = positions[i];
      if ((sparse || markIsolated) && !frame.interval && !prior && !next) {
        for (const {category, low, hi, value} of frame.samples) {
          if (sparse && low === hi) drawZero(plot, category, x(frame.time), axis.y(hi));
          else if (value !== 0) drawMark(plot, category, x(frame.time), axis.y(low), axis.y(hi));
        }
      }
      if (frame.interval && !prior) {
        appendAreaSpan(vertices, frame.samples, frame.samples, left, at, false, edges, axis);
      }
      if (next) {
        appendAreaSpan(vertices, frame.samples, frames[i + 1].samples, at, positions[i + 1].at,
          prior || frame.interval, edges, axis);
      } else if (frame.interval) {
        appendAreaSpan(vertices, frame.samples, frame.samples, at, right, true, edges, axis);
      }
    }
    for (const category of Array.from(vertices.keys()).sort(compareStackOrder)) {
      for (const points of vertices.get(category)) drawSegment(plot, category, points, axis);
    }
    drawDividers(plot, edges, 1);
  }

  function drawLines(svg, panel, frames, categories, axis, x) {
    const vertices = new Map();
    frames.forEach((frame, index) => {
      const at = x(frame.time);
      for (const {category, value} of frame.samples) {
        if (!vertices.has(category)) vertices.set(category, []);
        vertices.get(category).push({index, x: at, y: axis.y(value)});
      }
    });
    const panelID = linePanelID(panel);
    const visible = categories.filter(category => vertices.has(category));
    for (const [index, category] of visible.entries()) {
      const id = "area-" + panelID + "-" + index;
      addLineGradient(svg, id, category.color, visible.length);
      const points = vertices.get(category);
      let first = 0;
      for (let end = 1; end <= points.length; end++) {
        const previous = points[end - 1], next = points[end];
        if (next && next.index === previous.index + 1 && next.x !== previous.x) continue;
        drawLineRun(svg, id, category.color, points.slice(first, end), category.key);
        first = end;
      }
    }
  }

  function frameElapsed(start) {
    const second = 1000000000n;
    const split = time => {
      const nanos = (time % second + second) % second;
      return [(time - nanos) / second, nanos];
    };
    const [startSeconds, startNanos] = split(start);
    // Match the server's floating-point conversion so close readings
    // collapse to the same horizontal coordinates in both renderers.
    return time => {
      const [seconds, nanos] = split(time);
      return Number(seconds - startSeconds) * 1e9 + Number(nanos - startNanos);
    };
  }

  function stackAxis(low, high, thresholds, familyLines, sparse) {
    const [axisLow, axisHigh] = thresholdBounds(low, high, thresholds);
    const peak = !familyLines && axisLow === 0 && axisHigh === 0 ? 1 : axisHigh;
    return valueAxis(axisLow, peak, true, false, sparse);
  }

  function timeScale(start, end, left) {
    const elapsed = frameElapsed(start);
    const plotSpan = elapsed(end);
    return time => left + elapsed(time) / plotSpan * (right - left);
  }

  // These are bounded display values only. The separate, source-bound
  // history payload remains the sole proof of coverage for a local zoom.
  function readArea(body, chart, plot, hits, parseInstant, thresholds) {
    const metadata = plot.querySelector("metadata.area-base");
    if (!metadata || hits.length > maxObservations) return null;
    let rows;
    try { rows = JSON.parse(metadata.textContent); } catch { return null; }
    if (!Array.isArray(rows) || !rows.length || rows.length > maxTimes) return null;
    const start = parseInstant(chart.dataset.from), end = parseInstant(chart.dataset.to);
    const times = rows.map(row => parseInstant(row?.time));
    if (start === null || end === null || start >= end || times.some((at, i) =>
      at === null || at < start || at > end || (i && at <= times[i - 1]))) return null;
    const dense = chart.dataset.resolution === "interval";
    const categories = new Map();
    for (const chip of body.querySelectorAll(".legend-chip[data-series]")) {
      const key = chip.dataset.series, color = chip.style.getPropertyValue("--series-color").trim();
      categories.set(key, {key, color, label: chip.querySelector(".legend-name").textContent});
    }
    const frames = [];
    let count = 0, high = 0;
    for (const [i, row] of rows.entries()) {
      const from = times[i], to = times[i + 1] ?? end;
      const frame = {time: from, samples: [], breakBefore: row.breakBefore, rateReset: row.rateReset};
      if (dense) {
        frame.interval = {from, to};
        frame.time += (to - from) / 2n;
      }
      const pairs = row.samples ?? [];
      if (!Array.isArray(pairs) || count + pairs.length > hits.length) return null;
      let total = 0;
      // Go emits hits from the top down, in reverse layer order.
      count += pairs.length;
      for (const [j, pair] of pairs.entries()) {
        const hit = hits[count - j - 1];
        const category = categories.get(hit.dataset.series);
        if (!category || (hit.dataset.intervalStart ?? hit.dataset.time) !== row.time ||
            !Array.isArray(pair) || !Number.isSafeInteger(pair[0]) || !Number.isFinite(pair[1]) || pair[1] < 0) return null;
        const [order, value] = pair, low = total;
        category.order = order;
        total += value;
        frame.samples.push({category, value, low, hi: total});
      }
      if (row.gaps !== undefined) {
        if (!Array.isArray(row.gaps) || row.gaps.length > pairs.length) return null;
        for (const index of row.gaps) {
          if (!Number.isSafeInteger(index) || !frame.samples[index]) return null;
          frame.samples[index].gapBefore = true;
        }
      }
      high = Math.max(high, total);
      frames.push(frame);
    }
    if (count !== hits.length || !Number.isFinite(high)) return null;
    const low = Number(plot.dataset.pairLow ?? 0);
    const sparse = plot.hasAttribute("data-pair-low") && Boolean(chart.closest("[data-os], [data-derived-unit]"));
    const axis = stackAxis(low, Number(plot.dataset.pairHigh ?? high), thresholds, false, sparse);
    return {frames, axis, low, sparse, x: timeScale(start, end, Number(chart.dataset.plotLeft)),
      spanSeconds: Number(end - start) / 1e9, intervalSeconds: dense ? Number((times[1] ?? end) - start) / 1e9 : undefined};
  }

  // Changing membership can push a projected sum above every base total.
  // Keep the base scale while it has the normal headroom. If it runs out,
  // choose fresh rounded ticks without changing the measured plot width.
  function fitAreaHeight(chart, view, peak, thresholds) {
    const {axis} = view;
    const fitted = axis.fitsPeak(peak) ? axis : stackAxis(view.low ?? 0, peak, thresholds, false, view.sparse);
    if (fitted === (view.fitted ?? axis)) return fitted;
    view.fitted = fitted;
    const ticks = document.createElementNS(chart.namespaceURI, "g");
    valueTicks(ticks, {...fitted, left: Number(chart.dataset.plotLeft)}, chart.dataset.compact === "true");
    for (const node of chart.querySelectorAll(".grid, .label-y")) node.remove();
    const layout = window.YamaChartLayout;
    (layout?.surface(chart) ?? chart).prepend(...ticks.querySelectorAll(".grid"));
    chart.append(...ticks.children);
    chart.querySelectorAll(".threshold-line").forEach((line, i) => {
      const pos = coord(fitted.y(thresholds[i].value));
      line.setAttribute("y1", pos);
      line.setAttribute("y2", pos);
      if (line.hasAttribute("data-until-step")) {
        const step = line.nextElementSibling;
        step.setAttribute("y1", pos);
        step.setAttribute("y2", coord(fitted.y(thresholds[i + 1].value)));
      }
    });
    layout?.refreshTicks(chart, fitted !== axis);
    return fitted;
  }

  function fitDashboardTicks(chart, view) {
    if (window.YamaChartLayout || !view.fitted || view.fitted === view.axis) return;
    const ticks = Array.from(chart.querySelectorAll(".label-y"));
    window.YamaAxis.fitProjectedTicks(ticks, Number(chart.dataset.plotLeft) - 8);
  }

  function prepareArea(body, plot, parseInstant, thresholds, smoothingPx) {
    const chart = plot.ownerSVGElement;
    if (plot.hasAttribute("data-pair-low")) {
      body = plot.closest("[data-period]") ?? body;
      thresholds = Array.from(chart.querySelectorAll(".threshold-line"), line => ({value: Number(line.dataset.thresholdValue)}));
    }
    let view = areaViews.get(plot);
    if (!view?.hits) {
      const hits = plot.querySelectorAll("rect.hit[data-series]");
      view ??= readArea(body, chart, plot, hits, parseInstant, thresholds);
      if (!view) return false;
      // A continuing peer can keep Total present across another member's
      // reset. Bound independent smoothing on both sides without changing
      // the measured area or breaking other members' individual series.
      if (chart.closest("[data-sum-members]")) {
        for (const [i, frame] of view.frames.entries()) {
          if (frame.rateReset || view.frames[i - 1]?.rateReset) {
            for (const sample of frame.samples) sample.gapBefore = true;
          }
        }
      }
      view.hits = hits;
      view.labels = Array.from(hits, hit => hit.getAttribute("aria-label"));
      areaViews.set(plot, view);
    }
    const matrix = plot.getScreenCTM();
    const widthPx = matrix ? Math.hypot(matrix.a, matrix.b) * (chart.dataset.plotRight - chart.dataset.plotLeft) : 0;
    const seconds = window.YamaAreaSmoothing.windowSeconds(view.spanSeconds, widthPx, smoothingPx);
    return {plot, chart, view, thresholds, widthPx, seconds};
  }

  function refreshArea(body, parseInstant, thresholds, describe) {
    const panel = body.closest(".panel");
    const smoothingPx = Number(panel?.dataset.smoothingPx);
    if (!(smoothingPx > 0)) return false;
    const plot = body.querySelector("svg.chart .stack-plot:not(.column-plot)");
    if (!plot) return false;
    // Smoothing may raise one period above the common base ticks. Project
    // both periods before fitting either, keeping their original hit data.
    const paired = plot.hasAttribute("data-pair-low");
    const plots = paired ? panel.querySelectorAll(".stack-plot[data-pair-low]") : [plot];
    const areas = Array.from(plots, item => prepareArea(body, item, parseInstant, thresholds, smoothingPx));
    if (areas.some(area => !area)) return false;
    if (areas.every(({view, seconds}) => view.seconds === seconds)) {
      // Compact changes can replace the captions without changing the window.
      for (const {chart, view} of areas) fitDashboardTicks(chart, view);
      return false;
    }
    let peak = 0;
    for (const area of areas) {
      const {view, seconds, widthPx} = area;
      const {spanSeconds, intervalSeconds} = view;
      view.seconds = seconds;
      area.display = window.YamaAreaSmoothing.project(view.frames, {spanSeconds, intervalSeconds, widthPx, smoothingPx,
        missing: panel.dataset.smoothingMissing});
      peak = Math.max(peak, area.display?.high ?? 0);
    }
    if (!areas.some(({display, view}) => display || view.active)) return false;
    for (const area of areas) paintArea(area, peak, describe);
    const empty = paired && panel.querySelector("svg.empty-chart");
    if (empty) {
      const {axis, low, sparse} = areas[0].view;
      const view = areaViews.get(empty) ?? {axis, low, sparse};
      areaViews.set(empty, view);
      fitAreaHeight(empty, view, peak, []);
      fitDashboardTicks(empty, view);
    }
    return true;
  }

  function paintArea({plot, chart, view, thresholds, display}, peak, describe) {
    view.active = Boolean(display);
    const frames = display?.frames ?? view.frames;
    const axis = fitAreaHeight(chart, view, peak, thresholds);
    fitDashboardTicks(chart, view);
    const family = chart.hasAttribute("data-family");
    const layer = document.createElementNS(plot.namespaceURI, "g");
    const rate = chart.closest("[data-rate]") !== null;
    const markIsolated = chart.closest("[data-derived-unit]") !== null ||
      family && (rate || chart.closest("[data-delta]") !== null);
    drawArea(layer, frames, axis, view.x, family, false, markIsolated);
    for (const node of plot.querySelectorAll(":scope > path, :scope > g, :scope > .stack-mark, rect.hit[data-series]:not([data-value])")) node.remove();
    plot.prepend(layer);
    let index = 0;
    for (const frame of frames) {
      // Every estimate shares a time and horizontal bounds with a real
      // reading. Insert in top-down order without consuming its hit.
      const source = view.hits[index];
      let before = source;
      writeAreaHitRegions(frame.samples, axis, (sample, upper, lower) => {
        const hit = sample.estimated ? source.cloneNode(false) : view.hits[index];
        if (sample.estimated) {
          hit.dataset.series = sample.category.key;
          delete hit.dataset.value;
          delete hit.dataset.partial;
          delete hit.dataset.observedStart;
          plot.insertBefore(hit, before);
        } else {
          before = hit.nextSibling;
        }
        hit.setAttribute("y", upper);
        hit.setAttribute("height", lower - upper);
        if (display) describe(hit, sample, rate, family);
        else {
          delete hit.dataset.smoothed;
          hit.setAttribute("aria-label", view.labels[index]);
        }
        if (!sample.estimated) index++;
      });
    }
  }

  function draw(root, family, frames, categories, from, to, start, end,
    {panel, low = 0, high, compact, columns, familyLines = false, thresholds, format = decimal, sparse}) {
    const axis = stackAxis(low, high, thresholds, familyLines, sparse), span = end - start;
    const x = timeScale(start, end, axis.left);
    const svg = chartElement(root, from, to, axis.left, compact, family.replaceAll("\0", "\uFFFD"));
    if (family.includes("\0")) svg.dataset.familyIdentity = JSON.stringify(family);
    axes(svg, axis, start, span, x, frames.find(frame => frame.samples.length).time, compact);
    if (familyLines) drawLines(svg, panel, frames, categories, axis, x);
    const plot = element(svg, "g", familyLines ? {} : {class: columns ? "stack-plot column-plot" : "stack-plot"});
    if (!familyLines) {
      if (columns) drawBars(plot, frames, axis, x, family);
      else {
        drawArea(plot, frames, axis, x, family, sparse, family && root.matches("[data-rate], [data-delta]"));
        areaViews.set(plot, {frames, axis, x, spanSeconds: Number(span) / 1e9});
      }
    }
    let left = axis.left;
    frames.forEach((frame, index) => {
      const at = x(frame.time), next = frames[index + 1];
      const edge = next ? Math.max(left + 1e-6, Math.min(right - (frames.length - index - 1) * 1e-6, (at + x(next.time)) / 2)) : right;
      if (frame.samples.length) hitColumn(plot, frame, axis, left, edge, at, columns, familyLines, format);
      else if (frame.emptySnapshot) {
        element(plot, "rect", {class: "hit empty-hit", fill: "transparent", x: left, y: top, width: edge - left,
          height: bottom - top, "data-x": coord(at), "data-time": frame.stamp,
          role: "img", "aria-label": frame.stamp + " No observations"});
      }
      left = edge;
    });
    drawThresholds(svg, axis, thresholds);
    crosshair(svg);
  }

  function drawNamedStack(root, series, from, to, start, end, {columns, compact, thresholds, format = reading, sparse}) {
    const byTime = new Map();
    const state = message => emptyPlot(root, start, end, message);
    const invalid = reason => state(`Cannot stack ${reason}. Change the series selection or time range (${timestamp(start)} – ${timestamp(end)})`);
    let observations = 0;
    for (const {name, label, color, points, index} of series) {
      const category = {key: name, label, color, order: index};
      observations += points.length;
      if (observations > maxObservations) return false;
      for (const {time, value, breakBefore, observedStart} of points) {
        if (!byTime.has(time)) {
          if (byTime.size === maxTimes) return false;
          byTime.set(time, {time, stamp: timestamp(time), samples: []});
        }
        const frame = byTime.get(time), {samples} = frame;
        frame.negative ||= value < 0;
        const previous = samples.at(-1);
        // Replace the last segment for this series while the legend keeps every reading.
        if (previous?.category === category) previous.value = value;
        else samples.push({category, value, breakBefore, observedStart});
      }
    }
    if (!byTime.size) {
      state("No data in the selected period");
      return true;
    }
    const frames = Array.from(byTime.values()).sort((a, b) => Number(a.time - b.time));
    let high = 0;
    for (const [i, frame] of frames.entries()) {
      if (frame.negative) {
        invalid("negative values");
        return true;
      }
      let total = 0;
      for (const sample of frame.samples) {
        // A reset only interrupts a span if this same series contributed
        // a rate at the preceding frame. Otherwise the layer already tapers.
        if (sample.breakBefore && sample.category.lastFrame === i - 1) frame.breakBefore = true;
        sample.category.lastFrame = i;
        sample.low = total;
        total += sample.value;
        sample.hi = total;
      }
      if (!Number.isFinite(total)) {
        invalid("a non-finite total");
        return true;
      }
      high = Math.max(high, total);
    }
    draw(root, "", frames, [], from, to, start, end, {high, compact, columns, thresholds, format, sparse});
    return true;
  }

  // Sum only changes ending at this snapshot. Null includes new members,
  // decreases and reported resets, even if the counter rose.
  function memberTotal(previous, members, changes) {
    const prior = new Set(previous.map(member => member.key));
    let value = 0, count = 0, rateReset = false;
    for (const [i, change] of changes.entries()) {
      if (change === null) {
        rateReset ||= prior.has(members[i].key);
        continue;
      }
      value += change;
      count++;
    }
    return {value: count ? value : null, rateReset, partial: count !== prior.size || count !== members.length};
  }

  function render({family, panel, snapshots, rates, deltas, sumMembers, from, to, visible = () => true, parseInstant, compact = false,
    columns = false, familyLines = false, stackOrder, colors, updatedAt, thresholds = [], unitScale, sparse}) {
    const start = parseInstant(from), end = parseInstant(to);
    if (start === null || end === null || start >= end || !family || !panel || !Array.isArray(snapshots)) return null;
    const root = document.createElement("div");
    const changes = rates ?? deltas;
    if (changes) root.setAttribute(rates ? "data-rate" : "data-delta", "");
    if (sumMembers) root.setAttribute("data-sum-members", "");
    if (updatedAt) root.dataset.updatedAt = updatedAt;
    if (unitScale) {
      let peak = 0;
      snapshots = snapshots.filter(snapshot => {
        const time = utc(snapshot.timestamp, parseInstant);
        return time !== null && time >= start && time <= end;
      });
      for (const {observations} of snapshots) {
        for (const {key, value} of observations) if (visible(key)) peak = Math.max(peak, Math.abs(value));
      }
      const scale = selectionScale(peak, unitScale, thresholds);
      root.dataset.displayUnit = scale.unit;
      thresholds = scale.thresholds;
      if (scale.factor !== 1) snapshots = snapshots.map(snapshot => ({...snapshot,
        observations: snapshot.observations.map(({key, value}) => ({key, value: value * scale.factor}))}));
    }
    from = timestamp(start);
    to = timestamp(end);
    const state = message => emptyPlot(root, start, end, `${message} (${from} – ${to})`);
    const frames = [], categories = new Map();
    const order = new Map(stackOrder?.map((key, i) => [key, i]));
    const area = !columns && !familyLines;
    let low = familyLines ? Infinity : 0, high = familyLines ? -Infinity : 0;
    let selected = false, negative = false, overflow = false, baseType, mixed = false, count = 0, latest = [];
    for (const [i, snapshot] of snapshots.entries()) {
      const time = utc(snapshot.timestamp, parseInstant);
      if (time === null) return null;
      if (time < start || time > end) continue;
      latest = changes ? [] : snapshot.observations;
      count += snapshot.observations.length;
      if (frames.length === maxTimes || count > maxObservations) return null;
      if (snapshot.observations.length) {
        mixed ||= baseType !== undefined && baseType !== snapshot.value_type;
        baseType = snapshot.value_type;
      }
      const frame = {time, stamp: snapshot.timestamp, samples: [], emptySnapshot: area && !snapshot.observations.length};
      const members = snapshot.observations;
      const total = sumMembers && frames.length ? memberTotal(snapshots[i - 1].observations, members, changes[i]) : null;
      const observations = sumMembers && members.length ? [{key: "Total"}] : members;
      for (const [j, observation] of observations.entries()) {
        const {key} = observation;
        if (!colors?.has(key)) return null;
        if (!categories.has(key)) categories.set(key, {key, color: colors.get(key), visible: visible(key),
          order: order.get(key) ?? order.size, values: []});
        const category = categories.get(key);
        if (observation.label) category.label = observation.label;
        // Clipping removes the first selected frame's predecessor. Keep
        // its identities in the legend, but never its incoming changes.
        let value = observation.value;
        if (changes) value = !frames.length ? null : total ? total.value : changes[i][j];
        if (total && value !== null && !Number.isFinite(value)) {
          overflow ||= category.visible;
          continue;
        }
        if (changes && area && category.visible) {
          // Only a rejected pair between adjacent members cuts the shared
          // window. A new or returning member is an ordinary absence.
          frame.rateReset ||= total ? total.rateReset : value === null && category.lastSeen === i - 1;
          category.lastSeen = i;
        }
        if (value === null) continue;
        if (changes) latest.push({key, value});
        category.values.push(value);
        if (!category.visible) continue;
        frame.samples.push({category, value, partial: total?.partial, observedStart: deltas ? frames.at(-1).stamp : undefined});
      }
      if (changes && area) frame.breakBefore = !frame.samples.length || !frames.at(-1)?.samples.length;
      frame.samples.sort((a, b) => area ? compareStackOrder(a.category, b.category) :
        b.value - a.value || compareKeys(a.category.key, b.category.key));
      if (familyLines) {
        if (frame.samples.length) {
          low = Math.min(low, frame.samples.at(-1).value);
          high = Math.max(high, frame.samples[0].value);
        }
      } else {
        let total = 0;
        for (const sample of frame.samples) {
          negative ||= sample.value < 0;
          sample.low = total;
          total += sample.value;
          sample.hi = total;
        }
        overflow ||= !Number.isFinite(total);
        high = Math.max(high, total);
      }
      selected ||= frame.samples.length > 0;
      frames.push(frame);
    }
    for (const {key, value} of latest) categories.get(key).latest = value;
    // Color pairs come in server legend order. Narrowing the window can
    // remove keys, while the remaining entries keep their relative order.
    const sorted = Array.from(colors.keys(), key => categories.get(key)).filter(Boolean);
    if (!frames.length) state("No data in the selected period");
    else if (!sorted.length) state("No categories observed");
    else if (familyLines && mixed) state("Cannot plot mixed value types. Select a shorter range");
    else if (sumMembers && overflow) state("Cannot plot a non-finite interval sum. Select a shorter range");
    else if (!selected) state(changes ? "No data in the selected period" : "No selected categories");
    else if (mixed) state("Cannot stack mixed value types. Select a shorter range");
    else if (negative) state("Cannot stack negative values. Change the category selection or time range");
    else if (overflow) state("Cannot stack a non-finite total. Change the series selection or time range");
    else draw(root, family, frames, sorted, from, to, start, end, {panel, low, high, compact, columns, familyLines, thresholds,
      format: sparse || unitScale ? scaledReading : decimal, sparse});
    if (sorted.length) legend(root, sorted, sparse);
    return root;
  }

  window.YamaStacked = {familyIdentity, read, render, drawNamedStack, refreshArea};
})();
