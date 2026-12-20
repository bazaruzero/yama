(() => {
  let active;
  let pinned = false;

  function close() {
    if (!active) return;
    active.button.setAttribute("aria-expanded", "false");
    active.popup.hidden = true;
    active = null;
    pinned = false;
  }

  function position() {
    if (!active) return;
    const {button, popup, content} = active;
    const anchor = button.getBoundingClientRect();
    const viewport = window.visualViewport;
    const x = viewport?.offsetLeft ?? 0;
    const y = viewport?.offsetTop ?? 0;
    const width = viewport?.width ?? document.documentElement.clientWidth;
    const height = viewport?.height ?? document.documentElement.clientHeight;
    const offscreen = anchor.right <= x || anchor.left >= x + width ||
      anchor.bottom <= y || anchor.top >= y + height;
    if (offscreen && popup.contains(document.activeElement)) button.focus({preventScroll: true});
    popup.hidden = offscreen;
    button.setAttribute("aria-expanded", String(!offscreen));
    if (offscreen) return;

    const margin = 8;
    const leftEdge = x + margin;
    const topEdge = y + margin;
    const availableWidth = width - 2 * margin;
    const availableHeight = height - 2 * margin;
    const rightEdge = leftEdge + availableWidth;
    const bottomEdge = topEdge + availableHeight;
    const below = Math.max(0, bottomEdge - Math.max(anchor.bottom, topEdge));
    const above = Math.max(0, Math.min(anchor.top, bottomEdge) - topEdge);

    // The popup padding bridges the gap between the button and the text.
    popup.style.setProperty("--panel-description-max-width", availableWidth + "px");
    const bridge = popup.offsetHeight - content.offsetHeight;
    const naturalHeight = content.scrollHeight + content.offsetHeight - content.clientHeight + bridge;
    const placeAbove = below < naturalHeight && above > below;
    popup.toggleAttribute("data-above", placeAbove);
    popup.style.setProperty("--panel-description-max-height", Math.max(0, (placeAbove ? above : below) - bridge) + "px");
    const center = anchor.left + anchor.width / 2;
    const popupWidth = popup.getBoundingClientRect().width;
    const left = Math.max(leftEdge, Math.min(center - popupWidth / 2, rightEdge - popupWidth));
    popup.style.left = left + "px";
    popup.style.top = (placeAbove ? Math.min(anchor.top, bottomEdge) - popup.offsetHeight : Math.max(anchor.bottom, topEdge)) + "px";
    popup.style.setProperty("--panel-description-arrow-x", Math.max(margin, Math.min(popupWidth - margin, center - left)) + "px");
    if (content.scrollHeight > content.clientHeight) content.tabIndex = 0;
    else content.removeAttribute("tabindex");
  }

  function open(description) {
    if (active === description) return;
    close();
    active = description;
    position();
  }

  for (const wrapper of document.querySelectorAll(".panel-description")) {
    const button = wrapper.querySelector(".panel-description-button");
    const popup = document.getElementById(button.getAttribute("aria-controls"));
    const description = {wrapper, button, popup, content: popup.querySelector(".panel-description-text")};
    if (popup.hasAttribute("popover")) {
      // Tables use native disclosure until hover, focus and pinning are ready.
      popup.hidden = true;
      popup.removeAttribute("popover");
      button.removeAttribute("popovertarget");
      button.setAttribute("aria-expanded", "false");
      wrapper.addEventListener("detailschange", () => {
        if (active !== description) return;
        if (wrapper.hidden) close();
        else position();
      });
    }
    let hovering = false;
    wrapper.addEventListener("pointerenter", event => {
      if (event.pointerType === "touch") return;
      hovering = true;
      open(description);
    });
    wrapper.addEventListener("pointerleave", event => {
      if (event.pointerType === "touch") return;
      hovering = false;
      if (active === description && !pinned && !wrapper.contains(document.activeElement)) close();
    });
    wrapper.addEventListener("focusin", event => {
      if (!wrapper.contains(event.relatedTarget)) open(description);
    });
    wrapper.addEventListener("focusout", event => {
      if (active === description && !pinned && !hovering && !wrapper.contains(event.relatedTarget)) close();
    });
    button.addEventListener("click", () => {
      if (active === description && pinned) close();
      else {
        open(description);
        pinned = true;
      }
    });
  }

  document.addEventListener("click", event => {
    if (active && !active.wrapper.contains(event.target)) close();
  });
  document.addEventListener("keydown", event => {
    if (event.key !== "Escape" || !active) return;
    if (active.popup.contains(document.activeElement)) active.button.focus({preventScroll: true});
    close();
  });
  window.addEventListener("resize", position);
  window.addEventListener("scroll", position, true);
  window.visualViewport?.addEventListener("resize", position);
  window.visualViewport?.addEventListener("scroll", position);
  document.addEventListener("htmx:afterSwap", position);
})();
