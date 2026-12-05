// A source response proves coverage across its entire request interval. SVG hit
// targets describe plotted points only and never participate in that proof.
(() => {
  const palette = ["#d97d45", "#3f72af", "#5aa469", "#8e6bbf", "#c44e52", "#4c9a9f"];
  const svgNS = "http://www.w3.org/2000/svg";
  const top = 14, right = 788, bottom = 230;

  function read(body, panelName, parseInstant) {
    const root = body.firstElementChild;
    const payload = root?.querySelector(':scope > script.zoom-data[type="application/json"]');
    if (!payload || !root.dataset.updatedAt || root.querySelector(".state.error")) return null;
    let data;
    try { data = JSON.parse(payload.textContent); } catch { return null; }
    if (!data || data.version !== 1 || data.maxPoints !== 1000 || data.panel !== panelName ||
        !Array.isArray(data.series) || !data.series.length) return null;
    const instant = text => typeof text === "string" && text.endsWith("Z") ? parseInstant(text) : null;
    const start = instant(data.from), end = instant(data.to);
    if (start === null || end === null || start >= end) return null;
    const chart = root.querySelector("svg.chart");
    if (chart && (instant(chart.dataset.from) !== start || instant(chart.dataset.to) !== end)) return null;
    const chips = root.querySelectorAll(".legend-chip");
    if ((chart || data.series.length > 1) && chips.length !== data.series.length) return null;
    const names = new Set();
    for (const [index, s] of data.series.entries()) {
      if (!s || s.index !== index || typeof s.name !== "string" || !s.name || names.has(s.name) ||
          typeof s.hidden !== "boolean" || typeof s.complete !== "boolean") return null;
      const chip = chips[index];
      if (chip && (chip.dataset.series !== s.name || chip.dataset.seriesIndex !== String(index))) return null;
      if (data.series.length > 1 && chip.querySelector("button")?.getAttribute("aria-pressed") !== String(!s.hidden)) return null;
      names.add(s.name);
      if (!s.complete) {
        if (s.points !== undefined) return null;
        continue;
      }
      if (s.hidden || !Array.isArray(s.points) || s.points.length > data.maxPoints) return null;
      let previous = start;
      for (const p of s.points) {
        if (!p || !Number.isFinite(p.value)) return null;
        p.time = instant(p.timestamp);
        if (p.time === null || p.time < previous || p.time > end) return null;
        previous = p.time;
      }
    }
    return {panel: data.panel, series: data.series, start, end, updatedAt: root.dataset.updatedAt};
  }

  function element(parent, tag, attrs = {}, text) {
    const el = tag === "svg" || parent.namespaceURI === svgNS
      ? document.createElementNS(svgNS, tag) : document.createElement(tag);
    for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, value);
    if (text !== undefined) el.textContent = text;
    parent.append(el);
    return el;
  }

  function decimal(value) {
    if (Object.is(value, -0)) return "-0";
    const [digits, exp] = String(Math.abs(value)).split("e");
    if (exp === undefined) return String(value);
    const whole = digits.replace(".", "");
    const place = Number(exp) + 1;
    const text = place <= 0 ? "0." + "0".repeat(-place) + whole :
      place >= whole.length ? whole.padEnd(place, "0") : whole.slice(0, place) + "." + whole.slice(place);
    return (value < 0 ? "-" : "") + text;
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

  function mean(values) {
    const scale = Math.max(...values.map(Math.abs));
    if (!scale) return "0";
    let sum = 0, correction = 0;
    for (const raw of values) {
      const value = raw / scale - correction, next = sum + value;
      correction = (next - sum) - value;
      sum = next;
    }
    return String(BigInt(round(Math.max(-1, Math.min(1, sum / values.length)) * scale)));
  }

  function legend(root, series, visible) {
    const list = element(root, "ul", {class: "legend", "aria-label": "Series"});
    for (const s of series) {
      const chip = element(list, "li", {class: "legend-chip", "data-series": s.name,
        "data-series-index": s.index, style: "--series-color:" + palette[s.index % palette.length]});
      const label = series.length === 1 ? chip : element(chip, "button", {type: "button",
        "data-series": s.name, "aria-pressed": !s.hidden});
      element(label, "span", {class: "legend-name"}, s.name);
      if (s.hidden) continue;
      const values = s.points.map(p => p.value);
      function summary(tag, name, text) {
        label.append(" ");
        element(label, tag, {class: "legend-" + name}, text);
      }
      const current = values.length ? (visible === 1 ? "current " : "") + decimal(values.at(-1)) : "—";
      summary("strong", "current", current);
      if (!values.length) continue;
      if (visible === 1) {
        summary("span", "min", "min " + decimal(Math.min(...values)));
        summary("span", "max", "max " + decimal(Math.max(...values)));
      }
      summary("span", "mean", "mean " + mean(values));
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

  function valueAxis(low, high) {
    const magnitude = Math.max(Math.abs(low), Math.abs(high));
    let scale = magnitude ? 2 ** Math.min(1023, Math.floor(Math.log2(magnitude))) : 1;
    if (magnitude && scale > magnitude) scale /= 2;
    let lo = low / scale, hi = high / scale;
    if (hi - lo < 1e-10) { lo -= 0.5; hi += 0.5; }
    let step = niceStep((hi - lo) / 4 * scale) / scale;
    if (!step || !Number.isFinite(step)) step = Math.max((hi - lo) / 4, Number.MIN_VALUE);
    const first = Math.floor(lo / step), last = Math.ceil((hi + (hi - lo) * 0.08) / step);
    const ymin = first * step, ymax = last * step;
    const y = value => bottom - (value / scale - ymin) / (ymax - ymin) * (bottom - top);
    const ticks = [];
    let left = 48;
    for (let k = 0; k <= round(last - first); k++) {
      const value = (first + k) * step * scale;
      if (!Number.isFinite(value)) continue;
      const label = decimal(value || 0);
      left = Math.max(left, Math.ceil(12.5 * label.length + 8));
      ticks.push({label, y: round(y(value))});
    }
    return {ticks, left, y};
  }

  function timestamp(time) {
    const nanos = ((time % 1000000000n) + 1000000000n) % 1000000000n;
    const second = new Date(Number((time - nanos) / 1000000n)).toISOString().slice(0, 19);
    const fraction = String(nanos).padStart(9, "0").replace(/0+$/, "");
    return second + (fraction ? "." + fraction : "") + "Z";
  }

  function axes(svg, axis, start, span, x, earliest) {
    for (const {y, label} of axis.ticks) {
      element(svg, "line", {class: "grid", x1: axis.left, y1: y, x2: right, y2: y});
      element(svg, "text", {class: "label label-y", x: axis.left - 6, y: y + 4, "text-anchor": "end"}, label);
    }
    const long = span >= 43200000000000n, divisions = long ? 2 : 6;
    for (let k = 0; k <= divisions; k++) {
      const time = start + BigInt(Math.trunc(Number(span) * k / divisions));
      const iso = timestamp(time);
      const attrs = {class: "label label-x", x: round(x(time)), y: bottom + 18,
        "text-anchor": k === 0 ? "start" : k === divisions ? "end" : "middle", "data-time": iso};
      if (long) attrs["data-time-format"] = "date-time";
      element(svg, "text", attrs, (long ? iso.slice(5,10) + " " : "") + iso.slice(11,16));
    }
    if (earliest - start >= span / 2n) {
      const center = (axis.left + x(earliest)) / 2;
      const even = Number.isInteger(center - 0.5) ? Math.round(center / 2) * 2 : round(center);
      element(svg, "text", {class: "coverage-note", "text-anchor": "middle", "dominant-baseline": "middle",
        x: even, y: (top + bottom) / 2}, "No earlier samples");
    }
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
        const value = reading(h.point.value), time = h.point.timestamp;
        element(group, "rect", {class: "hit", x: coord(left), y: coord(upper), width: coord(edge-left),
          height: coord(lower-upper), "data-x": coord(h.x), "data-series": h.name, "data-time": time,
          "data-value": value, role: "img", "aria-label": [h.name, time, value].join(" ")});
        upper = lower;
      }
      i = end;
      left = edge;
    }
    element(svg, "line", {class: "crosshair", visibility: "hidden", "pointer-events": "none", y1: top, y2: bottom});
  }

  function render(snapshot, from, to, visibleNames, parseInstant) {
    const start = parseInstant(from), end = parseInstant(to);
    if (start === null || end === null || start >= end || start < snapshot.start || end > snapshot.end) return null;
    const visible = new Set(visibleNames);
    const selected = snapshot.series.filter(s => visible.has(s.name));
    if (!visible.size || selected.length !== visible.size || selected.some(s => !s.complete)) return null;
    const series = snapshot.series.map(s => ({name: s.name, index: s.index, hidden: !visible.has(s.name),
      points: visible.has(s.name) ? s.points.filter(p => p.time >= start && p.time <= end) : []}));
    const root = document.createElement("div");
    root.dataset.updatedAt = snapshot.updatedAt;
    let low = Infinity, high = -Infinity, earliest = end;
    for (const s of series) for (const p of s.points) {
      low = Math.min(low, p.value);
      high = Math.max(high, p.value);
      if (p.time < earliest) earliest = p.time;
    }
    if (low === Infinity) {
      element(root, "div", {class: "state nodata"}, "No data in the selected period");
      if (series.length > 1) legend(root, series, visible.size);
      return root;
    }
    const axis = valueAxis(low, high), span = end - start;
    const x = time => axis.left + Number(time - start) / Number(span) * (right - axis.left);
    const svg = element(root, "svg", {class: "chart", viewBox: "0 0 800 260", xmlns: svgNS, role: "group",
      "aria-label": "Metric chart, UTC", "data-from": from, "data-to": to, "data-plot-left": axis.left,
      "data-plot-right": right, "data-plot-top": top, "data-plot-bottom": bottom});
    axes(svg, axis, start, span, x, earliest);
    const panelID = btoa(Array.from(new TextEncoder().encode(snapshot.panel), b => String.fromCharCode(b)).join(""))
      .replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
    const hits = [];
    for (const s of series) {
      if (!s.points.length) continue;
      const color = palette[s.index % palette.length], id = "area-" + panelID + "-" + s.index;
      const gradient = element(element(svg, "defs"), "linearGradient", {id, x1: 0, y1: 0, x2: 0, y2: 1});
      element(gradient, "stop", {"stop-color": color, "stop-opacity": visible.size === 1 ? "0.18" : "0.09"});
      element(gradient, "stop", {offset: 1, "stop-color": color, "stop-opacity": 0});
      const vertices = s.points.map(point => ({x: x(point.time), y: axis.y(point.value), name: s.name, point}));
      hits.push(...vertices);
      const path = smoothPath(vertices);
      element(svg, "path", {class: "area", fill: "url(#" + id + ")", d: path + " V230 H" + coord(vertices[0].x) + " Z"});
      element(svg, "path", {class: "line", fill: "none", "stroke-linejoin": "round", "stroke-linecap": "round",
        style: "stroke:" + color, d: path});
    }
    hitAreas(svg, hits, axis.left);
    legend(root, series, visible.size);
    return root;
  }

  window.YamaZoom = {read, render};
})();
