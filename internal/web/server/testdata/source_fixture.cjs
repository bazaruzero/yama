const {createHash} = require('node:crypto');

const sourceHeader = 'Yama-Source-ID';

function descriptor(host, port, database) {
  const uint32 = value => {
    const bytes = Buffer.alloc(4);
    bytes.writeUInt32BE(value);
    return bytes;
  };
  const hostBytes = Buffer.from(host), databaseBytes = Buffer.from(database);
  const source_id = createHash('sha256').update(Buffer.concat([
    Buffer.from('yama-source-v1\0'), uint32(hostBytes.length), hostBytes,
    uint32(port), uint32(databaseBytes.length), databaseBytes,
  ])).digest('hex');
  return {host, port, database, source_id};
}

const fixtureSource = descriptor('fixture.postgres', 5432, 'observations');

function serveSource(url, response, current = fixtureSource) {
  if (url.pathname !== '/api/v1/source') return false;
  if (!current) response.writeHead(503).end();
  else response.writeHead(200, {'Content-Type': 'application/json'}).end(JSON.stringify(current));
  return true;
}

function pointHeaders(current = fixtureSource) {
  return {'Content-Type': 'application/json', [sourceHeader]: current.source_id};
}

module.exports = {descriptor, fixtureSource, pointHeaders, serveSource, sourceHeader};
