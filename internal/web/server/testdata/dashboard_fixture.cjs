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

module.exports = {showGraphs};
