// The built-in dashboard uses the same refresh clock and chart coordinates
// as configured graphs, including a standalone chart's projected surface.
(() => {
  const local = new Intl.DateTimeFormat(undefined, {
    year: "numeric", month: "2-digit", day: "2-digit",
    hour: "2-digit", minute: "2-digit", second: "2-digit", hourCycle: "h23"
  });
  const banner = document.getElementById("banner");
  let expanded = false, focused = false, scroll = 0;
  function updateStatus() {
    for (const time of banner.querySelectorAll(".self-overview time")) {
      time.title = time.dateTime;
      time.textContent = local.format(new Date(time.dateTime));
    }
    const details = banner.querySelector(".self-failures");
    if (!details) return;
    details.open = expanded;
    if (focused) details.querySelector("summary").focus({preventScroll: true});
    const table = details.querySelector(".self-table");
    if (table) table.scrollLeft = scroll;
  }
  document.addEventListener("htmx:beforeSwap", event => {
    if (event.detail.target !== banner) return;
    const details = banner.querySelector(".self-failures");
    if (details) {
      expanded = details.open;
      focused = details.querySelector("summary") === document.activeElement;
      scroll = details.querySelector(".self-table")?.scrollLeft || 0;
    }
  });
  document.addEventListener("htmx:afterSwap", event => {
    if (event.detail.target === banner) updateStatus();
  });
  updateStatus();

  function svg(parent, tag, attrs) {
    const node = document.createElementNS("http://www.w3.org/2000/svg", tag);
    for (const [key, value] of Object.entries(attrs)) node.setAttribute(key, value);
    parent.append(node);
    return node;
  }

  function annotate(body) {
    const data = body.querySelector("script.self-events");
    const chart = body.querySelector("svg.chart, svg.empty-chart");
    if (!data || !chart || chart.querySelector(".self-events-layer")) return;
    const events = JSON.parse(data.textContent);
    const bounds = chart.dataset;
    const from = Date.parse(bounds.from), to = Date.parse(bounds.to);
    const left = Number(bounds.plotLeft), right = Number(bounds.plotRight);
    const top = Number(bounds.plotTop), bottom = Number(bounds.plotBottom);
    if (!(from < to && right > left)) return;
    const x = time => left + (right - left) * (time - from) / (to - from);
    const plot = window.YamaChartLayout?.surface(chart) ?? chart;
    const layer = svg(plot, "g", {class: "self-events-layer"});
    for (const outage of events.outages || []) {
      const start = Math.max(from, Date.parse(outage.from)), end = Math.min(to, Date.parse(outage.to));
      if (start >= end) continue;
      const label = "PostgreSQL unavailable · " + local.format(start) + " – " + local.format(end);
      svg(layer, "rect", {class: "self-outage", x: x(start), y: top, width: x(end) - x(start),
        height: bottom - top, role: "img", "aria-label": label});
    }
    for (const launch of events.launches || []) {
      const start = Date.parse(launch.started);
      if (start < from || start > to) continue;
      const label = "Agent started · " + local.format(start) + " · " + launch.version + " · " + launch.commit;
      const marker = svg(layer, "g", {class: "self-launch", transform: "translate(" + x(start) + " 0)",
        role: "img", "aria-label": label, tabindex: 0});
      svg(marker, "title", {}).textContent = label;
      svg(marker, "line", {x1: 0, x2: 0, y1: top, y2: bottom});
      svg(marker, "path", {d: "M-5 " + (top - 8) + "h10l-5 8z"});
    }
  }
  for (const body of document.querySelectorAll(".panel-body")) {
    // Both htmx loads and local zoom replace the direct child of the panel.
    new MutationObserver(() => annotate(body)).observe(body, {childList: true});
    annotate(body);
  }
})();
