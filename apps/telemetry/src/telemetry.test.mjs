import assert from "node:assert/strict";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import test, { after } from "node:test";
import { stripTypeScriptTypes } from "node:module";
import { fileURLToPath, pathToFileURL } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const src = fs.readFileSync(path.join(__dirname, "index.ts"), "utf8");
const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "verodesk-telemetry-test-"));

const js = stripTypeScriptTypes(src, { mode: "transform" });
const outPath = path.join(tmpDir, "index.mjs");
fs.writeFileSync(outPath, js, "utf8");
const mod = await import(pathToFileURL(outPath).href);
const worker = mod.default;

after(() => {
  fs.rmSync(tmpDir, { recursive: true, force: true });
});

function createMockTelemetryD1() {
  const events = [];

  return {
    events,
    prepare(sql) {
      const normalized = sql.replace(/\s+/g, " ").trim();
      return {
        bind(...params) {
          return {
            async run() {
              if (normalized.startsWith("INSERT INTO events")) {
                const [ts, tool, event, osName, version, lang, host, pathVal, referrer, country, meta] = params;
                events.push({
                  id: events.length + 1,
                  ts,
                  tool,
                  event,
                  os: osName,
                  version,
                  lang,
                  host,
                  path: pathVal,
                  referrer,
                  country,
                  meta,
                });
                return { success: true };
              }
              throw new Error(`Query run() non gestita nel mock D1: ${normalized}`);
            },
            async first() {
              const [since] = params;
              const filtered = events.filter((e) => e.ts >= since);
              if (normalized.includes("AS total_events")) {
                return {
                  total_events: filtered.length,
                  downloads: filtered.filter((e) => e.event === "download" || e.event === "download_click").length,
                  views: filtered.filter((e) => e.event === "view").length,
                  uses: filtered.filter((e) => e.event === "use").length,
                  sessions: filtered.filter((e) => e.event === "session_start").length,
                  sponsor_impressions: filtered.filter((e) => e.event === "sponsor_impression").length,
                  sponsor_clicks: filtered.filter((e) => e.event === "sponsor_click").length,
                };
              }
              throw new Error(`Query first() non gestita nel mock D1: ${normalized}`);
            },
            async all() {
              const [since] = params;
              const filtered = events.filter((e) => e.ts >= since);
              if (normalized.includes("GROUP BY tool")) {
                const byTool = new Map();
                for (const e of filtered) {
                  const row = byTool.get(e.tool) || {
                    tool: e.tool,
                    views: 0,
                    uses: 0,
                    downloads: 0,
                    sessions: 0,
                    total: 0,
                  };
                  if (e.event === "view") row.views++;
                  if (e.event === "use") row.uses++;
                  if (e.event === "download" || e.event === "download_click") row.downloads++;
                  if (e.event === "session_start") row.sessions++;
                  row.total++;
                  byTool.set(e.tool, row);
                }
                return { results: [...byTool.values()] };
              }
              if (normalized.includes("GROUP BY os")) {
                return { results: [] };
              }
              if (normalized.includes("GROUP BY utm_source")) {
                return { results: [] };
              }
              if (normalized.includes("GROUP BY campaign")) {
                return { results: [] };
              }
              if (normalized.includes("GROUP BY country")) {
                return { results: [] };
              }
              if (normalized.includes("GROUP BY referrer")) {
                return { results: [] };
              }
              if (normalized.includes("ORDER BY id DESC LIMIT 25")) {
                return { results: [...filtered].reverse().slice(0, 25) };
              }
              throw new Error(`Query all() non gestita nel mock D1: ${normalized}`);
            },
          };
        },
      };
    },
  };
}

test("t.js resta rigorosamente sotto 1 KB (requisito Sovrano)", () => {
  assert.ok(mod.T_JS.length > 100, "t.js deve esistere");
  assert.ok(
    Buffer.byteLength(mod.T_JS, "utf8") < 1024,
    `t.js troppo grande: ${Buffer.byteLength(mod.T_JS, "utf8")} bytes`
  );
});

test("t.js usa navigator.sendBeacon e zero cookie/localStorage", () => {
  assert.ok(mod.T_JS.includes("sendBeacon"));
  assert.ok(!mod.T_JS.includes("document.cookie"));
  assert.ok(!mod.T_JS.includes("localStorage"));
});

test("allowlist CORS copre veroled.com, desk.verotek.io e veroled.it e blocca terzi", () => {
  assert.equal(mod.isAllowedOrigin("https://veroled.com"), true);
  assert.equal(mod.isAllowedOrigin("https://desk.verotek.io"), true);
  assert.equal(mod.isAllowedOrigin("https://veroled.it"), true);
  assert.equal(mod.isAllowedOrigin("https://evil.example.com"), false);
  assert.equal(mod.isAllowedOrigin("https://veroled.com.evil.io"), false);
  assert.equal(mod.isAllowedOrigin(null), false);
});

test("POST /t non salva mai indirizzi IP", () => {
  assert.ok(!src.includes("CF-Connecting-IP"));
  assert.ok(!src.includes("X-Forwarded-For"));
});

