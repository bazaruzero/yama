// Read rendered scale after layout without changing column or inspection geometry.
(() => {
  const opaquePanels = '.panel[data-column-chart][data-plot-opacity="100"]';
  const plots = new WeakMap();
  const filterId = "opaque-column-paint";
  const {element} = window.YamaPlot;
  let filterSerial = 0;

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
      return {node, left, right, width};
    });
    return {layer, columns, groups: [], signature: ""};
  }

  function gapPixel(left, right, scale, offset) {
    const from = left * scale + offset, to = right * scale + offset;
    if (Math.ceil(from) + 1 <= to) return null;
    return Math.floor((from + to) / 2);
  }

  function denseRuns(columns, scale, offset) {
    const gaps = columns.map(({left}, index) => index ? left - columns[index - 1].right : Infinity);
    const narrow = gaps.map(gap => gap * scale < 1);
    const dense = columns.map(({width}, index) => width * scale < 1 || narrow[index] || narrow[index + 1]);
    const runs = [];
    let start = null;
    for (let index = 0; index <= dense.length; index++) {
      if (start !== null && (!dense[index] || !narrow[index])) {
        runs.push([start, index]);
        start = null;
      }
      if (dense[index]) start ??= index;
    }

    return runs.map(([start, end], index) => {
      // A clear gap pixel needs no help. If both filtered edges touch every
      // pixel in a visible gap, keep the center pixel's original coverage.
      const first = columns[start], last = columns[end - 1];
      const before = runs[index - 1]?.[1] === start && gaps[start] * scale < 2
        ? gapPixel(columns[start - 1].right, first.left, scale, offset) : null;
      const after = runs[index + 1]?.[0] === end && gaps[end] * scale < 2
        ? gapPixel(last.right, columns[end].left, scale, offset) : null;
      if (before === null && after === null) return [start, end];
      // Crop at the centers of the pixels next to the preserved gap pixel.
      const left = before === null ? first.left : Math.max(first.left, (before + 1.5 - offset) / scale);
      const right = after === null ? last.right : Math.min(last.right, (after - 0.5 - offset) / scale);
      return [start, end, left, right];
    });
  }

  function applyFilter(group, left, right) {
    if (left === undefined) {
      group.setAttribute("filter", `url(#${filterId})`);
      return;
    }
    if (left >= right) return;

    const defs = element(group, "defs");
    const filter = document.getElementById(filterId).cloneNode(true);
    filter.id = `${filterId}-${++filterSerial}`;
    filter.setAttribute("primitiveUnits", "userSpaceOnUse");
    const opaque = filter.firstElementChild;
    opaque.setAttribute("x", left);
    opaque.setAttribute("width", right - left);
    opaque.setAttribute("result", "opaque");
    const merge = element(filter, "feMerge");
    element(merge, "feMergeNode", {in: "SourceGraphic"});
    element(merge, "feMergeNode", {in: "opaque"});
    defs.append(filter);
    group.setAttribute("filter", `url(#${filter.id})`);
  }

  function paint(plot) {
    if (!plot) return;
    const {layer, columns} = plot;
    const matrix = layer.getScreenCTM();
    const ratio = window.devicePixelRatio;
    const scale = matrix ? matrix.a * ratio : 0;
    const runs = scale > 0 ? denseRuns(columns, scale, matrix.e * ratio) : [];
    const signature = runs.join("|");
    if (signature === plot.signature) return;

    // Group only the crowded parts so an isolated narrow bar cannot affect
    // the space between columns elsewhere. Keep plotting and hit order.
    for (const group of plot.groups) group.replaceWith(...group.querySelectorAll(":scope > .chart-column"));
    plot.groups = runs.map(([start, end, left, right]) => {
      const group = document.createElementNS(layer.namespaceURI, "g");
      layer.insertBefore(group, columns[start].node);
      group.append(...columns.slice(start, end).map(({node}) => node));
      applyFilter(group, left, right);
      return group;
    });
    plot.signature = signature;
  }

  const resize = new ResizeObserver(entries => {
    for (const {target} of entries) plots.get(target)?.forEach(paint);
  });

  function refresh(body) {
    if (!body.matches(".panel-body") || !body.closest(opaquePanels)) return;
    const previous = plots.get(body);
    if (!previous) resize.observe(body);
    const current = Array.from(body.querySelectorAll("svg.chart .column-plot"), (layer, i) =>
      previous?.[i]?.layer === layer ? previous[i] : measure(layer));
    plots.set(body, current);
    current.forEach(paint);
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
