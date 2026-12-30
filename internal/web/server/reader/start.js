// Keep view changes in memory. The reader independently checks each interval
// against the saved period before it can return a panel or history page.
window.YamaReport = function (saved, {dashboard, setupPeriod, categoryName, epochNanos, readingTime,
  rememberPanelFocus, restorePanelView, updateChartReport, formatLegend, displayed, clear,
  interruptComparison, zoomTime, aggregationLabel}) {
  const panels = dashboard.querySelectorAll(".panel[data-panel]");
  const editor = setupPeriod("selection", (from, to) => select({from: from.timestamp, to: to.timestamp}));
  const reset = document.getElementById("dashboard-reset");
  const comparison = saved.compare && window.YamaComparison({dashboard, localStamp, epochNanos, formatLegend,
    displayed, zoomTime, aggregationLabel});
  const report = {query: saved.query, comparison, draw, select, reset: () => select(saved)};
  const shift = saved.compare && epochNanos(saved.compare.from) - epochNanos(saved.from);
  let selection = saved;
  const pending = new Set();

  function shifted({from, to}, delta) {
    return {from: window.YamaPlot.timestamp(epochNanos(from) + delta),
      to: window.YamaPlot.timestamp(epochNanos(to) + delta)};
  }

  function localStamp(timestamp) {
    const label = readingTime(timestamp);
    const [day, clock, offset] = label.split(" ");
    return {timestamp, label, day, clock, offset};
  }

  function stamp(id, local, {showDay = true, showFraction, showOffset} = {}) {
    const time = document.getElementById(id);
    time.dateTime = time.title = local.timestamp;
    time.setAttribute("aria-label", local.label);
    time.textContent = (showDay ? local.day + " " : "") +
      (showFraction ? local.clock : local.clock.slice(0, 8)) + (showOffset ? " " + local.offset : "");
  }

  function stampRange(prefix, {from, to}) {
    const start = localStamp(from), end = localStamp(to);
    const details = {
      showOffset: start.offset !== end.offset,
      showFraction: epochNanos(to) - epochNanos(from) < 1000000000n,
    };
    stamp(prefix + "from", start, details);
    stamp(prefix + "to", end, {...details, showDay: start.day !== end.day});
  }

  function draw(panel) {
    interruptComparison();
    const body = panel.querySelector(".panel-body");
    clear(panel);
    rememberPanelFocus(body);
    // Yield between panels on larger dashboards. Only the identity is
    // queued so a pending draw always uses the latest query and bounds.
    if (panels.length > 8) {
      if (!pending.size) setTimeout(drawNext, 0);
      pending.add(panel);
      body.textContent = "Reading report…";
      updateChartReport(body, {loading: true});
      return;
    }
    render(panel, body);
  }

  function drawNext() {
    const panel = pending.values().next().value;
    pending.delete(panel);
    if (displayed(panel)) render(panel, panel.querySelector(".panel-body"));
    if (pending.size) setTimeout(drawNext, 0);
  }

  function render(panel, body) {
    const html = window.yamaReportPanel(panel.dataset.panel, selection.from, selection.to, report.query);
    if (html && comparison) {
      comparison.render(panel, body, html, selection);
    } else if (html) {
      // Only the escaped Go template can supply markup, just as in a live panel swap.
      body.innerHTML = html;
    } else {
      body.textContent = "Could not read this panel from the report.";
    }
    updateChartReport(body, {report: body.querySelector("template.chart-report")});
    restorePanelView(body);
  }

  function select(period, chart) {
    if (chart?.closest('[data-period="B"]')) period = shifted(period, -shift);
    const start = epochNanos(period.from), end = epochNanos(period.to);
    if (start < epochNanos(saved.from)) {
      return editor.invalidate(editor.start.input, "Start must be within the saved period.");
    }
    if (end > epochNanos(saved.to)) {
      return editor.invalidate(editor.end.input, "End must be within the saved period.");
    }
    selection = comparison ? {...period, compare: shifted(period, shift)} : period;
    stampRange("report-", period);
    if (comparison) stampRange("report-b-", selection.compare);
    editor.populate(period);
    reset.hidden = start === epochNanos(saved.from) && end === epochNanos(saved.to);
    for (const panel of panels) {
      const local = panel.querySelector(".zoom-reset");
      if (local) local.hidden = reset.hidden;
      if (displayed(panel)) draw(panel);
    }
  }

  function expand(panel) {
    interruptComparison();
    const active = panel.classList.toggle("report-expanded");
    const button = panel.querySelector(".chart-open");
    button.setAttribute("aria-pressed", String(active));
    button.title = active ? "Return to report" : "Expand panel";
    panel.scrollIntoView({block: "nearest"});
  }

  for (const group of dashboard.querySelectorAll("details.category")) {
    group.open = saved.open.includes(categoryName(group));
  }
  for (const panel of panels) {
    panel.toggleAttribute("data-legend-open", saved.legends.includes(panel.dataset.panel));
    panel.querySelector(".chart-open").addEventListener("click", () => expand(panel));
  }
  document.addEventListener("keydown", event => {
    if (event.key !== "Escape" || document.querySelector("dialog[open], .panel-description-button[aria-expanded=true]")) return;
    const expanded = dashboard.querySelector(".report-expanded");
    if (expanded) expand(expanded);
  });
  stamp("report-generated", localStamp(saved.generatedAt));
  stampRange("report-saved-", saved);
  stampRange("report-", saved);
  if (comparison) {
    stampRange("report-saved-b-", saved.compare);
    stampRange("report-b-", saved.compare);
  }
  editor.populate(saved);
  editor.form.hidden = false;
  return report;
};

(async () => {
  function bytes(id, release) {
    const element = document.getElementById(id);
    const encoded = element.textContent;
    if (release) element.remove();
    if (Uint8Array.fromBase64) return Uint8Array.fromBase64(encoded);
    const raw = atob(encoded);
    const compressed = new Uint8Array(raw.length);
    for (let i = 0; i < raw.length; i++) compressed[i] = raw.charCodeAt(i);
    return compressed;
  }

  // Keep compressed evidence in its own inert element for subsequent
  // selections. The reader checks its digest before decoding the block.
  window.yamaReportBlock = id => {
    try {
      return bytes("report-block-" + id, false);
    } catch {
      return null;
    }
  };

  async function unpack(id) {
    const compressed = bytes(id, true);
    const stream = new Blob([compressed]).stream().pipeThrough(new DecompressionStream("gzip"));
    return new Uint8Array(await new Response(stream).arrayBuffer());
  }

  try {
    const go = new Go();
    const {instance} = await WebAssembly.instantiate(await unpack("report-wasm"), go.importObject);
    window.yamaReportData = await unpack("report-data");
    // A working Go reader remains suspended between synchronous callbacks.
    await go.run(instance);
  } catch {
    // Browser policy or a damaged file can prevent startup.
  }
  const status = document.getElementById("report-status");
  status.hidden = false;
  status.textContent = "Could not open this report. Try a current browser with JavaScript, WebAssembly and gzip decompression enabled.";
})();
