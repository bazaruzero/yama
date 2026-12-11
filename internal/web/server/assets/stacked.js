// Complete source-bound snapshots retain original membership during local zoom.
(() => {
  const {top, right, bottom, maxTimes, maxObservations, element, coord, mean, reading,
    columnBounds, thresholdBounds, valueAxis, axes, timestamp, chartElement, drawThresholds, crosshair,
    linePanelID, addLineGradient, drawLineRun} = window.YamaPlot;
  const {decimal} = window.YamaAxis;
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

  // Unicode scalar order is also UTF-8 byte order for valid category keys.
  function compareKeys(a, b) {
    for (let i = 0; i < a.length && i < b.length;) {
      const ac = a.codePointAt(i), bc = b.codePointAt(i);
      if (ac !== bc) return ac - bc;
      i += ac > 0xffff ? 2 : 1;
    }
    return a.length - b.length;
  }

  function validSnapshots(snapshots, start, end, parseInstant) {
    if (!Array.isArray(snapshots) || snapshots.length > maxTimes) return false;
    const categories = new Set();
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
    if (!fields(data, ["version", "sourceId", "panel", "family", "from", "to", "snapshots"]) || data.version !== 1 ||
        typeof sourceId !== "string" || !/^[a-f0-9]{64}$/.test(sourceId) || data.sourceId !== sourceId ||
        typeof panel !== "string" || !panel || data.panel !== panel || typeof family !== "string" || !family || data.family !== family) return null;
    const start = utc(data.from, parseInstant), end = utc(data.to, parseInstant);
    if (start === null || end === null || start >= end || !validSnapshots(data.snapshots, start, end, parseInstant)) return null;
    const charts = root.querySelectorAll("svg.chart");
    if (charts.length > 1) return null;
    const chart = charts[0];
    if (chart && (chart.dataset.resolution === "interval" ||
        familyIdentity(chart) !== family || utc(chart.dataset.from, parseInstant) !== start ||
        utc(chart.dataset.to, parseInstant) !== end)) return null;
    return {sourceId, panel, family, start, end, snapshots: data.snapshots, updatedAt: root.dataset.updatedAt};
  }

  function stackedColor(family, key) {
    let hash = 2166136261;
    for (const byte of encoder.encode(family + "\0" + key)) hash = Math.imul(hash ^ byte, 16777619);
    const mixed = (hash ^ (hash >>> 16)) >>> 0;
    return `hsl(${mixed % 360} ${52 + (mixed >>> 16) % 17}% ${40 + (mixed >>> 24) % 15}%)`;
  }

  function legend(root, categories) {
    const list = element(root, "ul", {class: "legend", "aria-label": "Series"});
    categories.forEach((category, index) => {
      const {key, color, visible, latest, values} = category;
      const chip = element(list, "li", {class: "legend-chip", "data-series": key, "data-series-index": index,
        style: "--series-color:" + color});
      const button = element(chip, "button", {type: "button", "data-series": key, "aria-pressed": visible});
      element(button, "span", {class: "legend-name"}, key);
      if (latest !== undefined) {
        button.append(" ");
        element(button, "strong", {class: "legend-current"}, decimal(latest));
      }
      for (const [name, text] of [
        ["min", "min " + decimal(Math.min(...values))],
        ["max", "max " + decimal(Math.max(...values))],
        ["mean", "mean " + mean(values)],
      ]) {
        button.append(" ");
        element(button, "span", {class: "legend-" + name}, text);
      }
    });
  }

  function drawSegment(plot, category, points) {
    const {key, color} = category, first = points[0];
    // A single observation needs a mark if its band rounds to one SVG coordinate.
    if (points.length > 1 || coord(first.left) !== coord(first.right)) {
      const upper = [], lower = [];
      for (const {left, right, hi, low} of points) {
        upper.push(coord(left) + " " + coord(hi));
        lower.push(coord(left) + " " + coord(low));
        if (right > left) {
          upper.push(coord(right) + " " + coord(hi));
          lower.push(coord(right) + " " + coord(low));
        }
      }
      element(plot, "path", {class: "stack-layer", "data-series": key, fill: color, "fill-opacity": 0.7,
        d: "M " + [...upper, ...lower.reverse()].join(" L ") + " Z"});
    } else if (first.low !== first.hi) drawMark(plot, category, first.x, first.low, first.hi);
    for (const point of points) {
      if (point.zero || point.low === point.hi) {
        drawZero(plot, category, point.x, point.hi);
      }
    }
  }

  function drawMark(plot, {key, color}, at, low, hi) {
    element(plot, "line", {class: "stack-mark", "data-series": key, x1: coord(at), x2: coord(at),
      y1: coord(low), y2: coord(hi), stroke: color, "stroke-width": 3, "stroke-linecap": "round",
      "vector-effect": "non-scaling-stroke"});
  }

  function drawZero(plot, {key, color}, at, y) {
    element(plot, "circle", {class: "stack-zero", "data-series": key, cx: coord(at), cy: coord(y), r: 2.5, fill: color});
  }

  function drawBars(plot, frames, axis, x) {
    frames.forEach((frame, i) => {
      if (!frame.samples.length) return;
      const at = x(frame.time), previous = frames[i - 1], next = frames[i + 1];
      const [left, edge] = columnBounds(at, previous ? x(previous.time) : -Infinity,
        next ? x(next.time) : Infinity, axis.left);
      const collapsed = coord(left) === coord(edge);
      const column = element(plot, "g", {class: "chart-column stack-column", "data-time": frame.stamp});
      for (const sample of frame.samples) {
        if (sample.value === 0) continue;
        const low = axis.y(sample.low), hi = axis.y(sample.hi), category = sample.category;
        if (low === hi) drawZero(column, category, at, hi);
        else if (collapsed) drawMark(column, category, at, low, hi);
        else element(column, "rect", {class: "stack-layer stack-bar", "data-series": category.key,
          x: left, y: hi, width: edge - left, height: low - hi, fill: category.color, "fill-opacity": 0.7});
      }
    });
  }

  function hitColumn(plot, frame, axis, left, edge, at, columns, familyLines, format) {
    const time = frame.stamp, records = frame.samples;
    const writeHit = (sample, upper, lower) => {
      const {key, label = key} = sample.category, value = format(sample.value);
      element(plot, "rect", {class: "hit", fill: "transparent", x: left, y: upper, width: edge - left, height: lower - upper,
        "data-x": coord(at), "data-series": key, "data-time": time, "data-value": value,
        role: "img", "aria-label": [label, time, value].join(" ")});
    };
    if (familyLines) {
      writeLineHitRegions(records, axis, writeHit);
      return;
    }
    if (columns) {
      writeBarHitRegions(records, axis, writeHit);
      return;
    }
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

  function drawArea(plot, frames, categories, axis, x) {
    const vertices = new Map();
    let entry = x(frames[0].time);
    frames.forEach((frame, index) => {
      const at = x(frame.time), next = frames[index + 1];
      let exit = at, nextEntry = at;
      if (next) {
        nextEntry = x(next.time);
        const sameOrder = frame.samples.length === next.samples.length &&
          frame.samples.every((sample, i) => sample.category === next.samples[i].category);
        if (!sameOrder) {
          // Move every layer at one boundary when membership or rank changes.
          exit = (at + nextEntry) / 2;
          nextEntry = exit;
        }
      }
      for (const sample of frame.samples) {
        if (!vertices.has(sample.category)) vertices.set(sample.category, []);
        vertices.get(sample.category).push({index, x: at, left: entry, right: exit,
          low: axis.y(sample.low), hi: axis.y(sample.hi), zero: sample.value === 0});
      }
      entry = nextEntry;
    });
    for (const category of categories) {
      const points = vertices.get(category) ?? [];
      for (let start = 0, i = 1; i <= points.length; i++) {
        if (i === points.length || points[i].index !== points[i - 1].index + 1) {
          drawSegment(plot, category, points.slice(start, i));
          start = i;
        }
      }
    }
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

  function familyLineElapsed(start) {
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

  function draw(root, family, frames, categories, from, to, start, end,
    {panel, low = 0, high, compact, columns, familyLines = false, thresholds, format = decimal}) {
    const [axisLow, axisHigh] = thresholdBounds(low, high, thresholds);
    const peak = !familyLines && axisLow === 0 && axisHigh === 0 ? 1 : axisHigh;
    const axis = valueAxis(axisLow, peak, true), span = end - start;
    const elapsed = familyLines ? familyLineElapsed(start) : time => Number(time - start);
    const plotSpan = elapsed(end);
    const x = time => axis.left + elapsed(time) / plotSpan * (right - axis.left);
    const svg = chartElement(root, from, to, axis.left, compact, family.replaceAll("\0", "\uFFFD"));
    if (family.includes("\0")) svg.dataset.familyIdentity = JSON.stringify(family);
    axes(svg, axis, start, span, x, frames.find(frame => frame.samples.length).time, compact);
    if (familyLines) drawLines(svg, panel, frames, categories, axis, x);
    const plot = element(svg, "g", familyLines ? {} : {class: columns ? "stack-plot column-plot" : "stack-plot"});
    if (!familyLines) {
      if (columns) drawBars(plot, frames, axis, x);
      else drawArea(plot, frames, categories, axis, x);
    }
    let left = axis.left;
    frames.forEach((frame, index) => {
      const at = x(frame.time), next = frames[index + 1];
      const edge = next ? Math.max(left + 1e-6, Math.min(right - (frames.length - index - 1) * 1e-6, (at + x(next.time)) / 2)) : right;
      if (frame.samples.length) hitColumn(plot, frame, axis, left, edge, at, columns, familyLines, format);
      left = edge;
    });
    drawThresholds(svg, axis, thresholds);
    crosshair(svg);
  }

  function drawNamedColumns(root, series, from, to, start, end, compact, thresholds, format = reading) {
    const byTime = new Map();
    const state = message => element(root, "div", {class: "state nodata"}, message);
    const invalid = reason => state(`Cannot stack ${reason}. Change the series selection or time range (${timestamp(start)} – ${timestamp(end)})`);
    let observations = 0, negative = false;
    for (const {name, label, color, points} of series) {
      const category = {key: name, label, color};
      observations += points.length;
      if (observations > maxObservations) return false;
      for (const {time, value} of points) {
        negative ||= value < 0;
        if (!byTime.has(time)) {
          if (byTime.size === maxTimes) return false;
          byTime.set(time, {time, stamp: timestamp(time), samples: []});
        }
        const {samples} = byTime.get(time);
        const previous = samples.at(-1);
        // Replace the last segment for this series while the legend keeps every reading.
        if (previous?.category === category) previous.value = value;
        else samples.push({category, value});
      }
    }
    if (negative) {
      invalid("negative values");
      return true;
    }
    if (!byTime.size) {
      state("No data in the selected period");
      return true;
    }
    const frames = Array.from(byTime.values()).sort((a, b) => Number(a.time - b.time));
    let high = 0;
    for (const frame of frames) {
      let total = 0;
      for (const sample of frame.samples) {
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
    draw(root, "", frames, [], from, to, start, end, {high, compact, columns: true, thresholds, format});
    return true;
  }

  function render({family, panel, snapshots, from, to, visible = () => true, parseInstant, compact = false,
    columns = false, familyLines = false, updatedAt, thresholds = []}) {
    const start = parseInstant(from), end = parseInstant(to);
    if (start === null || end === null || start >= end || !family || !panel || !Array.isArray(snapshots)) return null;
    const root = document.createElement("div");
    if (updatedAt) root.dataset.updatedAt = updatedAt;
    from = timestamp(start);
    to = timestamp(end);
    const state = message => element(root, "div", {class: "state nodata"}, `${message} (${from} – ${to})`);
    const frames = [], categories = new Map();
    let low = familyLines ? Infinity : 0, high = familyLines ? -Infinity : 0;
    let selected = false, negative = false, overflow = false, baseType, mixed = false, count = 0, latest = [];
    for (const snapshot of snapshots) {
      const time = utc(snapshot.timestamp, parseInstant);
      if (time === null) return null;
      if (time < start || time > end) continue;
      latest = snapshot.observations;
      count += snapshot.observations.length;
      if (frames.length === maxTimes || count > maxObservations) return null;
      if (snapshot.observations.length) {
        mixed ||= baseType !== undefined && baseType !== snapshot.value_type;
        baseType = snapshot.value_type;
      }
      const frame = {time, stamp: snapshot.timestamp, samples: []};
      for (const {key, value} of snapshot.observations.toSorted((a, b) => compareKeys(a.key, b.key))) {
        if (!categories.has(key)) categories.set(key, {key, color: stackedColor(family, key), visible: visible(key), values: []});
        const category = categories.get(key);
        category.values.push(value);
        if (!category.visible) continue;
        frame.samples.push({category, value});
      }
      // Stable sorting keeps the exact key order for equal values.
      frame.samples.sort((a, b) => b.value - a.value);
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
    const sorted = Array.from(categories.values()).sort((a, b) => compareKeys(a.key, b.key));
    if (!frames.length) state("No data in the selected period");
    else if (!sorted.length) state("No categories observed");
    else if (familyLines && mixed) state("Cannot plot mixed value types. Select a shorter range");
    else if (!selected) state("No selected categories");
    else if (mixed) state("Cannot stack mixed value types. Select a shorter range");
    else if (negative) state("Cannot stack negative values. Change the category selection or time range");
    else if (overflow) state("Cannot stack a non-finite total. Change the category selection or time range");
    else draw(root, family, frames, sorted, from, to, start, end, {panel, low, high, compact, columns, familyLines, thresholds});
    if (sorted.length) legend(root, sorted);
    return root;
  }

  window.YamaStacked = {familyIdentity, read, render, drawNamedColumns};
})();
