// Read rendered scale after layout without changing column or inspection geometry.
(() => {
  const opaquePanels = '.panel[data-column-chart][data-plot-opacity="100"]';
  const plots = new WeakMap();
  const filter = "url(#opaque-column-paint)";

  function measure(layer) {
    const columns = Array.from(layer.querySelectorAll(":scope > .chart-column"), node => {
      let left = Infinity, right = -Infinity, width = Infinity;
      for (const bar of node.querySelectorAll("rect.metric-bar, rect.stack-bar")) {
        const span = Number(bar.getAttribute("width"));
        if (span <= 0) continue;
        const x = Number(bar.getAttribute("x"));
        left = Math.min(left, x);
        right = Math.max(right, x + span);
        width = Math.min(width, span);
      }
      return {node, center: (left + right) / 2, width};
    });
    return {layer, columns, groups: [], signature: ""};
  }

  function denseRuns(columns, scale) {
    const dense = columns.map(({width}) => width * scale < 1);
    for (let index = 1; index < columns.length; index++) {
      // Two columns need room for a painted pixel and a gap per time step.
      const pitch = columns[index].center - columns[index - 1].center;
      if (pitch * scale < 2) dense[index] = dense[index - 1] = true;
    }
    const runs = [];
    let start = null;
    for (let index = 0; index <= dense.length; index++) {
      if (dense[index]) {
        start ??= index;
      } else if (start !== null) {
        runs.push([start, index]);
        start = null;
      }
    }
    return runs;
  }

  function paint(plot) {
    if (!plot) return;
    const {layer, columns} = plot;
    const matrix = layer.getScreenCTM();
    const scale = matrix ? Math.abs(matrix.a) * window.devicePixelRatio : 0;
    const runs = scale > 0 ? denseRuns(columns, scale) : [];
    const signature = runs.join("|");
    if (signature === plot.signature) return;

    // Group only the crowded parts so an isolated narrow bar cannot affect
    // the space between columns elsewhere. Keep plotting and hit order.
    for (const group of plot.groups) group.replaceWith(...group.children);
    plot.groups = runs.map(([start, end]) => {
      const group = document.createElementNS(layer.namespaceURI, "g");
      group.setAttribute("filter", filter);
      layer.insertBefore(group, columns[start].node);
      group.append(...columns.slice(start, end).map(({node}) => node));
      return group;
    });
    plot.signature = signature;
  }

  const resize = new ResizeObserver(entries => {
    for (const {target} of entries) paint(plots.get(target));
  });

  function refresh(body) {
    if (!body.matches(".panel-body") || !body.closest(opaquePanels)) return;
    const layer = body.querySelector("svg.chart .column-plot");
    if (!plots.has(body)) resize.observe(body);
    if (layer !== plots.get(body)?.layer) plots.set(body, layer ? measure(layer) : null);
    paint(plots.get(body));
  }

  function watchResolution() {
    const media = window.matchMedia(`(resolution: ${window.devicePixelRatio}dppx)`);
    media.addEventListener("change", () => {
      for (const body of document.querySelectorAll(opaquePanels + " .panel-body")) refresh(body);
      watchResolution();
    }, {once: true});
  }

  if (document.querySelector(opaquePanels)) watchResolution();
  window.YamaColumnPaint = {refresh};
})();
