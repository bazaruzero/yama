// Reflow the server and local SVGs without changing their plot coordinates.
(() => {
  const layouts = new WeakMap();

  function labels(chart, selector) {
    return Array.from(chart.querySelectorAll(selector), node => ({
      node, x: node.x.baseVal.getItem(0).value, y: node.y.baseVal.getItem(0).value,
    }));
  }

  function prepare(chart) {
    const plot = document.createElementNS(chart.namespaceURI, "g");
    const vertical = labels(chart, ".label-y").map(label => ({...label, value: label.node.textContent}));
    const time = labels(chart, ".label-x");
    const notes = labels(chart, ".coverage-note");
    // Keep definitions and labels in the SVG's pixel coordinate system.
    plot.append(...chart.querySelectorAll(":scope > :is(.grid, .area, .line, g, .crosshair)"));
    chart.append(plot, ...[...vertical, ...time, ...notes].map(label => label.node));
    const layout = {plot, vertical, time, notes};
    layouts.set(chart, layout);
    return layout;
  }

  function position(node, x, y) {
    node.setAttribute("x", x);
    node.setAttribute("y", y);
  }

  function scientificCaptions(ticks) {
    const values = ticks.map(({value}) => Number(value));
    const distinct = new Set(values).size;
    let digits = 2;
    while (true) {
      const captions = values.map(value => value === 0 ? "0" : value.toExponential(digits));
      // Add precision only when rounding would merge different ticks.
      if (new Set(captions).size === distinct || digits === 16) return captions;
      digits++;
    }
  }

  function valueAxisGutter(ticks, right) {
    const padding = 10;
    const gutterLimit = Math.max(16, right - Math.min(96, right / 2));
    const captionLimit = gutterLimit - padding;
    for (const {node, value} of ticks) {
      node.removeAttribute("textLength");
      node.removeAttribute("lengthAdjust");
      node.removeAttribute("role");
      node.removeAttribute("aria-label");
      if (node.firstElementChild || node.textContent !== value) node.textContent = value;
    }
    const widest = Math.max(0, ...ticks.map(({node}) => node.getComputedTextLength()));
    if (widest <= captionLimit) return Math.max(16, widest + padding);

    const captions = scientificCaptions(ticks);
    let width = 0;
    ticks.forEach(({node, value}, index) => {
      const caption = document.createElementNS(node.namespaceURI, "tspan");
      caption.textContent = captions[index];
      caption.setAttribute("aria-hidden", "true");
      node.replaceChildren(caption);
      // Name the graphic with the exact value when its rendered text is abbreviated.
      node.setAttribute("role", "img");
      node.setAttribute("aria-label", value);
      const advance = node.getComputedTextLength();
      if (advance > captionLimit) {
        // Preserve both the caption and the plot in unusually small canvases.
        node.setAttribute("textLength", captionLimit);
        node.setAttribute("lengthAdjust", "spacingAndGlyphs");
      }
      width = Math.max(width, Math.min(advance, captionLimit));
    });
    return Math.max(16, width + padding);
  }

  function positionTimeLabels(labels, projectX, left, right, baseline) {
    const first = labels[0].node;
    const last = labels.at(-1).node;
    const gap = 8;
    const firstWidth = first.getComputedTextLength();
    const lastStart = right - last.getComputedTextLength();
    // Reserve space for both endpoint labels before selecting interior ticks.
    const firstStart = Math.max(4, Math.min(left, lastStart - gap - firstWidth));
    position(first, firstStart, baseline);
    position(last, right, baseline);
    let previousEnd = firstStart + firstWidth;
    for (const {node, x} of labels.slice(1, -1)) {
      const center = projectX(x);
      const half = node.getComputedTextLength() / 2;
      const visible = center - half >= previousEnd + gap && center + half <= lastStart - gap;
      position(node, center, baseline);
      node.style.visibility = visible ? "visible" : "hidden";
      if (visible) previousEnd = center + half;
    }
  }

  function reflow(chart) {
    const {width, height} = chart.getBoundingClientRect();
    const originalLeft = Number(chart.dataset.plotLeft);
    const originalRight = Number(chart.dataset.plotRight);
    const originalTop = Number(chart.dataset.plotTop);
    const originalBottom = Number(chart.dataset.plotBottom);
    const top = 14, right = width - 12, bottom = height - 26;
    if (right <= 16 || bottom <= top || originalRight <= originalLeft || originalBottom <= originalTop) return;
    const {plot, vertical, time, notes} = layouts.get(chart) ?? prepare(chart);
    const left = valueAxisGutter(vertical, right);

    const sx = (right - left) / (originalRight - originalLeft);
    const sy = (bottom - top) / (originalBottom - originalTop);
    const tx = left - originalLeft * sx;
    const ty = top - originalTop * sy;
    const projectX = x => x * sx + tx;
    const projectY = y => y * sy + ty;
    chart.setAttribute("viewBox", `0 0 ${width} ${height}`);
    plot.setAttribute("transform", `matrix(${sx} 0 0 ${sy} ${tx} ${ty})`);
    for (const {node, y} of vertical) {
      // The renderer places these baselines four units below their gridlines.
      position(node, left - 6, projectY(y - 4) + 4);
    }
    positionTimeLabels(time, projectX, left, right, bottom + 18);
    for (const {node, x, y} of notes) {
      const half = node.getComputedTextLength() / 2;
      position(node, Math.max(half + 4, Math.min(width - half - 4, projectX(x))), projectY(y));
    }
  }

  function refresh(root) {
    for (const chart of root.querySelectorAll("svg.chart")) reflow(chart);
  }

  function surface(chart) {
    return layouts.get(chart)?.plot ?? chart;
  }

  function observe(onResize) {
    const body = document.querySelector(".focused-chart .panel-body");
    if (body) new ResizeObserver(() => onResize(body)).observe(body);
  }

  window.YamaChartLayout = {surface, refresh, observe};
})();
