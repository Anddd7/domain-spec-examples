const http = require("node:http");
const assert = require("node:assert/strict");
const test = require("node:test");

const { createGatewayServer } = require("./server");

async function startServer(server) {
  await new Promise((resolve) => server.listen(0, "127.0.0.1", resolve));
  const address = server.address();
  return `http://127.0.0.1:${address.port}`;
}

async function closeServer(server) {
  await new Promise((resolve, reject) => {
    server.close((error) => {
      if (error) {
        reject(error);
        return;
      }
      resolve();
    });
  });
}

function createUpstreamServer(handler) {
  return http.createServer(handler);
}

test("forwards /products requests to PBM and returns upstream response", async () => {
  const pbm = createUpstreamServer((req, res) => {
    assert.equal(req.url, "/products?tenantId=t1");
    res.statusCode = 201;
    res.setHeader("content-type", "application/json");
    res.end('{"ok":true,"target":"pbm"}');
  });

  const tac = createUpstreamServer((req, res) => {
    res.statusCode = 500;
    res.end("unexpected");
  });

  const pbmUrl = await startServer(pbm);
  const tacUrl = await startServer(tac);
  const gateway = createGatewayServer({
    port: 0,
    pbmUpstreamBaseUrl: pbmUrl,
    tacUpstreamBaseUrl: tacUrl,
    requestTimeoutMs: 500,
  });
  const gatewayUrl = await startServer(gateway);

  const response = await fetch(`${gatewayUrl}/products?tenantId=t1`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: '{"name":"p"}',
  });

  assert.equal(response.status, 201);
  assert.equal(await response.text(), '{"ok":true,"target":"pbm"}');

  await closeServer(gateway);
  await closeServer(pbm);
  await closeServer(tac);
});

test("forwards /tenant-access requests to TAC and returns upstream response", async () => {
  const pbm = createUpstreamServer((req, res) => {
    res.statusCode = 500;
    res.end("unexpected");
  });

  const tac = createUpstreamServer((req, res) => {
    assert.equal(req.url, "/tenant-access/verify");
    res.statusCode = 200;
    res.setHeader("content-type", "application/json");
    res.end('{"allowed":true}');
  });

  const pbmUrl = await startServer(pbm);
  const tacUrl = await startServer(tac);
  const gateway = createGatewayServer({
    port: 0,
    pbmUpstreamBaseUrl: pbmUrl,
    tacUpstreamBaseUrl: tacUrl,
    requestTimeoutMs: 500,
  });
  const gatewayUrl = await startServer(gateway);

  const response = await fetch(`${gatewayUrl}/tenant-access/verify`, {
    method: "POST",
    headers: { "content-type": "application/json" },
    body: '{"tenantId":"t1","actorId":"u1"}',
  });

  assert.equal(response.status, 200);
  assert.equal(await response.text(), '{"allowed":true}');

  await closeServer(gateway);
  await closeServer(pbm);
  await closeServer(tac);
});

test("returns deterministic 404 for unmatched route", async () => {
  const pbm = createUpstreamServer((req, res) => {
    res.statusCode = 200;
    res.end("ok");
  });

  const tac = createUpstreamServer((req, res) => {
    res.statusCode = 200;
    res.end("ok");
  });

  const pbmUrl = await startServer(pbm);
  const tacUrl = await startServer(tac);
  const gateway = createGatewayServer({
    port: 0,
    pbmUpstreamBaseUrl: pbmUrl,
    tacUpstreamBaseUrl: tacUrl,
    requestTimeoutMs: 500,
  });
  const gatewayUrl = await startServer(gateway);

  const response = await fetch(`${gatewayUrl}/unknown`);
  const body = await response.json();

  assert.equal(response.status, 404);
  assert.equal(body.error, "route-not-found");

  await closeServer(gateway);
  await closeServer(pbm);
  await closeServer(tac);
});

test("returns deterministic 504 for upstream timeout", async () => {
  const pbm = createUpstreamServer((req, res) => {
    setTimeout(() => {
      res.statusCode = 200;
      res.end("late");
    }, 150);
  });

  const tac = createUpstreamServer((req, res) => {
    res.statusCode = 200;
    res.end("ok");
  });

  const pbmUrl = await startServer(pbm);
  const tacUrl = await startServer(tac);
  const gateway = createGatewayServer({
    port: 0,
    pbmUpstreamBaseUrl: pbmUrl,
    tacUpstreamBaseUrl: tacUrl,
    requestTimeoutMs: 30,
  });
  const gatewayUrl = await startServer(gateway);

  const response = await fetch(`${gatewayUrl}/products`);
  const body = await response.json();

  assert.equal(response.status, 504);
  assert.equal(body.error, "upstream-timeout");

  await closeServer(gateway);
  await closeServer(pbm);
  await closeServer(tac);
});

test("returns deterministic 502 for upstream connectivity failure", async () => {
  const tac = createUpstreamServer((req, res) => {
    res.statusCode = 200;
    res.end("ok");
  });

  const tacUrl = await startServer(tac);
  const gateway = createGatewayServer({
    port: 0,
    pbmUpstreamBaseUrl: "http://127.0.0.1:9",
    tacUpstreamBaseUrl: tacUrl,
    requestTimeoutMs: 100,
  });
  const gatewayUrl = await startServer(gateway);

  const response = await fetch(`${gatewayUrl}/products`);
  const body = await response.json();

  assert.equal(response.status, 502);
  assert.equal(body.error, "upstream-unreachable");

  await closeServer(gateway);
  await closeServer(tac);
});
