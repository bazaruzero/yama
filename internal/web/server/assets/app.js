// The server defines each sample's hit area, snapped position and reading.
// Only the pointer location survives a swap. Re-hit-test the new surface
// synchronously so the crosshair is ready for the same paint as the chart.
(() => {
  let pointer;
  let drag;
  const legendFocus = new WeakMap();

  function localDate(timestamp) {
    // RFC3339Nano can exceed Date's millisecond precision. Let the browser
    // resolve the timezone at this second; the tooltip keeps the exact fraction.
    return new Date(timestamp.replace(/\.\d+Z$/, "Z"));
  }

  function twoDigits(value) {
    return String(value).padStart(2, "0");
  }

  function clockTime(date) {
    return twoDigits(date.getHours()) + ":" + twoDigits(date.getMinutes());
  }

  function readingTime(timestamp) {
    const date = localDate(timestamp);
    const offset = -date.getTimezoneOffset();
    const magnitude = Math.abs(offset);
    const zone = offset === 0 ? "UTC" : "UTC" + (offset > 0 ? "+" : "-")
      + twoDigits(Math.floor(magnitude / 60)) + ":" + twoDigits(magnitude % 60);
    const day = [String(date.getFullYear()).padStart(4, "0"),
      twoDigits(date.getMonth() + 1), twoDigits(date.getDate())].join("-");
    const fraction = timestamp.slice(19, -1);
    return day + " " + clockTime(date) + ":" + twoDigits(date.getSeconds()) + fraction + " " + zone;
  }

  function localizeCharts(root) {
    for (const chart of root.querySelectorAll("svg.chart")) {
      for (const tick of chart.querySelectorAll(".label-x[data-time]")) {
        const date = localDate(tick.dataset.time);
        const day = tick.dataset.timeFormat === "date-time"
          ? twoDigits(date.getMonth() + 1) + "-" + twoDigits(date.getDate()) + " " : "";
        tick.textContent = day + clockTime(date);
      }
      const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
      if (zone !== "UTC") {
        chart.setAttribute("aria-label", "Metric chart, " + zone + " time axis. Sample descriptions in UTC.");
      }
    }
  }

  function clear(panel) {
    panel.querySelector(".chart-tooltip").hidden = true;
    panel.querySelector(".crosshair")?.setAttribute("visibility", "hidden");
  }

  function inspect(target) {
    const {panel, x, y} = pointer;
    const hit = target?.closest("rect.hit");
    if (!hit || !panel.contains(hit)) {
      clear(panel);
      return;
    }
    const {series, time, value, x: sampleX} = hit.dataset;
    const line = hit.ownerSVGElement.querySelector(".crosshair");
    line.setAttribute("x1", sampleX);
    line.setAttribute("x2", sampleX);
    line.setAttribute("visibility", "visible");

    const tip = panel.querySelector(".chart-tooltip");
    const stamp = tip.querySelector("time");
    if (stamp.dateTime !== time) {
      stamp.dateTime = time;
      stamp.textContent = readingTime(time);
    }
    tip.querySelector(".reading").textContent = series + " · " + value;
    tip.hidden = false;
    const gap = 12;
    const left = x + gap + tip.offsetWidth <= document.documentElement.clientWidth
      ? x + gap : x - gap - tip.offsetWidth;
    const top = y + gap + tip.offsetHeight <= document.documentElement.clientHeight
      ? y + gap : y - gap - tip.offsetHeight;
    tip.style.left = Math.max(0, left) + "px";
    tip.style.top = Math.max(0, top) + "px";
  }

  function restore() {
    if (pointer && !drag) inspect(document.elementFromPoint(pointer.x, pointer.y));
  }

  // Date supplies calendar conversion; keep sub-millisecond precision for
  // the bounds that go back to the agent, including instants before 1970.
  function epochNanos(text) {
    const match = /^(\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d)(?:\.(\d{1,9}))?(Z|[+-](?:[01]\d|2[0-3]):[0-5]\d)$/.exec(text);
    if (!match) return null;
    const civil = new Date(match[1] + "Z");
    if (!Number.isFinite(civil.getTime()) || !civil.toISOString().startsWith(match[1])) return null;
    const ms = Date.parse(match[1] + match[3]);
    return BigInt(ms) * 1000000n + BigInt((match[2] || "").padEnd(9, "0"));
  }

  function zoomTime(chart, x) {
    const {from, to, plotLeft, plotRight} = chart.dataset;
    const start = epochNanos(from);
    const end = epochNanos(to);
    if (start === null || end === null || end <= start) return null;
    const scale = 2n ** 52n;
    const ratio = (x - Number(plotLeft)) / (Number(plotRight) - Number(plotLeft));
    const fraction = BigInt(Math.round(ratio * Number(scale)));
    const instant = start + ((end - start) * fraction + scale / 2n) / scale;
    const nanos = ((instant % 1000000000n) + 1000000000n) % 1000000000n;
    const seconds = new Date(Number((instant - nanos) / 1000000n)).toISOString().slice(0, 19);
    const digits = String(nanos).padStart(9, "0").replace(/0+$/, "");
    return seconds + (digits ? "." + digits : "") + "Z";
  }

  function plotPosition(chart, event) {
    const matrix = chart.getScreenCTM();
    if (!matrix) return null;
    const point = new DOMPoint(event.clientX, event.clientY).matrixTransform(matrix.inverse());
    const {plotLeft, plotRight, plotTop, plotBottom} = chart.dataset;
    return point.x >= Number(plotLeft) && point.x <= Number(plotRight)
      && point.y >= Number(plotTop) && point.y <= Number(plotBottom) ? point.x : null;
  }

  function redrawPanel(panel) {
    const body = panel.querySelector(".panel-body");
    htmx.trigger(body, "htmx:abort");
    htmx.trigger(body, "rangeChanged");
  }

  function toggleSeries(event, button) {
    const panel = button.closest(".panel");
    const legend = button.closest(".legend");
    const key = "p." + panel.dataset.panel + ".series";
    const url = new URL(location.href);
    const requested = url.searchParams.getAll(key);
    if (button.hasAttribute("data-series-all") && !requested.length) return;

    const names = Array.from(legend.querySelectorAll("button[data-series]"), chip => chip.dataset.series);
    // Read selection from the current URL: several clicks can arrive before
    // the first server-rendered replacement. The DOM supplies identities only.
    let visible = new Set(requested);
    if (!visible.size || visible.size !== requested.length || requested.some(name => !names.includes(name))) {
      visible = new Set(names);
    }
    const name = button.dataset.series;
    if (button.hasAttribute("data-series-all")) {
      visible.clear();
    } else if (event.ctrlKey || event.metaKey) {
      if (visible.has(name)) visible.delete(name);
      else visible.add(name);
    } else if (visible.size === 1 && visible.has(name)) {
      visible.clear();
    } else {
      visible = new Set([name]);
    }
    url.searchParams.delete(key);
    if (visible.size < names.length) {
      for (const member of names) {
        if (visible.has(member)) url.searchParams.append(key, member);
      }
    }
    history.pushState(null, "", url);
    redrawPanel(panel);
  }

  function setPanelPicker(panel, value) {
    const select = panel.querySelector(".panel-range");
    const fixed = select.querySelector('[value="fixed"]');
    if (value === "fixed" && !fixed) {
      const option = new Option("Fixed period", "fixed");
      option.disabled = true;
      select.add(option);
    } else if (value !== "fixed") {
      fixed?.remove();
    }
    select.value = value;
    panel.querySelector(".zoom-reset").hidden = value !== "fixed";
  }

  function applyZoom(panel, chart, from, to) {
    const url = new URL(location.href);
    const prefix = "p." + panel.dataset.panel + ".";
    const previous = panel.querySelector(".panel-range").value;
    if (previous !== "fixed" || !url.searchParams.has(prefix + "zoomBack")) {
      const backup = new URLSearchParams();
      if (previous === "fixed") {
        backup.set("from", chart.dataset.from);
        backup.set("to", chart.dataset.to);
      } else if (previous !== "inherit") {
        backup.set("range", previous);
      }
      url.searchParams.set(prefix + "zoomBack", backup.toString());
    }
    url.searchParams.delete(prefix + "range");
    url.searchParams.set(prefix + "from", from);
    url.searchParams.set(prefix + "to", to);
    history.pushState(null, "", url);
    setPanelPicker(panel, "fixed");
    redrawPanel(panel);
  }

  function resetZoom(panel) {
    const url = new URL(location.href);
    const prefix = "p." + panel.dataset.panel + ".";
    const backups = url.searchParams.getAll(prefix + "zoomBack");
    const backup = new URLSearchParams(backups.length === 1 ? backups[0] : "");
    for (const key of ["range", "from", "to", "zoomBack"]) url.searchParams.delete(prefix + key);
    let value = "inherit";
    const preset = backup.get("range");
    const options = panel.querySelector(".panel-range").options;
    if (backup.size === 1 && preset !== "inherit" && preset !== "fixed"
        && Array.from(options).some(option => option.value === preset)) {
      value = preset;
      url.searchParams.set(prefix + "range", preset);
    } else if (backup.size === 2 && backup.has("from") && backup.has("to")) {
      const from = epochNanos(backup.get("from"));
      const to = epochNanos(backup.get("to"));
      if (from !== null && to !== null && to > from && to - from <= (1n << 63n) - 1n) {
        value = "fixed";
        url.searchParams.set(prefix + "from", backup.get("from"));
        url.searchParams.set(prefix + "to", backup.get("to"));
      }
    }
    history.pushState(null, "", url);
    setPanelPicker(panel, value);
    redrawPanel(panel);
  }

  function cancelDrag(resumeRequest = true) {
    if (!drag) return;
    const {chart, id, selection, body, interruptedRequest} = drag;
    drag = null;
    selection.remove();
    if (chart.hasPointerCapture(id)) chart.releasePointerCapture(id);
    restore();
    // A cancelled gesture must still finish any range change it interrupted,
    // including when the dashboard is paused and there will be no later poll.
    if (resumeRequest && interruptedRequest) htmx.trigger(body, "rangeChanged");
  }

  document.addEventListener("pointerdown", event => {
    if (event.button !== 0 || event.pointerType !== "mouse" || drag) return;
    const chart = event.target.closest(".panel[data-panel] svg.chart");
    if (!chart) return;
    const x = plotPosition(chart, event);
    if (x === null) return;
    const panel = chart.closest(".panel");
    const body = panel.querySelector(".panel-body");
    const selection = document.createElementNS(chart.namespaceURI, "rect");
    selection.setAttribute("class", "zoom-selection");
    selection.setAttribute("aria-hidden", "true");
    selection.setAttribute("y", chart.dataset.plotTop);
    selection.setAttribute("height", Number(chart.dataset.plotBottom) - Number(chart.dataset.plotTop));
    selection.setAttribute("width", 0);
    drag = {chart, panel, body, selection, x, clientX: event.clientX, id: event.pointerId,
      interruptedRequest: body.classList.contains("htmx-request")};
    pointer = {panel, x: event.clientX, y: event.clientY};
    htmx.trigger(body, "htmx:abort");
    clear(panel);
    chart.appendChild(selection);
    chart.setPointerCapture(event.pointerId);
    event.preventDefault();
  });
  document.addEventListener("pointermove", event => {
    if (drag?.id !== event.pointerId) return;
    pointer = {panel: drag.panel, x: event.clientX, y: event.clientY};
    const x = plotPosition(drag.chart, event);
    drag.selection.setAttribute("x", x === null ? drag.x : Math.min(x, drag.x));
    drag.selection.setAttribute("width", x === null ? 0 : Math.abs(x - drag.x));
  });
  document.addEventListener("pointerup", event => {
    if (drag?.id !== event.pointerId) return;
    const {chart, panel, x, clientX} = drag;
    pointer = {panel, x: event.clientX, y: event.clientY};
    const end = plotPosition(chart, event);
    if (end === null || Math.abs(event.clientX - clientX) < 8) {
      cancelDrag();
      return;
    }
    const from = zoomTime(chart, Math.min(x, end));
    const to = zoomTime(chart, Math.max(x, end));
    if (!from || !to || from === to) {
      cancelDrag();
      return;
    }
    cancelDrag(false);
    applyZoom(panel, chart, from, to);
  });
  for (const type of ["pointercancel", "lostpointercapture"]) {
    document.addEventListener(type, event => {
      if (drag?.id === event.pointerId) cancelDrag();
    });
  }
  document.addEventListener("keydown", event => {
    if (event.key === "Escape") cancelDrag();
  });
  window.addEventListener("blur", () => {
    pointer = undefined;
    cancelDrag();
  });
  document.addEventListener("htmx:beforeSwap", event => {
    const body = event.detail.target;
    if (drag?.body === body) event.detail.shouldSwap = false;
    const active = document.activeElement;
    if (event.detail.shouldSwap && body.matches(".panel-body") && body.contains(active)
        && active.matches(".legend button")) {
      legendFocus.set(body, active.dataset.series ?? null);
    }
  });
  document.addEventListener("click", event => {
    const reset = event.target.closest(".zoom-reset");
    if (reset) resetZoom(reset.closest(".panel"));
    const chip = event.target.closest(".legend button[data-series], .legend button[data-series-all]");
    if (chip) toggleSeries(event, chip);
  });

  function setupRefresh() {
    const dashboard = document.getElementById("dashboard");
    if (!dashboard) return;
    const select = document.getElementById("refresh-cadence");
    const form = document.getElementById("custom-refresh");
    const input = document.getElementById("custom-cadence");
    const feedback = document.getElementById("refresh-feedback");
    const status = document.getElementById("last-updated");
    const stamp = status.querySelector("time");
    const bodies = Array.from(dashboard.querySelectorAll(".panel-body"));
    const defaultValue = dashboard.dataset.defaultRefresh;
    const defaultSeconds = Number(dashboard.dataset.defaultSeconds);
    const presetSeconds = {off: 0, "5s": 5, "10s": 10, "30s": 30, "1m": 60, "5m": 300};
    let seconds = Number(dashboard.dataset.refreshSeconds);
    let timer;

    function ensureChoice(value) {
      if (!Array.from(select.options).some(option => option.value === value)) {
        select.add(new Option(value, value), select.lastElementChild);
      }
    }
    ensureChoice(defaultValue);

    function refresh(automatic) {
      for (const target of [...bodies, document.getElementById("banner")]) {
        if (target === drag?.body) continue;
        // A slow request covers this tick. Keep manual and range events available.
        if (automatic && target.classList.contains("htmx-request")) continue;
        htmx.trigger(target, "refreshTick");
      }
    }

    function recordSuccess(body) {
      const time = body.firstElementChild?.dataset.updatedAt;
      if (time) body.dataset.lastSuccess = time;
    }
    function updateStatus() {
      // The oldest successful panel gives a conservative dashboard freshness.
      // A failed response leaves that panel's previous success in place.
      let earliest;
      for (const body of bodies) {
        const time = body.dataset.lastSuccess;
        if (!time) return;
        if (!earliest || Date.parse(time) < Date.parse(earliest)) earliest = time;
      }
      if (!earliest) {
        stamp.textContent = "No panels";
        return;
      }
      stamp.dateTime = earliest;
      stamp.textContent = readingTime(earliest).replace(/\.\d+ UTC/, " UTC");
    }
    bodies.forEach(recordSuccess);
    updateStatus();
    document.addEventListener("htmx:afterSwap", event => {
      const body = event.detail.target;
      if (body.matches(".panel-body")) {
        recordSuccess(body);
        updateStatus();
      }
    });

    // Schedule one network tick; paused dashboards have no polling timer.
    function step() {
      refresh(true);
      timer = setTimeout(step, seconds * 1000);
    }
    function resetTimer() {
      clearTimeout(timer);
      if (seconds > 0) timer = setTimeout(step, seconds * 1000);
    }

    function applyCadence(value, interval, useDefault = false) {
      const url = new URL(location.href);
      if (useDefault) url.searchParams.delete("refresh");
      else url.searchParams.set("refresh", value);
      history.replaceState(history.state, "", url);
      ensureChoice(value);
      select.value = value;
      form.hidden = true;
      seconds = interval;
      resetTimer();
    }
    function customSeconds(value) {
      if (!/^[1-9][0-9]*[mh]$/.test(value)) return 0;
      const interval = Number(value.slice(0, -1)) * (value.endsWith("h") ? 3600 : 60);
      return interval <= 86400 ? interval : 0;
    }

    select.addEventListener("change", () => {
      feedback.textContent = "";
      if (select.value === "custom") {
        form.hidden = false;
        input.focus();
      } else if (select.value in presetSeconds) {
        applyCadence(select.value, presetSeconds[select.value]);
      } else {
        const interval = customSeconds(select.value);
        applyCadence(select.value, interval || defaultSeconds, !interval);
      }
    });
    form.addEventListener("submit", event => {
      event.preventDefault();
      const value = input.value.trim();
      const interval = customSeconds(value);
      if (interval) {
        applyCadence(value, interval);
        feedback.textContent = "";
      } else {
        applyCadence(defaultValue, defaultSeconds, true);
        feedback.textContent = "Use whole minutes or hours from 1m to 24h. Using " + defaultValue + ".";
      }
      select.focus();
    });
    document.getElementById("refresh-now").addEventListener("click", () => refresh(false));
    resetTimer();
  }

  setupRefresh();
  localizeCharts(document);
  // Polls and immediate redraws read the same URL, including after a panel
  // switches from a fixed period back to an inherited rolling range.
  document.addEventListener("htmx:configRequest", event => {
    if (event.detail.elt.matches(".panel-body")) {
      const endpoint = new URL(event.detail.path, location.href);
      event.detail.path = endpoint.pathname + location.search;
    }
  });
  document.addEventListener("change", event => {
    const select = event.target;
    if (!select.matches("#dashboard-range, .panel-range")) return;
    const panel = select.closest(".panel");
    const prefix = panel ? "p." + panel.dataset.panel + "." : "";
    const url = new URL(location.href);
    for (const key of ["range", "from", "to"]) url.searchParams.delete(prefix + key);
    if (panel) {
      url.searchParams.delete(prefix + "zoomBack");
      setPanelPicker(panel, select.value);
    }
    if (select.value !== "inherit") url.searchParams.set(prefix + "range", select.value);
    history.pushState(null, "", url);
    const panels = panel ? [panel] : document.querySelectorAll(".panel");
    for (const target of panels) {
      if (!panel && target.querySelector(".panel-range").value !== "inherit") continue;
      if (target === drag?.panel) cancelDrag(false);
      redrawPanel(target);
    }
  });
  window.addEventListener("popstate", () => location.reload());
  for (const panel of document.querySelectorAll(".panel")) {
    panel.addEventListener("pointermove", event => {
      if (event.pointerType === "touch" || drag) return;
      pointer = {panel, x: event.clientX, y: event.clientY};
      inspect(event.target);
    });
    panel.addEventListener("pointerleave", () => {
      clear(panel);
      if (pointer?.panel === panel) pointer = undefined;
    });
  }
  document.addEventListener("htmx:afterSwap", event => {
    const body = event.detail.target;
    localizeCharts(body);
    if (pointer?.panel.contains(body)) restore();
    if (legendFocus.has(body)) {
      const member = legendFocus.get(body);
      legendFocus.delete(body);
      if (document.activeElement === document.body) {
        const buttons = body.querySelectorAll(".legend button");
        const replacement = Array.from(buttons).find(button => (button.dataset.series ?? null) === member);
        replacement?.focus({preventScroll: true});
      }
    }
  });
  window.addEventListener("resize", restore);
  document.addEventListener("scroll", restore, {capture: true, passive: true});
})();
