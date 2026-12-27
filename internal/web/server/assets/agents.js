(() => {
  'use strict';

  const byID = id => document.getElementById(id);
  const search = byID('search'), environment = byID('env'), groupFilter = byID('group');
  const order = byID('order'), expand = byID('expand'), refresh = byID('refresh');
  const results = byID('results'), reset = byID('reset');
  const compare = new Intl.Collator('en', {numeric: true}).compare;

  // Keep the native links and their exact bookmark queries. Only the headings change.
  const table = document.createElement('table');
  table.setAttribute('aria-label', 'All matching agents');
  const heading = results.querySelector('thead');
  table.append(heading);
  const groups = Array.from(results.querySelectorAll('.grouped'), (section, index) => {
    const summary = section.querySelector('summary');
    const toggle = document.createElement('button');
    toggle.id = 'group-' + index;
    toggle.className = 'groupbar';
    toggle.dataset.group = summary.dataset.group;
    toggle.append(...summary.childNodes);
    const body = section.querySelector('tbody');
    body.setAttribute('aria-labelledby', toggle.id);
    const cell = document.createElement('th');
    cell.scope = 'rowgroup';
    cell.colSpan = heading.rows[0].cells.length;
    cell.append(toggle);
    body.insertRow(0).append(cell);
    const group = {body, toggle, name: toggle.dataset.group, open: section.open};
    group.rows = Array.from(body.querySelectorAll('.agent-row'), row => ({
      row, group, id: row.dataset.id,
      env: row.querySelector('.env').textContent,
      description: row.querySelector('.description')?.textContent || '',
      endpoint: row.querySelector('.server-cell code').textContent,
      status: 'checking', source: '', lastSuccess: null,
    }));
    toggle.onclick = () => {
      disclose(group, !group.open);
      updateExpandButton();
    };
    return group;
  });
  groups.sort((a, b) => compare(a.name, b.name));
  for (const group of groups) table.append(group.body);
  results.replaceChildren(table);

  const agents = groups.flatMap(group => group.rows);
  for (const env of [...new Set(agents.map(agent => agent.env))].sort(compare)) {
    environment.add(new Option(env, env));
  }
  for (const group of groups) groupFilter.add(new Option(group.name, group.name));

  function disclose(group, open) {
    group.open = open;
    group.toggle.setAttribute('aria-expanded', open);
    for (const agent of group.rows) agent.row.hidden = !open || !agent.matches;
  }
  function allExpanded() {
    return groups.every(group => group.body.hidden || group.open);
  }
  function updateExpandButton() {
    const allOpen = allExpanded();
    expand.title = allOpen ? 'Collapse all' : 'Expand all';
    expand.setAttribute('aria-label', expand.title);
    expand.querySelector('path').setAttribute('d', allOpen
      ? 'm6.5 3 5.5 5.5L17.5 3M6.5 21l5.5-5.5 5.5 5.5' : 'm6.5 8 5.5-5.5L17.5 8M6.5 16l5.5 5.5 5.5-5.5');
  }
  expand.onclick = () => {
    const open = !allExpanded();
    for (const group of groups) if (!group.body.hidden) disclose(group, open);
    updateExpandButton();
  };

  let filtered = false, terms = [];
  function filterGroup(group) {
    let count = 0;
    for (const agent of group.rows) {
      const text = [agent.id, agent.description, agent.endpoint, agent.source, agent.env, group.name].join(' ').toLowerCase();
      agent.matches = (!groupFilter.value || groupFilter.value === group.name) &&
        (!environment.value || environment.value === agent.env) && terms.every(term => text.includes(term));
      if (agent.matches) count++;
    }
    group.body.hidden = count === 0;
    group.toggle.querySelector('small').textContent = '(' + count + ')';
    disclose(group, group.open);
  }
  function updateResults(focused) {
    const empty = groups.every(group => group.body.hidden);
    if (results.hidden !== empty) {
      results.hidden = expand.hidden = order.hidden = empty;
      reset.hidden = !empty;
      const status = byID('empty-status');
      if (empty) status.appendChild(document.createElement('h2')).textContent = 'No matching agents';
      else status.replaceChildren();
    }
    updateExpandButton();
    if (focused?.closest('[hidden]')) search.focus();
    if (trigger?.closest('[hidden]')) hideTime();
  }
  function filtersChanged() {
    const focused = document.activeElement;
    terms = search.value.trim().toLowerCase().split(/\s+/).filter(Boolean);
    const active = !!(terms.length || environment.value || groupFilter.value);
    for (const group of groups) {
      if (!filtered) group.unfilteredOpen = group.open;
      group.open = active || group.unfilteredOpen;
      filterGroup(group);
    }
    filtered = active;
    byID('clear').hidden = !environment.value && !groupFilter.value;
    byID('clear-search').hidden = !search.value;
    updateResults(focused);
  }
  search.oninput = environment.onchange = groupFilter.onchange = filtersChanged;
  byID('clear').onclick = reset.onclick = () => {
    environment.value = groupFilter.value = '';
    byID('clear-search').click();
  };
  byID('clear-search').onclick = () => {
    search.value = '';
    filtersChanged();
    search.focus();
  };
  document.addEventListener('keydown', event => {
    if (event.key === 'Escape') hideTime();
    if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey ||
        event.target.matches('input,select,textarea') || event.target.isContentEditable) return;
    event.preventDefault();
    search.focus();
    search.select();
  });

  let sort = 'id', direction = 1;
  function sortRows({body, rows}) {
    rows.sort((a, b) => {
      if (sort === 'status' && a.status !== b.status) {
        if (a.status === 'checking') return 1;
        if (b.status === 'checking') return -1;
      }
      return direction * compare(a[sort], b[sort]) || compare(a.id, b.id);
    });
    const focus = document.activeElement;
    rows.forEach(({row}, i) => {
      // The row-group heading is always first.
      if (body.rows[i + 1] !== row) body.insertBefore(row, body.rows[i + 1]);
    });
    if (body.contains(focus) && document.activeElement !== focus) focus.focus({preventScroll: true});
  }
  const headers = heading.querySelectorAll('[data-sort]');
  const arrow = byID('sort-arrow').content.firstElementChild;
  function sortBy(key, dir) {
    sort = key;
    direction = dir;
    for (const header of headers) {
      if (header.dataset.sort === key) {
        header.setAttribute('aria-sort', dir === 1 ? 'ascending' : 'descending');
        header.firstElementChild.append(arrow);
      } else header.removeAttribute('aria-sort');
    }
    order.value = key + ':' + dir;
    groups.forEach(sortRows);
  }
  for (const header of headers) {
    const key = header.dataset.sort;
    const label = {endpoint: 'Endpoint', source: 'Source'}[key] || header.textContent;
    order.add(new Option(key === 'status' ? 'DOWN first' : label + ' A–Z', key + ':1'));
    order.add(new Option(key === 'status' ? 'UP first' : label + ' Z–A', key + ':-1'));
    const button = document.createElement('button');
    button.title = 'Sort by ' + header.textContent;
    button.textContent = header.textContent;
    button.onclick = () => sortBy(key, key === sort ? -direction : 1);
    header.replaceChildren(button);
  }
  order.onchange = () => {
    const [key, dir] = order.value.split(':');
    sortBy(key, Number(dir));
  };

  const note = byID('source-note');
  let trigger = null, pinned = false;
  function hideTime() {
    trigger?.setAttribute('aria-expanded', 'false');
    trigger = null;
    pinned = false;
    note.hidden = true;
  }
  function showTime(button, pin = false) {
    if (button !== trigger) hideTime();
    trigger = button;
    pinned ||= pin;
    button.setAttribute('aria-expanded', 'true');
    const time = note.querySelector('time');
    time.dateTime = button.dataset.verified;
    time.textContent = button.dataset.local;
    note.hidden = false;
    positionTime();
  }
  function positionTime() {
    const box = trigger.getBoundingClientRect();
    const left = Math.min(innerWidth - note.offsetWidth - 10, box.right - note.offsetWidth);
    note.style.left = Math.max(10, left) + 'px';
    note.style.top = (box.bottom + 8 + note.offsetHeight < innerHeight ? box.bottom + 6 : box.top - note.offsetHeight - 6) + 'px';
  }
  results.onpointerover = event => {
    const button = event.target.closest('.source-time');
    if (button && event.pointerType === 'mouse' && !pinned) showTime(button);
  };
  results.onpointerout = event => {
    if (trigger && !pinned && trigger.contains(event.target) && !trigger.contains(event.relatedTarget) &&
        !trigger.matches(':focus-visible')) hideTime();
  };
  results.addEventListener('focusin', event => {
    if (event.target.matches('.source-time')) showTime(event.target);
  });
  results.addEventListener('focusout', event => {
    if (event.target === trigger) hideTime();
  });
  document.addEventListener('pointerdown', event => {
    if (!trigger || trigger.contains(event.target)) return;
    // Keep focus on the button when tapping its displayed verification time.
    if (note.contains(event.target)) event.preventDefault();
    else hideTime();
  });
  window.addEventListener('scroll', () => {
    if (!trigger) return;
    // Tabbing to a button can scroll the page after focusin.
    if (trigger === document.activeElement) positionTime();
    else hideTime();
  }, {passive: true});
  window.addEventListener('resize', hideTime);
  results.onclick = event => {
    const time = event.target.closest('.source-time');
    if (time) {
      if (pinned && trigger === time) hideTime();
      else showTime(time, true);
      return;
    }
    const row = event.target.closest('.agent-row');
    if (!row || event.target.closest('a,button,.self-cell') || window.getSelection()?.toString()) return;
    const link = row.querySelector('a');
    if (event.ctrlKey || event.metaKey || event.shiftKey) window.open(link.href, '_blank', 'noopener');
    else link.click();
  };

  function updateSelf(row, state) {
    const cell = row.querySelector('.self-cell');
    const previous = cell.querySelector('.self-icon');
    const hint = state === 'enabled' ? 'View' : state === 'disabled' ? 'Disabled'
      : state === 'unavailable' ? 'Unavailable' : 'Unsupported';
    if (previous.title === hint) return;
    const icon = document.createElement(state === 'enabled' ? 'a' : 'span');
    if (state === 'enabled') icon.setAttribute('href', cell.dataset.url);
    else icon.setAttribute('role', 'img');
    icon.className = 'self-icon';
    icon.title = hint;
    icon.setAttribute('aria-label', hint);
    icon.append(previous.querySelector('svg'));
    if (previous === document.activeElement) row.querySelector('.agent-link').focus();
    previous.replaceWith(icon);
  }

  function timestamp(element, date) {
    element.dateTime = date.toISOString();
    element.title = date.toLocaleString();
    element.textContent = date.toTimeString().slice(0, 8);
  }
  function publish(agent, result) {
    const {row} = agent;
    // A missing or malformed response cannot erase a verified address.
    // An explicit DOWN with neither metadata field clears history after a restart.
    const verified = (result?.status === 'UP' || result?.status === 'DOWN') &&
      typeof result.source === 'string' && result.source.trim() &&
      typeof result.last_success === 'string' && Number.isFinite(Date.parse(result.last_success));
    if (verified) {
      agent.source = result.source;
      agent.lastSuccess = new Date(result.last_success);
    } else if (result?.status === 'DOWN' && result.source === undefined && result.last_success === undefined) {
      agent.source = '';
      agent.lastSuccess = null;
    }
    agent.status = verified && result.status === 'UP' ? 'up' : 'down';
    updateSelf(row, agent.status === 'up' ? result.self_monitoring : 'unavailable');
    const status = row.querySelector('.status');
    status.className = 'status ' + agent.status;
    status.title = agent.status.toUpperCase();
    status.setAttribute('aria-label', status.title);
    status.querySelector('path').setAttribute('d', agent.status === 'up'
      ? 'M4.7 8.1 7 10.4 11.4 5.8' : 'M5.6 5.6l4.8 4.8m0-4.8-4.8 4.8');
    const source = row.querySelector('.db');
    source.textContent = agent.source || 'Unavailable';
    source.classList.toggle('unavailable', !agent.source);
    const history = row.querySelector('.source-time');
    const wasFocused = history === document.activeElement;
    history.hidden = agent.status !== 'down' || !agent.lastSuccess;
    if (history.hidden) {
      if (history === trigger) hideTime();
      if (wasFocused) row.querySelector('a').focus();
    } else {
      const date = agent.lastSuccess;
      history.dataset.verified = date.toISOString();
      history.dataset.local = date.toLocaleDateString() + ', ' + date.toTimeString().slice(0, 8);
      history.setAttribute('aria-label', 'Source last verified ' + history.dataset.local);
    }
    if (sort === 'status' || sort === 'source') sortRows(agent.group);
    // Only a source change can affect search. Avoid re-filtering the fleet on each check.
    if (terms.length) {
      const focused = document.activeElement;
      filterGroup(agent.group);
      updateResults(focused);
    }
    // Any result can move the row with the open verification time.
    if (history === trigger) showTime(history);
    else if (trigger) positionTime();
  }

  const interval = Number(document.body.dataset.interval) * 1000;
  let active, timer, due = 0;
  function schedule() {
    clearTimeout(timer);
    if (document.hidden || active) return;
    const remaining = due - Date.now();
    if (remaining <= 0) return checkAll();
    timer = setTimeout(schedule, Math.min(remaining, 2147483647));
  }
  async function checkAll(manual = false) {
    if (document.hidden || active) return;
    clearTimeout(timer);
    active = new AbortController();
    const {signal} = active;
    refresh.disabled = true;
    if (manual) refresh.setAttribute('aria-busy', 'true');
    // Workers share one cursor. A stalled agent occupies just one slot.
    let next = 0;
    async function worker() {
      while (!signal.aborted && next < agents.length) {
        const agent = agents[next++];
        let result;
        try {
          const response = await fetch('/agents/' + encodeURIComponent(agent.id) + '/status', {signal, cache: 'no-store'});
          if (response.ok) result = await response.json();
        } catch {
          // Treat failed frontend requests independently of the rest of the pass.
        }
        if (!signal.aborted) publish(agent, result);
      }
    }
    await Promise.all(Array.from({length: Math.min(6, agents.length)}, worker));
    if (signal.aborted) return;
    clearActiveCheck();
    const finished = new Date();
    timestamp(byID('checked'), finished);
    due = finished.getTime() + interval;
    schedule();
  }
  refresh.onclick = () => checkAll(true);
  function clearActiveCheck() {
    active = null;
    refresh.disabled = false;
    refresh.removeAttribute('aria-busy');
  }
  function stop() {
    clearTimeout(timer);
    active?.abort();
    clearActiveCheck();
    due = 0;
  }
  function visibilityChanged() {
    if (document.hidden && active) stop();
    else schedule();
  }
  window.addEventListener('pagehide', () => {
    document.removeEventListener('visibilitychange', visibilityChanged);
    stop();
  });
  window.addEventListener('pageshow', event => {
    if (!event.persisted) return;
    document.addEventListener('visibilitychange', visibilityChanged);
    schedule();
  });
  document.addEventListener('visibilitychange', visibilityChanged);

  document.querySelector('.filters').hidden = document.querySelector('.actions').hidden = false;
  const root = document.documentElement, bar = byID('heading');
  function fitHeader() {
    const height = bar.offsetHeight;
    const pinned = root.clientWidth > 710 && root.clientHeight - height > 330;
    root.classList.toggle('pinned', pinned);
    root.style.setProperty('--pin', pinned ? height + 'px' : '0px');
    const width = search.offsetWidth;
    search.placeholder = width < 172 ? 'Search' : width < 250 ? 'Search agents' :
      width < 287 ? 'Search agents or hosts' : 'Search agents, hosts or databases';
  }
  const resize = new ResizeObserver(fitHeader);
  resize.observe(bar);
  resize.observe(search);
  window.addEventListener('resize', fitHeader);
  sortBy(sort, direction);
  filtersChanged();
  fitHeader();
  schedule();
})();
