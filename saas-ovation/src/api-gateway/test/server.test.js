const http = require("node:http");
const test = require("node:test");
const assert = require("node:assert/strict");

const { createGatewayServer } = require("../src/server");

function listen(server) {
  return new Promise((resolve) => {
    server.listen(0, "127.0.0.1", () => {
      resolve(server.address());
    });
  });
}

function close(server) {
  return new Promise((resolve, reject) => {
    server.close((error) => {
      if (error) {
        reject(error);
        return;
      }

      resolve();
    });
  });
}

function sendJson(address, payload) {
  return new Promise((resolve, reject) => {
    const body = Buffer.from(JSON.stringify(payload));
    const request = http.request(
      {
        host: address.address,
        port: address.port,
        path: "/products",
        method: "POST",
        headers: {
          "content-type": "application/json",
          "content-length": String(body.length),
          "x-tenant-id": payload.tenantId,
        },
      },
      (response) => {
        const chunks = [];
        response.on("data", (chunk) => chunks.push(chunk));
        response.on("end", () => {
          resolve({
            statusCode: response.statusCode,
            body: JSON.parse(Buffer.concat(chunks).toString("utf8")),
          });
        });
      },
    );

    request.on("error", reject);
    request.end(body);
  });
}

test("Gateway_forwards_post_products_request_and_response", async () => {
  const downstreamServer = http.createServer((request, response) => {
    const chunks = [];

    request.on("data", (chunk) => chunks.push(chunk));
    request.on("end", () => {
      const payload = JSON.parse(Buffer.concat(chunks).toString("utf8"));
      assert.equal(request.method, "POST");
      assert.equal(request.url, "/products");
      assert.equal(request.headers["x-tenant-id"], "tenant-1");

      response.writeHead(201, { "content-type": "application/json" });
      response.end(
        JSON.stringify({
          productId: "product-1",
          tenantId: payload.tenantId,
          name: payload.name,
          description: payload.description,
        }),
      );
    });
  });

  const downstreamAddress = await listen(downstreamServer);
  const gatewayServer = createGatewayServer({
    targetBaseUrl: `http://${downstreamAddress.address}:${downstreamAddress.port}`,
  });
  const gatewayAddress = await listen(gatewayServer);

  try {
    const response = await sendJson(gatewayAddress, {
      tenantId: "tenant-1",
      name: "Project Alpha",
      description: "Initial product",
    });

    assert.equal(response.statusCode, 201);
    assert.deepEqual(response.body, {
      productId: "product-1",
      tenantId: "tenant-1",
      name: "Project Alpha",
      description: "Initial product",
    });
  } finally {
    await close(gatewayServer);
    await close(downstreamServer);
  }
});

test("Gateway_forwards_post_backlog_items_request_and_response", async () => {
  const downstreamServer = http.createServer((request, response) => {
    const chunks = [];

    request.on("data", (chunk) => chunks.push(chunk));
    request.on("end", () => {
      assert.equal(request.method, "POST");
      assert.equal(request.url, "/products/prd-1/backlog-items");

      response.writeHead(201, { "content-type": "application/json" });
      response.end(
        JSON.stringify({
          backlogItemId: "bli-1",
          productId: "prd-1",
          status: "Planned",
        }),
      );
    });
  });

  const downstreamAddress = await listen(downstreamServer);
  const gatewayServer = createGatewayServer({
    targetBaseUrl: `http://${downstreamAddress.address}:${downstreamAddress.port}`,
  });
  const gatewayAddress = await listen(gatewayServer);

  try {
    const body = Buffer.from(
      JSON.stringify({
        tenantId: "tenant-1",
        summary: "setup repo",
        storyPoints: 3,
        priority: 1,
      }),
    );

    const response = await new Promise((resolve, reject) => {
      const request = http.request(
        {
          host: gatewayAddress.address,
          port: gatewayAddress.port,
          path: "/products/prd-1/backlog-items",
          method: "POST",
          headers: {
            "content-type": "application/json",
            "content-length": String(body.length),
          },
        },
        (incoming) => {
          const chunks = [];
          incoming.on("data", (chunk) => chunks.push(chunk));
          incoming.on("end", () => {
            resolve({
              statusCode: incoming.statusCode,
              body: JSON.parse(Buffer.concat(chunks).toString("utf8")),
            });
          });
        },
      );
      request.on("error", reject);
      request.end(body);
    });

    assert.equal(response.statusCode, 201);
    assert.deepEqual(response.body, {
      backlogItemId: "bli-1",
      productId: "prd-1",
      status: "Planned",
    });
  } finally {
    await close(gatewayServer);
    await close(downstreamServer);
  }
});