test("GET /health, GET /t.js e preflight OPTIONS CORS rispettano il contratto", async () => {
  const env = { DB: createMockTelemetryD1(), TELEMETRY_ADMIN_TOKEN: "adm-secret-token" };

  const healthRes = await worker.fetch(new Request("https://telemetry.veroled.com/health"), env);
  assert.equal(healthRes.status, 200);
  const healthJson = await healthRes.json();
  assert.equal(healthJson.ok, true);
  assert.equal(healthJson.service, "veroled-telemetry");

  const tjsRes = await worker.fetch(new Request("https://telemetry.veroled.com/t.js"), env);
  assert.equal(tjsRes.status, 200);
  assert.match(tjsRes.headers.get("Content-Type") || "", /application\/javascript/);
  const body = await tjsRes.text();
  assert.ok(Buffer.byteLength(body, "utf8") < 1024);

  const okCors = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "OPTIONS",
      headers: { Origin: "https://desk.verotek.io" },
    }),
    env
  );
  assert.equal(okCors.status, 204);
  assert.equal(okCors.headers.get("Access-Control-Allow-Origin"), "https://desk.verotek.io");

  const badCors = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "OPTIONS",
      headers: { Origin: "https://evil.example.com" },
    }),
    env
  );
  assert.equal(badCors.status, 204);
  assert.equal(badCors.headers.get("Access-Control-Allow-Origin"), null);
});

test("POST /t valida payload, rifiuta input invalidi/oversize e registra eventi sanitizzati su D1", async () => {
  const db = createMockTelemetryD1();
  const env = { DB: db, TELEMETRY_ADMIN_TOKEN: "adm-secret-token" };

  // JSON malformato -> 400
  const badJson = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", { method: "POST", body: "{broken" }),
    env
  );
  assert.equal(badJson.status, 400);

  // Payload > 2048 byte -> 400
  const oversized = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "POST",
      body: JSON.stringify({ tool: "verodesk", event: "view", path: "a".repeat(2100) }),
    }),
    env
  );
  assert.equal(oversized.status, 400);

  // Slug tool non valido -> 400
  const badSlug = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "POST",
      body: JSON.stringify({ tool: "<script>", event: "view" }),
    }),
    env
  );
  assert.equal(badSlug.status, 400);

  // Payload valido -> 204 e salvato su D1
  const okPost = await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "POST",
      headers: { Origin: "https://veroled.com", "Content-Type": "application/json" },
      body: JSON.stringify({
        tool: "verodesk",
        event: "session_start",
        os: "macOS",
        lang: "it",
        host: "desk.verotek.io",
        path: "/",
        country: "it",
        meta: { campaign: "vc7-core" },
      }),
    }),
    env
  );
  assert.equal(okPost.status, 204);
  assert.equal(okPost.headers.get("Access-Control-Allow-Origin"), "https://veroled.com");
  assert.equal(db.events.length, 1);
  assert.equal(db.events[0].tool, "verodesk");
  assert.equal(db.events[0].event, "session_start");
  assert.equal(db.events[0].country, "IT");
});

test("GET /stats e /dashboard sono fail-closed senza token e rispondono con Bearer/key validi", async () => {
  const db = createMockTelemetryD1();
  const envNoToken = { DB: db };
  const env = { DB: db, TELEMETRY_ADMIN_TOKEN: "super-secret-admin-key" };

  // Senza TELEMETRY_ADMIN_TOKEN configurato -> 401
  assert.equal((await worker.fetch(new Request("https://telemetry.veroled.com/stats"), envNoToken)).status, 401);
  assert.equal((await worker.fetch(new Request("https://telemetry.veroled.com/dashboard"), envNoToken)).status, 401);

  // Token errato -> 401
  assert.equal(
    (
      await worker.fetch(
        new Request("https://telemetry.veroled.com/stats", {
          headers: { Authorization: "Bearer wrong" },
        }),
        env
      )
    ).status,
    401
  );

  // Inserisce un evento e legge /stats e /dashboard autenticati
  await worker.fetch(
    new Request("https://telemetry.veroled.com/t", {
      method: "POST",
      body: JSON.stringify({ tool: "verodesk", event: "view", os: "Windows", country: "IT" }),
    }),
    env
  );

  const statsRes = await worker.fetch(
    new Request("https://telemetry.veroled.com/stats?range=7d", {
      headers: { Authorization: "Bearer super-secret-admin-key" },
    }),
    env
  );
  assert.equal(statsRes.status, 200);
  const stats = await statsRes.json();
  assert.equal(stats.totals.views, 1);
  assert.equal(stats.byTool[0].tool, "verodesk");

  const dashRes = await worker.fetch(
    new Request("https://telemetry.veroled.com/dashboard?range=7d&key=super-secret-admin-key"),
    env
  );
  assert.equal(dashRes.status, 200);
  assert.equal(dashRes.headers.get("X-Robots-Tag"), "noindex, nofollow");
  const html = await dashRes.text();
  assert.match(html, /Sponsor VC7/);
  assert.match(html, /veroled-telemetry-db/);
});
