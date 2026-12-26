// Keep view changes in memory. The reader independently checks each interval
// against the saved period before it can return a panel or history page.
window.YamaReport = function (saved, {dashboard, setupPeriod, categoryName, epochNanos, readingTime,
  rememberPanelFocus, restorePanelView, updateChartReport, displayed, clear}) {
  const panels = dashboard.querySelectorAll(".panel[data-panel]");
  const editor = setupPeriod("selection", (from, to) => select({from: from.timestamp, to: to.timestamp}));
  const reset = document.getElementById("dashboard-reset");
  const report = {query: saved.query, draw, select, reset: () => select(saved)};
  let selection = saved;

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
    const body = panel.querySelector(".panel-body");
    const html = window.yamaReportPanel(panel.dataset.panel, selection.from, selection.to, report.query);
    clear(panel);
    rememberPanelFocus(body);
    if (html) {
      // Only the escaped Go template can supply markup, just as in a live panel swap.
      body.innerHTML = html;
    } else {
      body.textContent = "Could not read this panel from the report.";
    }
    updateChartReport(body, {report: body.querySelector("template.chart-report")});
    restorePanelView(body);
  }

  function select(period) {
    const start = epochNanos(period.from), end = epochNanos(period.to);
    if (start < epochNanos(saved.from)) {
      return editor.invalidate(editor.start.input, "Start must be within the saved period.");
    }
    if (end > epochNanos(saved.to)) {
      return editor.invalidate(editor.end.input, "End must be within the saved period.");
    }
    selection = period;
    stampRange("report-", period);
    editor.populate(period);
    reset.hidden = start === epochNanos(saved.from) && end === epochNanos(saved.to);
    for (const panel of panels) {
      const local = panel.querySelector(".zoom-reset");
      if (local) local.hidden = reset.hidden;
      if (displayed(panel)) draw(panel);
    }
  }

  function expand(panel) {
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
  editor.populate(saved);
  editor.form.hidden = false;
  return report;
};

(async () => {
  async function unpack(id) {
    const element = document.getElementById(id);
    const encoded = element.textContent;
    element.remove();
    let compressed;
    if (Uint8Array.fromBase64) {
      compressed = Uint8Array.fromBase64(encoded);
    } else {
      const raw = atob(encoded);
      compressed = new Uint8Array(raw.length);
      for (let i = 0; i < raw.length; i++) compressed[i] = raw.charCodeAt(i);
    }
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
