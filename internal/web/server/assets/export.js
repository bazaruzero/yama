// The export drafts and pending download are independent of the applied
// dashboard period, its calendar draft and the polling schedule.
window.YamaExport = function ({dashboard, setupPeriod, period, preferences,
  localDate, twoDigits, localFieldsAsUTC, offsetLabel}) {
  const action = document.getElementById("export-html");
  const dialog = document.getElementById("export-dialog");
  const editor = setupPeriod("export", download, "");
  const comparison = editor.setupDraft("compare");
  const single = document.getElementById("export-single");
  const compare = document.getElementById("export-compare");
  const rowB = document.getElementById("compare-period");
  const durationA = document.getElementById("export-duration");
  const durationB = document.getElementById("compare-duration");
  const button = editor.form.querySelector('button[type="submit"]');
  const zone = new Intl.DateTimeFormat("en-US", {timeZoneName: "short"});
  let pending, initializedB;

  function durationText(draft) {
    if (!draft) return "—";
    const seconds = draft.duration / 1000000000n;
    const fraction = String(draft.duration % 1000000000n).padStart(9, "0").replace(/0+$/, "");
    const parts = [];
    if (seconds >= 86400n) parts.push(seconds / 86400n + " d");
    if (seconds / 3600n % 24n) parts.push(seconds / 3600n % 24n + " h");
    if (seconds / 60n % 60n) parts.push(seconds / 60n % 60n + " min");
    if (seconds % 60n || fraction) parts.push(seconds % 60n + (fraction ? "." + fraction : "") + " s");
    return parts.join(" ");
  }

  function updateDrafts() {
    const a = editor.preview();
    durationA.textContent = durationText(a);
    rowB.hidden = !compare.checked;
    if (rowB.hidden) return;
    if (!initializedB) {
      // Start with the interval immediately before A, even across a clock
      // change. Once shown, B belongs to the user until this dialog closes.
      const earliest = BigInt(Date.parse("0000-01-01T00:00:00Z")) * 1000000n;
      const from = a && a.from.nanos - a.duration;
      comparison.populate({
        from: a && from >= earliest ? window.YamaPlot.timestamp(from) : "",
        to: a?.from.timestamp,
      });
      initializedB = true;
    }
    durationB.textContent = durationText(comparison.preview());
  }

  action.addEventListener("click", () => {
    single.checked = true;
    initializedB = false;
    editor.populate(period());
    updateDrafts();
    dialog.showModal();
  });
  editor.form.addEventListener("input", updateDrafts);
  document.getElementById("export-cancel").addEventListener("click", cancel);
  dialog.addEventListener("cancel", cancel);
  window.addEventListener("pagehide", cancel);

  function busy(request) {
    pending = request;
    for (const field of editor.form.querySelectorAll("input, select, button[type=submit]")) {
      field.disabled = Boolean(request);
    }
    if (request) button.setAttribute("aria-busy", "true");
    else button.removeAttribute("aria-busy");
  }

  function cancel() {
    pending?.abort();
    busy(null);
    dialog.close();
  }

  function fileStamp(timestamp) {
    const date = localDate(timestamp);
    const offset = localFieldsAsUTC(date) - date.getTime();
    let suffix = zone.formatToParts(date).find(part => part.type === "timeZoneName")?.value;
    if (zone.resolvedOptions().timeZone === "Europe/Moscow" && offset === 3 * 3600000) {
      suffix = "MSK";
    } else if (!/^[A-Z]{2,6}$/.test(suffix)) {
      suffix = offsetLabel(offset).replaceAll(":", "");
    }
    return twoDigits(date.getDate()) + twoDigits(date.getMonth() + 1) + String(date.getFullYear()).padStart(4, "0")
      + "T" + twoDigits(date.getHours()) + twoDigits(date.getMinutes()) + suffix;
  }

  function fileName(from, to, other) {
    if (!other) return action.dataset.filePrefix + fileStamp(from.timestamp) + "-" + fileStamp(to.timestamp) + ".html";
    // The server receives the drafts and applies the shorter elapsed
    // duration to both starts. Match that calculation before formatting.
    const elapsed = to.nanos - from.nanos;
    const duration = elapsed < other.duration ? elapsed : other.duration;
    const range = start => fileStamp(start.timestamp) + "-" + fileStamp(window.YamaPlot.timestamp(start.nanos + duration));
    return action.dataset.compareFilePrefix + range(from) + "-vs-" + range(other.from) + ".html";
  }

  async function download(from, to) {
    if (pending) return;
    const other = compare.checked ? comparison.read() : null;
    if (compare.checked && !other) return;
    const {sourceId, hostId, hostState, prefix} = dashboard.dataset;
    if (!sourceId || dashboard.dataset.sourceBlocked === "true" || dashboard.dataset.hostBlocked) {
      editor.feedback.textContent = "Reload the dashboard with the current source and OS host before exporting.";
      return;
    }
    // A shared URL can retain a pin even after discovery confirms there
    // is no OS source. Keep it on the live URL for future refreshes.
    const noHost = hostState === "disabled" || hostState === "unsupported";
    const request = new AbortController();
    busy(request);
    editor.feedback.textContent = "Preparing report…";
    try {
      // Freeze the editor's local times before a timezone change during capture.
      const filename = fileName(from, to, other);
      const response = await fetch(prefix + "/export", {
        method: "POST", mode: "same-origin", redirect: "error", signal: request.signal,
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({from: from.timestamp, to: to.timestamp, source: sourceId,
          compare_from: other?.from.timestamp, compare_to: other?.to.timestamp,
          host_id: noHost ? "" : hostId || "", ...preferences()}),
      });
      if (!response.ok && response.headers.get("Content-Type")?.startsWith("text/plain")) {
        const message = await response.text();
        if (pending === request) editor.feedback.textContent = message.trim();
        return;
      }
      if (response.status !== 200 || !response.headers.get("Content-Disposition")?.startsWith("attachment;")) {
        throw new Error("Missing attachment");
      }
      const file = await response.blob();
      // Fetch decodes the body, but a proxy's Content-Length counts the encoded bytes.
      const length = response.headers.get("Yama-Report-Bytes") ??
        (response.headers.has("Content-Encoding") ? null : response.headers.get("Content-Length"));
      if (!file.size || !/^\d+$/.test(length ?? "") || file.size !== Number(length) ||
          !(await file.slice(-64).text()).trimEnd().endsWith("</html>")) {
        throw new Error("Incomplete attachment");
      }
      if (pending !== request) return;
      const link = document.createElement("a");
      link.href = URL.createObjectURL(file);
      link.download = filename;
      link.click();
      setTimeout(() => URL.revokeObjectURL(link.href), 1000);
      dialog.close();
    } catch {
      if (pending === request) editor.feedback.textContent = "Could not download the report. Check the connection and try again.";
    } finally {
      if (pending === request) busy(null);
    }
  }
};
