// This editor owns a draft and a single pending download. Neither changes
// the applied dashboard period, its calendar draft or the polling schedule.
window.YamaExport = function ({dashboard, setupPeriod, period, preferences,
  localDate, twoDigits, localFieldsAsUTC, offsetLabel}) {
  const action = document.getElementById("export-html");
  const dialog = document.getElementById("export-dialog");
  const editor = setupPeriod("export", download);
  const button = editor.form.querySelector('button[type="submit"]');
  const zone = new Intl.DateTimeFormat("en-US", {timeZoneName: "short"});
  let pending;

  action.addEventListener("click", () => {
    editor.populate(period());
    dialog.showModal();
  });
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

  async function download(from, to) {
    if (pending) return;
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
      const filename = action.dataset.filePrefix + fileStamp(from.timestamp) + "-" + fileStamp(to.timestamp) + ".html";
      const response = await fetch(prefix + "/export", {
        method: "POST", mode: "same-origin", redirect: "error", signal: request.signal,
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({from: from.timestamp, to: to.timestamp, source: sourceId,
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
