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
