// The server defines each sample's hit area, snapped position and reading.
// Only the pointer location survives a swap. Re-hit-test the new surface
// synchronously so the crosshair is ready for the same paint as the chart.
(() => {
  let pointer;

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
    stamp.dateTime = time;
    stamp.textContent = time.replace("T", " ").replace(/Z$/, " UTC");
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
    if (pointer?.panel.contains(event.detail.target)) restore();
  });
  window.addEventListener("resize", restore);
  document.addEventListener("scroll", restore, {capture: true, passive: true});
})();
