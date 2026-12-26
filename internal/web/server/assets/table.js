// Table headers survive htmx swaps. The scrollport and its buttons do not.
window.YamaTable = function ({dashboard, sourceId, readingTime, sourceConflict, transitionHost, offline}) {
  const positions = new WeakMap();
  const dialog = document.getElementById("metric-history");
  const label = dialog.querySelector("#history-label");
  const identifier = dialog.querySelector("#history-identifier");
  const hint = dialog.querySelector(".history-hint");
  const period = dialog.querySelectorAll(".history-period time");
  const status = dialog.querySelector(".history-status");
  const page = dialog.querySelector(".history-page");
  const endpoints = page.querySelectorAll("dd");
  const scroll = page.querySelector(".history-scroll");
  const rows = scroll.querySelector("tbody");
  const detail = page.querySelector(".history-snapshot");
  const newer = page.querySelector(".history-newer");
  const older = page.querySelector(".history-older");
  let current;

  // A table-only grid can be visible while every chart is collapsed.
  // Measure just the first chart row's headers in the available column
  // width, without opening a category or copying its request targets.
  function measureHeader(grid) {
    if (grid.closest(".category:not([open])")) return;
    const columns = getComputedStyle(grid).gridTemplateColumns.split(" ");
    const first = dashboard.querySelector(".panel:not([data-table])") ?? grid.querySelector("[data-table]");
    const pair = first.nextElementSibling;
    const row = columns.length > 1 && pair?.matches(".panel:not([data-table])") ? [first, pair] : [first];
    const probe = document.createElement("div");
    probe.className = "panel table-reference";
    probe.inert = true;
    probe.style.width = columns[0];
    for (const panel of row) {
      const header = panel.querySelector(".panel-header").cloneNode(true);
      header.style.removeProperty("--header-gap");
      header.querySelector(".panel-description-popup")?.remove();
      probe.append(header);
    }
    grid.append(probe);
    const height = Math.max(...Array.from(probe.children, header => header.getBoundingClientRect().height));
    probe.remove();
    grid.style.setProperty("--chart-header-height", height + "px");
  }

  function layout(grid) {
    if (!grid.querySelector("[data-table]")) return;
    const header = grid.querySelector(".panel:not([data-table]) .panel-header");
    if (!header) {
      const measure = () => measureHeader(grid);
      grid.closest(".category")?.addEventListener("toggle", measure);
      window.addEventListener("resize", measure);
      measure();
      return;
    }
    // Observe the chart header alone, including wrapping and paired padding.
    // Opening a legend must never increase the height of a table.
    new ResizeObserver(([entry]) => {
      const height = entry.borderBoxSize[0].blockSize;
      if (height) grid.style.setProperty("--chart-header-height", height + "px");
    }).observe(header, {box: "border-box"});
  }

  function remember(body) {
    const active = document.activeElement;
    const saved = new Map();
    for (const snapshot of body.querySelectorAll(".table-window")) {
      const scroll = snapshot.querySelector(".table-scroll");
      const button = snapshot.contains(active) ? active.closest(".table-history") ?? active.closest("tr")?.querySelector(".table-history") : null;
      saved.set(periodID(snapshot), {top: scroll.scrollTop, left: scroll.scrollLeft, metric: button?.dataset.metric, value: active.matches(".table-value")});
    }
    // A dashboard zoom clears the previous table before the replacement
    // arrives. Its empty pre-swap body must not overwrite the saved position.
    if (saved.size) positions.set(body, saved);
  }

  function periodID(node) {
    return node.closest("[data-period]")?.dataset.period;
  }

  // Native title hints are unavailable on many touch screens. Let focus
  // reveal the original text, without adding tab stops for short values.
  function fitValues(body) {
    for (const text of body.querySelectorAll(".table-entry")) {
      const cell = text.parentElement;
      if (cell === document.activeElement) continue;
      if (text.scrollHeight > text.clientHeight) cell.tabIndex = 0;
      else cell.removeAttribute("tabindex");
    }
  }
  const resize = new ResizeObserver(entries => {
    for (const {target, borderBoxSize} of entries) {
      if (target.matches(".panel-body")) fitValues(target);
      else target.parentElement.style.setProperty("--table-header-height", borderBoxSize[0].blockSize + "px");
    }
  });
  for (const panel of dashboard.querySelectorAll("[data-table]")) {
    resize.observe(panel.querySelector(".panel-body"));
    resize.observe(panel.querySelector(".panel-header"), {box: "border-box"});
  }

  function localize(node, timestamp, format) {
    const exact = readingTime(timestamp);
    node.dateTime = timestamp;
    node.title = exact;
    if (format === "cutoff") node.textContent = exact.replace(/\.\d+ UTC/, " UTC");
    else if (format === "history") node.textContent = exact.split(" UTC")[0];
    else node.textContent = exact.slice(0, 19);
    return node;
  }

  function metricName(button) {
    return new URLSearchParams("metric=" + button.dataset.metric).get("metric");
  }

  function updateDetails(panel, ...snapshots) {
    const details = panel.querySelector(".panel-description");
    const cutoff = details.querySelector(".table-cutoff");
    cutoff.replaceChildren(cutoff.querySelector("strong"), " ");
    for (const snapshot of snapshots) {
      const id = periodID(snapshot);
      if (id) cutoff.append(document.createElement("br"), id + " ");
      cutoff.append(localize(document.createElement("time"), snapshot.dataset.to, "cutoff"));
    }
    cutoff.hidden = !snapshots.length;
    details.hidden = cutoff.hidden && !details.querySelector(".table-description");
    details.dispatchEvent(new Event("detailschange"));
  }

  function restore(body) {
    const saved = positions.get(body);
    positions.delete(body);
    const snapshots = body.querySelectorAll(".table-window");
    updateDetails(body.closest(".panel"), ...snapshots);
    for (const snapshot of snapshots) restoreSnapshot(snapshot, saved?.get(periodID(snapshot)));
  }

  function restoreSnapshot(snapshot, position) {
    for (const time of snapshot.querySelectorAll(".table-updated time")) localize(time, time.dateTime);
    let focus;
    for (const button of snapshot.querySelectorAll(".table-history")) {
      button.title = metricName(button);
      if (button.title === "host.boot_time" && button.closest("[data-os]")) {
        const boot = button.closest("tr").querySelector(".table-value[data-type=text]");
        if (boot) boot.textContent = readingTime(boot.textContent);
      }
      if (current?.panel.contains(button) && current.metric === button.title && current.period === periodID(button)) {
        button.setAttribute("aria-expanded", "true");
      }
      if (button.dataset.metric === position?.metric) focus = button;
    }
    for (const value of snapshot.querySelectorAll(".table-value[data-type=text]:not(:has(.table-empty))")) {
      const text = document.createElement("span");
      text.className = "table-entry";
      value.title = text.textContent = value.textContent;
      value.replaceChildren(text);
    }
    fitValues(snapshot);
    if (focus && document.activeElement === document.body) {
      if (position.value) focus = focus.closest("tr").querySelector(".table-value[tabindex]") ?? focus;
      focus.focus({preventScroll: true});
    }
    if (position) snapshot.querySelector(".table-scroll").scrollTo(position.left, position.top);
  }

  function historyTime(timestamp) {
    return localize(document.createElement("time"), timestamp, "history");
  }

  function readingValue(value) {
    if (!current.panel.hasAttribute("data-os")) return String(value);
    switch (current.metric) {
      case "host.boot_time": return readingTime(value);
      case "host.fqdn": return value.includes(".") ? value : value + " (short hostname)";
      case "host.memory": {
        const units = ["B", "KiB", "MiB", "GiB", "TiB", "PiB", "EiB"];
        let i = 0;
        while (value >= 1024 && i < units.length - 1) {
          value /= 1024;
          i++;
        }
        return Math.round(value * 100) / 100 + " " + units[i];
      }
      default: return String(value);
    }
  }

  function clearSnapshot() {
    detail.hidden = true;
    detail.replaceChildren();
    page.querySelector('.snapshot-toggle[aria-expanded="true"]')?.setAttribute("aria-expanded", "false");
  }

  // The server has checked every envelope, including both endpoints. Materialize
  // just one when requested, since a page can hold over 200,000 cells.
  function inspectSnapshot(button, point) {
    const close = button.getAttribute("aria-expanded") === "true";
    clearSnapshot();
    if (close) return;
    const {fields, rows} = JSON.parse(point.value);
    const title = document.createElement("h4");
    title.append("Recorded ", historyTime(point.timestamp));
    const viewport = document.createElement("div");
    viewport.className = "table-scroll";
    const table = document.createElement("table");
    table.className = "records-table";
    table.setAttribute("aria-label", current.metric);
    const heading = table.createTHead().insertRow();
    for (const field of fields) {
      const th = document.createElement("th");
      th.scope = "col";
      th.dataset.type = field.type;
      const text = document.createElement("span");
      text.textContent = field.name;
      th.append(text);
      heading.append(th);
    }
    const body = table.createTBody();
    for (const values of rows) {
      const row = body.insertRow();
      for (const [i, value] of values.entries()) {
        const cell = row.insertCell();
        cell.dataset.type = fields[i].type;
        if (value === "") cell.className = "table-empty";
        cell.textContent = value === "" ? "Empty string" : String(value);
      }
    }
    viewport.append(table);
    if (!rows.length) {
      const empty = document.createElement("div");
      empty.className = "records-status";
      empty.textContent = "No records";
      viewport.append(empty);
    }
    button.setAttribute("aria-expanded", "true");
    detail.append(title, viewport);
    detail.hidden = false;
    detail.scrollIntoView({block: "nearest"});
  }

  function historyValue(reading) {
    if (current.records && reading) {
      const button = document.createElement("button");
      button.className = "snapshot-toggle";
      button.textContent = "View snapshot";
      button.setAttribute("aria-controls", detail.id);
      button.setAttribute("aria-expanded", "false");
      button.setAttribute("aria-label", "View snapshot recorded " + readingTime(reading.timestamp));
      button.addEventListener("click", () => inspectSnapshot(button, reading));
      return button;
    }
    const text = document.createElement("span");
    text.className = "history-value";
    if (!reading) {
      text.textContent = "—";
      text.setAttribute("aria-label", "No data");
    } else if (reading.value === "") {
      text.textContent = "Empty string";
      text.classList.add("table-empty");
    } else {
      text.textContent = readingValue(reading.value);
      if (text.textContent.length > 16) text.classList.add("history-long");
    }
    return text;
  }

  function render(data, index) {
    clearSnapshot();
    for (const [i, point] of [data.at_start, data.at_end].entries()) {
      endpoints[i].replaceChildren(historyValue(point));
      if (point) endpoints[i].append(historyTime(point.timestamp));
    }
    rows.replaceChildren();
    for (const point of data.records) {
      const row = rows.insertRow();
      row.insertCell().append(historyTime(point.timestamp));
      row.insertCell().append(historyValue(point));
    }
    const count = data.records.length;
    const start = index * 25 + 1;
    page.querySelector(".history-pager span").textContent = count ? "Records " + start + "–" + (start + count - 1) : "";
    page.querySelector(".history-empty").hidden = count > 0;
    scroll.hidden = !count;
    scroll.scrollTop = 0;
    page.hidden = false;
  }

  async function load(cursors) {
    const owner = current;
    if (!owner || owner.request) return;
    if (offline) {
      const {panel, metric, from, to} = owner.query;
      const raw = window.yamaReportHistory(panel, metric, from, to, cursors.length, ...(owner.period === "B" ? ["B"] : []));
      if (!raw) {
        status.textContent = "History unavailable in this report.";
        return;
      }
      const data = JSON.parse(raw);
      render(data, cursors.length);
      owner.cursors = cursors;
      owner.next = data.next;
      newer.disabled = !cursors.length;
      older.disabled = !data.next;
      status.textContent = "";
      return;
    }
    const query = new URLSearchParams(owner.query);
    if (cursors.length) query.set("cursor", cursors.at(-1));
    owner.request = new AbortController();
    newer.disabled = older.disabled = true;
    status.textContent = "Loading history…";
    try {
      const response = await fetch(dashboard.dataset.prefix + "/table-history?" + query, {
        signal: owner.request.signal, mode: "same-origin", redirect: "error",
      });
      if (current !== owner) return;
      const source = response.headers.get("Yama-Source-ID");
      sourceConflict(response.status, source);
      if (current !== owner) return;
      if (owner.query.host_id && source === sourceId) {
        const state = response.headers.get("Yama-OS-Metrics");
        const id = response.headers.get("Yama-OS-Host-ID") || "";
        if (response.status === 409) transitionHost(state, id, true);
        if (current !== owner) return;
        if (state !== "enabled" || owner.query.host_id !== id) {
          status.textContent = "History unavailable.";
          return;
        }
      }
      if (response.status === 501) {
        status.textContent = "This agent does not support metric history.";
        return;
      }
      if (source !== sourceId || response.status !== 200) {
        status.textContent = source === sourceId && response.status === 422 ?
          "History exceeds the response limit." : "History unavailable.";
        return;
      }
      const data = await response.json();
      if (current !== owner) return;
      render(data, cursors.length);
      // Commit the navigation only once a verified page has arrived.
      owner.cursors = cursors;
      owner.next = data.next;
      status.textContent = "";
    } catch {
      if (current === owner) status.textContent = "History unavailable.";
    } finally {
      if (current === owner) {
        owner.request = null;
        newer.disabled = !owner.cursors.length;
        older.disabled = !owner.next;
      }
    }
  }

  function open(button) {
    if (current || !(offline || sourceId)) return;
    const panel = button.closest("[data-table]");
    const {from, to} = button.closest(".table-window").dataset;
    const metric = metricName(button);
    current = {panel, metric, period: periodID(button), cursors: [], query: {panel: panel.dataset.panel, source: sourceId, metric, from, to}};
    current.records = !!button.closest(".records-summary");
    dialog.classList.toggle("records-history", current.records);
    if (panel.hasAttribute("data-os")) current.query.host_id = dashboard.dataset.hostId;
    button.setAttribute("aria-expanded", "true");
    label.textContent = button.querySelector(".table-label").textContent;
    label.title = hint.title = identifier.textContent = metric;
    hint.hidden = label.textContent === metric;
    localize(period[0], from, "history");
    localize(period[1], to, "history");
    page.querySelector(".history-caption span").textContent =
      (current.period ? "Period " + current.period + " · " : "") + Intl.DateTimeFormat().resolvedOptions().timeZone;
    dialog.showModal();
    dialog.scrollTop = 0;
    load([]);
  }

  function dismiss() {
    if (!current) return;
    const owner = current;
    current = null;
    owner.request?.abort();
    dialog.close();
    page.hidden = identifier.hidden = true;
    clearSnapshot();
    hint.setAttribute("aria-expanded", "false");
    rows.replaceChildren();
    for (const item of endpoints) item.replaceChildren();
    status.textContent = label.textContent = identifier.textContent = "";
    // A rolling refresh may have replaced the button that opened the dialog.
    const button = owner.panel.querySelector('.table-history[aria-expanded="true"]');
    button?.removeAttribute("aria-expanded");
    (button ?? owner.panel.querySelector(".panel-range")).focus({preventScroll: true});
  }

  dashboard.addEventListener("click", event => {
    const button = event.target.closest(".table-history");
    if (button) open(button);
  });
  hint.addEventListener("click", () => {
    identifier.hidden = !identifier.hidden;
    hint.setAttribute("aria-expanded", String(!identifier.hidden));
  });
  older.addEventListener("click", () => load([...current.cursors, current.next]));
  newer.addEventListener("click", () => load(current.cursors.slice(0, -1)));
  dialog.querySelector(".history-close").addEventListener("click", dismiss);
  dialog.addEventListener("cancel", event => {
    event.preventDefault();
    dismiss();
  });
  dialog.addEventListener("click", event => {
    if (event.target === dialog && event.clientX < dialog.getBoundingClientRect().left) dismiss();
  });
  window.addEventListener("pagehide", dismiss);

  function dismissOS() {
    if (current?.query.host_id) dismiss();
  }

  return {layout, remember, restore, updateDetails, dismiss, dismissOS};
};
