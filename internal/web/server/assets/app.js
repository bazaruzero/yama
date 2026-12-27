// Re-hit-test the new plot after a swap so inspection follows its geometry.
(() => {
  let pointer;
  let touch;
  let focusedThreshold;
  let tooltipPanel;
  let drag;
  let inspection;
  const panelFocus = new WeakMap();
  const showAllFocus = Symbol();
  const legendFocus = Symbol();
  const thresholdSelector = ".threshold-lines > .threshold-line";
  const thresholdTolerance = 4;
  const zoomSnapshots = new WeakMap();
  // A pending selection can leave the previous plot available for inspection.
  // Reuse requires a matching local or network redraw.
  const stalePanels = new WeakSet();
  const dynamicShareWarning = new WeakSet();
  const chartLayout = window.YamaChartLayout;
  const dashboard = document.getElementById("dashboard");
  const offline = dashboard?.hasAttribute("data-report");
  const paired = dashboard?.hasAttribute("data-compare");
  let report;
  const bodies = dashboard?.querySelectorAll(".panel-body") || [];
  const dashboardReset = document.getElementById("dashboard-reset");
  let dashboardZoom = dashboard?.dataset.zoomFrom ?
    {from: dashboard.dataset.zoomFrom, to: dashboard.dataset.zoomTo} : null;
  const dashboardPath = (dashboard?.dataset.prefix || "") + "/";
  const chartPath = dashboardPath + "chart";
  const dashboardLink = document.getElementById("dashboard-link");
  const sourceId = dashboard?.dataset.sourceId || "";
  const hostNotice = document.getElementById("host-notice");
  const hostRequests = new WeakMap();
  let hostGeneration = 0;
  const tables = document.querySelector(".panel[data-table]") ?
    window.YamaTable({dashboard, sourceId, readingTime, sourceConflict, transitionHost, offline}) : null;
  let suspended = dashboard?.dataset.sourceBlocked === "true";
  let stopRefresh = () => {};

  function sourceFields(fields, id, notice = false) {
    const kept = fields.filter(field => !["source", "source-changed"].includes(queryFieldName(field)));
    if (id) kept.push("source=" + id);
    if (notice) kept.push("source-changed=1");
    return kept;
  }

  function suspendDocument() {
    if (suspended) return;
    suspended = true;
    stopRefresh();
    tables?.dismiss();
    pointer = undefined;
    touch = undefined;
    focusedThreshold = undefined;
    cancelDrag(false);
    clear();
    for (const body of document.querySelectorAll(".panel-body")) discardSelection(body);
    for (const tooltip of document.querySelectorAll(".chart-tooltip")) tooltip.hidden = true;
    for (const link of document.querySelectorAll(".chart-open, #dashboard-link")) link.hidden = true;
    document.getElementById("metrics-source").textContent = "Unavailable";
    document.getElementById("connection-source").textContent = "Unavailable";
    document.getElementById("connection-details").hidePopover?.();
    showUpdate(null, "Awaiting data");
    for (const target of document.querySelectorAll(".panel-body, #banner")) htmx.trigger(target, "htmx:abort");
  }

  function transitionSource() {
    if (suspended) return;
    suspendDocument();
    const url = new URL(location.href);
    if (dashboard.dataset.followSource === "true") {
      const fields = sourceFields(viewQueryFields(), "", Boolean(sourceId));
      url.search = fields.length ? "?" + fields.join("&") : "";
    }
    location.replace(url.href);
  }

  function sourceConflict(status, id) {
    if (status === 409 && /^[0-9a-f]{64}$/.test(id || "") && id !== sourceId) transitionSource();
  }

  function hostMessage() {
    if (dashboard.dataset.hostBlocked) return "The selected OS host does not match the current host.";
    const state = dashboard.dataset.hostState;
    return state && state !== "enabled" ? "OS metrics " + state + "." : "";
  }

  function hostFields(fields, id) {
    const kept = fields.filter(field => queryFieldName(field) !== "host_id");
    if (id) kept.push("host_id=" + id);
    return kept;
  }

  // The address bar records the current selection for sharing. Only a host
  // selector present on entry pins this live document to that selection.
  function transitionHost(state, id, conflict = false, retried = false) {
    if (!hostNotice || suspended || !["enabled", "disabled", "unsupported", "unavailable"].includes(state)) return;
    if (state === "enabled" ? !/^[0-9a-f]{64}$/.test(id) : id) return;
    const data = dashboard.dataset;
    const follow = data.followHost === "true";
    const blocked = !follow && (data.hostId === "invalid" || (state === "enabled" && id !== data.hostId));
    if (!conflict && state === data.hostState && blocked === Boolean(data.hostBlocked) &&
        (!follow || id === data.hostId)) return;
    hostGeneration++;
    tables?.dismissOS();
    for (const body of dashboard.querySelectorAll("[data-os] .panel-body")) {
      closePanel(body);
      discardSelection(body);
      const tip = body.closest(".panel").querySelector(".chart-tooltip");
      if (tip) {
        tip.querySelector(".reading").replaceChildren();
        tip.querySelector("time").replaceChildren();
      }
    }
    updateStatus();
    data.hostState = state;
    if (follow) {
      data.hostId = id;
      const url = new URL(location.href);
      url.search = hostFields(viewQueryFields(), id).join("&");
      history.replaceState(history.state, "", url);
    }
    hostNotice.replaceChildren();
    if (blocked) {
      data.hostBlocked = "true";
      const warning = document.createElement("div");
      warning.className = "banner-down";
      const link = document.createElement("a");
      link.textContent = "Use current host";
      warning.append(hostMessage() + " ", link);
      hostNotice.append(warning);
    } else {
      delete data.hostBlocked;
      if (state === "enabled" && follow) {
        const notice = document.createElement("div");
        notice.className = "banner-notice";
        notice.textContent = "OS host changed";
        hostNotice.append(notice);
      }
    }
    updateChartLinks();
    for (const body of dashboard.querySelectorAll("[data-os] .panel-body")) {
      const target = new URL(body.getAttribute("hx-get"), location.href);
      if (data.hostId) target.searchParams.set("host_id", data.hostId);
      else target.searchParams.delete("host_id");
      body.setAttribute("hx-get", target.pathname + target.search);
      if (!displayed(body)) continue;
      // One automatic retry per transition chain, even when consecutive
      // conflicts alternate host IDs. A later user action or poll may retry.
      if (retried) panelMessage(body, false);
      else htmx.trigger(body, "refreshTick", {hostRetry: true});
    }
  }

  // The server stores range durations in a signed 64-bit count of nanoseconds.
  const maxRangeNanoseconds = (1n << 63n) - 1n;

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

  function localCalendarTime(date) {
    const day = [String(date.getFullYear()).padStart(4, "0"),
      twoDigits(date.getMonth() + 1), twoDigits(date.getDate())].join("-");
    return day + "T" + clockTime(date) + ":" + twoDigits(date.getSeconds());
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

  function intervalTime(start, end) {
    return readingTime(start) + " – " + readingTime(end);
  }

  function legendLabel(chip) {
    return chip.querySelector(".legend-name")?.textContent || chip.dataset.series;
  }

  const localizedIntervals = new WeakSet();

  function localizeReports(root) {
    for (const time of root.querySelectorAll(".family-status time")) {
      time.textContent = readingTime(time.dateTime).replace(/\.\d+ UTC/, " UTC");
    }
  }

  // Only an accepted body supplies a report. Keep the trigger, configured
  // context and open popup when the selected data is replaced or discarded.
  function updateChartReport(body, {report, loading} = {}) {
    const panel = body.closest(".panel[data-family]");
    const details = panel?.querySelector(".chart-diagnostics");
    if (!details) return;
    if (report) {
      details.replaceChildren(report.content);
      report.remove();
      localizeReports(details);
    } else {
      details.textContent = loading ? "Awaiting data" : "Data unavailable";
    }
    const button = panel.querySelector(".panel-description-button");
    const severity = report?.dataset.severity || (loading ? "Information" : "Warning");
    button.dataset.severity = severity;
    button.setAttribute("aria-label", severity + " for " + panel.dataset.panel);
    button.closest(".panel-description").dispatchEvent(new Event("detailschange"));
  }

  function localizeCharts(root) {
    for (const chart of root.querySelectorAll("svg.chart, svg.empty-chart")) {
      for (const tick of chart.querySelectorAll(".label-x[data-time]")) {
        const date = localDate(tick.dataset.time);
        const day = tick.dataset.timeFormat === "date-time"
          ? twoDigits(date.getMonth() + 1) + "-" + twoDigits(date.getDate()) + " " : "";
        tick.textContent = day + clockTime(date);
      }
      const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
      if (zone !== "UTC") {
        if (chart.matches(".empty-chart")) {
          chart.setAttribute("aria-label", "Time axis, " + zone);
          continue;
        }
        const intervals = chart.dataset.resolution === "interval";
        const aggregation = chart.dataset.aggregation || "mean";
        const detail = aggregation === "max" ? "maxima" : aggregation === "sum" ? "sums" : "means";
        chart.setAttribute("aria-label", "Metric chart, " + (intervals ? "interval " + detail + ", " : "") + zone +
          " time axis." + (intervals ? "" : " Sample descriptions in UTC."));
        if (intervals && !localizedIntervals.has(chart)) {
          const labels = new Map(Array.from(root.querySelectorAll(".legend-chip[data-series]"),
            chip => [chip.dataset.series, legendLabel(chip)]));
          const descriptions = new Map();
          for (const hit of chart.querySelectorAll("rect.hit[data-interval-start]")) {
            const {series, value, intervalStart, intervalEnd} = hit.dataset;
            if (!descriptions.has(intervalStart)) descriptions.set(intervalStart, intervalTime(intervalStart, intervalEnd));
            hit.setAttribute("aria-label", (labels.get(series) || series) + " " + aggregationLabel(hit) + value + ", " + descriptions.get(intervalStart));
          }
          localizedIntervals.add(chart);
        }
      }
    }
  }

  function hideGuides() {
    inspection?.vertical.setAttribute("visibility", "hidden");
    inspection?.horizontal?.setAttribute("visibility", "hidden");
  }

  function clearInspection() {
    if (!inspection) return;
    hideGuides();
    for (const node of inspection.highlighted) node.removeAttribute("data-inspected");
    inspection = undefined;
  }

  function clear(panel = tooltipPanel) {
    if (!panel) return;
    const tip = panel.querySelector(".chart-tooltip");
    if (!tip) return;
    tip.hidden = true;
    const details = tip.querySelector(".threshold-details");
    if (details) details.hidden = true;
    if (tooltipPanel === panel) tooltipPanel = undefined;
    if (inspection?.panel === panel) clearInspection();
  }

  function interruptComparison() {
    if (!paired) return;
    pointer = touch = undefined;
    report?.comparison.clear();
    clear();
  }

  function inspectionValue(hit, rate, derivedUnit) {
    const {value, smoothed} = hit.dataset;
    let base = value ?? "—";
    if (value !== undefined && rate && !derivedUnit) {
      base = (derivedUnit === undefined ? window.YamaPlot.formatTwoDecimals(Number(value)) : value) + "/s";
    }
    return smoothed === undefined ? base : base + " (" + smoothed + ")";
  }

  function aggregationLabel(hit) {
    const partial = hit.dataset.partial ? "partial " : "";
    if (!hit.dataset.intervalStart) return partial;
    return partial + (hit.ownerSVGElement.dataset.aggregation || "mean") + " ";
  }

  function describeAreaHit(hit, {value, category}, rate, family) {
    const {time, intervalStart, intervalEnd} = hit.dataset;
    const {formatTwoDecimals, reading} = window.YamaPlot;
    const derived = hit.closest("[data-derived-unit]")?.dataset;
    if (derived) {
      const {scaledReading, formatDecimalPlaces} = window.YamaPlot;
      const precision = derived.derivedPrecision;
      let text = precision === undefined ? scaledReading(value) : formatDecimalPlaces(value, Number(precision));
      if (value && Number(text) === 0) text = scaledReading(value);
      hit.dataset.smoothed = text;
    } else if (hit.closest("[data-os]")) hit.dataset.smoothed = window.YamaPlot.scaledReading(value);
    else if (rate) hit.dataset.smoothed = formatTwoDecimals(value) + "/s";
    else if (!family && !intervalStart) hit.dataset.smoothed = reading(value);
    else {
      // Keep fractional family values concise without displaying a small
      // positive layer as a measured zero.
      hit.dataset.smoothed = value && value < 0.01 ? window.YamaAxis.decimal(Number(value.toPrecision(3)))
        : formatTwoDecimals(value).replace(/\.?0+$/, "");
    }
    const pair = inspectionValue(hit, rate, derived?.derivedUnit);
    const period = hit.dataset.observedStart ? hit.dataset.observedStart + " to " + time : time;
    const readingLabel = aggregationLabel(hit) + pair + (derived?.derivedUnit ? " " + derived.derivedUnit : "");
    const description = intervalStart ? readingLabel + ", " + intervalTime(intervalStart, intervalEnd) : period + " " + readingLabel;
    hit.setAttribute("aria-label", (category.label || category.key) + " " + description);
  }

  function showReadings(panel, hit, tip) {
    const chart = hit.ownerSVGElement;
    const {series, time, intervalStart, intervalEnd, x: sampleX} = hit.dataset;
    const vertical = chart.querySelector(".crosshair");
    vertical.setAttribute("x1", sampleX);
    vertical.setAttribute("x2", sampleX);

    const stamp = tip.querySelector("time");
    const description = intervalStart
      ? intervalTime(intervalStart, intervalEnd)
      : hit.dataset.observedStart ? intervalTime(hit.dataset.observedStart, time) : readingTime(time);
    if (stamp.textContent !== description) {
      stamp.dateTime = intervalStart ?? time;
      stamp.textContent = description;
    }
    const highlighted = [];
    inspection = {panel, hit, highlighted, vertical, horizontal: chart.querySelector(".crosshair-horizontal")};
    if (hit.classList.contains("empty-hit")) {
      tip.querySelector(".reading").textContent = "No observations";
      return;
    }
    const timestamp = intervalStart
      ? `[data-interval-start="${CSS.escape(intervalStart)}"]`
      : `[data-time="${CSS.escape(time)}"]`;
    const readings = new Map();
    for (const sample of chart.querySelectorAll("rect.hit" + timestamp)) {
      if (!readings.has(sample.dataset.series)) readings.set(sample.dataset.series, sample);
    }
    // Preserve the pointed reading when an ordinary series has duplicate timestamps.
    readings.set(series, hit);
    function highlight(node) {
      node.setAttribute("data-inspected", "");
      highlighted.push(node);
    }
    const rows = document.createDocumentFragment();
    const rate = chart.closest("[data-rate]") !== null;
    const derivedUnit = chart.closest("[data-derived-unit]")?.dataset.derivedUnit;
    const unit = derivedUnit ?? chart.closest("[data-display-unit]")?.dataset.displayUnit ??
      (panel.hasAttribute("data-os") ? panel.querySelector(".chart-unit")?.textContent : undefined);
    function addReading(sample, label = sample.dataset.series, color) {
      const row = document.createElement("span");
      row.className = "reading-row";
      row.toggleAttribute("data-hovered", sample === hit);
      if (color) row.style.setProperty("--series-color", color);
      const value = inspectionValue(sample, rate, derivedUnit);
      const start = sample.dataset.observedStart;
      // Named counters can reach the same endpoint on different schedules.
      const period = start && start !== hit.dataset.observedStart ? " · " + intervalTime(start, time) : "";
      row.textContent = label + " · " + aggregationLabel(sample) + value + (unit ? " " + unit : "") + period;
      rows.append(row);
    }
    for (const chip of panel.querySelectorAll(".legend-chip[data-series]")) {
      const name = chip.dataset.series, sample = readings.get(name);
      if (!sample) continue;
      addReading(sample, legendLabel(chip), chip.style.getPropertyValue("--series-color"));
      highlight(chip);
      readings.delete(name);
    }
    for (const sample of readings.values()) addReading(sample);
    const column = chart.querySelector(".chart-column" + timestamp);
    if (column) highlight(column);
    tip.querySelector(".reading").replaceChildren(rows);
  }

  function positionHorizontalGuide(guides, plotY) {
    const {vertical} = guides;
    const chart = vertical.ownerSVGElement;
    let horizontal = guides.horizontal;
    if (plotY === undefined) {
      horizontal?.setAttribute("visibility", "hidden");
      return;
    }
    if (!horizontal) {
      horizontal = document.createElementNS(chart.namespaceURI, "line");
      horizontal.setAttribute("class", "crosshair-horizontal");
      horizontal.setAttribute("aria-hidden", "true");
      guides.horizontal = horizontal;
    }
    if (horizontal.parentNode !== vertical.parentNode) vertical.after(horizontal);
    horizontal.setAttribute("x1", chart.dataset.plotLeft);
    horizontal.setAttribute("x2", chart.dataset.plotRight);
    horizontal.setAttribute("y1", plotY);
    horizontal.setAttribute("y2", plotY);
    horizontal.setAttribute("visibility", "visible");
  }

  function showTooltip(panel, x, y, hit, thresholds, plotY, retainTooltip = false) {
    if (tooltipPanel && (tooltipPanel !== panel || (!hit && !thresholds.length))) clear(tooltipPanel);
    if (!hit && !thresholds.length) return;
    const tip = panel.querySelector(".chart-tooltip");
    if (inspection?.hit !== hit) {
      clearInspection();
      if (hit) showReadings(panel, hit, tip);
    }
    if (retainTooltip) {
      hideGuides();
    } else if (hit) {
      inspection.vertical.setAttribute("visibility", "visible");
      positionHorizontalGuide(inspection, plotY);
    }
    const readings = tip.querySelector(".reading");
    const details = tip.querySelector(".threshold-details");
    readings.hidden = !hit;
    tip.querySelector("time").hidden = !hit;
    if (details) {
      const captions = thresholds.map(line => line.dataset.thresholdCaption).join("\n");
      if (details.textContent !== captions) details.textContent = captions;
      details.hidden = !thresholds.length;
    }
    tooltipPanel = panel;
    tip.hidden = false;
    const scrollable = readings.scrollHeight > readings.clientHeight || details?.scrollHeight > details?.clientHeight;
    tip.toggleAttribute("data-scrollable", scrollable);
    const gap = scrollable ? 1 : 12;
    const {offsetWidth: width, offsetHeight: height} = tip;
    const {clientWidth, clientHeight} = document.documentElement;
    const fitsRight = x + gap + width <= clientWidth;
    const left = fitsRight ? x + gap : x - gap - width;
    let top = y + gap + height <= clientHeight ? y + gap : y - gap - height;
    if (scrollable) {
      // Make the list reachable without covering the hovered point.
      top = Math.min(y - height / 2, clientHeight - height);
    }
    tip.style.left = Math.max(0, Math.min(left, clientWidth - width)) + "px";
    tip.style.top = Math.max(0, top) + "px";
  }

  function nearestThresholds(chart, x, y) {
    const lines = chart.querySelectorAll(thresholdSelector);
    if (!lines.length) return [];
    const matrix = plotSurface(chart).getScreenCTM();
    if (!matrix) return [];
    const nearest = [];
    let nearestDistance = Infinity;
    let nearestY;
    for (const line of lines) {
      const plotY = line.y1.baseVal.value;
      const start = new DOMPoint(line.x1.baseVal.value, plotY).matrixTransform(matrix);
      const end = new DOMPoint(line.x2.baseVal.value, plotY).matrixTransform(matrix);
      const exclusive = line.hasAttribute("data-until-step");
      // A reading exactly at the inclusive end can fall between pointer pixels.
      const toleranceX = !exclusive && start.x === end.x ? 1 : 0;
      if (x < Math.min(start.x, end.x) - toleranceX || x > Math.max(start.x, end.x) + toleranceX) continue;
      if (exclusive && x >= end.x) continue;
      const distance = Math.abs(y - start.y);
      if (distance > thresholdTolerance) continue;
      if (distance < nearestDistance) {
        nearest.length = 0;
        nearestDistance = distance;
        nearestY = start.y;
      }
      if (start.y === nearestY) nearest.push(line);
    }
    return nearest;
  }

  function plotTarget(x, y) {
    return document.elementsFromPoint(x, y)
      .find(element => !element.closest(".chart-tooltip"));
  }

  function pointerOverTooltip() {
    const {panel, x, y} = pointer;
    return document.elementFromPoint(x, y)?.closest(".chart-tooltip")?.closest(".panel") === panel;
  }

  function showThreshold(line, tapFraction) {
    const bounds = line.getBoundingClientRect();
    const {clientWidth, clientHeight} = document.documentElement;
    const left = Math.max(0, bounds.left), right = Math.min(clientWidth, bounds.right);
    const tapped = tapFraction !== undefined;
    const x = tapped ? bounds.left + bounds.width * tapFraction : (left + right) / 2;
    const y = bounds.top;
    if (left > right || x < left || x > right || y < 0 || y >= clientHeight) return clear();
    const chart = line.ownerSVGElement;
    const hit = tapped ? plotTarget(x, y)?.closest("rect.hit") : undefined;
    const thresholds = tapped ? nearestThresholds(chart, x, y) : [line];
    showTooltip(line.closest(".panel"), x, y, hit?.ownerSVGElement === chart ? hit : undefined, thresholds);
  }

  // A sampled setting may disappear or have a different number of steps
  // after a refresh. Its old position can now belong to another line.
  function thresholdSelection(root, line) {
    const index = Array.from(root.querySelectorAll(thresholdSelector)).indexOf(line);
    return {index, caption: line.dataset.thresholdCaption};
  }

  function selectedThreshold(root, selection) {
    const line = root.querySelectorAll(thresholdSelector)[selection.index];
    return line?.dataset.thresholdCaption === selection.caption ? line : undefined;
  }

  function restore(target) {
    if (paired && (!pointer || pointer.dismissed || drag || focusedThreshold && !focusedThreshold.dismissed)) {
      report?.comparison.clear();
    }
    if (suspended || drag) return;
    if (focusedThreshold && !focusedThreshold.line.isConnected) focusedThreshold = undefined;
    if (focusedThreshold && !focusedThreshold.dismissed) return showThreshold(focusedThreshold.line);
    if (touch) {
      const line = selectedThreshold(touch.panel, touch);
      if (line) return showThreshold(line, touch.fraction);
      touch = undefined;
    }
    if (!pointer) return clear();
    const {panel, tooltipAnchor} = pointer;
    const retainTooltip = tooltipAnchor && pointerOverTooltip();
    if (!retainTooltip) delete pointer.tooltipAnchor;
    const {x, y} = retainTooltip ? tooltipAnchor : pointer;
    target ??= plotTarget(x, y);
    const chart = target?.closest(paired ? "svg.chart, svg.empty-chart" : "svg.chart");
    if (!chart || !panel.contains(chart)) {
      report?.comparison?.clear();
      clear();
    } else {
      const thresholds = pointer.dismissed ? [] : nearestThresholds(chart, x, y);
      const hit = target.closest("rect.hit") ?? undefined;
      const point = (paired || hit) && !retainTooltip ? plotPoint(chart, x, y) : null;
      if (paired) {
        // The comparison grid shows the readings. Keep threshold tooltips.
        showTooltip(panel, x, y, undefined, thresholds);
        if (point && !pointer.dismissed) report.comparison.move(chart, point, hit, positionHorizontalGuide);
        else report.comparison.clear();
      } else showTooltip(panel, x, y, hit, thresholds, point?.y, retainTooltip);
    }
    if (retainTooltip && !pointerOverTooltip()) {
      delete pointer.tooltipAnchor;
      restore();
    }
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

  function plotPoint(chart, clientX, clientY) {
    const matrix = plotSurface(chart).getScreenCTM();
    if (!matrix) return null;
    const point = new DOMPoint(clientX, clientY).matrixTransform(matrix.inverse());
    const {plotLeft, plotRight, plotTop, plotBottom} = chart.dataset;
    return point.x >= Number(plotLeft) && point.x <= Number(plotRight)
      && point.y >= Number(plotTop) && point.y <= Number(plotBottom) ? point : null;
  }

  function dragEndpoint(chart, startX, clientX) {
    const matrix = plotSurface(chart).getScreenCTM();
    if (!matrix || !(matrix.a > 0)) return null;
    const left = Number(chart.dataset.plotLeft), right = Number(chart.dataset.plotRight);
    // Both chart layouts translate and scale the horizontal time axis.
    const screenLeft = left * matrix.a + matrix.e, screenRight = right * matrix.a + matrix.e;
    if (!(screenRight > screenLeft)) return null;
    const screenX = Math.max(screenLeft, Math.min(screenRight, clientX));
    const x = screenX === screenLeft ? left : screenX === screenRight ? right : (screenX - matrix.e) / matrix.a;
    const screenStart = startX * matrix.a + matrix.e;
    // Allow for rounding when projecting the plot anchor back into screen coordinates.
    const tolerance = 4 * Number.EPSILON * Math.max(1, Math.abs(screenStart), Math.abs(screenX), Math.abs(matrix.e));
    return {x, wideEnough: Math.abs(screenX - screenStart) >= 8 - tolerance};
  }

  function plotSurface(chart) {
    return chartLayout ? chartLayout.surface(chart) : chart;
  }

  function displayed(body) {
    return !body.closest(".category:not([open])");
  }

  function clearReadings(body) {
    zoomSnapshots.delete(body);
    body.replaceChildren();
  }

  function discardSelection(body) {
    panelFocus.delete(body);
    delete body.dataset.lastSuccess;
    clearReadings(body);
    if (body.closest("[data-table]")) tables.restore(body);
    else updateChartReport(body, {loading: true});
  }

  // htmx keeps only the last queued event per target. Track it by target
  // until it starts, then by XHR so a later click can queue independently.
  const manualLoads = new Map();
  function finishLoad(request) {
    for (const [button, pending] of manualLoads) {
      if (!pending.delete(request) || pending.size) continue;
      button.removeAttribute("aria-busy");
      manualLoads.delete(button);
    }
  }

  function triggerLoad(target, type, button) {
    finishLoad(target);
    if (button) {
      if (!manualLoads.has(button)) manualLoads.set(button, new Set());
      manualLoads.get(button).add(target);
      button.setAttribute("aria-busy", "true");
    }
    htmx.trigger(target, type);
    if (!target.classList.contains("htmx-request")) finishLoad(target);
  }

  if (!offline) document.addEventListener("htmx:beforeSend", event => {
    const {target, xhr} = event.detail;
    if (hostNotice && (target.id === "banner" || target.closest("[data-os]"))) hostRequests.set(xhr, hostGeneration);
    for (const pending of manualLoads.values()) {
      if (pending.delete(target)) pending.add(xhr);
    }
    xhr.addEventListener("loadend", () => {
      finishLoad(xhr);
      // htmx has drained its queue. A closed panel can reject the queued
      // event before it gets a beforeSend or an afterRequest of its own.
      if (!target.classList.contains("htmx-request")) finishLoad(target);
    });
  });

  // Aborting an htmx request immediately starts its last queued event. Drop
  // that obsolete read too, including when the new view renders locally.
  const abortingPanels = new WeakSet();
  function abortPanel(body) {
    if (offline) return;
    abortingPanels.add(body);
    htmx.trigger(body, "htmx:abort");
    abortingPanels.delete(body);
  }

  function redrawPanel(panel, button) {
    if (suspended) return;
    if (offline) return report.draw(panel);
    const body = panel.querySelector(".panel-body");
    stalePanels.add(body);
    abortPanel(body);
    if (displayed(body)) triggerLoad(body, "rangeChanged", button);
    else discardSelection(body);
  }

  function selectedSeries(url, key, names, panel) {
    const requested = url.searchParams.getAll(key);
    if (!requested.length && panel.hasAttribute("data-os") && names.length > 1) {
      return new Set(names.filter(name => name !== "load.cpu_count"));
    }
    const selected = new Set(requested);
    if (!selected.size || selected.size !== requested.length || requested.some(name => !names.includes(name))) {
      return new Set(names);
    }
    return selected;
  }

  function graphThresholds(owner) {
    const fixed = owner.querySelector(":scope > script.graph-thresholds");
    if (fixed) return JSON.parse(fixed.textContent);
    // Sampled charts carry only effective levels in the current fragment.
    return Array.from(owner.querySelectorAll(".threshold-line[data-threshold-value]"),
      line => ({value: Number(line.dataset.thresholdValue)}));
  }

  function installSnapshot(body) {
    const owner = body.closest(".panel");
    if (owner.hasAttribute("data-table")) return;
    const {panel} = owner.dataset;
    const family = window.YamaStacked?.familyIdentity(owner);
    const snapshot = family === undefined ? window.YamaZoom?.read(body, panel, epochNanos, sourceId) :
      window.YamaStacked?.read(body, panel, family, epochNanos, sourceId);
    if (snapshot) {
      if (owner.hasAttribute("data-os")) snapshot.hostId = dashboard.dataset.hostId;
      snapshot.thresholds = graphThresholds(owner);
      if (family !== undefined) {
        snapshot.viewFrom = window.YamaPlot.timestamp(snapshot.start);
        snapshot.viewTo = window.YamaPlot.timestamp(snapshot.end);
      }
      zoomSnapshots.set(body, snapshot);
    } else {
      zoomSnapshots.delete(body);
    }
  }

  function rememberPanelFocus(body) {
    if (body.closest("[data-table]")) return tables.remember(body);
    const active = document.activeElement;
    if (!body.contains(active)) return;
    if (active.matches(thresholdSelector)) {
      panelFocus.set(body, {...thresholdSelection(body, active), dismissed: focusedThreshold?.dismissed});
    } else if (active.matches(".dynamic-show-all")) panelFocus.set(body, showAllFocus);
    else if (active.matches(".legend-toggle")) panelFocus.set(body, legendFocus);
    else if (active.matches(".legend button")) {
      panelFocus.set(body, active.dataset.series ?? null);
    }
  }

  function restorePanelFocus(body) {
    if (!panelFocus.has(body)) return;
    const member = panelFocus.get(body);
    panelFocus.delete(body);
    if (document.activeElement !== document.body) return;
    if (member !== null && typeof member === "object") {
      const line = selectedThreshold(body, member);
      if (line) {
        focusedThreshold = {line, dismissed: member.dismissed};
        line.focus({preventScroll: true});
      }
      return;
    }
    const toggle = body.querySelector(".legend-toggle");
    const buttons = body.querySelectorAll(".legend:not([hidden]) button");
    const replacement = member === legendFocus ? toggle :
      member === showAllFocus ? body.querySelector(".dynamic-show-all") ?? buttons[0] ?? toggle :
      Array.from(buttons).find(button => (button.dataset.series ?? null) === member);
    replacement?.focus({preventScroll: true});
  }

  // Observe the persistent body, never a button replaced by a redraw.
  const legendResize = new ResizeObserver(entries => {
    for (const {target} of entries) fitLegend(target);
  });

  function fitLegend(body) {
    const keys = body.querySelector(".legend-keys");
    if (!keys?.childElementCount || !body.clientWidth) return;
    const count = body.querySelector(".legend-count");
    const labels = Array.from(keys.children);
    count.hidden = true;
    for (const key of labels) key.hidden = false;

    // Try the full row before reserving space for a count. The available
    // width already excludes the chevron and adapts to the count's digits.
    const edge = keys.getBoundingClientRect().right;
    let shown = labels.findIndex(key => key.getBoundingClientRect().right > edge);
    if (shown < 0) return;
    count.hidden = false;
    for (;;) {
      count.textContent = "+" + (labels.length - shown);
      if (!shown || labels[shown - 1].getBoundingClientRect().right <= keys.getBoundingClientRect().right) break;
      shown--;
    }
    for (const key of labels.slice(shown)) key.hidden = true;
  }

  // Both server fragments and local redraws supply the same labeled statistics.
  // Use their formatted strings directly, including rate units and exact decimals.
  function formatLegend(legend, chips) {
    const fields = ["Current", "Min", "Max", "Mean"];
    const header = document.createElement("li");
    header.className = "legend-head";
    header.setAttribute("aria-hidden", "true");
    for (const label of ["Series", ...fields]) {
      const cell = document.createElement("span");
      cell.textContent = label;
      header.append(cell);
    }
    legend.prepend(header);
    for (const chip of chips) {
      const row = chip.querySelector("button") ?? chip;
      row.classList.add("legend-row");
      const labels = [legendLabel(chip)];
      if (row.title && row.title !== labels[0]) labels.push(row.title);
      for (const label of fields) {
        const key = label.toLowerCase();
        const cell = row.querySelector(".legend-" + key) ?? document.createElement("span");
        cell.className = "legend-" + key;
        cell.textContent = cell.textContent.replace(/^(current|min|max|mean) /, "") || "—";
        if (cell.textContent === "—") cell.classList.add("missing");
        labels.push(label + " " + cell.textContent);
        row.append(cell);
      }
      row.setAttribute("aria-label", labels.join(", "));
    }
  }

  function prepareLegend(panel, body) {
    const legend = body.querySelector(".legend");
    if (!legend || legend.querySelector(".legend-head")) return;
    const chips = legend.querySelectorAll(".legend-chip");
    if (!chips.length) {
      legend.remove();
      return;
    }
    formatLegend(legend, chips);
    if (panel.closest(".focused-chart")) return;
    legend.id = "legend-" + encodeURIComponent(panel.dataset.panel);
    const toggle = document.createElement("button");
    toggle.type = "button";
    toggle.className = "legend-toggle";
    toggle.setAttribute("aria-label", panel.dataset.panel + " legend");
    toggle.setAttribute("aria-controls", legend.id);
    const keys = document.createElement("span");
    keys.className = "legend-keys";
    keys.setAttribute("aria-hidden", "true");
    for (const chip of chips) {
      if (chip.querySelector('button[aria-pressed="false"]')) continue;
      const key = document.createElement("span");
      key.className = "legend-key";
      key.style.setProperty("--series-color", chip.style.getPropertyValue("--series-color"));
      key.textContent = legendLabel(chip);
      keys.append(key);
    }
    const count = document.createElement("span");
    count.className = "legend-count";
    count.setAttribute("aria-hidden", "true");
    count.hidden = true;
    const chevron = document.createElement("span");
    chevron.className = "legend-chevron";
    chevron.setAttribute("aria-hidden", "true");
    toggle.append(keys, count, chevron);
    function update() {
      legend.hidden = !panel.hasAttribute("data-legend-open");
      toggle.setAttribute("aria-expanded", String(!legend.hidden));
    }
    toggle.addEventListener("click", () => {
      panel.toggleAttribute("data-legend-open");
      update();
    });
    update();
    legend.before(toggle);
    fitLegend(body);
    legendResize.observe(body);
  }

  function refreshPlot(body) {
    chartLayout?.refresh(body);
    window.YamaColumnPaint.refresh(body);
    const owner = body.closest(".panel[data-smoothing-px]");
    if (owner && window.YamaStacked.refreshArea(body, epochNanos, graphThresholds(owner), describeAreaHit) &&
        inspection?.panel === owner) clearInspection();
    report?.comparison?.layout(body);
  }

  function restorePanelView(body) {
    if (body.matches(".panel-body")) {
      const panel = body.closest(".panel");
      if (panel.hasAttribute("data-table")) return tables.restore(body);
      // A request may have started before the latest display preference.
      const compact = compactMode(readViewURL(), panel.dataset.panel);
      panel.querySelector(".compact-toggle").setAttribute("aria-pressed", String(compact));
      const labeledChart = body.querySelector(".unit-plot > .chart");
      if (labeledChart && !chartLayout) labeledChart.setAttribute("preserveAspectRatio", "none");
      window.YamaAxis.apply(body, compact);
      if (dynamicShareWarning.has(body)) showDynamicShareWarning(body);
      if (!paired) prepareLegend(panel, body);
    }
    localizeCharts(body);
    refreshPlot(body);
    restorePanelFocus(body);
    restore();
  }

  const rangeKeys = ["range", "from", "to"];
  const zoomKeys = rangeKeys.map(key => "zoom." + key);
  const panelRangeKeys = [...rangeKeys, "zoomBack"];
  const maxRequestTargetBytes = 8192;
  const utf8 = new TextEncoder();
  const decodeUTF8 = new TextDecoder("utf-8", {fatal: true, ignoreBOM: true});

  function compactKey(name) {
    return "p." + name + ".compact";
  }

  function compactMode(url, name) {
    const values = url.searchParams.getAll(compactKey(name));
    return values.length === 1 && values[0] === "1";
  }

  function viewQueryFields() {
    if (offline) return report.query.split("&").filter(Boolean);
    return location.search.slice(1).split("&").filter(field => {
      // Trust the server's initial validation. Dropping just a malformed
      // duplicate could revive a rejected pair on the next fragment request.
      if (!dashboardZoom && zoomKeys.includes(queryFieldName(field))) return false;
      if (!field || validQueryField(field)) return Boolean(field);
      // A malformed dynamic selector still counts toward the server's duplicate check.
      const name = queryFieldName(field);
      return name?.startsWith("p.") && name.endsWith(".dynamic_series");
    });
  }

  function validQueryField(field) {
    // Go discards whole fields with a literal semicolon or invalid percent escape.
    return !/;|%(?![0-9a-f]{2})/i.test(field);
  }

  function queryFieldName(field) {
    const [name] = field.split("=", 1);
    try {
      return decodeURIComponent(name.replaceAll("+", " "));
    } catch {
      // An invalid UTF-8 key cannot match a supported name. Keep the raw
      // field so we can preserve it in the browser history without decoding.
      return null;
    }
  }

  function readViewURL() {
    const url = new URL(location.href);
    const fields = viewQueryFields().filter(field => validQueryField(field) && queryFieldName(field) !== null);
    url.search = fields.length ? "?" + fields.join("&") : "";
    return url;
  }

  function dynamicFilterKey(panel) {
    return "p." + panel.dataset.panel + ".dynamic_series";
  }

  function encodeDynamicToken(value) {
    return btoa(String.fromCharCode(...utf8.encode(value))).replaceAll("+", "-").replaceAll("/", "_").replace(/=+$/, "");
  }

  function decodeDynamicToken(token) {
    if (!/^[A-Za-z0-9_-]+$/.test(token)) return null;
    try {
      const binary = atob(token.replaceAll("-", "+").replaceAll("_", "/"));
      const value = decodeUTF8.decode(Uint8Array.from(binary, character => character.charCodeAt(0)));
      return encodeDynamicToken(value) === token ? value : null;
    } catch {
      return null;
    }
  }

  function readDynamicFilter(panel, fields) {
    const name = dynamicFilterKey(panel);
    const matching = fields.filter(field => queryFieldName(field) === name);
    if (matching.length !== 1 || !validQueryField(matching[0])) return null;
    const value = new URLSearchParams(matching[0]).get(name);
    if (value.length > maxRequestTargetBytes) return null;
    const parts = value.match(/^(include|exclude)\.([^.]+)\.([^.]+)$/);
    const family = window.YamaStacked.familyIdentity(panel);
    if (!family || !parts || decodeDynamicToken(parts[2]) !== family) return null;
    const keys = new Set();
    for (const token of parts[3].split(",")) {
      const key = decodeDynamicToken(token);
      if (!key || key.includes("\0") || /^\p{White_Space}+$/u.test(key) || utf8.encode(key).length > 256 || keys.has(key)) return null;
      keys.add(key);
    }
    return {mode: parts[1], keys, field: matching[0]};
  }

  function dynamicVisible(filter, name) {
    return !filter || filter.keys.has(name) === (filter.mode === "include");
  }

  function panelViewLink(path, panel, current) {
    const name = panel.dataset.panel;
    const prefix = "p." + name + ".";
    const keys = [...rangeKeys, "refresh", "source", prefix + "series", compactKey(name)];
    if (panel.hasAttribute("data-os")) keys.push("host_id");
    const fields = [];
    if (path === chartPath) fields.push(new URLSearchParams({panel: name}).toString());
    if (dashboardZoom) {
      // A standalone tab owns a local zoom and one local Reset destination.
      const saved = panel.querySelector(".panel-range").dataset.baseRange;
      const backup = new URLSearchParams();
      if (saved === "fixed") {
        const params = new URLSearchParams(current.join("&"));
        for (const key of ["from", "to"]) {
          const value = params.get(prefix + key);
          const time = pendingPanelInstant(value);
          backup.set(key, time === null ? value : window.YamaPlot.timestamp(time));
        }
      } else if (saved !== "inherit") backup.set("range", saved);
      fields.push(new URLSearchParams({
        [prefix + "from"]: dashboardZoom.from, [prefix + "to"]: dashboardZoom.to, [prefix + "zoomBack"]: backup,
      }).toString());
    } else keys.push(...panelRangeKeys.map(key => prefix + key));
    fields.push(...current.filter(field => keys.includes(queryFieldName(field))));
    if (panel.hasAttribute("data-family")) {
      const filter = readDynamicFilter(panel, current);
      if (filter) fields.push(filter.field);
    }
    return path + "?" + fields.join("&");
  }

  function updateChartLinks() {
    if (!sourceId || suspended) return;
    const current = viewQueryFields();
    const useHost = hostNotice?.querySelector("a");
    if (useHost) useHost.href = location.pathname + "?" + hostFields(current, "").join("&");
    for (const panel of document.querySelectorAll(".panel[data-panel]")) {
      panel.querySelector(".chart-open").href = panelViewLink(chartPath, panel, current);
      if (dashboardLink) dashboardLink.href = panelViewLink(dashboardPath, panel, current);
    }
  }

  function editedViewFields(url, editedKeys) {
    // Use the order produced by the URL edits and restore the raw bytes
    // of untouched fields, including fields the editable URL omits.
    const untouched = new Map();
    const omitted = [];
    viewQueryFields().forEach((field, index) => {
      const key = queryFieldName(field);
      if (editedKeys.includes(key)) return;
      if (key === null || !validQueryField(field)) {
        omitted.push({field, index});
      } else {
        if (!untouched.has(key)) untouched.set(key, []);
        untouched.get(key).push(field);
      }
    });
    const fields = url.search.slice(1).split("&").filter(Boolean)
      .map(field => untouched.get(queryFieldName(field))?.shift() ?? field);
    for (const {field, index} of omitted) fields.splice(index, 0, field);
    return fields;
  }

  function writeViewHistory(url, editedKeys, replace = false) {
    if (suspended) return;
    if (offline) {
      report.query = url.searchParams.toString();
      return;
    }
    const fields = editedViewFields(url, editedKeys);
    url.search = fields.length ? "?" + fields.join("&") : "";
    if (replace) history.replaceState(history.state, "", url);
    else history.pushState(null, "", url);
    updateChartLinks();
  }

  function toggleSeries(event, button) {
    const panel = button.closest(".panel");
    const legend = button.closest(".legend");
    const key = "p." + panel.dataset.panel + ".series";
    const url = readViewURL();

    const names = Array.from(legend.querySelectorAll("button[data-series]"), chip => chip.dataset.series);
    // Read selection from the current URL: several clicks can arrive before
    // the first server-rendered replacement. The DOM supplies identities only.
    let visible = selectedSeries(url, key, names, panel);
    const name = button.dataset.series;
    if (event.ctrlKey || event.metaKey) {
      if (visible.has(name)) visible.delete(name);
      else visible.add(name);
    } else if (visible.size === 1 && visible.has(name)) {
      visible.clear();
    } else {
      visible = new Set([name]);
    }
    url.searchParams.delete(key);
    if (visible.size < names.length || (panel.hasAttribute("data-os") && names.includes("load.cpu_count"))) {
      for (const member of names) {
        if (visible.has(member)) url.searchParams.append(key, member);
      }
    }
    writeViewHistory(url, [key]);
    redrawPanel(panel);
  }

  function addDynamicShowAll(root) {
    if (!root.querySelector(".dynamic-show-all")) {
      const button = document.createElement("button");
      button.className = "dynamic-show-all";
      button.type = "button";
      button.textContent = "Show all series";
      const frame = root.querySelector(".empty-plot");
      if (frame) frame.append(button);
      else root.insertBefore(button, root.querySelector(".legend"));
    }
  }

  function showDynamicShareWarning(body) {
    dynamicShareWarning.add(body);
    const root = paired ? body.querySelector(".comparison-legend") : body.firstElementChild;
    if (!root || root.querySelector(".dynamic-share-feedback")) return;
    const message = document.createElement("div");
    message.className = "dynamic-share-feedback";
    message.setAttribute("role", "status");
    root.insertBefore(message, root.querySelector(".legend"));
    message.textContent = "Selection is too large to share";
    addDynamicShowAll(root);
    fitLegend(body);
  }

  function editDynamicFilter(panel, selection) {
    const body = panel.querySelector(".panel-body");
    const key = dynamicFilterKey(panel);
    const url = readViewURL();
    url.searchParams.delete(key);
    if (selection?.keys.size) {
      const family = window.YamaStacked.familyIdentity(panel);
      if (!family) return;
      if (family.length > maxRequestTargetBytes) return showDynamicShareWarning(body);
      const {mode, keys} = selection;
      const value = [mode, encodeDynamicToken(family), Array.from(keys, encodeDynamicToken).join(",")].join(".");
      url.searchParams.set(key, value);
      const fields = editedViewFields(url, [key]);
      const target = url.pathname + "?" + fields.join("&");
      if (offline ? value.length > maxRequestTargetBytes :
          utf8.encode(target).length > maxRequestTargetBytes || utf8.encode(panelViewLink(chartPath, panel, fields)).length > maxRequestTargetBytes) {
        return showDynamicShareWarning(body);
      }
    }
    dynamicShareWarning.delete(body);
    writeViewHistory(url, [key]);
    if (!renderDynamic(panel)) redrawPanel(panel);
  }

  function toggleDynamicSeries(event, button) {
    const panel = button.closest(".panel");
    const name = button.dataset.series;
    const filter = readDynamicFilter(panel, viewQueryFields());
    if (event.ctrlKey || event.metaKey) {
      const selection = filter ?? {mode: "exclude", keys: new Set()};
      if (selection.keys.has(name)) selection.keys.delete(name);
      else selection.keys.add(name);
      editDynamicFilter(panel, selection);
      return;
    }
    const restore = filter?.mode === "include" && filter.keys.size === 1 && filter.keys.has(name);
    editDynamicFilter(panel, restore ? null : {mode: "include", keys: new Set([name])});
  }

  function toggleCompact(panel) {
    interruptComparison();
    const name = panel.dataset.panel;
    const key = compactKey(name);
    const url = readViewURL();
    if (compactMode(url, name)) url.searchParams.delete(key);
    else url.searchParams.set(key, "1");
    writeViewHistory(url, [key]);
    const body = panel.querySelector(".panel-body");
    if (drag?.body === body) cancelDrag();
    restorePanelView(body);
  }

  function setRangePicker(select, value, before = null) {
    const fixed = select.querySelector('[value="fixed"]');
    if (value === "fixed" && !fixed) {
      const option = new Option("Fixed period", "fixed");
      option.disabled = true;
      select.add(option, before);
    } else if (value !== "fixed") {
      fixed?.remove();
    }
    select.value = value;
  }

  function setPanelPicker(panel, value) {
    setRangePicker(panel.querySelector(".panel-range"), value);
    const reset = panel.querySelector(".zoom-reset");
    if (reset) reset.hidden = value !== "fixed";
  }

  function replaceLocalPanel(body, root) {
    const chart = root.querySelector("svg.chart");
    const template = body.closest(".panel").querySelector(".unit-plot-template");
    if (chart && template) {
      const plot = template.content.firstElementChild.cloneNode(true);
      if (root.dataset.displayUnit) {
        const label = plot.querySelector(".chart-unit");
        label.title = label.textContent = root.dataset.displayUnit;
      }
      chart.replaceWith(plot);
      plot.append(chart);
    }
    // A view action can start another request while a zoom gesture is in progress.
    abortPanel(body);
    rememberPanelFocus(body);
    stalePanels.delete(body);
    body.replaceChildren(root);
    restorePanelView(body);
  }

  function renderDynamic(panel, from, to) {
    const body = panel.querySelector(".panel-body");
    const snapshot = zoomSnapshots.get(body);
    const name = panel.dataset.panel;
    const family = window.YamaStacked.familyIdentity(panel);
    if (!snapshot || snapshot.sourceId !== sourceId || snapshot.panel !== name || snapshot.family !== family) return false;
    if (panel.hasAttribute("data-os") && snapshot.hostId !== dashboard.dataset.hostId) return false;
    from ??= snapshot.viewFrom;
    to ??= snapshot.viewTo;
    const start = epochNanos(from), end = epochNanos(to);
    if (start === null || end === null || start >= end || start < snapshot.start || end > snapshot.end) return false;

    const filter = readDynamicFilter(panel, viewQueryFields());
    const root = window.YamaStacked.render({family, panel: name, snapshots: snapshot.snapshots, stackOrder: snapshot.stackOrder,
      colors: snapshot.colors, rates: snapshot.rates, deltas: snapshot.deltas, sumMembers: snapshot.sumMembers, from, to,
      visible: key => dynamicVisible(filter, key), parseInstant: epochNanos,
      compact: compactMode(readViewURL(), name), columns: panel.hasAttribute("data-column-chart"),
      familyLines: panel.hasAttribute("data-family-lines"), sparse: panel.hasAttribute("data-os"),
      updatedAt: snapshot.updatedAt, thresholds: snapshot.thresholds, unitScale: snapshot.unitScale});
    if (!root) return false;
    // A selected key with only a baseline has a button but no statistics.
    if (filter && !root.querySelector('.legend button[aria-pressed="true"] .legend-min')) addDynamicShowAll(root);
    // Later zoom, Reset and filter edits still use this response's original coverage.
    snapshot.viewFrom = from;
    snapshot.viewTo = to;
    if (drag?.body === body) cancelDrag(false);
    replaceLocalPanel(body, root);
    return true;
  }

  function applyZoom(panel, chart, from, to) {
    if (suspended) return;
    if (offline) return report.select({from, to}, chart);
    if (dashboardReset) return applyDashboardZoom({from, to});
    const url = readViewURL();
    const prefix = "p." + panel.dataset.panel + ".";
    const editedKeys = rangeKeys.map(key => prefix + key);
    const backupKey = prefix + "zoomBack";
    const previous = panel.querySelector(".panel-range").value;
    if (previous !== "fixed" || !url.searchParams.has(backupKey)) {
      const backup = new URLSearchParams();
      if (previous === "fixed") {
        backup.set("from", chart.dataset.from);
        backup.set("to", chart.dataset.to);
      } else if (previous !== "inherit") {
        backup.set("range", previous);
      }
      url.searchParams.set(backupKey, backup.toString());
      editedKeys.push(backupKey);
    }
    url.searchParams.delete(prefix + "range");
    url.searchParams.set(prefix + "from", from);
    url.searchParams.set(prefix + "to", to);
    writeViewHistory(url, editedKeys);
    setPanelPicker(panel, "fixed");
    if (!renderZoom(panel, url, from, to)) redrawPanel(panel);
  }

  function renderZoom(panel, url, from, to) {
    if (panel.hasAttribute("data-family")) return renderDynamic(panel, from, to);
    const body = panel.querySelector(".panel-body");
    const snapshot = zoomSnapshots.get(body);
    if (snapshot?.sourceId === sourceId && (!panel.hasAttribute("data-os") || snapshot.hostId === dashboard.dataset.hostId)) {
      const names = Array.from(body.querySelectorAll(".legend-chip"), chip => chip.dataset.series);
      const visible = selectedSeries(url, "p." + panel.dataset.panel + ".series", names, panel);
      const root = window.YamaZoom.render(snapshot, from, to, visible, epochNanos,
        compactMode(url, panel.dataset.panel), panel.hasAttribute("data-column-chart"));
      if (root) {
        replaceLocalPanel(body, root);
        return true;
      }
    }
    return false;
  }

  function resetZoom(panel) {
    const url = readViewURL();
    const prefix = "p." + panel.dataset.panel + ".";
    const backups = url.searchParams.getAll(prefix + "zoomBack");
    const backup = new URLSearchParams(backups.length === 1 ? backups[0] : "");
    const editedKeys = panelRangeKeys.map(key => prefix + key);
    for (const key of editedKeys) url.searchParams.delete(key);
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
      if (from !== null && to !== null && to > from && to - from <= maxRangeNanoseconds) {
        value = "fixed";
        url.searchParams.set(prefix + "from", backup.get("from"));
        url.searchParams.set(prefix + "to", backup.get("to"));
      }
    }
    writeViewHistory(url, editedKeys);
    setPanelPicker(panel, value);
    if (restoreDynamicRange(panel, url)) return;
    if (panel.hasAttribute("data-family")) zoomSnapshots.delete(panel.querySelector(".panel-body"));
    redrawPanel(panel);
  }

  function restoreDynamicRange(panel, url, changeBase = false) {
    if (!panel.hasAttribute("data-family")) return false;
    const value = panel.querySelector(".panel-range").value;
    // Calendar Apply always fetches a newly applied dashboard period.
    if (value !== "fixed" && (value !== "inherit" || changeBase || appliedSelection !== "fixed")) return false;
    const scope = value === "fixed" ? "p." + panel.dataset.panel + "." : "";
    return renderDynamic(panel, url.searchParams.get(scope + "from"), url.searchParams.get(scope + "to"));
  }

  // Set all controls and links before any panel can start a request. A nested
  // drag changes only the temporary pair, never the underlying selections.
  function applyDashboardZoom(zoom, url = readViewURL(), {changeBase, button} = {}) {
    if (suspended) return;
    cancelDrag(false);
    dashboardZoom = zoom;
    for (const key of zoomKeys) url.searchParams.delete(key);
    if (zoom) {
      url.searchParams.set("zoom.from", zoom.from);
      url.searchParams.set("zoom.to", zoom.to);
      dashboard.dataset.zoomFrom = zoom.from;
      dashboard.dataset.zoomTo = zoom.to;
    } else {
      delete dashboard.dataset.zoomFrom;
      delete dashboard.dataset.zoomTo;
    }
    dashboardReset.hidden = !zoom;
    calendar.setZoom(zoom, changeBase);
    const panels = dashboard.querySelectorAll(".panel[data-panel]");
    for (const panel of panels) {
      const picker = panel.querySelector(".panel-range");
      if (zoom) picker.dataset.baseRange ??= picker.value;
      setPanelPicker(panel, zoom ? "fixed" : picker.dataset.baseRange);
      if (!zoom) delete picker.dataset.baseRange;
      picker.disabled = Boolean(zoom);
      const reset = panel.querySelector(".zoom-reset");
      if (reset) reset.setAttribute("aria-label", zoom ? "Reset dashboard zoom" : "Reset time range for " + panel.dataset.panel);
    }
    writeViewHistory(url, changeBase ? [...zoomKeys, ...rangeKeys] : zoomKeys);
    for (const panel of panels) {
      if (displayed(panel)) {
        if (zoom ? renderZoom(panel, url, zoom.from, zoom.to) : restoreDynamicRange(panel, url, changeBase)) continue;
        // A failed request for a different window must not leave old chart
        // samples or a table with a stale cutoff under the new selection.
        const body = panel.querySelector(".panel-body");
        clear(panel);
        rememberPanelFocus(body);
        clearReadings(body);
        // Preserve the table's scroll and focus until the next snapshot arrives.
        if (panel.hasAttribute("data-table")) tables.updateDetails(panel);
      }
      redrawPanel(panel, button);
    }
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
    if (resumeRequest && interruptedRequest) triggerLoad(body, "rangeChanged");
  }

  document.addEventListener("pointerdown", event => {
    if (suspended || !(offline || sourceId) || event.button !== 0 || event.pointerType !== "mouse" || drag) return;
    const chart = event.target.closest(paired ? ".panel[data-panel] :is(svg.chart, svg.empty-chart)" : ".panel[data-panel] svg.chart");
    if (!chart) return;
    const point = plotPoint(chart, event.clientX, event.clientY);
    if (!point) return;
    const x = point.x;
    const panel = chart.closest(".panel");
    const body = panel.querySelector(".panel-body");
    const selection = document.createElementNS(chart.namespaceURI, "rect");
    selection.setAttribute("class", "zoom-selection");
    selection.setAttribute("aria-hidden", "true");
    selection.setAttribute("y", chart.dataset.plotTop);
    selection.setAttribute("height", Number(chart.dataset.plotBottom) - Number(chart.dataset.plotTop));
    selection.setAttribute("width", 0);
    drag = {chart, panel, body, selection, x, id: event.pointerId,
      interruptedRequest: body.classList.contains("htmx-request")};
    if (paired) drag.bounds = chart.getBoundingClientRect();
    touch = undefined;
    pointer = {panel, x: event.clientX, y: event.clientY};
    abortPanel(body);
    clear(panel);
    report?.comparison?.clear();
    plotSurface(chart).appendChild(selection);
    chart.setPointerCapture(event.pointerId);
    event.preventDefault();
  });
  document.addEventListener("pointermove", event => {
    if (drag?.id !== event.pointerId) return;
    pointer = {panel: drag.panel, x: event.clientX, y: event.clientY};
    const x = dragEndpoint(drag.chart, drag.x, event.clientX)?.x ?? drag.x;
    drag.selection.setAttribute("x", Math.min(x, drag.x));
    drag.selection.setAttribute("width", Math.abs(x - drag.x));
  });
  document.addEventListener("pointerup", event => {
    if (drag?.id !== event.pointerId) return;
    const {chart, panel, x} = drag;
    pointer = {panel, x: event.clientX, y: event.clientY};
    const end = dragEndpoint(chart, x, event.clientX);
    if (!end?.wideEnough) {
      cancelDrag();
      return;
    }
    const from = zoomTime(chart, Math.min(x, end.x));
    const to = zoomTime(chart, Math.max(x, end.x));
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
    if (event.key !== "Escape") return;
    if (focusedThreshold) focusedThreshold.dismissed = true;
    if (pointer) pointer.dismissed = true;
    touch = undefined;
    cancelDrag();
    restore();
  });
  window.addEventListener("blur", () => {
    interruptComparison();
    pointer = undefined;
    touch = undefined;
    cancelDrag();
    clear();
  });
  window.addEventListener("focus", () => restore());
  if (!offline) document.addEventListener("htmx:beforeSwap", event => {
    const body = event.detail.target;
    if (!body.matches(".panel-body, #banner")) return;
    const xhr = event.detail.xhr;
    const responseSource = xhr.getResponseHeader("Yama-Source-ID");
    // A verified SQL change supersedes every host generation.
    sourceConflict(xhr.status, responseSource);
    if (hostRequests.has(xhr) && hostRequests.get(xhr) !== hostGeneration) {
      event.preventDefault();
      return;
    }
    if (hostNotice && !suspended && responseSource === sourceId) {
      const state = xhr.getResponseHeader("Yama-OS-Metrics");
      const id = xhr.getResponseHeader("Yama-OS-Host-ID") || "";
      if (body.id === "banner" && xhr.status === 200) transitionHost(state, id);
      if (body.closest("[data-os]")) {
        if (xhr.status === 409) {
          const retry = event.detail.requestConfig.triggeringEvent?.detail?.hostRetry;
          transitionHost(state, id, true, retry);
        }
        if (xhr.status !== 200 || state !== "enabled" || id !== dashboard.dataset.hostId || hostMessage()) {
          event.preventDefault();
          return;
        }
      }
    }
    if (suspended || (xhr.status >= 200 && xhr.status < 300 && (!sourceId || responseSource !== sourceId))) {
      zoomSnapshots.delete(body);
      event.detail.shouldSwap = false;
      event.preventDefault();
      return;
    }
    // HTMX processes a completed 204 here and keeps the old panel in the DOM.
    if (event.detail.xhr.status === 204) zoomSnapshots.delete(body);
    if (drag?.body === body || !displayed(body)) event.detail.shouldSwap = false;
    if (event.detail.shouldSwap && body.matches(".panel-body")) rememberPanelFocus(body);
  });
  document.addEventListener("click", event => {
    if (suspended) return;
    if (event.pointerType === "touch") {
      const chart = event.target.closest(".panel svg.chart");
      const line = chart && nearestThresholds(chart, event.clientX, event.clientY)[0];
      touch = undefined;
      if (line) {
        const {left, width} = line.getBoundingClientRect();
        const panel = chart.closest(".panel");
        touch = {panel, ...thresholdSelection(panel, line),
          fraction: width ? (event.clientX - left) / width : 0};
      }
      if (focusedThreshold) focusedThreshold.dismissed = true;
      pointer = undefined;
      restore();
    }
    const compact = event.target.closest(".compact-toggle");
    if (compact) toggleCompact(compact.closest(".panel"));
    const reset = event.target.closest(".zoom-reset, #dashboard-reset");
    if (reset) {
      if (offline) report.reset();
      else if (dashboardZoom) applyDashboardZoom(null);
      else if (reset !== dashboardReset) resetZoom(reset.closest(".panel"));
    }
    const showAll = event.target.closest(".dynamic-show-all");
    if (showAll) editDynamicFilter(showAll.closest(".panel"), null);
    const chip = event.target.closest(".legend button[data-series]");
    if (chip) {
      if (chip.closest(".panel").hasAttribute("data-family")) toggleDynamicSeries(event, chip);
      else toggleSeries(event, chip);
    }
  });

  // While a custom period is being edited, the previous selection still applies.
  let appliedSelection;

  function pendingPanelInstant(value) {
    // The fixed picker has already passed Go's time parser. Accept its extra
    // input forms here without relaxing validation of any snapshot timestamps.
    const normalized = value?.replace(/T(\d):/, "T0$1:").replace(/[,.](\d{1,9})\d*/, ".$1");
    return epochNanos(normalized);
  }

  function panelMessage(body, loading) {
    const panel = body.closest(".panel");
    const table = panel.hasAttribute("data-table");
    // A partial table still has usable rows and an exact cutoff.
    if (table && body.querySelector(".table-window")) return;
    const choice = panel.querySelector(".panel-range").value;
    const range = choice === "inherit" ? appliedSelection : choice;
    let start, end;
    if (dashboardZoom) {
      start = epochNanos(dashboardZoom.from);
      end = epochNanos(dashboardZoom.to);
    } else if (choice === "fixed") {
      const prefix = "p." + panel.dataset.panel + ".";
      const {searchParams} = readViewURL();
      start = pendingPanelInstant(searchParams.get(prefix + "from"));
      end = pendingPanelInstant(searchParams.get(prefix + "to"));
    } else if (range === "fixed") {
      const {from, to} = document.getElementById("absolute-range").dataset;
      start = epochNanos(from);
      end = epochNanos(to);
    } else {
      const minutes = parseInt(range, 10) * (range.endsWith("h") ? 60 : 1);
      end = BigInt(Date.now()) * 1000000n;
      start = end - BigInt(minutes) * 60000000000n;
    }
    const root = document.createElement("div");
    const text = (panel.hasAttribute("data-os") && hostMessage()) || (loading ? "Loading…" : "Data unavailable");
    const state = loading ? "loading" : "error";
    const message = !table && start !== null && end !== null && start < end
      ? window.YamaPlot.emptyPlot(root, start, end, text, state)
      : window.YamaPlot.element(root, "div", {class: "state " + state}, text);
    message.setAttribute("role", "status");
    const previous = body.querySelector(".empty-plot");
    if (previous) {
      // Retain the legend and filter recovery action, but retry on reopening.
      delete body.firstElementChild.dataset.updatedAt;
      const action = previous.querySelector(".dynamic-show-all");
      if (action) message.after(action);
      previous.replaceWith(...root.children);
    } else body.replaceChildren(root);
    if (!table) updateChartReport(body, {loading});
    localizeCharts(body);
    chartLayout?.refresh(body);
  }

  function closePanel(body) {
    interruptComparison();
    const panel = body.closest(".panel");
    if (pointer?.panel === panel) pointer = undefined;
    if (touch?.panel === panel) touch = undefined;
    if (body.contains(focusedThreshold?.line)) focusedThreshold = undefined;
    if (drag?.body === body) cancelDrag(false);
    clear(panel);
    abortPanel(body);
    if (stalePanels.has(body)) discardSelection(body);
  }

  function alignHeaders(grid) {
    // Observe the natural content boxes. Only pad the shorter header, keeping
    // the cards independent when one of their legends expands.
    tables?.layout(grid);
    let pending;
    for (const right of grid.querySelectorAll(".panel-header")) {
      if (right.closest("[data-table]")) {
        pending = undefined;
        continue;
      }
      if (!pending) {
        pending = right;
        continue;
      }
      const left = pending;
      pending = undefined;
      let a = 0, b = 0;
      const observer = new ResizeObserver(entries => {
        for (const entry of entries) {
          if (entry.target === left) a = entry.contentRect.height;
          else b = entry.contentRect.height;
        }
        left.style.setProperty("--header-gap", Math.max(0, b - a) + "px");
        right.style.setProperty("--header-gap", Math.max(0, a - b) + "px");
      });
      observer.observe(left);
      observer.observe(right);
    }
  }

  function setupCategories() {
    const button = document.getElementById("toggle-categories");
    const categories = Array.from(document.querySelectorAll("details.category"));
    const allOpen = () => categories.every(category => category.open);
    // Native toggle events cover both manual and bulk changes. HTMX binds
    // the fragment triggers at DOMContentLoaded, after deferred scripts run.
    for (const grid of document.querySelectorAll(".categories div.grid")) {
      const category = grid.closest(".category");
      alignHeaders(grid);
      let syncedOpen;
      function sync() {
        // Restoring an open group queues a native toggle after the report
        // has already drawn its initial panels synchronously.
        if (offline && category) {
          if (syncedOpen === category.open) return;
          syncedOpen = category.open;
        }
        if (button) {
          button.title = allOpen() ? "Hide All" : "Show All";
          button.setAttribute("aria-label", button.title);
          if (offline) button.textContent = button.title;
        }
        for (const body of grid.querySelectorAll(".panel-body")) {
          if (!displayed(body)) closePanel(body);
          else if (offline) report.draw(body.closest(".panel"));
          else if (suspended || (!category && !sourceId)) panelMessage(body, false);
          else if (!body.firstElementChild?.dataset.updatedAt && !body.classList.contains("htmx-request")) {
            triggerLoad(body, "refreshTick");
          }
        }
        if (!offline) updateStatus();
      }
      category?.addEventListener("toggle", sync);
      if (displayed(grid)) sync();
    }
    button?.addEventListener("click", () => {
      const open = !allOpen();
      for (const category of categories) category.open = open;
    });
  }

  function setupHeader() {
    const header = dashboard.querySelector(".dashboard-header");
    const values = header.querySelectorAll(".agent-id, #metrics-source");
    const details = document.getElementById("connection-details");
    const info = document.getElementById("connection-info");
    details?.addEventListener("beforetoggle", event => {
      if (event.newState !== "open") return;
      const anchor = info.getBoundingClientRect();
      details.style.left = "clamp(8px, " + (anchor.right - 240) + "px, 100% - 22rem - 8px)";
      details.style.top = Math.min(innerHeight * 0.3, anchor.bottom + 8) + "px";
      details.style.translate = "none";
    });

    // Try the two smaller type sizes before giving a long address its own row.
    const narrow = matchMedia("(max-width: 48rem)");
    const fit = new ResizeObserver(() => {
      for (const size of ["normal", "small", "compact"]) {
        header.dataset.fit = size;
        const lines = Math.max(...Array.from(values, el => el.offsetHeight / parseFloat(getComputedStyle(el).lineHeight)));
        if (lines <= 1.1) break;
        if (size === "compact" && lines > 2.1 && !narrow.matches) header.dataset.fit = "wrap";
      }
      document.documentElement.style.setProperty("--bar-height", header.offsetHeight + "px");
    });
    fit.observe(header);
    fit.observe(header.querySelector(".dashboard-actions"));
  }

  function showUpdate(time, placeholder) {
    const stamp = document.querySelector("#last-updated time");
    const full = document.querySelector("#connection-details time");
    if (time) {
      stamp.dateTime = full.dateTime = time;
      full.textContent = readingTime(time).replace(/\.\d+ UTC/, " UTC");
      stamp.textContent = full.textContent.slice(11, 19);
    } else {
      for (const field of [stamp, full]) {
        field.removeAttribute("datetime");
        field.textContent = placeholder;
      }
    }
  }

  function updateStatus() {
    // The oldest successful panel gives a conservative dashboard freshness.
    // A failed response leaves that panel's previous success in place.
    let earliest;
    for (const body of bodies) {
      if (!displayed(body)) continue;
      const time = body.dataset.lastSuccess;
      if (!time) return showUpdate(null, "Awaiting data");
      if (!earliest || epochNanos(time) < epochNanos(earliest)) earliest = time;
    }
    showUpdate(earliest, bodies.length ? "—" : "No panels");
  }

  function setupRefresh() {
    const dashboard = document.getElementById("dashboard");
    if (!dashboard) return;
    const select = document.getElementById("refresh-cadence");
    const refreshNow = document.getElementById("refresh-now");
    const form = document.getElementById("custom-refresh");
    const input = document.getElementById("custom-cadence");
    const feedback = document.getElementById("refresh-feedback");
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
      if (suspended) return;
      for (const target of [...bodies, document.getElementById("banner")]) {
        if (!displayed(target) || target === drag?.body) continue;
        // A slow request covers this tick. Keep manual and range events available.
        if (automatic && target.classList.contains("htmx-request")) continue;
        triggerLoad(target, "refreshTick", automatic ? undefined : refreshNow);
      }
    }

    function recordSuccess(body) {
      const time = body.firstElementChild?.dataset.updatedAt;
      if (time) {
        stalePanels.delete(body);
        body.dataset.lastSuccess = time;
      }
    }
    bodies.forEach(recordSuccess);
    updateStatus();
    document.addEventListener("DOMContentLoaded", setupCategories);
    document.addEventListener("htmx:afterSwap", event => {
      const body = event.detail.target;
      if (body.matches(".panel-body")) {
        recordSuccess(body);
        updateStatus();
      }
    });

    // Schedule one network tick; paused dashboards have no polling timer.
    function step() {
      if (suspended) return;
      refresh(true);
      timer = setTimeout(step, seconds * 1000);
    }
    function resetTimer() {
      clearTimeout(timer);
      if (!suspended && seconds > 0) timer = setTimeout(step, seconds * 1000);
    }
    stopRefresh = () => clearTimeout(timer);

    function applyCadence(value, interval, useDefault = false) {
      const url = readViewURL();
      if (useDefault) url.searchParams.delete("refresh");
      else url.searchParams.set("refresh", value);
      writeViewHistory(url, ["refresh"], true);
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
    refreshNow.addEventListener("click", () => refresh(false));
    resetTimer();
    return () => {
      feedback.textContent = "";
      if (seconds !== 0 || select.value !== "off") applyCadence("off", 0);
    };
  }

  function applyRangeChange(url, editedKeys, {panel, unchanged, button} = {}) {
    if (suspended) return;
    if (!panel) {
      for (const option of dashboard.querySelectorAll('.panel-range option[value="inherit"]')) {
        option.textContent = "Dashboard · " + (appliedSelection === "fixed" ? "Fixed" : appliedSelection);
      }
    }
    if (dashboardZoom && !panel) return applyDashboardZoom(null, url, {changeBase: true, button});
    writeViewHistory(url, editedKeys);
    const panels = panel ? [panel] : document.querySelectorAll(".panel");
    for (const target of panels) {
      if (!panel && target.querySelector(".panel-range").value !== "inherit") continue;
      if (unchanged && !displayed(target)) continue;
      if (target === drag?.panel) cancelDrag(false);
      if (target.hasAttribute("data-family")) zoomSnapshots.delete(target.querySelector(".panel-body"));
      redrawPanel(target, button);
    }
  }

  // Interpret a Date's local fields on the UTC calendar, without applying
  // another timezone conversion or losing historical sub-minute offsets.
  function localFieldsAsUTC(date) {
    const wallTime = new Date(0);
    wallTime.setUTCFullYear(date.getFullYear(), date.getMonth(), date.getDate());
    return wallTime.setUTCHours(date.getHours(), date.getMinutes(), date.getSeconds(), 0);
  }

  function localTimeCandidates(wallTime) {
    const offsets = new Set();
    const hour = 3600000;
    // Probe both sides of nearby transitions. The wall-clock timestamp is an
    // offset away from the real instant, so include more than a day each way.
    for (let probe = wallTime - 36 * hour; probe <= wallTime + 36 * hour; probe += hour) {
      offsets.add(localFieldsAsUTC(new Date(probe)) - probe);
    }
    return Array.from(offsets, offset => wallTime - offset)
      .filter(instant => localFieldsAsUTC(new Date(instant)) === wallTime)
      .sort((first, second) => first - second);
  }

  function wholeSecondISO(instant) {
    return new Date(instant).toISOString().replace(/\.000Z$/, "Z");
  }

  function offsetLabel(offset) {
    const seconds = Math.abs(offset) / 1000;
    const hours = Math.floor(seconds / 3600);
    const minutes = Math.floor(seconds / 60) % 60;
    const remainder = seconds % 60;
    return "UTC" + (offset < 0 ? "-" : "+") + twoDigits(hours) + ":" + twoDigits(minutes)
      + (remainder ? ":" + twoDigits(remainder) : "");
  }

  function setupPeriod(prefix, apply, timezonePrefix = "Timezone: ") {
    const form = document.getElementById(prefix + "-range");
    const feedback = document.getElementById(prefix + "-feedback");
    const timezoneLabel = document.getElementById(prefix + "-timezone");
    const timezone = Intl.DateTimeFormat().resolvedOptions().timeZone;
    timezoneLabel.textContent = timezonePrefix + timezone;
    let timezoneChanged = false;
    let invalidControl;

    function clearValidation() {
      if (!invalidControl) return;
      invalidControl.removeAttribute("aria-invalid");
      invalidControl = undefined;
      feedback.textContent = "";
    }

    function checkTimezone() {
      const current = Intl.DateTimeFormat().resolvedOptions().timeZone;
      if (!timezoneChanged && current === timezone) return true;
      const label = timezonePrefix + current;
      if (timezoneLabel.textContent !== label) timezoneLabel.textContent = label;
      if (!timezoneChanged) {
        // Keep the draft blocked even if the browser returns to the first zone.
        timezoneChanged = true;
        clearValidation();
        feedback.textContent = "Browser timezone changed. Reload the dashboard and review both times before applying.";
      }
      return false;
    }

    function invalidate(control, message) {
      invalidControl = control;
      control.setAttribute("aria-invalid", "true");
      feedback.textContent = message;
      control.focus();
      return null;
    }

    function setupBound(fields, key, label) {
      const input = document.getElementById(fields + "-" + key);
      const occurrence = document.getElementById(fields + "-" + key + "-occurrence");
      let appliedTimestamp = form.dataset[key];
      let displayedValue;
      let candidates = [];

      function updateChoices() {
        if (!checkTimezone()) return false;
        if (input.value === displayedValue) return true;
        displayedValue = input.value;
        const wallTime = input.valueAsNumber;
        candidates = input.validity.valid && Number.isFinite(wallTime) ? localTimeCandidates(wallTime) : [];
        occurrence.parentElement.hidden = candidates.length < 2;
        occurrence.required = candidates.length > 1;
        occurrence.replaceChildren(new Option("Choose an occurrence", ""));
        for (const candidate of candidates) {
          const iso = wholeSecondISO(candidate);
          occurrence.add(new Option(offsetLabel(wallTime - candidate) + " · " + iso, iso));
        }
        return true;
      }

      function populate(timestamp) {
        appliedTimestamp = timestamp;
        input.value = timestamp ? localCalendarTime(localDate(timestamp)) : "";
        updateChoices();
        if (timestamp && candidates.length > 1) occurrence.value = wholeSecondISO(localDate(timestamp));
      }
      populate(appliedTimestamp);
      input.addEventListener("input", () => {
        if (input.value !== displayedValue) appliedTimestamp = undefined;
        updateChoices();
      });

      function read(invalid) {
        if (!updateChoices()) return null;
        if (!input.validity.valid) {
          return invalid(input, "Enter a valid " + label.toLowerCase() + " time to the second.");
        }
        if (!candidates.length) {
          return invalid(input, label + " time does not exist in " + timezone + ".");
        }
        const instant = candidates.length === 1 ? wholeSecondISO(candidates[0]) : occurrence.value;
        if (!instant) {
          return invalid(occurrence, "Choose an occurrence for the repeated " + label.toLowerCase() + " time.");
        }
        const timestamp = appliedTimestamp && wholeSecondISO(localDate(appliedTimestamp)) === instant
          ? appliedTimestamp : instant;
        const nanos = epochNanos(timestamp);
        if (nanos === null) return invalid(input, label + " UTC time is outside the supported year range.");
        return {timestamp, nanos};
      }
      function rememberApplied(timestamp) {
        appliedTimestamp = timestamp;
      }
      let baseDraft;
      function setZoom(zoom, keepDraft) {
        if (zoom) {
          baseDraft ??= {value: input.value, occurrence: occurrence.value, appliedTimestamp};
          populate(zoom[key]);
        } else {
          if (!keepDraft) {
            input.value = baseDraft.value;
            appliedTimestamp = baseDraft.appliedTimestamp;
            updateChoices();
            occurrence.value = baseDraft.occurrence;
          }
          baseDraft = undefined;
        }
      }
      return {input, read, rememberApplied, setZoom, populate};
    }

    // Drafts in one form share timezone checks and feedback. A preview
    // (for example a duration) must not steal focus during a partial edit.
    function setupDraft(fields) {
      const start = setupBound(fields, "from", "Start");
      const end = setupBound(fields, "to", "End");
      function read(invalid = invalidate) {
        const from = start.read(invalid);
        if (!from) return null;
        const to = end.read(invalid);
        if (!to) return null;
        const duration = to.nanos - from.nanos;
        if (duration <= 0n) return invalid(end.input, "End must be after start.");
        if (duration > maxRangeNanoseconds) {
          return invalid(end.input, "This period is too long. Choose an end time closer to the start.");
        }
        return {from, to, duration};
      }
      function populate({from, to}) {
        if (!checkTimezone()) return;
        clearValidation();
        feedback.textContent = "";
        start.populate(from);
        end.populate(to);
      }
      return {start, end, read, preview: () => read(() => null), populate};
    }

    const draft = setupDraft(prefix);
    function checkVisibleTimezone() {
      if (!form.hidden && !document.hidden) checkTimezone();
    }
    window.addEventListener("focus", checkVisibleTimezone);
    document.addEventListener("visibilitychange", checkVisibleTimezone);
    form.addEventListener("input", () => {
      if (checkTimezone()) clearValidation();
    });
    form.addEventListener("submit", event => {
      event.preventDefault();
      if (!checkTimezone()) return;
      clearValidation();
      const period = draft.read();
      if (period) apply(period.from, period.to);
    });
    return {form, feedback, ...draft, setupDraft, clearValidation, checkTimezone, invalidate};
  }

  function setupAbsoluteRange(pauseRefresh) {
    const picker = document.getElementById("dashboard-range");
    if (!picker) return;
    appliedSelection = picker.dataset.baseRange ?? picker.value;
    const {form, start, end, clearValidation, checkTimezone} = setupPeriod("absolute", apply);
    function openForm() {
      form.hidden = false;
      checkTimezone();
    }
    let baseCalendar;
    function setZoom(zoom, changeBase) {
      // A preset hides an open draft for later editing. Reset or a preset
      // chosen with the form closed recovers the pre-zoom draft.
      const keepDraft = changeBase && !form.hidden;
      clearValidation();
      if (zoom) {
        // Only the first drag has a live calendar to save. On reload the
        // server supplies the applied range, without any unapplied draft.
        if (!picker.dataset.baseRange) baseCalendar = {value: picker.value, hidden: form.hidden};
        picker.dataset.baseRange = appliedSelection;
        setRangePicker(picker, "fixed", picker.firstElementChild);
      } else {
        delete picker.dataset.baseRange;
        setRangePicker(picker, appliedSelection, picker.firstElementChild);
        if (baseCalendar && !changeBase) {
          picker.value = baseCalendar.value;
          form.hidden = baseCalendar.hidden;
        } else form.hidden = appliedSelection !== "fixed";
        baseCalendar = undefined;
      }
      start.setZoom(zoom, keepDraft);
      end.setZoom(zoom, keepDraft);
    }
    if (appliedSelection === "fixed") openForm();
    if (dashboardZoom) setZoom(dashboardZoom);

    picker.addEventListener("change", () => {
      const value = picker.value;
      if (value === "custom") {
        pauseRefresh();
        openForm();
        form.scrollIntoView({block: "nearest"});
        return;
      }
      if (!dashboardZoom) {
        form.hidden = true;
        if (value === appliedSelection) return;
      }
      const url = readViewURL();
      url.searchParams.delete("from");
      url.searchParams.delete("to");
      url.searchParams.set("range", value);
      setRangePicker(picker, value);
      appliedSelection = value;
      applyRangeChange(url, rangeKeys);
    });

    function apply(from, to) {
      const url = readViewURL();
      const unchanged = appliedSelection === "fixed" && from.nanos === epochNanos(url.searchParams.get("from"))
        && to.nanos === epochNanos(url.searchParams.get("to"));
      url.searchParams.delete("range");
      url.searchParams.set("from", from.timestamp);
      url.searchParams.set("to", to.timestamp);
      setRangePicker(picker, "fixed", picker.firstElementChild);
      appliedSelection = "fixed";
      form.dataset.from = from.timestamp;
      form.dataset.to = to.timestamp;
      applyRangeChange(url, rangeKeys, {unchanged, button: form.querySelector("button")});
      start.rememberApplied(from.timestamp);
      end.rememberApplied(to.timestamp);
    }
    return {setZoom};
  }

  function exportPeriod() {
    if (dashboardZoom) return dashboardZoom;
    if (appliedSelection === "fixed") return document.getElementById("absolute-range").dataset;
    const minutes = parseInt(appliedSelection, 10) * (appliedSelection.endsWith("h") ? 60 : 1);
    const end = Date.now();
    return {from: new Date(end - minutes * 60000).toISOString(), to: new Date(end).toISOString()};
  }

  function categoryName(group) {
    const name = group.querySelector("[data-category]")?.dataset.category;
    return name ? new URLSearchParams("name=" + name).get("name") : group.querySelector("summary").textContent;
  }

  function exportPreferences() {
    const keys = new Set();
    for (const panel of dashboard.querySelectorAll(".panel:not([data-table])")) {
      const name = panel.dataset.panel;
      keys.add(compactKey(name));
      keys.add(panel.hasAttribute("data-family") ? dynamicFilterKey(panel) : "p." + name + ".series");
    }
    return {
      query: viewQueryFields().filter(field => keys.has(queryFieldName(field))).join("&"),
      open: Array.from(dashboard.querySelectorAll(".category[open]"), categoryName),
      legends: Array.from(dashboard.querySelectorAll("[data-legend-open]"), panel => panel.dataset.panel),
    };
  }

  // HTML normalizes line endings. Use the encoded name on the report
  // header or the live chart link to recover the exact configured key.
  for (const panel of document.querySelectorAll(".panel[data-panel]")) {
    const query = offline ? "panel=" + panel.querySelector(".panel-header").dataset.name : panel.querySelector(".chart-open").search;
    panel.dataset.panel = new URLSearchParams(query).get("panel");
    if (!panel.hasAttribute("data-table")) setupInspection(panel);
  }
  window.addEventListener("resize", () => {
    interruptComparison();
    restore();
  });
  document.addEventListener("scroll", () => restore(), {capture: true, passive: true});
  setupHeader();
  const areaResize = chartLayout && !paired ? null : new ResizeObserver(entries => {
    for (const {target} of entries) {
      if (paired && drag?.body === target) {
        const {width, height} = drag.chart.getBoundingClientRect();
        if (width !== drag.bounds.width || height !== drag.bounds.height) cancelDrag();
      }
      refreshPlot(target);
    }
    restore();
  });
  for (const body of bodies) {
    if (paired || Number(body.closest(".panel")?.dataset.smoothingPx) > 0) areaResize?.observe(body);
  }

  if (offline) {
    window.startYamaReport = state => {
      report = window.YamaReport(state, {dashboard, setupPeriod, categoryName, epochNanos, readingTime,
        rememberPanelFocus, restorePanelView, updateChartReport, formatLegend, displayed, clear,
        interruptComparison, zoomTime, aggregationLabel});
      setupCategories();
      document.getElementById("report-status").hidden = true;
      dashboard.inert = false;
    };
    return;
  }

  const calendar = setupAbsoluteRange(setupRefresh());
  window.YamaExport?.({dashboard, setupPeriod, period: exportPeriod, preferences: exportPreferences,
    localDate, twoDigits, localFieldsAsUTC, offsetLabel});
  if (sourceId || hostNotice && dashboard.dataset.hostId === "invalid") {
    const url = new URL(location.href);
    let fields = sourceId ? viewQueryFields().filter(field => queryFieldName(field) !== "source-changed") :
      url.search.slice(1).split("&");
    if (hostNotice) fields = hostFields(fields, dashboard.dataset.hostId);
    if (sourceId && !fields.some(field => queryFieldName(field) === "source")) fields.push("source=" + sourceId);
    url.search = "?" + fields.join("&");
    history.replaceState(history.state, "", url);
  }
  updateChartLinks();
  // Observe persistent panel bodies. The focused layout already observes its
  // own body and must reflow the label gutter before we measure the plot.
  localizeReports(document);
  for (const body of document.querySelectorAll(".panel-body")) {
    restorePanelView(body);
    installSnapshot(body);
  }
  chartLayout?.observe(body => {
    if (drag?.body === body) cancelDrag();
    refreshPlot(body);
    restore();
  });
  for (const type of ["htmx:responseError", "htmx:sendError", "htmx:timeout"]) {
    document.addEventListener(type, event => {
      const body = event.detail.target;
      zoomSnapshots.delete(body);
      // An empty result describes only its original range. Keep real readings
      // available for inspection and leave intentional aborts alone.
      if (!suspended && displayed(body) && body.matches(".panel-body") && body.querySelector(".state.nodata")) {
        panelMessage(body, false);
      }
    });
  }
  // Polls and immediate redraws read the same URL, including after a panel
  // switches from a fixed period back to an inherited rolling range.
  document.addEventListener("htmx:configRequest", event => {
    if (event.detail.elt.matches(".panel-body, #banner")) {
      if (suspended || abortingPanels.has(event.detail.elt) || !displayed(event.detail.elt)) {
        event.preventDefault();
        return;
      }
      const endpoint = new URL(event.detail.path, location.href);
      let fields = sourceFields(viewQueryFields(), sourceId);
      if (hostNotice) {
        const os = event.detail.elt.closest("[data-os]");
        if (os && hostMessage()) {
          panelMessage(event.detail.elt, false);
          event.preventDefault();
          return;
        }
        if (!os && event.detail.elt.id !== "banner") fields = hostFields(fields, "");
      }
      if (endpoint.pathname === chartPath && event.detail.elt.closest(".categories")) {
        // Only the panel's own link selects a graph for this dashboard fragment.
        fields = fields.filter(field => queryFieldName(field) !== "panel");
        fields.push(new URLSearchParams({panel: endpoint.searchParams.get("panel")}).toString());
      }
      event.detail.path = endpoint.pathname + (fields.length ? "?" + fields.join("&") : "");
    }
  });
  document.addEventListener("htmx:beforeRequest", event => {
    const body = event.detail.target;
    if (suspended || !displayed(body)) event.preventDefault();
    else if (body.matches(".panel-body")) {
      // An empty diagnosis belongs to the old selection. Real measurements
      // stay inspectable while the new report is pending.
      const staleReport = stalePanels.has(body) && body.closest(".panel").querySelector(".chart-diagnostics");
      if (!body.firstElementChild?.dataset.updatedAt || (staleReport && body.querySelector(".state.nodata"))) {
        panelMessage(body, true);
      } else if (staleReport) updateChartReport(body, {loading: true});
    }
  });
  document.addEventListener("htmx:afterRequest", event => {
    const body = event.detail.target;
    if (suspended || abortingPanels.has(body) || !displayed(body) || drag?.body === body) return;
    const message = body.matches(".panel-body") && body.querySelector(".state.loading");
    if (message) {
      message.classList.replace("loading", "error");
      message.textContent = "Data unavailable";
      updateChartReport(body);
    } else if (stalePanels.has(body) && body.firstElementChild?.dataset.updatedAt) {
      // A 204 or rejected source leaves the old readings without a new report.
      // An accepted replacement already cleared stalePanels in recordSuccess.
      updateChartReport(body);
    }
  });
  document.addEventListener("change", event => {
    if (suspended) return;
    const select = event.target;
    if (dashboardZoom || !select.matches(".panel-range")) return;
    const panel = select.closest(".panel");
    const prefix = "p." + panel.dataset.panel + ".";
    const url = readViewURL();
    const editedKeys = panelRangeKeys.map(key => prefix + key);
    for (const key of editedKeys) url.searchParams.delete(key);
    setPanelPicker(panel, select.value);
    if (select.value !== "inherit") url.searchParams.set(prefix + "range", select.value);
    applyRangeChange(url, editedKeys, {panel});
  });
  function reloadPinnedView() {
    // History changes location before the replacement document is ready.
    // Freeze the old live owner before any late response can follow a switch.
    suspendDocument();
    location.reload();
  }
  window.addEventListener("popstate", reloadPinnedView);
  window.addEventListener("pageshow", event => {
    if (event.persisted) reloadPinnedView();
  });
  function setupInspection(panel) {
    panel.addEventListener("pointermove", event => {
      if (suspended || event.pointerType === "touch" || drag) return;
      const {clientX: x, clientY: y} = event;
      if (event.target.closest(".chart-tooltip")) {
        if (pointer?.panel === panel) {
          // Preserve the plot reading while the pointer scrolls the tooltip.
          pointer.tooltipAnchor ??= {x: pointer.x, y: pointer.y};
          pointer.x = x;
          pointer.y = y;
          hideGuides();
          report?.comparison?.clear();
        }
        return;
      }
      touch = undefined;
      if (focusedThreshold) focusedThreshold.dismissed = true;
      pointer = {panel, x, y};
      restore(event.target);
    });
    panel.addEventListener("pointerleave", event => {
      if (event.pointerType === "touch" || pointer?.panel !== panel) return;
      pointer = undefined;
      restore();
    });
    panel.addEventListener("focusin", event => {
      if (suspended || !event.target.matches(thresholdSelector)) return;
      if (focusedThreshold?.line !== event.target) focusedThreshold = {line: event.target};
      touch = undefined;
      restore();
    });
    panel.addEventListener("focusout", event => {
      if (focusedThreshold?.line !== event.target) return;
      focusedThreshold = undefined;
      restore();
    });
  }
  document.addEventListener("htmx:afterSwap", event => {
    const body = event.detail.target;
    if (body.matches(".panel-body")) {
      updateChartReport(body, {report: body.querySelector("template.chart-report")});
      installSnapshot(body);
    }
    restorePanelView(body);
  });
})();
