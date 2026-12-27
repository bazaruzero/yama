(() => {
  const suffixes = ["", "K", "M", "B", "T", "e15"];

  function decimal(value) {
    if (Object.is(value, -0)) return "-0";
    const [digits, exp] = String(Math.abs(value)).split("e");
    if (exp === undefined) return String(value);
    const whole = digits.replace(".", "");
    const place = Number(exp) + 1;
    const text = place <= 0 ? "0." + "0".repeat(-place) + whole :
      place >= whole.length ? whole.padEnd(place, "0") : whole.slice(0, place) + "." + whole.slice(place);
    return (value < 0 ? "-" : "") + text;
  }

  function labels(values, compact, fit = false) {
    const captions = axisLabels(values, compact);
    return fit ? captions.map((caption, index) => fitCaption(values[index], caption)) : captions;
  }

  function axisLabels(values, compact) {
    const full = values.map(value => decimal(value === 0 ? 0 : value));
    if (!compact) return full;

    const distinct = new Set(values).size;
    for (let precision = 2; precision <= 15; precision++) {
      const captions = values.map((value, index) => compactLabel(value, full[index], precision));
      if (new Set(captions).size === distinct) return captions;
    }
    return values.map((value, index) => Math.abs(value) < 1e15 ? full[index] : scientific(value));
  }

  function scientific(value) {
    return value.toExponential().replace("e+", "e");
  }

  function fitCaption(value, caption) {
    return caption.length > 24 ? scientific(value) : caption;
  }

  function compactLabel(value, full, precision) {
    const magnitude = Math.abs(value);
    if (magnitude < 1000) return full;
    if (magnitude >= 1e15) return scientific(value);

    const sign = value < 0 ? "-" : "";
    const [whole, fraction = ""] = full.slice(sign.length).split(".");
    const unit = Math.floor((whole.length - 1) / 3);
    let point = whole.length - 3 * unit;
    let digits = whole + fraction;
    const cut = point + precision;
    // Round the decimal digits directly so scaling cannot move a half across the tie.
    if (digits.length > cut) {
      const retained = BigInt(digits.slice(0, cut));
      digits = String(retained + (digits[cut] >= "5" ? 1n : 0n));
      point += digits.length - cut;
    }
    if (point === 4) return sign + "1" + suffixes[unit + 1];
    const decimals = digits.slice(point).replace(/0+$/, "");
    return sign + digits.slice(0, point) + (decimals ? "." + decimals : "") + suffixes[unit];
  }

  function setCaption(node, caption, fullValue) {
    if (caption === fullValue) {
      node.removeAttribute("role");
      node.removeAttribute("aria-label");
      if (node.firstElementChild || node.textContent !== caption) node.textContent = caption;
      return;
    }
    const child = node.ownerDocument.createElementNS(node.namespaceURI, "tspan");
    child.textContent = caption;
    child.setAttribute("aria-hidden", "true");
    node.replaceChildren(child);
    node.setAttribute("role", "img");
    node.setAttribute("aria-label", fullValue);
  }

  // A projected scale keeps the base gutter. Shorten long decimal tails
  // such as 3 * 0.05 only if the captions still distinguish every tick.
  function fitProjectedTicks(ticks, room) {
    for (const tick of ticks) {
      tick.removeAttribute("textLength");
      tick.removeAttribute("lengthAdjust");
    }
    const captions = ticks.map(tick => {
      const text = tick.textContent;
      if (tick.getComputedTextLength() <= room) return text;
      const value = Number(tick.dataset.value);
      const rounded = Number(value.toPrecision(15));
      const short = String(Number.isFinite(rounded) ? rounded : value);
      return short.length < text.length ? short : text;
    });
    if (new Set(captions).size === ticks.length) {
      ticks.forEach((tick, i) => {
        if (tick.textContent !== captions[i]) setCaption(tick, captions[i], tick.dataset.value);
      });
    }
    for (const tick of ticks) {
      if (tick.getComputedTextLength() <= room) continue;
      tick.setAttribute("textLength", room);
      tick.setAttribute("lengthAdjust", "spacingAndGlyphs");
    }
  }

  function apply(root, compact) {
    const mode = String(compact);
    for (const chart of root.querySelectorAll("svg.chart, svg.empty-chart[data-compact]")) {
      if (chart.dataset.compact === mode) continue;
      const ticks = Array.from(chart.querySelectorAll(".label-y[data-value]"));
      const fit = chart.hasAttribute("data-family") || !!chart.closest(".panel[data-column-chart], .panel[data-stacked-area]") ||
        !!chart.querySelector(".threshold-lines");
      const captions = labels(ticks.map(tick => Number(tick.dataset.value)), compact, fit);
      ticks.forEach((tick, index) => setCaption(tick, captions[index], tick.dataset.value));
      chart.dataset.compact = mode;
    }
  }

  window.YamaAxis = {labels, setCaption, fitProjectedTicks, decimal, apply};
})();
