import { readFileSync, readdirSync } from "node:fs";
import http from "node:http";
import https from "node:https";
import { pipeline } from "node:stream/promises";
import { render } from "./templates/layout.mjs";

function bundle(extension, type) {
  if (extension === "js") {
    return { body: readFileSync(new URL("./build/app.js", import.meta.url), "utf8"), type };
  }
  const dir = new URL(`./assets/${extension}/`, import.meta.url);
  const body = readdirSync(dir).filter(name => name.endsWith("." + extension))
    .sort().map(name => readFileSync(new URL(name, dir), "utf8")).join("\n");
  return { body, type };
}

const assets = new Map([
  ["/assets/app.css", bundle("css", "text/css")],
  ["/assets/app.js", bundle("js", "text/javascript")],
]);

const csp = "default-src 'none'; connect-src 'self'; style-src 'self'; script-src 'self' 'wasm-unsafe-eval'; form-action 'self'; base-uri 'none'; frame-ancestors 'none'";

async function readLimited(stream, limit) {
  const chunks = [];
  let size = 0;
  for await (const chunk of stream.iterator({ destroyOnReturn: false })) {
    size += chunk.length;
    if (size > limit) return null;
    chunks.push(chunk);
  }
  return Buffer.concat(chunks);
}

// Forward only the headers needed by the API. In particular the browser
// cannot select the upstream host or override the deployment's scheme.
function send(api, scheme, req, body, signal) {
  const transport = api.protocol === "https:" ? https : http;
  const headers = { host: req.headers.host, "x-forwarded-proto": scheme };
  for (const name of ["content-type", "cookie", "x-csrf-token"]) {
    if (req.headers[name]) headers[name] = req.headers[name];
  }
  return new Promise((resolve, reject) => {
    const request = transport.request(api, {
      method: req.method, path: req.url, headers, signal
    }, resolve);
    request.on("error", reject);
    request.end(body);
  });
}

async function handle(api, scheme, req, res) {
  const path = req.url.split("?")[0];
  const get = req.method === "GET" || req.method === "HEAD";
  if (!path.startsWith("/") || path.startsWith("//") || (!get && req.method !== "POST")) {
    return res.writeHead(400).end();
  }

  const asset = assets.get(path);
  if (get && asset) {
    return res.writeHead(200, {
      "Content-Type": asset.type + "; charset=utf-8",
      "Cache-Control": "public, max-age=300"
    }).end(asset.body);
  }
  if (get && path === "/healthz") return res.writeHead(200).end();

  const signed = path === "/v1/project" && req.method === "POST";
  const apiRequest = path.startsWith("/api/");
  const projectSecrets = path.startsWith("/api/projects/") && path.endsWith("/secrets") && req.method === "POST";
  const body = await readLimited(req, signed || projectSecrets ? 1 << 20 : 64 << 10);
  if (!body) return res.writeHead(413, { Connection: "close" }).end();

  const controller = new AbortController();
  res.once("close", () => controller.abort());
  const signal = AbortSignal.any([controller.signal, AbortSignal.timeout(20000)]);
  const upstream = await send(api, scheme, req, body, signal);
  const status = upstream.statusCode;
  const headers = upstream.headers;
  try {
    if (signed || apiRequest || (get && path === "/ready")) {
      if (headers["content-type"]) res.setHeader("Content-Type", headers["content-type"]);
      if (headers["set-cookie"]) res.setHeader("Set-Cookie", headers["set-cookie"]);
      if (headers["cache-control"]) res.setHeader("Cache-Control", headers["cache-control"]);
      res.writeHead(status);
      return await pipeline(upstream, res);
    }

    if (headers["set-cookie"]) res.setHeader("Set-Cookie", headers["set-cookie"]);
    if (status === 303 && /^\/(?![/\\])/.test(headers.location)) {
      return res.writeHead(status, { Location: headers.location }).end();
    }
    if (headers["content-type"] !== "application/json") {
      return res.writeHead(status >= 400 ? status : 502).end();
    }

    const raw = await readLimited(upstream, 8 << 20);
    if (!raw) return res.writeHead(502).end();
    const page = req.method === "HEAD" ? "" : render(JSON.parse(raw.toString()));
    res.writeHead(status, {
      "Content-Type": "text/html; charset=utf-8",
      "Content-Security-Policy": csp
    }).end(page);
  } finally {
    upstream.destroy();
  }
}

export function requestRoute(method, rawURL) {
  const path = new URL(rawURL, "http://sealr.invalid").pathname;
  if (["/", "/ready", "/healthz", "/login", "/setup", "/logout", "/projects", "/assets/app.css", "/assets/app.js",
    "/api/opaque/registration/start", "/api/opaque/registration/finish", "/api/opaque/login/start", "/api/opaque/login/finish"].includes(path)) return path;
  if (/^\/invite\/[^/]+$/.test(path)) return "/invite/{code}";
  if (/^\/projects\/[^/]+$/.test(path)) return "/projects/{slug}";
  if (/^\/projects\/[^/]+\/(invite|update|archive|secret-access-request)$/.test(path)) return path.replace(/^\/projects\/[^/]+/, "/projects/{slug}");
  if (/^\/api\/projects\/[^/]+\/secrets$/.test(path)) return "/api/projects/{slug}/secrets";
  if (method === "POST" && path === "/v1/project") return path;
  return "unmatched";
}

export function createServer(origin, scheme, writeLog = line => process.stdout.write(`${line}\n`)) {
  const api = URL.parse(origin);
  if (!api || !["http:", "https:"].includes(api.protocol) || api.username || api.password ||
      api.pathname !== "/" || api.search || api.hash || !["http", "https"].includes(scheme)) {
    throw new Error("Invalid SEALR_API_ORIGIN or SEALR_PUBLIC_SCHEME");
  }
  return http.createServer({ headersTimeout: 5000, requestTimeout: 15000,
    connectionsCheckingInterval: 1000, maxHeaderSize: 16384 }, (req, res) => {
    const started = process.hrtime.bigint();
    const route = requestRoute(req.method, req.url);
    res.once("finish", () => writeLog(JSON.stringify({ service: "frontend", method: req.method, route,
      status: res.statusCode, duration_ms: Number((process.hrtime.bigint() - started) / 1000000n) })));
    res.setHeader("Cache-Control", "no-store");
    res.setHeader("Content-Security-Policy", "default-src 'none'");
    res.setHeader("X-Content-Type-Options", "nosniff");
    res.setHeader("Referrer-Policy", "no-referrer");
    handle(api, scheme, req, res).catch(() => {
      if (res.headersSent) return res.destroy();
      res.writeHead(502).end("Service unavailable");
    });
  });
}

if (import.meta.main) {
  const server = createServer(process.env.SEALR_API_ORIGIN, process.env.SEALR_PUBLIC_SCHEME);
  server.listen(8080);
  for (const signal of ["SIGINT", "SIGTERM"]) process.once(signal, () => server.close());
}
