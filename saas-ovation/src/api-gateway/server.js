const http = require("node:http");

const HOP_BY_HOP_HEADERS = new Set([
  "connection",
  "keep-alive",
  "proxy-authenticate",
  "proxy-authorization",
  "te",
  "trailers",
  "transfer-encoding",
  "upgrade",
]);

function loadConfig(env = process.env) {
  return {
    port: Number(env.PORT || 8080),
    pbmUpstreamBaseUrl: env.PBM_UPSTREAM_BASE_URL || "http://127.0.0.1:8081",
    tacUpstreamBaseUrl: env.TAC_UPSTREAM_BASE_URL || "http://127.0.0.1:8082",
    requestTimeoutMs: Number(env.REQUEST_TIMEOUT_MS || 3000),
  };
}

function resolveUpstreamBaseUrl(pathname, config) {
  if (pathname.startsWith("/products")) {
    return config.pbmUpstreamBaseUrl;
  }

  if (
    pathname.startsWith("/tenant-access") ||
    pathname.startsWith("/tenants")
  ) {
    return config.tacUpstreamBaseUrl;
  }

  return null;
}

function writeJson(res, statusCode, payload) {
  const body = JSON.stringify(payload);
  res.statusCode = statusCode;
  res.setHeader("content-type", "application/json; charset=utf-8");
  res.setHeader("content-length", Buffer.byteLength(body));
  res.end(body);
}

function toForwardHeaders(headers) {
  const result = { ...headers };
  delete result.host;
  return result;
}

function copyResponseHeaders(sourceHeaders, targetResponse) {
  for (const [headerName, headerValue] of sourceHeaders.entries()) {
    if (HOP_BY_HOP_HEADERS.has(headerName.toLowerCase())) {
      continue;
    }

    targetResponse.setHeader(headerName, headerValue);
  }
}

function readRequestBody(req) {
  return new Promise((resolve, reject) => {
    const chunks = [];

    req.on("data", (chunk) => {
      chunks.push(chunk);
    });

    req.on("end", () => {
      resolve(Buffer.concat(chunks));
    });

    req.on("error", reject);
  });
}

async function forwardRequest(req, res, config) {
  const requestUrl = new URL(req.url, "http://gateway.local");
  const upstreamBaseUrl = resolveUpstreamBaseUrl(requestUrl.pathname, config);

  if (!upstreamBaseUrl) {
    writeJson(res, 404, {
      error: "route-not-found",
      message: "No upstream mapping for the requested path",
    });
    return;
  }

  const targetUrl = new URL(req.url, upstreamBaseUrl);
  const method = req.method || "GET";
  const body =
    method === "GET" || method === "HEAD"
      ? undefined
      : await readRequestBody(req);

  try {
    const upstreamResponse = await fetch(targetUrl, {
      method,
      headers: toForwardHeaders(req.headers),
      body,
      signal: AbortSignal.timeout(config.requestTimeoutMs),
    });

    const upstreamBody = Buffer.from(await upstreamResponse.arrayBuffer());
    res.statusCode = upstreamResponse.status;
    copyResponseHeaders(upstreamResponse.headers, res);
    res.end(upstreamBody);
  } catch (error) {
    if (error && error.name === "TimeoutError") {
      writeJson(res, 504, {
        error: "upstream-timeout",
        message: "Upstream request timed out",
      });
      return;
    }

    writeJson(res, 502, {
      error: "upstream-unreachable",
      message: "Unable to reach upstream service",
    });
  }
}

function createGatewayServer(config) {
  return http.createServer((req, res) => {
    forwardRequest(req, res, config).catch(() => {
      writeJson(res, 502, {
        error: "upstream-unreachable",
        message: "Unable to reach upstream service",
      });
    });
  });
}

module.exports = {
  createGatewayServer,
  loadConfig,
  resolveUpstreamBaseUrl,
};
