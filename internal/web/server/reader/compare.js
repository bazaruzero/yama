// The Go reader returns two independently escaped panel fragments. Keep their
// plots, evidence and statistics local, with one set of controls per graph.
window.YamaComparison = function ({dashboard, localStamp, epochNanos, formatLegend, displayed, zoomTime, aggregationLabel}) {
  const pairs = new Map();
  const {timestamp, crosshair} = window.YamaPlot;
  const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const date = new Intl.DateTimeFormat("en-GB", {day: "numeric", month: "short", year: "numeric"});

  function element(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  for (const controls of dashboard.querySelectorAll(".panel-controls")) {
    controls.prepend(element("span", "period-zone", timezone));
  }

  function heading(id, {from, to}) {
    const start = localStamp(from), end = localStamp(to);
    const showOffset = start.offset !== end.offset;
    const showFraction = epochNanos(to) - epochNanos(from) < 1000000000n;
    const minutes = !showOffset && !showFraction && [start, end].every(t => t.clock.slice(6, 8) === "00");
    function clock(t) {
      return (showFraction ? t.clock : t.clock.slice(0, minutes ? 5 : 8)) + (showOffset ? " " + t.offset : "");
    }
    const stamp = element("span", "period-range");
    stamp.title = from + " – " + to;
    stamp.setAttribute("aria-label", start.label + " – " + end.label);
    const endDate = start.day === end.day ? "" : date.format(new Date(to)) + " ";
    stamp.append(element("span", "", date.format(new Date(from))),
      element("span", "", clock(start) + "–" + endDate + clock(end)));
    const row = element("div", "period-heading");
    row.append(element("strong", "", id), stamp);
    return row;
  }

  function section(id, period, html) {
    const root = element("section");
    root.dataset.period = id;
    root.setAttribute("aria-label", "Period " + id);
    root.innerHTML = html;
    root.prepend(heading(id, period));
    // Gradients are scoped to a graph in the original single-plot SVG.
    if (id === "B") {
      for (const gradient of root.querySelectorAll("linearGradient[id]")) gradient.id += "-B";
      for (const area of root.querySelectorAll("path.area[fill]")) {
        area.setAttribute("fill", area.getAttribute("fill").replace(/\)$/, "-B)"));
      }
    }
    return root;
  }

  function combineDiagnostics(body) {
    const reports = body.querySelectorAll("template.chart-report");
    if (!reports.length) return;
    const summary = element("template", "chart-report");
    const severity = ["Information", "Warning", "Error"];
    let level = 0;
    for (const report of reports) {
      const block = element("div");
      block.append(element("strong", "", "Period " + report.closest("[data-period]").dataset.period), report.content);
      summary.content.append(block);
      level = Math.max(level, severity.indexOf(report.dataset.severity));
      report.remove();
    }
    summary.dataset.severity = severity[level];
    body.append(summary);
  }

  function sharedLegend(panel, body, plots) {
    const series = new Map();
    const stats = [];
    for (const legend of body.querySelectorAll(".legend")) {
      const id = legend.closest("[data-period]").dataset.period;
      const chips = legend.querySelectorAll(".legend-chip[data-series]");
      if (!chips.length) continue;
      for (const chip of chips) {
        const key = chip.dataset.series;
        const button = chip.querySelector("button");
        if (!series.has(key)) {
          const control = button?.cloneNode(false) ?? element("span");
          control.append(chip.querySelector(".legend-name").cloneNode(true));
          control.style.setProperty("--series-color", chip.style.getPropertyValue("--series-color"));
          series.set(key, control);
        }
        if (button) button.replaceWith(...button.childNodes);
      }
      legend.id = "legend-" + id + "-" + encodeURIComponent(panel.dataset.panel);
      legend.setAttribute("aria-label", "Period " + id + " statistics");
      formatLegend(legend, chips);
      stats.push(legend);
    }
    const legend = element("div", "legend comparison-legend");
    const grid = element("div", "comparison-grid");
    const captions = element("div", "comparison-captions");
    const elapsed = element("span", "comparison-elapsed", "Elapsed");
    captions.append(elapsed, element("span", "", "A"), element("span", "", "B"), element("span", "", "A − B"));
    const clocks = plots.map((_, i) => {
      const time = element("time");
      captions.children[i + 1].append(time);
      return time;
    });
    const hidden = element("div", "comparison-hidden");
    const rows = new Map();
    function add(control, key) {
      const row = element("div", "comparison-series");
      if (key === undefined) row.classList.add("comparison-total");
      else row.dataset.key = key;
      const cells = ["A", "B", "A minus B"].map(label => {
        const cell = element("span", "comparison-value", "—");
        cell.dataset.label = label;
        return cell;
      });
      row.append(control, ...cells);
      grid.append(row);
      rows.set(key, cells);
    }
    grid.append(captions);
    for (const [key, control] of series) {
      if (control.getAttribute("aria-pressed") === "false") hidden.append(control);
      else add(control, key);
    }
    const total = !!body.querySelector(".stack-plot") && !body.querySelector("[data-sum-members]");
    if (total && rows.size) add(element("span", "", "Total"));
    pairs.set(panel, {plots, rows, clocks, elapsed, total});
    if (!stats.length) return;
    if (rows.size) legend.append(grid);
    if (hidden.childElementCount) legend.append(hidden);
    const toggle = element("button", "legend-toggle");
    toggle.type = "button";
    toggle.append(element("span", "", "Series statistics"), element("span", "legend-chevron"));
    toggle.setAttribute("aria-label", "Series statistics for " + panel.dataset.panel);
    toggle.setAttribute("aria-controls", stats.map(list => list.id).join(" "));
    function update() {
      const open = panel.hasAttribute("data-legend-open");
      for (const list of stats) list.hidden = !open;
      toggle.setAttribute("aria-expanded", String(open));
    }
    toggle.addEventListener("click", () => {
      panel.toggleAttribute("data-legend-open");
      update();
    });
    update();
    body.append(legend, toggle);
  }

  // Use the same time partitions as the renderer, including the combined
  // width of adjacent columns. A dense gap has no frame. Smoothing estimates
  // lack data-value and never become observations.
  function indexPlot(root) {
    const chart = root.querySelector("svg.chart, svg.empty-chart");
    const {from, to, plotLeft, plotRight, plotTop, plotBottom, resolution, aggregation} = chart.dataset;
    const start = epochNanos(from), span = epochNanos(to) - start;
    const frames = [];
    for (const hit of chart.querySelectorAll("rect.hit[data-value]")) {
      const {series, time, intervalStart, intervalEnd} = hit.dataset;
      const stamp = intervalStart ?? time;
      let frame = frames.at(-1);
      const x = Number(hit.getAttribute("x")), right = x + Number(hit.getAttribute("width"));
      if (frame?.stamp !== stamp) {
        frame = {stamp, intervalEnd, samples: new Map(),
          left: intervalStart ? epochNanos(intervalStart) - start : x,
          right: intervalEnd ? epochNanos(intervalEnd) - start : right};
        frames.push(frame);
      } else if (!intervalStart) {
        frame.right = Math.max(frame.right, right);
      }
      if (!frame.samples.has(series)) frame.samples.set(series, hit);
      if (hit.dataset.partial) frame.partial = true;
    }
    const dense = resolution === "interval";
    const unit = root.querySelector(".chart-unit")?.textContent ?? (root.querySelector("[data-rate]") ? "/s" : "");
    const heading = root.querySelector(".period-heading");
    const summary = element("span", "period-reading");
    const clock = element("time", "period-clock"), value = element("strong", "period-value");
    summary.append(clock, value);
    heading.append(summary);
    if (!chart.querySelector(".crosshair")) crosshair(chart);
    const marker = chart.querySelector(".stack-plot") && window.YamaPlot.element(chart, "circle",
      {class: "comparison-marker", r: 4.5, "pointer-events": "none", visibility: "hidden"});
    return {chart, start, span, frames, dense, unit, aggregation, clock, value, marker,
      left: Number(plotLeft), right: Number(plotRight), top: Number(plotTop), bottom: Number(plotBottom),
      vertical: chart.querySelector(".crosshair")};
  }

  // Project a stack total through the currently rendered ticks. Smoothing
  // may have fitted a different axis since the previous resize.
  function layout(body) {
    const pair = pairs.get(body.closest(".panel"));
    if (!pair) return;
    for (const plot of pair.plots) {
      const {chart, marker} = plot;
      if (!marker) continue;
      const ticks = chart.querySelectorAll(".label-y"), grid = chart.querySelectorAll(".grid");
      const surface = window.YamaChartLayout.surface(chart);
      if (ticks.length < 2 || surface === chart) continue;
      const matrix = surface.transform.baseVal.getItem(0).matrix;
      const low = Number(ticks[0].dataset.value), high = Number(ticks[1].dataset.value);
      const y = grid[0].y1.baseVal.value;
      const scale = (grid[1].y1.baseVal.value - y) / (high - low);
      plot.markerX = x => matrix.a * x + matrix.e;
      plot.markerY = value => matrix.d * (y + (value - low) * scale) + matrix.f;
      surface.after(marker);
    }
  }

  function frameAt(plot, x, offset) {
    const {dense, frames} = plot;
    const at = dense ? offset : x;
    let low = 0, high = frames.length;
    while (low < high) {
      const mid = (low + high) >>> 1;
      if (frames[mid].left <= at) low = mid + 1;
      else high = mid;
    }
    const frame = frames[low - 1];
    if (frame && (at < frame.right || at === frame.right && at === (dense ? plot.span : plot.right))) return frame;
  }

  // The reader writes base-10 values in the common display unit. Align the
  // decimals before summing or subtracting so 0.3 - 0.2 reads as +0.1.
  function sum(values, subtract = false) {
    if (!values.length || values.includes(undefined)) return;
    const parts = values.map(value => value.split("."));
    const digits = Math.max(...parts.map(([, fraction = ""]) => fraction.length));
    let result = 0n;
    for (const [i, [whole, fraction = ""]] of parts.entries()) {
      const value = BigInt(whole + fraction.padEnd(digits, "0"));
      result += subtract && i ? -value : value;
    }
    if (!result) return "0";
    const sign = result < 0n ? "-" : subtract ? "+" : "";
    const text = String(result < 0n ? -result : result).padStart(digits + 1, "0");
    return sign + (digits ? (text.slice(0, -digits) + "." + text.slice(-digits)).replace(/\.?0+$/, "") : text);
  }

  function number(hit) {
    if (hit?.hasAttribute("data-value")) return hit.dataset.preciseValue ?? hit.dataset.value;
  }

  function display(value) {
    if (value === undefined) return "—";
    const text = value.includes(".") ? value.replace(/\.?0+$/, "") : value;
    if (text.length <= 12 || !text.includes(".")) return text;
    return (text.startsWith("+") ? "+" : "") + Number(Number(text).toPrecision(6));
  }

  function elapsedLabel(offset) {
    const seconds = Math.round(Number(offset) / 1e9);
    if (seconds < 60) return "+" + seconds + " s";
    return "+" + Math.floor(seconds / 60) + " min" + (seconds % 60 ? " " + seconds % 60 + " s" : "");
  }

  function compatible([a, b], [first, second]) {
    if (!first || !second || a.unit !== b.unit || a.dense !== b.dense || a.aggregation !== b.aggregation) return false;
    if (a.dense && (first.left !== second.left || first.right !== second.right)) return false;
    return true;
  }

  function update(pair, frames, offset) {
    const {plots, rows, clocks, elapsed} = pair;
    const active = offset !== undefined;
    const label = active ? elapsedLabel(offset) : "Elapsed";
    if (elapsed.textContent !== label) elapsed.textContent = label;
    const values = frames.map((frame, index) => {
      const plot = plots[index];
      const instant = active ? frame?.stamp ?? timestamp(plot.start + offset) : "";
      const stamp = instant && localStamp(instant);
      const description = stamp && stamp.label + (frame?.intervalEnd ? " – " + localStamp(frame.intervalEnd).label : "");
      for (const clock of [plot.clock, clocks[index]]) {
        const text = stamp && stamp.clock.slice(0, 8);
        if (clock.textContent !== text) clock.textContent = text;
        clock.dateTime = instant;
        clock.title = description;
      }
      const samples = frame ? Array.from(frame.samples.values(), number) : [];
      const value = pair.total ? sum(samples) : samples.length === 1 ? samples[0] : undefined;
      const coverage = frame?.partial ? "partial " : "";
      plot.value.textContent = coverage + (value === undefined ? "" : display(value) + (plot.unit ? " " + plot.unit : ""));
      if (plot.marker && plot.markerY) {
        plot.marker.setAttribute("visibility", value === undefined ? "hidden" : "visible");
        if (value !== undefined) plot.marker.setAttribute("cy", plot.markerY(Number(value)));
      }
      return value;
    });
    const matched = compatible(plots, frames);
    for (const [key, cells] of rows) {
      const hits = frames.map(frame => frame?.samples.get(key));
      const readings = key === undefined ? values : hits.map(number);
      const partial = key === undefined ? frames.some(frame => frame?.partial) : hits.some(hit => hit?.dataset.partial);
      const delta = matched && !partial ? sum(readings, true) : undefined;
      for (const [i, cell] of cells.entries()) {
        const value = i === 2 ? delta : readings[i];
        const hit = hits[i];
        const text = display(value);
        if (cell.textContent !== text) cell.textContent = text;
        const detail = hit ? aggregationLabel(hit) + value +
          (hit.dataset.smoothed ? " (" + hit.dataset.smoothed + " smoothed)" : "") : value;
        const start = hit?.dataset.observedStart;
        const period = start ? localStamp(start).label + " – " + clocks[i].title : clocks[i]?.title;
        cell.title = value === undefined ? "No comparable reading" :
          cell.dataset.label + " · " + detail + (plots[0].unit ? " " + plots[0].unit : "") + (period ? " · " + period : "");
      }
    }
  }

  let inspecting = false;
  function move(chart, {x, y}, hit, positionHorizontalGuide) {
    const {plotLeft, plotRight, plotTop, plotBottom, from} = chart.dataset;
    const fraction = (x - plotLeft) / (plotRight - plotLeft);
    const height = (y - plotTop) / (plotBottom - plotTop);
    const offset = epochNanos(zoomTime(chart, x)) - epochNanos(from);
    const expanded = dashboard.querySelector(".report-expanded");
    inspecting = true;
    for (const [panel, pair] of pairs) {
      if (!displayed(panel) || expanded && expanded !== panel) continue;
      const frames = pair.plots.map(plot => {
        const at = plot.left + fraction * (plot.right - plot.left);
        plot.vertical.setAttribute("visibility", "visible");
        plot.vertical.setAttribute("x1", at);
        plot.vertical.setAttribute("x2", at);
        positionHorizontalGuide(plot, plot.top + height * (plot.bottom - plot.top));
        if (plot.markerX) plot.marker.setAttribute("cx", plot.markerX(at));
        const frame = frameAt(plot, at, offset);
        // A line may have multiple original readings at one timestamp.
        if (frame && plot.chart === chart && hit?.hasAttribute("data-value") && frame.samples.get(hit.dataset.series) !== hit &&
            (hit.dataset.intervalStart ?? hit.dataset.time) === frame.stamp) {
          return {...frame, samples: new Map(frame.samples).set(hit.dataset.series, hit)};
        }
        return frame;
      });
      update(pair, frames, offset);
    }
  }

  function clear() {
    if (!inspecting) return;
    inspecting = false;
    for (const pair of pairs.values()) {
      for (const plot of pair.plots) {
        plot.vertical.setAttribute("visibility", "hidden");
        plot.horizontal?.setAttribute("visibility", "hidden");
      }
      update(pair, [undefined, undefined]);
    }
  }

  function render(panel, body, [a, b], period) {
    body.replaceChildren(section("A", period, a), section("B", period.compare, b));
    combineDiagnostics(body);
    if (!panel.hasAttribute("data-table")) {
      sharedLegend(panel, body, Array.from(body.querySelectorAll("[data-period]"), indexPlot));
    }
  }

  return {render, move, clear, layout};
};
