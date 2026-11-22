// The server defines each sample's hit area, snapped position and reading.
// Only the pointer location survives a swap. Re-hit-test the new surface
// synchronously so the crosshair is ready for the same paint as the chart.
(() => {
  let pointer;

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
    if (pointer) inspect(document.elementFromPoint(pointer.x, pointer.y));
  }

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
    if (select.value !== "inherit") url.searchParams.set(prefix + "range", select.value);
    history.pushState(null, "", url);
    const panels = panel ? [panel] : document.querySelectorAll(".panel");
    for (const target of panels) {
      if (!panel && target.querySelector(".panel-range").value !== "inherit") continue;
      const body = target.querySelector(".panel-body");
      htmx.trigger(body, "htmx:abort");
      htmx.trigger(body, "rangeChanged");
    }
  });
  window.addEventListener("popstate", () => location.reload());
  for (const panel of document.querySelectorAll(".panel")) {
    panel.addEventListener("pointermove", event => {
      if (event.pointerType === "touch") return;
      pointer = {panel, x: event.clientX, y: event.clientY};
      inspect(event.target);
    });
    panel.addEventListener("pointerleave", () => {
      clear(panel);
      if (pointer?.panel === panel) pointer = undefined;
    });
  }
  document.addEventListener("htmx:afterSwap", event => {
    localizeCharts(event.detail.target);
    if (pointer?.panel.contains(event.detail.target)) restore();
  });
  window.addEventListener("resize", restore);
  document.addEventListener("scroll", restore, {capture: true, passive: true});
})();
