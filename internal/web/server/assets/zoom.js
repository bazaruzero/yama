// A source response proves coverage across its entire request interval. SVG hit
// targets describe plotted points only and never participate in that proof.
(() => {
  const svgNS = "http://www.w3.org/2000/svg";
  const top = 14, right = 788, bottom = 230;
  const maxTimes = 3000, maxObservations = 48000;
  const {decimal, labels, setCaption} = window.YamaAxis;

  function validScale(scale, root) {
    if (scale === undefined) return !root.hasAttribute("data-display-unit");
    return scale && [1000, 1024].includes(scale.step) && Array.isArray(scale.units) &&
      scale.units.length && scale.units.length <= 7 && scale.units.every(u => typeof u === "string" && u) &&
      [scale.index, scale.base].every(i => Number.isInteger(i) && i >= 0 && i < scale.units.length) &&
      scale.units[scale.index] === root.dataset.displayUnit;
  }

  function read(body, panelName, parseInstant, sourceId) {
    const root = body.firstElementChild;
    const payload = root?.querySelector(':scope > script.zoom-data[type="application/json"]');
    if (!payload || !root.dataset.updatedAt || root.querySelector(".state.error")) return null;
    let data;
    try { data = JSON.parse(payload.textContent); } catch { return null; }
    if (!sourceId || !data || data.version !== 2 || data.sourceId !== sourceId ||
        data.maxPoints !== maxTimes || data.maxValues !== maxObservations || data.panel !== panelName ||
        !Array.isArray(data.series) || !data.series.length) return null;
    if (data.stackColumns !== undefined && typeof data.stackColumns !== "boolean") return null;
    const stackColumns = data.stackColumns === true;
    const {stackedArea} = data, owner = body.closest(".panel");
    if (typeof stackedArea !== "boolean" || (stackedArea && stackColumns) ||
        (owner && owner.hasAttribute("data-stacked-area") !== stackedArea)) return null;
    if (data.rate !== undefined && typeof data.rate !== "boolean") return null;
    if (data.delta !== undefined && typeof data.delta !== "boolean") return null;
    const rate = data.rate === true, delta = data.delta === true;
    if (root.hasAttribute("data-rate") !== rate || root.hasAttribute("data-delta") !== delta ||
        (delta && (rate || owner?.hasAttribute("data-os")))) return null;
    const instant = text => typeof text === "string" && text.endsWith("Z") ? parseInstant(text) : null;
    const start = instant(data.from), end = instant(data.to);
    if (start === null || end === null || start >= end) return null;
    const chart = root.querySelector("svg.chart");
    if (chart && (chart.dataset.resolution === "interval" ||
        instant(chart.dataset.from) !== start || instant(chart.dataset.to) !== end ||
        Boolean(chart.querySelector(".stack-plot.column-plot")) !== stackColumns ||
        Boolean(chart.querySelector(".stack-plot:not(.column-plot)")) !== stackedArea)) return null;
    const chips = root.querySelectorAll(".legend-chip");
    if ((chart || data.series.length > 1) && chips.length !== data.series.length) return null;
    const names = new Set();
    const times = new Set();
    let observations = 0;
    for (const [index, s] of data.series.entries()) {
      if (!s || s.index !== index || typeof s.name !== "string" || !s.name || names.has(s.name) ||
          typeof s.color !== "string" || s.color.length !== 7 || !/^#[0-9a-fA-F]{6}$/.test(s.color) ||
          typeof s.hidden !== "boolean" || typeof s.complete !== "boolean" ||
          (s.dashed !== undefined && typeof s.dashed !== "boolean")) return null;
      const chip = chips[index];
      if (chip && (chip.dataset.series !== s.name || chip.dataset.seriesIndex !== String(index))) return null;
      if (data.series.length > 1 && chip.querySelector("button")?.getAttribute("aria-pressed") !== String(!s.hidden)) return null;
      s.label = chip?.querySelector(".legend-name")?.textContent || s.name;
      names.add(s.name);
      if (!s.complete) {
        if (s.points !== undefined) return null;
        continue;
      }
      if (s.hidden || !Array.isArray(s.points)) return null;
      observations += s.points.length;
      if (observations > maxObservations) return null;
      let previous = start;
      for (const p of s.points) {
        if (!p || !Number.isFinite(p.value)) return null;
        p.time = instant(p.timestamp);
        if (p.time === null || p.time < previous || p.time > end) return null;
        if (p.missingAt !== undefined) {
          p.missingAt = instant(p.missingAt);
          if (p.missingAt === null || p.missingAt <= p.time || p.missingAt > end) return null;
        }
        times.add(p.time);
        if (times.size > maxTimes) return null;
        previous = p.time;
      }
    }
    const events = root.querySelector("script.self-events");
    const {unitScale} = data;
    if (!validScale(unitScale, root)) return null;
    return {sourceId, panel: data.panel, series: data.series, unitScale, stackColumns, stackedArea, rate, delta, start, end,
      sparse: owner?.hasAttribute("data-os"),
      events: events?.cloneNode(true), threeDecimals: data.threeDecimals === true, updatedAt: root.dataset.updatedAt};
  }

  function element(parent, tag, attrs = {}, text) {
    const el = tag === "svg" || parent.namespaceURI === svgNS
      ? document.createElementNS(svgNS, tag) : document.createElement(tag);
    for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, value);
    if (text !== undefined) el.textContent = text;
    parent.append(el);
    return el;
  }

  const round = value => Math.sign(value) * Math.round(Math.abs(value));
  const coord = value => decimal(round(value * 100) / 100);

  function reading(value) {
    const magnitude = Math.abs(value);
    const sign = value < 0 || Object.is(value, -0) ? "-" : "";
    if (magnitude >= 1e21) return sign + BigInt(magnitude) + ".00";
    // Go formats exact halfway cases to even. Exactly representable half
    // cents round down at .125 and .625, and up at .375 and .875.
    if (magnitude % 0.5 === 0.125) return sign + magnitude.toFixed(3).slice(0, -1);
    return sign + magnitude.toFixed(2);
  }

  // Use binary scaling and compensated summation like the Go renderer.
  function scaledMean(values) {
    let scale = 0, largest = 0, sum = 0, correction = 0;
    for (const raw of values) {
      const magnitude = Math.abs(raw);
      if (!magnitude) continue;
      largest = Math.max(largest, magnitude);
      if (magnitude >= 2 * scale) {
        let nextScale = 2 ** Math.min(1023, Math.floor(Math.log2(magnitude)));
        if (nextScale > magnitude) nextScale /= 2;
        const ratio = scale / nextScale;
        sum *= ratio;
        correction *= ratio;
        scale = nextScale;
      }
      const value = raw / scale, next = sum + value;
      correction += Math.abs(sum) >= Math.abs(value) ? (sum - next) + value : (value - next) + sum;
      sum = next;
    }
    if (!scale) return 0;
    const limit = largest / scale;
    return Math.max(-limit, Math.min(limit, (sum + correction) / values.length)) * scale;
  }

  function formatTwoDecimals(value) {
    return formatDecimalPlaces(value, 2);
  }

  // Like the server, round the shortest decimal representation, including
  // exact half steps that would round down in binary floating point.
  function formatDecimalPlaces(value, places) {
    const [whole, fraction = ""] = decimal(Math.abs(value)).split(".");
    const digits = fraction.padEnd(places + 1, "0");
    let rounded = whole + digits.slice(0, places);
    if (digits[places] >= "5") rounded = String(BigInt(rounded) + 1n).padStart(places + 1, "0");
    const text = places ? rounded.slice(0, -places) + "." + rounded.slice(-places) : rounded;
    return value < 0 && Number(text) !== 0 ? "-" + text : text;
  }

  function mean(values) {
    return formatTwoDecimals(scaledMean(values));
  }

  function fixedHalfEven(value, places) {
    // Exact binary halfway cases repeat every four half steps. Round
    // down when the last retained digit is even, consistent with Go.
    const half = 2 ** (-places - 1);
    if (Math.abs(value) % (4 * half) === half) return value.toFixed(places + 1).slice(0, -1);
    return value.toFixed(places);
  }

  // Keep small components visible beside a large total, as in chart.formatScaled.
  function scaledReading(value) {
    const magnitude = Math.abs(value);
    if (!magnitude) return "0";
    const places = Math.max(3, 2 - Math.floor(Math.log10(magnitude)));
    if (places > 99) return decimal(Number(value.toPrecision(3)));
    return decimal(Number(fixedHalfEven(value, places)));
  }

  function legend(root, series, visible, sparse) {
    const list = element(root, "ul", {class: "legend", "aria-label": "Series"});
    const rate = root.hasAttribute("data-rate");
    const suffix = rate ? "/s" : "";
    const precise = root.hasAttribute("data-three-decimals");
    const scaled = sparse || root.hasAttribute("data-display-unit");
    const format = scaled ? scaledReading : precise ? v => fixedHalfEven(v, 3) : rate ? formatTwoDecimals : decimal;
    for (const s of series) {
      const chip = element(list, "li", {class: "legend-chip", "data-series": s.name,
        "data-series-index": s.index, style: "--series-color:" + s.color});
      const label = series.length === 1 ? chip : element(chip, "button", {type: "button",
        "data-series": s.name, "aria-pressed": !s.hidden});
      element(label, "span", {class: "legend-name"}, s.label);
      if (s.hidden) continue;
      const values = s.points.map(p => p.value);
      function summary(tag, name, text) {
        label.append(" ");
        element(label, tag, {class: "legend-" + name}, text);
      }
      const current = values.length && !s.currentMissing
        ? (visible === 1 ? "current " : "") + format(values.at(-1)) + suffix
        : "—";
      summary("strong", "current", current);
      if (!values.length) continue;
      summary("span", "min", "min " + format(Math.min(...values)) + suffix);
      summary("span", "max", "max " + format(Math.max(...values)) + suffix);
      summary("span", "mean", "mean " + (precise || scaled ? format(scaledMean(values)) : mean(values)) + suffix);
    }
  }

  function niceStep(target) {
    if (!target) return 0;
    const exp = Math.floor(Math.log10(target));
    // Match math.Pow10's split at multiples of 32, including its rounding
    // when the full decade is close to the float64 range limits.
    const block = Math.trunc(exp / 32) * 32;
    const remainder = Number("1e" + Math.abs(exp - block));
    const base = exp < 0 ? Number("1e" + block) / remainder : Number("1e" + block) * remainder;
    for (const factor of [1, 2, 5]) if (target <= factor * base) return factor * base;
    return 10 * base;
  }

  function thresholdBounds(low, high, thresholds) {
    for (const {value} of thresholds) {
      low = Math.min(low, value);
      high = Math.max(high, value);
    }
    return [low, high];
  }

  function valueAxis(low, high, fit, threeDecimals = false, sparse = false) {
    const magnitude = Math.max(Math.abs(low), Math.abs(high));
    let scale = magnitude ? 2 ** Math.min(1023, Math.floor(Math.log2(magnitude))) : 1;
    if (magnitude && scale > magnitude) scale /= 2;
    let lo = low / scale, hi = high / scale;
    if (hi - lo < 1e-10) { lo -= 0.5; hi += 0.5; }
    let step = niceStep((hi - lo) / 4 * scale) / scale;
    if (threeDecimals) step = Math.max(step, .001 / scale);
    if (!step || !Number.isFinite(step)) step = Math.max((hi - lo) / 4, Number.MIN_VALUE);
    const topTick = upper => Math.ceil((upper + (upper - lo) * 0.08) / step);
    const first = Math.floor(lo / step), last = topTick(hi);
    const ymin = first * step, ymax = last * step;
    const y = value => bottom - (value / scale - ymin) / (ymax - ymin) * (bottom - top);
    const ticks = [];
    for (let k = 0; k <= round(last - first); k++) {
      const raw = (first + k) * step * scale;
      const rounded = sparse ? Number(raw.toPrecision(14)) : raw;
      const value = threeDecimals ? Math.round(raw * 1000) / 1000 : Number.isFinite(rounded) ? rounded : raw;
      if (!Number.isFinite(value)) continue;
      const full = decimal(value || 0);
      ticks.push({value, full, y: round(y(value))});
    }
    const wide = fit ? labels(ticks.map(tick => tick.value), false, true) : ticks.map(tick => tick.full);
    const left = Math.max(48, ...wide.map(label => Math.ceil(12.5 * label.length + 8)));
    return {ticks, left, y, fit, fitsPeak: peak => topTick(peak / scale) <= last};
  }

  function timestamp(time) {
    const nanos = ((time % 1000000000n) + 1000000000n) % 1000000000n;
    const second = new Date(Number((time - nanos) / 1000000n)).toISOString().slice(0, 19);
    const fraction = String(nanos).padStart(9, "0").replace(/0+$/, "");
    return second + (fraction ? "." + fraction : "") + "Z";
  }

  function valueTicks(svg, axis, compact) {
    const captions = compact || axis.fit ? labels(axis.ticks.map(tick => tick.value), compact, axis.fit) : null;
    axis.ticks.forEach(({y, full}, index) => {
      element(svg, "line", {class: "grid", x1: axis.left, y1: y, x2: right, y2: y});
      const node = element(svg, "text", {class: "label label-y", x: axis.left - 6, y: y + 4,
        "text-anchor": "end", "data-value": full});
      setCaption(node, captions?.[index] ?? full, full);
    });
  }

  function axes(svg, axis, start, span, x, earliest, compact) {
    valueTicks(svg, axis, compact);
    timeLabels(svg, start, span, x);
    if (earliest - start >= span / 2n) {
      const center = (axis.left + x(earliest)) / 2;
      const even = Number.isInteger(center - 0.5) ? Math.round(center / 2) * 2 : round(center);
      const message = svg.closest("[data-delta]") ? "No earlier valid deltas" :
        svg.closest("[data-rate]") ? "No earlier rates" : "No earlier samples";
      element(svg, "text", {class: "coverage-note", "text-anchor": "middle", "dominant-baseline": "middle",
        x: even, y: (top + bottom) / 2}, message);
    }
  }

  function timeLabels(svg, start, span, x) {
    const long = span >= 43200000000000n, divisions = long ? 2 : 6;
    for (let k = 0; k <= divisions; k++) {
      const time = start + (k === divisions ? span : BigInt(Math.trunc(Number(span) * k / divisions)));
      const iso = timestamp(time);
      const attrs = {class: "label label-x", x: round(x(time)), y: bottom + 18,
        "text-anchor": k === 0 ? "start" : k === divisions ? "end" : "middle", "data-time": iso};
      if (long) attrs["data-time-format"] = "date-time";
      element(svg, "text", attrs, (long ? iso.slice(5,10) + " " : "") + iso.slice(11,16));
    }
  }

  function emptyPlot(root, start, end, message, state = "nodata") {
    const frame = element(root, "div", {class: "empty-plot"});
    const left = 48, span = end - start;
    const svg = element(frame, "svg", {class: "empty-chart", viewBox: "0 0 800 260", xmlns: svgNS,
      role: "group", "aria-label": "Time axis, UTC", "pointer-events": "none",
      "data-from": timestamp(start), "data-to": timestamp(end), "data-plot-left": left,
      "data-plot-right": right, "data-plot-top": top, "data-plot-bottom": bottom});
    for (let i = 0; i <= 4; i++) {
      const y = top + i * (bottom - top) / 4;
      element(svg, "line", {class: "grid", x1: left, y1: y, x2: right, y2: y});
    }
    timeLabels(svg, start, span, time => left + Number(time - start) / Number(span) * (right - left));
    return element(frame, "div", {class: "state " + state}, message);
  }

  function smoothPath(points) {
    const first = points[0];
    let path = "M " + coord(first.x) + " " + coord(first.y);
    if (points.length === 1) return path + " h0.01";
    const slopes = points.slice(1).map((p, i) => {
      const dx = p.x - points[i].x;
      return dx ? (p.y - points[i].y) / dx : 0;
    });
    const tangents = points.map((_, i) => {
      if (i === 0) return slopes[0];
      if (i === slopes.length) return slopes.at(-1);
      const a = slopes[i-1], b = slopes[i];
      return a*b <= 0 ? 0 : a*b / (a+b);
    });
    let started = false;
    for (let i = 0; i < slopes.length; i++) {
      const a = points[i], b = points[i+1], dx = b.x - a.x;
      if (!dx) continue;
      if (!started) { path += " C"; started = true; }
      path += " " + [a.x + dx/3, a.y + tangents[i]*dx/3, b.x - dx/3, b.y - tangents[i+1]*dx/3,
        b.x, b.y].map(coord).join(" ");
    }
    return path;
  }

  function linePanelID(panel) {
    return btoa(Array.from(new TextEncoder().encode(panel), b => String.fromCharCode(b)).join(""))
      .replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
  }

  function addLineGradient(svg, id, color, visible) {
    const gradient = element(element(svg, "defs"), "linearGradient", {id, x1: 0, y1: 0, x2: 0, y2: 1});
    element(gradient, "stop", {"stop-color": color, "stop-opacity": visible === 1 ? "0.18" : "0.09"});
    element(gradient, "stop", {offset: 1, "stop-color": color, "stop-opacity": 0});
  }

  function drawLineRun(svg, id, color, points, series, dashed = false) {
    const path = smoothPath(points);
    const attrs = {class: "line", fill: "none", "stroke-linejoin": "round", "stroke-linecap": "round",
      style: "stroke:" + color, d: path};
    if (dashed) attrs["stroke-dasharray"] = "6 4";
    else element(svg, "path", {class: "area", fill: "url(#" + id + ")", d: path + " V" + bottom + " H" + coord(points[0].x) + " Z"});
    if (series !== undefined) attrs["data-series"] = series;
    else if (points.length === 1) attrs["data-isolated"] = "true";
    element(svg, "path", attrs);
  }

  function hitAreas(svg, hits, left) {
    const group = element(svg, "g", {fill: "transparent"});
    hits.sort((a,b) => a.x - b.x || a.y - b.y);
    for (let i = 0; i < hits.length;) {
      let end = i + 1;
      while (end < hits.length && hits[end].x === hits[i].x) end++;
      const edge = end === hits.length ? right : round((hits[i].x + hits[end].x) * 50) / 100;
      let upper = top;
      for (let j = i; j < end; j++) {
        const h = hits[j];
        const lower = j + 1 === end ? bottom : round((h.y + hits[j+1].y) * 50) / 100;
        writeHit(group, h, left, edge, upper, lower);
        upper = lower;
      }
      i = end;
      left = edge;
    }
  }

  function writeHit(group, hit, left, edge, upper, lower) {
    const value = hit.scaled ? scaledReading(hit.point.value) :
      hit.threeDecimals ? fixedHalfEven(hit.point.value, 3) : hit.counter ? decimal(hit.point.value) : reading(hit.point.value);
    const {timestamp: time, observedStart} = hit.point;
    const period = observedStart ? observedStart + " to " + time : time;
    const rect = element(group, "rect", {class: "hit", x: coord(left), y: coord(upper), width: coord(edge - left),
      height: coord(lower - upper), "data-x": coord(hit.x), "data-series": hit.name, "data-time": time,
      "data-value": value, role: "img", "aria-label": [hit.label, period, value].join(" ")});
    if (observedStart) rect.dataset.observedStart = observedStart;
  }

  function columnBounds(at, previous, next, left) {
    const half = Math.min(12, 0.42 * (at - previous), 0.42 * (next - at));
    return [Math.max(left, at - half), Math.min(right, at + half)];
  }

  function metricColumns(svg, hits, axis) {
    const plot = element(svg, "g", {class: "column-plot"});
    hits.sort((a, b) => Number(a.point.time - b.point.time));
    const baseline = axis.y(0);
    let previous = -Infinity, hitLeft = axis.left;
    for (let i = 0; i < hits.length;) {
      const {point, x: at} = hits[i];
      let end = i + 1;
      while (end < hits.length && hits[end].point.time === point.time) end++;
      const next = hits[end]?.x ?? Infinity;
      const hitRight = end < hits.length ? (at + next) / 2 : right;
      const [left, edge] = columnBounds(at, previous, next, axis.left);
      const step = (edge - left) / (end - i);
      const column = element(plot, "g", {class: "chart-column", "data-time": point.timestamp, fill: "transparent"});
      for (let j = i; j < end; j++) {
        const hit = hits[j], start = left + (j - i) * step;
        let y = Math.min(baseline, hit.y), height = Math.abs(hit.y - baseline);
        if (height < 1) {
          y = Math.max(top, Math.min(bottom - 1, y - 0.5));
          height = 1;
        }
        element(column, "rect", {class: "metric-bar", "data-series": hit.name, x: start, y, width: step,
          height, fill: hit.color, "fill-opacity": 0.7});
        const hitEdge = j + 1 === end ? hitRight : start + step;
        writeHit(column, hit, hitLeft, hitEdge, top, bottom);
        hitLeft = hitEdge;
      }
      previous = at;
      i = end;
    }
  }

  function drawThresholds(svg, axis, thresholds) {
    if (!thresholds.length) return;
    const group = element(svg, "g", {class: "threshold-lines"});
    const suffix = svg.closest("[data-rate]") ? "/s" : "";
    for (const {value, label, color_hex, line_style} of thresholds) {
      // Match the browser's parsing of the server-rendered caption.
      const formatted = decimal(value) + suffix;
      const caption = label ? label.replaceAll("\0", "\uFFFD") + " · " + formatted : formatted;
      const y = coord(axis.y(value));
      const attrs = {class: "threshold-line", x1: axis.left, x2: right, y1: y, y2: y, stroke: color_hex,
        "stroke-width": 1.5, "vector-effect": "non-scaling-stroke", "pointer-events": "none",
        tabindex: 0, role: "img", "aria-label": caption, "data-threshold-caption": caption};
      if (line_style === "dashed") attrs["stroke-dasharray"] = "7 5";
      element(group, "line", attrs);
    }
  }

  function crosshair(svg) {
    element(svg, "line", {class: "crosshair", visibility: "hidden", "pointer-events": "none", y1: top, y2: bottom});
  }

  function chartElement(root, from, to, left, compact, family) {
    const attrs = {class: "chart", viewBox: "0 0 800 260", xmlns: svgNS, role: "group",
      "aria-label": "Metric chart, UTC", "data-from": from, "data-to": to, "data-plot-left": left,
      "data-plot-right": right, "data-plot-top": top, "data-plot-bottom": bottom, "data-compact": compact};
    if (family) attrs["data-family"] = family;
    return element(root, "svg", attrs);
  }

  // Match the server's counter calculation after clipping to the new range.
  // The cached original readings remain reusable.
  function deriveChanges(series, perSecond) {
    const second = 1000000000n, nanosPerSecond = Number(second);
    const observations = series.points, changes = [];
    let breakBefore = false;
    for (let i = 1; i < observations.length; i++) {
      const previous = observations[i - 1], sample = observations[i];
      const elapsed = sample.time - previous.time;
      if (elapsed <= 0n) {
        if (!perSecond) breakBefore = true;
        series.currentMissing = true;
        continue;
      }
      const delta = sample.value - previous.value;
      let value = delta;
      if (perSecond) {
        const nanos = Number(elapsed / second) * nanosPerSecond + Number(elapsed % second);
        const scaled = delta * nanosPerSecond;
        value = nanos % nanosPerSecond === 0 || !Number.isFinite(scaled)
          ? delta / (nanos / nanosPerSecond)
          : scaled / nanos;
      }
      series.currentMissing = delta < 0 || !Number.isFinite(value);
      if (series.currentMissing) {
        breakBefore = true;
        continue;
      }
      changes.push({...sample, value: Math.max(0, value), breakBefore, observedStart: perSecond ? undefined : previous.timestamp});
      breakBefore = false;
    }
    series.points = changes;
  }

  // Only the filtered series are rescaled. Cached points also serve later
  // selections and must stay in the unit of the original response.
  function selectionScale(peak, {units, step, base, index}, thresholds) {
    let selected = peak ? index : base;
    while (peak >= step && selected + 1 < units.length) {
      peak /= step;
      selected++;
    }
    while (peak > 0 && peak < 1 && selected > 0) {
      peak *= step;
      selected--;
    }
    return {unit: units[selected], factor: step ** (index - selected),
      thresholds: thresholds.map(t => ({...t, value: t.value * step ** (base - selected)}))};
  }

  function render(snapshot, from, to, visibleNames, parseInstant, compact = false, columns = false) {
    const start = parseInstant(from), end = parseInstant(to);
    if (start === null || end === null || start >= end || start < snapshot.start || end > snapshot.end) return null;
    const visible = new Set(visibleNames);
    const selected = snapshot.series.filter(s => visible.has(s.name));
    if (!visible.size || selected.length !== visible.size || selected.some(s => !s.complete)) return null;
    const series = snapshot.series.map(s => ({name: s.name, label: s.label, index: s.index, color: s.color, dashed: s.dashed, hidden: !visible.has(s.name),
      points: visible.has(s.name) ? s.points.filter(p => p.time >= start && p.time <= end) : []}));
    for (const s of series) {
      const missingAt = s.points.at(-1)?.missingAt;
      if (missingAt !== undefined && missingAt <= end) s.currentMissing = true;
    }
    const root = document.createElement("div");
    root.dataset.updatedAt = snapshot.updatedAt;
    if (snapshot.events) root.append(snapshot.events.cloneNode(true));
    let thresholds = snapshot.thresholds ?? [];
    if (snapshot.unitScale) {
      let peak = 0;
      for (const s of series) for (const p of s.points) peak = Math.max(peak, Math.abs(p.value));
      const scale = selectionScale(peak, snapshot.unitScale, thresholds);
      root.dataset.displayUnit = scale.unit;
      thresholds = scale.thresholds;
      if (scale.factor !== 1) {
        for (const s of series) s.points = s.points.map(p => ({...p, value: p.value * scale.factor}));
      }
    }
    if (snapshot.threeDecimals) root.setAttribute("data-three-decimals", "");
    const counter = snapshot.rate || snapshot.delta;
    if (counter) {
      root.setAttribute(snapshot.rate ? "data-rate" : "data-delta", "");
      for (const s of series) deriveChanges(s, snapshot.rate);
    }
    if (snapshot.stackColumns || snapshot.stackedArea) {
      const format = snapshot.sparse ? scaledReading : counter ? decimal : reading;
      if (!window.YamaStacked.drawNamedStack(root, series, from, to, start, end,
        {compact, columns: snapshot.stackColumns, thresholds, format, sparse: snapshot.sparse})) return null;
      legend(root, series, visible.size, snapshot.sparse);
      return root;
    }
    let low = Infinity, high = -Infinity, earliest = end;
    for (const s of series) for (const p of s.points) {
      low = Math.min(low, p.value);
      high = Math.max(high, p.value);
      if (p.time < earliest) earliest = p.time;
    }
    if (low === Infinity) {
      emptyPlot(root, start, end, "No data in the selected period");
      legend(root, series, visible.size, snapshot.sparse);
      return root;
    }
    if (columns) {
      low = Math.min(low, 0);
      high = Math.max(high, 0);
    }
    const [axisLow, axisHigh] = thresholdBounds(low, high, thresholds);
    const axis = valueAxis(axisLow, axisHigh, columns || thresholds.length > 0, snapshot.threeDecimals, snapshot.sparse);
    const span = end - start;
    const x = time => axis.left + Number(time - start) / Number(span) * (right - axis.left);
    const svg = chartElement(root, from, to, axis.left, compact);
    axes(svg, axis, start, span, x, earliest, compact);
    const panelID = linePanelID(snapshot.panel);
    const hits = [];
    for (const s of series) {
      if (!s.points.length) continue;
      const {color} = s;
      const vertices = s.points.map(point => ({
        x: x(point.time), y: axis.y(point.value), name: s.name, label: s.label, point, color, counter,
        threeDecimals: snapshot.threeDecimals, scaled: snapshot.sparse || Boolean(snapshot.unitScale)
      }));
      hits.push(...vertices);
      if (columns) continue;
      const id = "area-" + panelID + "-" + s.index;
      if (!s.dashed) addLineGradient(svg, id, color, visible.size);
      let first = 0;
      for (let end = 1; end <= vertices.length; end++) {
        if (end < vertices.length && !vertices[end].point.breakBefore) continue;
        drawLineRun(svg, id, color, vertices.slice(first, end), undefined, s.dashed);
        first = end;
      }
    }
    if (columns) metricColumns(svg, hits, axis);
    else hitAreas(svg, hits, axis.left);
    drawThresholds(svg, axis, thresholds);
    crosshair(svg);
    legend(root, series, visible.size, snapshot.sparse);
    return root;
  }

  window.YamaZoom = {read, render};
  window.YamaPlot = {top, right, bottom, maxTimes, maxObservations, element, coord, mean, reading, formatTwoDecimals,
    validScale, selectionScale, scaledReading, scaledMean, formatDecimalPlaces,
    columnBounds, thresholdBounds, valueAxis, valueTicks, axes, timestamp, chartElement, emptyPlot, drawThresholds, crosshair,
    linePanelID, addLineGradient, drawLineRun};
})();
