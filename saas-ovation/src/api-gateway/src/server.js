const http = require("node:http");

const BACKLOG_ITEMS_PATH = /^\/products\/[^/]+\/backlog-items$/;
const SPRINTS_PATH = /^\/products\/[^/]+\/sprints$/;
const SCHEDULE_PATH = /^\/products\/[^/]+\/backlog-items\/[^/]+\/schedule$/;
const COMMIT_PATH =
  /^\/products\/[^/]+\/sprints\/[^/]+\/backlog-items\/[^/]+\/commit$/;
const COMPLETE_PATH = /^\/products\/[^/]+\/backlog-items\/[^/]+\/complete$/;

function isProxyablePostPath(pathname) {
  if (pathname === "/products") {
    return true;
  }

  return (
    BACKLOG_ITEMS_PATH.test(pathname) ||
    SPRINTS_PATH.test(pathname) ||
    SCHEDULE_PATH.test(pathname) ||
    COMMIT_PATH.test(pathname) ||
    COMPLETE_PATH.test(pathname)
  );
}

function collectRequestBody(request) {
  return new Promise((resolve, reject) => {
    const chunks = [];

    request.on("data", (chunk) => chunks.push(chunk));
    request.on("end", () => resolve(Buffer.concat(chunks)));
    request.on("error", reject);
  });
}

function buildProxyHeaders(request, bodyLength) {
  const headers = { ...request.headers };

  delete headers.host;
  headers["content-length"] = String(bodyLength);

  return headers;
}

function proxyRequest(targetBaseUrl, request, response, body) {
  const targetUrl = new URL(request.url, targetBaseUrl);
  const outbound = http.request(
    targetUrl,
    {
      method: request.method,
      headers: buildProxyHeaders(request, body.length),
    },
    (downstreamResponse) => {
      response.writeHead(
        downstreamResponse.statusCode || 502,
        downstreamResponse.headers,
      );
      downstreamResponse.pipe(response);
    },
  );

  outbound.on("error", (error) => {
    response.writeHead(502, { "content-type": "application/json" });
    response.end(
      JSON.stringify({ error: "gateway_unavailable", message: error.message }),
    );
  });

  outbound.end(body);
}

function createGatewayServer(options = {}) {
  const targetBaseUrl =
    options.targetBaseUrl ||
    process.env.PBM_BASE_URL ||
    "http://127.0.0.1:8080";

  return http.createServer(async (request, response) => {
    if (request.method !== "POST" || !isProxyablePostPath(request.url)) {
      response.writeHead(404, { "content-type": "application/json" });
      response.end(JSON.stringify({ error: "not_found" }));
      return;
    }

    try {
      const body = await collectRequestBody(request);
      proxyRequest(targetBaseUrl, request, response, body);
    } catch (error) {
      response.writeHead(500, { "content-type": "application/json" });
      response.end(
        JSON.stringify({ error: "gateway_error", message: error.message }),
      );
    }
  });
}

module.exports = {
  createGatewayServer,
};
