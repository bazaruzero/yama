// Expected civil times are literal so the checks are independent of app.js.
(() => {
  const cases = {
    UTC: [["06:59", "07:00", "21:00"], "2026-10-20 21:00:00.123456789 UTC"],
    "Europe/Moscow": [["09:59", "10:00", "00:00"], "2026-10-21 00:00:00.123456789 UTC+03:00"],
    "Asia/Kolkata": [["12:29", "12:30", "02:30"], "2026-10-21 02:30:00.123456789 UTC+05:30"],
    "America/New_York": [["01:59", "03:00", "17:00"], "2026-10-20 17:00:00.123456789 UTC-04:00"],
  };
  const zone = Intl.DateTimeFormat().resolvedOptions().timeZone;
  const expected = cases[zone === "Asia/Calcutta" ? "Asia/Kolkata" : zone];
  const result = document.querySelector("#result");
  if (!expected) {
    result.textContent = "Select a supported timezone in DevTools Sensors: " + Object.keys(cases).join(", ");
    return;
  }
  function verify(message, condition) {
    if (!condition) throw new Error(message);
  }
  function verifyReadings() {
    const labels = Array.from(document.querySelectorAll(".label-x"), label => label.textContent);
    verify("axis showed " + labels.join(", "), labels.join() === expected[0].join());
    const tip = document.querySelector(".chart-tooltip");
    verify("tooltip hidden", !tip.hidden);
    verify("tooltip showed " + tip.textContent, tip.querySelector("time").textContent === expected[1]);
    verify("machine timestamp changed", tip.querySelector("time").dateTime === "2026-10-20T21:00:00.123456789Z");
    const title = document.querySelector(".chart").getAttribute("aria-label");
    verify("accessible chart name lacks timezone", title.includes(zone));
  }
  function report(check) {
    try { check(); } catch (error) { result.textContent = "FAIL " + zone + " " + error.message; }
  }
  function hover(hit) {
    const box = hit.getBoundingClientRect();
    hit.dispatchEvent(new PointerEvent("pointermove", {
      bubbles: true, clientX: box.left + 1, clientY: box.top + 1, pointerType: "mouse",
    }));
  }
  const firstChart = document.querySelector(".chart");
  const hits = firstChart.querySelectorAll(".hit");
  report(() => {
    if (zone === "America/New_York") {
      for (const [index, offset] of [[1, "-04:00"], [2, "-05:00"]]) {
        hover(hits[index]);
        const time = document.querySelector(".chart-tooltip time").textContent;
        verify("fall-back reading showed " + time, time === "2026-11-01 01:30:00 UTC" + offset);
      }
    }
    hover(hits[0]);
    verifyReadings();
  });
  document.addEventListener("htmx:afterSwap", () => {
    if (result.textContent.startsWith("FAIL")) return;
    report(() => {
      verify("chart still attached", !firstChart.isConnected);
      verifyReadings();
      result.textContent = "PASS " + zone + " initial render, hover and htmx refresh";
    });
  }, {once: true});
})();
