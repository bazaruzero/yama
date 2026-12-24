const assert = require('node:assert/strict');
const http = require('node:http');
const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rmdir, unlink, writeFile} = require('node:fs/promises');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {setTimeout: delay} = require('node:timers/promises');
const {descriptor, pointHeaders, serveSource, sourceHeader} = require('./source_fixture.cjs');

const host = '127.0.0.1';
const family = 'wait_activity';
const first = descriptor('db-a.test', 5432, 'observations-a');
const second = descriptor('db-b.test', 5432, 'observations-b');
const from = '2026-01-01T00:00:00Z';
const to = '2026-01-01T01:00:00Z';
const view = '/agents/default/?' + new URLSearchParams({from, to, refresh: 'off'});
const times = [10, 20, 30, 40, 50].map(minute => new Date(Date.parse(from) + minute * 60_000).toISOString());
const sample = times.map((timestamp, i) => snapshot(timestamp, [
  [['CPU', 1], ['IO', 1], ['Lock', 8]],
  [['CPU', 2], ['IO', 1]],
  [['CPU', 1], ['IO', 1], ['Lock', 4]],
  [],
  [['CPU', 0]],
][i]));
const alternate = times.map(timestamp => snapshot(timestamp, [['CPU', 9], ['Timeout', 3]]));

function snapshot(timestamp, rows, value_type = 'gauge') {
  return {timestamp, value_type, observations: rows.map(([key, value]) => ({key, value})).sort((a, b) =>
    Buffer.compare(Buffer.from(a.key), Buffer.from(b.key)))};
}

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

// A zoom boundary can fall a few nanoseconds past a stored millisecond.
// Date.parse alone would let an out-of-range snapshot through to the client.
function nanos(timestamp) {
  const milliseconds = Date.parse(timestamp);
  if (!Number.isFinite(milliseconds)) return null;
  const remainder = timestamp.match(/\.\d{3}(\d{1,6})/)?.[1] ?? '';
  return BigInt(milliseconds) * 1000000n + BigInt(remainder.padEnd(6, '0'));
}

async function launch(t, owner = family, {columns, namedColumns = false, namedStack = false, graphsYAML, resetFamily} = {}) {
  const requests = [];
  let current = first, frames = sample, resets = [], processWeb;
  const agent = http.createServer({maxHeaderSize: 512 * 1024}, (req, res) => {
    const url = new URL(req.url, 'http://' + host);
    if (serveSource(url, res, current)) {
      requests.push({kind: 'discover', current: current.source_id});
      return;
    }
    const dynamic = url.pathname === '/api/v1/dynamic/snapshots';
    const balance = url.pathname === '/api/v1/metrics/balance/data';
    const waitKey = namedStack && /^\/api\/v1\/metrics\/we\.(CPU|IO|Lock|LWLock)\/data$/.exec(url.pathname)?.[1];
    if (!dynamic && !balance && !waitKey && url.pathname !== '/api/v1/metrics/total/data') return res.writeHead(404).end();
    const source = url.searchParams.get('source');
    const from = url.searchParams.get('from'), to = url.searchParams.get('to');
    requests.push({kind: dynamic ? 'dynamic' : 'point', source, current: current.source_id, from, to,
      family: url.searchParams.get('family')});
    if (source !== current.source_id) return res.writeHead(409, {[sourceHeader]: current.source_id}).end();
    const lower = nanos(from), upper = nanos(to);
    if (lower === null || upper === null) return res.writeHead(400).end();
    const name = url.searchParams.get('family');
    const history = !dynamic || name === owner ? frames : name === resetFamily ? resets : [];
    const inRange = history.filter(frame => {
      const stamp = nanos(frame.timestamp);
      return stamp !== null && stamp >= lower && stamp <= upper;
    });
    let points;
    if (waitKey) {
      points = inRange.flatMap(snap => snap.observations.filter(point => point.key === waitKey)
        .map(point => ({timestamp: snap.timestamp, value: point.value})));
    } else if (balance) {
      points = inRange.filter(s => s.timestamp === times[0] || s.timestamp === times[2])
        .map(s => ({timestamp: s.timestamp, value: s.timestamp === times[0] ? -2 : -1.25}));
    } else {
      points = inRange.map(s => ({timestamp: s.timestamp,
        value: s.observations.reduce((sum, point) => sum + point.value, 0)}));
    }
    const payload = dynamic ? {family: name, snapshots: inRange} : points;
    res.writeHead(200, pointHeaders(current)).end(JSON.stringify(payload));
  });

  const scratch = await mkdtemp(path.join(tmpdir(), 'yama-dynamic-browser-'));
  const config = path.join(scratch, 'webui.yaml'), graphs = path.join(scratch, 'graphs.yaml');
  t.after(async () => {
    if (processWeb?.pid && processWeb.exitCode === null) {
      const exited = once(processWeb, 'exit');
      processWeb.kill();
      await exited;
    }
    if (agent.listening) await new Promise(resolve => agent.close(resolve));
    for (const file of [config, graphs]) await unlink(file).catch(err => { if (err.code !== 'ENOENT') throw err; });
    await rmdir(scratch);
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  try {
    await writeFile(config, 'agent:\n  host: ' + host + '\n  port: ' + agentPort +
      '\nui:\n  listen: ' + host + ':' + port + '\nrefresh:\n  interval: 5s\n');
    const mode = columns === undefined ? '' : '\n    column_chart: ' + columns;
    const named = namedColumns ? '[total, balance]\n    column_chart: true' : 'total';
    const namedGraph = namedStack ? `  - name: Wait Event Types
    column_chart: true
    metric:
      - {name: we.CPU, color_hex: "#3EA31C"}
      - {name: we.IO, color_hex: "#264CC7"}
      - {name: we.Lock, color_hex: "#F72107"}
` : '  - name: Total\n    metric: ' + named + '\n';
    await writeFile(graphs, graphsYAML ?? ('graphs:\n  - name: Wait activity\n    family: ' + JSON.stringify(owner) +
      mode + '\n' + namedGraph));
  } finally {
    await new Promise(resolve => reservation.close(resolve));
  }

  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  processWeb = spawn(binary, ['--config', config, '--graphs', graphs], {windowsHide: true});
  let stderr = '', startupError;
  processWeb.stderr.on('data', bytes => { stderr += bytes; });
  processWeb.on('error', err => { startupError = err; });
  const deadline = Date.now() + 5000;
  while (!stderr.includes('dashboard listening')) {
    if (startupError) throw startupError;
    if (processWeb.exitCode !== null || Date.now() > deadline) throw new Error(stderr || 'Startup timeout');
    await delay(30);
  }

  return {
    origin: 'http://' + host + ':' + port,
    requests,
    useSource(value) {
      assert.ok(value === first || value === second);
      current = value;
      frames = current === first ? sample : alternate;
      resets = [];
    },
    useSnapshots(snapshots, markers = []) { frames = snapshots; resets = markers; },
    reset() { current = first; frames = sample; resets = []; requests.length = 0; },
  };
}

module.exports = {family, first, second, from, to, times, view, sample, snapshot, launch};
