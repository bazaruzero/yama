const {spawn} = require('node:child_process');
const {once} = require('node:events');
const {mkdtemp, rmdir, unlink, writeFile} = require('node:fs/promises');
const http = require('node:http');
const {tmpdir} = require('node:os');
const path = require('node:path');
const {setTimeout: delay} = require('node:timers/promises');

const host = '127.0.0.1';

async function listen(server) {
  server.listen(0, host);
  await once(server, 'listening');
  return server.address().port;
}

async function launch(t, graphs, agentRequest) {
  const agent = http.createServer(agentRequest);
  const scratch = await mkdtemp(path.join(tmpdir(), 'yama-dashboard-browser-'));
  const config = path.join(scratch, 'webui.yaml'), panels = path.join(scratch, 'graphs.yaml');
  let web;
  t.after(async () => {
    if (web?.pid && web.exitCode === null) {
      const ended = once(web, 'exit');
      web.kill();
      await ended;
    }
    await new Promise(resolve => agent.close(resolve));
    for (const file of [config, panels]) await unlink(file);
    await rmdir(scratch);
  });
  const agentPort = await listen(agent);
  const reservation = http.createServer();
  const port = await listen(reservation);
  await new Promise(resolve => reservation.close(resolve));
  await writeFile(config, JSON.stringify({agent: {host, port: agentPort}, ui: {listen: host + ':' + port}}));
  await writeFile(panels, JSON.stringify({graphs}));
  const binary = process.env.YAMA_WEB_BINARY || path.resolve(__dirname, '../../../../bin',
    process.platform === 'win32' ? 'yama-web.exe' : 'yama-web');
  web = spawn(binary, ['--config', config, '--graphs', panels], {windowsHide: true});
  let stderr = '', startupError;
  web.stderr.on('data', bytes => { stderr += bytes; });
  web.on('error', err => { startupError = err; });
  const deadline = Date.now() + 5000;
  while (!stderr.includes('dashboard listening')) {
    if (startupError) throw startupError;
    if (web.exitCode !== null || Date.now() > deadline) throw new Error(stderr || 'Startup timeout');
    await delay(30);
  }
  return 'http://' + host + ':' + port;
}

module.exports = {launch};
