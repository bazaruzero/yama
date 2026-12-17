(() => {
  'use strict';

  const byID = id => document.getElementById(id);
  const search = byID('search'), environment = byID('env'), groupFilter = byID('group');
  const statusButtons = document.querySelectorAll('[data-state]');
  const order = byID('order'), expand = byID('expand'), refresh = byID('refresh');
  const compare = new Intl.Collator('en', {numeric: true}).compare;
  const groups = Array.from(document.querySelectorAll('.grouped'), section => {
    const toggle = section.querySelector('.groupbar');
    const rows = Array.from(section.querySelectorAll('tbody tr'), row => ({
      row, id: row.dataset.id,
      env: row.querySelector('.env').textContent,
      description: row.querySelector('.description')?.textContent || '',
      endpoint: row.querySelector('.server-cell span:last-child').textContent,
      status: 'checking', source: '', lastSuccess: null,
    }));
    return {section, toggle, name: toggle.dataset.group, rows};
  });
  groups.sort((a, b) => compare(a.name, b.name));
  for (const group of groups) byID('results').append(group.section);
  const agents = groups.flatMap(group => group.rows);
  for (const env of [...new Set(agents.map(agent => agent.env))].sort(compare)) {
    environment.add(new Option(env, env));
  }
  for (const group of groups) groupFilter.add(new Option(group.name, group.name));

  let statusFilter = 'all';
  function allExpanded() {
    return groups.every(({section}) => section.hidden || section.open);
  }
  function updateExpandButton() {
    const allOpen = allExpanded();
    expand.querySelector('span').textContent = allOpen ? 'Collapse all' : 'Expand all';
    expand.querySelector('path').setAttribute('d', allOpen
      ? 'm6 3 6 6 6-6m-12 18 6-6 6 6' : 'm6 9 6-6 6 6m-12 6 6 6 6-6');
  }
  expand.onclick = () => {
    const open = !allExpanded();
    for (const {section} of groups) if (!section.hidden) section.open = open;
  };
  for (const {section} of groups) section.ontoggle = updateExpandButton;

  const count = (n, label) => n + ' ' + label + (n === 1 ? '' : 's');
  const searchHint = search.placeholder;
  const emptyActions = byID('empty-actions');
  let filtered = false;
  function applyFilters(edited = false) {
    const focused = document.activeElement;
    const terms = search.value.trim().toLowerCase().split(/\s+/).filter(Boolean);
    const wasFiltered = filtered;
    filtered = !!(terms.length || environment.value || groupFilter.value || statusFilter !== 'all');
    const totals = {all: 0, up: 0, down: 0, checking: 0};
    let hasResults = false;
    for (const group of groups) {
      // Save the original choices once. Health updates never change disclosure.
      if (edited) {
        if (!wasFiltered) group.unfilteredOpen = group.section.open;
        group.section.open = filtered || group.unfilteredOpen;
      }
      const matches = {all: 0, up: 0, down: 0, checking: 0};
      for (const agent of group.rows) {
        const text = [agent.id, agent.description, agent.endpoint, agent.source, agent.env, group.name].join(' ').toLowerCase();
        const included = (!groupFilter.value || groupFilter.value === group.name) &&
          (!environment.value || environment.value === agent.env) && terms.every(term => text.includes(term));
        if (included) {
          totals.all++;
          totals[agent.status]++;
        }
        agent.row.hidden = !included || (statusFilter !== 'all' && statusFilter !== agent.status);
        if (agent.row.hidden) continue;
        matches.all++;
        matches[agent.status]++;
      }
      group.section.hidden = matches.all === 0;
      if (group.section.hidden) continue;
      hasResults = true;
      group.toggle.querySelector('small').textContent = count(matches.all, 'agent');
      for (const state of ['up', 'down']) {
        const tally = group.toggle.querySelector('.tally.' + state);
        tally.hidden = !matches[state];
        tally.lastElementChild.textContent = matches[state] + ' ' + state.toUpperCase();
      }
    }
    for (const button of statusButtons) {
      button.setAttribute('aria-pressed', button.dataset.state === statusFilter);
      button.querySelector('.num').textContent = totals[button.dataset.state];
    }
    if (wasFiltered !== filtered) {
      byID('clear').hidden = !filtered;
      search.placeholder = filtered ? 'Search agents' : searchHint;
    }
    if (emptyActions.hidden !== hasResults) {
      emptyActions.hidden = hasResults;
      const status = byID('empty-status');
      if (hasResults) status.replaceChildren();
      else status.appendChild(document.createElement('h2')).textContent = 'No matching agents';
    }
    byID('sortBy').hidden = expand.hidden = !hasResults;
    updateExpandButton();
    if (focused?.closest('[hidden]')) {
      document.querySelector('[data-state][aria-pressed="true"]').focus();
    }
  }

  function filtersChanged() {
    applyFilters(true);
  }
  search.oninput = environment.onchange = groupFilter.onchange = filtersChanged;
  for (const button of statusButtons) {
    button.onclick = () => {
      statusFilter = button.dataset.state;
      filtersChanged();
    };
  }
  byID('clear').onclick = byID('reset').onclick = () => {
    environment.value = groupFilter.value = '';
    statusFilter = 'all';
    byID('clear-search').click();
  };
  byID('clear-search').onclick = () => {
    search.value = '';
    filtersChanged();
    search.focus();
  };
  document.addEventListener('keydown', event => {
    if (event.key !== '/' || event.ctrlKey || event.metaKey || event.altKey || event.target.matches('input,select')) return;
    event.preventDefault();
    search.focus();
    search.select();
  });

  let sort = 'id', direction = 1;
  function sortRows(group) {
    group.rows.sort((a, b) => direction * compare(a[sort], b[sort]) || compare(a.id, b.id));
    const body = group.section.querySelector('tbody');
    const focus = document.activeElement;
    group.rows.forEach(({row}, i) => {
      if (body.children[i] !== row) body.insertBefore(row, body.children[i]);
    });
    if (body.contains(focus) && document.activeElement !== focus) focus.focus({preventScroll: true});
  }
  const headers = document.querySelectorAll('[data-sort]');
  function sortBy(key, dir) {
    sort = key;
    direction = dir;
    for (const button of headers) {
      const active = button.dataset.sort === key;
      const header = button.closest('th');
      if (active) header.setAttribute('aria-sort', dir === 1 ? 'ascending' : 'descending');
      else header.removeAttribute('aria-sort');
      button.querySelector('path').setAttribute('d', !active ? 'm8 8 4-4 4 4m-8 8 4 4 4-4' :
        dir === 1 ? 'M12 20V4M5 11l7-7 7 7' : 'M12 4v16m-7-7 7 7 7-7');
    }
    order.value = key + ':' + dir;
    groups.forEach(sortRows);
  }
  for (const [key, label] of Object.entries({id: 'Agent', env: 'Environment', endpoint: 'Endpoint', source: 'Source', status: 'Status'})) {
    order.add(new Option(key === 'status' ? 'DOWN first' : label + ' A–Z', key + ':1'));
    order.add(new Option(key === 'status' ? 'UP first' : label + ' Z–A', key + ':-1'));
  }
  order.onchange = () => {
    const [key, dir] = order.value.split(':');
    sortBy(key, Number(dir));
  };
  for (const button of headers) {
    button.onclick = () => sortBy(button.dataset.sort, button.dataset.sort === sort ? -direction : 1);
  }
  byID('results').onclick = event => {
    const row = event.target.closest('tbody tr');
    if (!row || event.target.closest('a') || window.getSelection()?.toString()) return;
    const link = row.querySelector('a');
    if (event.ctrlKey || event.metaKey) window.open(link.href, '_blank', 'noopener');
    else link.click();
  };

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
    row.classList.toggle('down', agent.status === 'down');
    const status = row.querySelector('.status');
    status.className = 'status ' + agent.status;
    status.lastElementChild.textContent = agent.status.toUpperCase();
    const source = row.querySelector('.db');
    source.textContent = agent.source || 'Unavailable';
    source.classList.toggle('unavailable', !agent.source);
    const last = row.querySelector('.last');
    last.hidden = agent.status !== 'down' || !agent.lastSuccess;
    if (!last.hidden) timestamp(last.querySelector('time'), agent.lastSuccess);
    if (sort === 'status' || sort === 'source') sortRows(groups.find(g => g.rows.includes(agent)));
    applyFilters();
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
  sortBy(sort, direction);
  filtersChanged();
  schedule();
})();
