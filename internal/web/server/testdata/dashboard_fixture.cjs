// A new dashboard has panel headers but no history. Wait for every first
// response, including no-data and error states that have no chart or timestamp.
async function showGraphs(page, {clockPaused = false} = {}) {
  await page.getByRole('button', {name: 'Show All', exact: true}).click();
  await page.waitForFunction(paused => {
    const bodies = document.querySelectorAll('.panel-body');
    // The polling boundary test freezes the clock, including htmx's settle timer.
    return bodies.length && Array.from(bodies).every(body =>
      body.firstElementChild && !body.querySelector('.loading') && !body.matches('.htmx-request') &&
      (paused || !body.matches('.htmx-settling')));
  }, clockPaused);
}

// Chromium reports a favicon lookup on history changes even on cache hits.
// Keep counting every application request, including fetches for this URL.
function isBrowserTabIcon(request, origin) {
  return request.resourceType() === 'other' && request.url() === origin + '/static/favicon.svg?v=1';
}

async function dragChart(page, target, start, end) {
  await target.scrollIntoViewIfNeeded();
  const locations = await target.evaluate((svg, fractions) => {
    const {plotLeft, plotRight, plotTop, plotBottom} = svg.dataset;
    const surface = (window.YamaChartLayout?.surface(svg) ?? svg).getScreenCTM();
    return fractions.map(fraction => new DOMPoint(Number(plotLeft) + (Number(plotRight) - Number(plotLeft)) * fraction,
      (Number(plotTop) + Number(plotBottom)) / 2).matrixTransform(surface).toJSON());
  }, [start, end]);
  await page.mouse.move(locations[0].x, locations[0].y);
  await page.mouse.down();
  await page.mouse.move(locations[1].x, locations[1].y, {steps: 4});
  await page.mouse.up();
}

module.exports = {showGraphs, isBrowserTabIcon, dragChart};
