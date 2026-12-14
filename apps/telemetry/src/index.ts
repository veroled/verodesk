export interface Env {
  DB: D1Database;
  TELEMETRY_ADMIN_TOKEN?: string;
}

const ALLOWED_ORIGIN_RE =
  /^https:\/\/([a-z0-9-]+\.)?(veroled\.com|verotek\.io|veroled\.it|veroledsrl\.com)$|^http:\/\/(localhost|127\.0\.0\.1)(:\d+)?$/i;

const CLEAN_SLUG_RE = /^[a-z0-9._-]{1,64}$/i;

export const T_JS = `(()=>{try{const d=document,n=navigator,l=location,H=l.hostname,p=l.pathname,u="https://telemetry.veroled.com/t",m=p.match(/\\/(?:en\\/|cn\\/)?tool\\/([a-z0-9-]+)/i),t=d.currentScript?.dataset.tool||(m?m[1]:H.replace(/^www\\./,"")),a=n.userAgent,o=/iPhone|iPad/i.test(a)?"iOS":/Android/i.test(a)?"Android":/Mac/i.test(a)?"macOS":/Win/i.test(a)?"Windows":"other",L=(d.documentElement.lang||n.language||"").slice(0,8),U={};for(const[k,v]of new URLSearchParams(l.search))k.startsWith("utm_")&&(U[k]=v.slice(0,48));let r="";try{const h=d.referrer&&new URL(d.referrer).hostname;h&&h!==H&&(r=h)}catch{}const g=(e,w)=>{const b=JSON.stringify({tool:t,event:e,os:o,lang:L,host:H,path:p.slice(0,120),referrer:r,meta:{...U,...w}});n.sendBeacon?n.sendBeacon(u,b):fetch(u,{method:"POST",body:b,keepalive:!0})};self.veroTrack=g;g("view");let x=0,f=()=>x||(x=1,g("use")),E=addEventListener,O={once:!0,passive:!0};E("change",f,O);E("submit",f,O);E("click",e=>e.target?.closest?.("button,a[download]")&&f(),{passive:!0})}catch{}})();`;

export function isAllowedOrigin(origin: string | null): boolean {
  if (!origin) return false;
  return ALLOWED_ORIGIN_RE.test(origin);
}

function corsHeaders(request: Request): Record<string, string> {
  const origin = request.headers.get("Origin");
  const headers: Record<string, string> = {
    Vary: "Origin",
    "Access-Control-Allow-Methods": "GET, POST, OPTIONS",
    "Access-Control-Allow-Headers": "Content-Type, Authorization",
    "Access-Control-Max-Age": "86400",
  };
  if (origin && isAllowedOrigin(origin)) {
    headers["Access-Control-Allow-Origin"] = origin;
  }
  return headers;
}

export function cleanSlug(raw: unknown, fallback = ""): string {
  const s = String(raw || "").trim().toLowerCase().slice(0, 64);
  return CLEAN_SLUG_RE.test(s) ? s : fallback;
}

export function cleanText(raw: unknown, maxLen: number): string {
  return String(raw || "")
    .replace(/[\x00-\x1f\x7f]/g, "")
    .trim()
    .slice(0, maxLen);
}

export function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

function timingSafeEqualStr(a: string, b: string): boolean {
  if (!a || !b || a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) {
    diff |= a.charCodeAt(i) ^ b.charCodeAt(i);
  }
  return diff === 0;
}

function isAdminAuthorized(request: Request, env: Env): boolean {
  const secret = env.TELEMETRY_ADMIN_TOKEN || "";
  if (!secret) return false;
  const auth = request.headers.get("Authorization") || "";
  if (auth.startsWith("Bearer ") && timingSafeEqualStr(auth.slice(7).trim(), secret)) {
    return true;
  }
  const key = new URL(request.url).searchParams.get("key") || "";
  return timingSafeEqualStr(key, secret);
}

function sinceTsForRange(range: string): number {
  const now = Math.floor(Date.now() / 1000);
  if (range === "24h") return now - 86400;
  if (range === "7d") return now - 86400 * 7;
  if (range === "30d") return now - 86400 * 30;
  return 0;
}

async function queryStats(db: D1Database, range: string) {
  const since = sinceTsForRange(range);
  const [totalsRow, byTool, downloadsByOs, sponsors, campaigns, countries, referrers, recent] = await Promise.all([
    db
      .prepare(
        `SELECT
          COUNT(*) AS total_events,
          SUM(CASE WHEN event IN ('download', 'download_click') THEN 1 ELSE 0 END) AS downloads,
          SUM(CASE WHEN event = 'view' THEN 1 ELSE 0 END) AS views,
          SUM(CASE WHEN event = 'use' THEN 1 ELSE 0 END) AS uses,
          SUM(CASE WHEN event = 'session_start' THEN 1 ELSE 0 END) AS sessions,
          SUM(CASE WHEN event = 'account_signup' THEN 1 ELSE 0 END) AS signups,
          SUM(CASE WHEN event = 'sponsor_impression' THEN 1 ELSE 0 END) AS sponsor_impressions,
          SUM(CASE WHEN event = 'sponsor_click' THEN 1 ELSE 0 END) AS sponsor_clicks
        FROM events WHERE ts >= ?`
      )
      .bind(since)
      .first<Record<string, number>>(),
    db
      .prepare(
        `SELECT tool,
          SUM(CASE WHEN event = 'view' THEN 1 ELSE 0 END) AS views,
          SUM(CASE WHEN event = 'use' THEN 1 ELSE 0 END) AS uses,
          SUM(CASE WHEN event IN ('download', 'download_click') THEN 1 ELSE 0 END) AS downloads,
          SUM(CASE WHEN event = 'session_start' THEN 1 ELSE 0 END) AS sessions,
          COUNT(*) AS total
        FROM events WHERE ts >= ?
        GROUP BY tool ORDER BY total DESC LIMIT 50`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT os, COUNT(*) AS count
        FROM events WHERE ts >= ? AND event IN ('download', 'download_click')
        GROUP BY os ORDER BY count DESC LIMIT 12`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT
          json_extract(meta, '$.campaign') AS campaign,
          SUM(CASE WHEN event = 'sponsor_impression' THEN 1 ELSE 0 END) AS impressions,
          SUM(CASE WHEN event = 'sponsor_click' THEN 1 ELSE 0 END) AS clicks
        FROM events WHERE ts >= ? AND event IN ('sponsor_impression', 'sponsor_click')
        GROUP BY campaign ORDER BY impressions DESC LIMIT 20`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT
          COALESCE(json_extract(meta, '$.utm_source'), '') AS utm_source,
          COALESCE(json_extract(meta, '$.utm_campaign'), '') AS utm_campaign,
          SUM(CASE WHEN event = 'view' THEN 1 ELSE 0 END) AS views,
          SUM(CASE WHEN event = 'use' THEN 1 ELSE 0 END) AS uses,
          SUM(CASE WHEN event IN ('download', 'download_click') THEN 1 ELSE 0 END) AS downloads,
          SUM(CASE WHEN event = 'session_start' THEN 1 ELSE 0 END) AS sessions,
          COUNT(*) AS total
        FROM events
        WHERE ts >= ? AND (json_extract(meta, '$.utm_source') IS NOT NULL OR json_extract(meta, '$.utm_campaign') IS NOT NULL)
        GROUP BY utm_source, utm_campaign
        ORDER BY total DESC LIMIT 30`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT country, COUNT(*) AS count
        FROM events WHERE ts >= ? AND country != ''
        GROUP BY country ORDER BY count DESC LIMIT 15`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT referrer, COUNT(*) AS count
        FROM events WHERE ts >= ? AND referrer != ''
        GROUP BY referrer ORDER BY count DESC LIMIT 15`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
    db
      .prepare(
        `SELECT ts, tool, event, os, country, path, meta
        FROM events WHERE ts >= ? ORDER BY id DESC LIMIT 25`
      )
      .bind(since)
      .all<Record<string, unknown>>(),
  ]);

  return {
    range,
    since,
    totals: totalsRow || {},
    byTool: byTool.results || [],
    downloadsByOs: downloadsByOs.results || [],
    sponsors: sponsors.results || [],
    campaigns: campaigns.results || [],
    countries: countries.results || [],
    referrers: referrers.results || [],
    recent: recent.results || [],
  };
}

function renderDashboardHtml(stats: Awaited<ReturnType<typeof queryStats>>, key: string): string {
  const t = stats.totals;
  const imp = Number(t.sponsor_impressions || 0);
  const clk = Number(t.sponsor_clicks || 0);
  const ctr = imp > 0 ? `${((clk / imp) * 100).toFixed(2)}%` : "0.00%";
  const qKey = encodeURIComponent(key);

  const rangeBtn = (r: string, label: string) =>
    `<a class="pill ${stats.range === r ? "active" : ""}" href="/dashboard?range=${r}&key=${qKey}">${label}</a>`;

  const toolRows =
    stats.byTool.length > 0
      ? stats.byTool
          .map(
            (r) =>
              `<tr><td class="mono">${escapeHtml(String(r.tool || ""))}</td><td>${Number(r.views || 0)}</td><td>${Number(r.uses || 0)}</td><td>${Number(r.downloads || 0)}</td><td>${Number(r.sessions || 0)}</td><td><strong>${Number(r.total || 0)}</strong></td></tr>`
          )
          .join("")
      : `<tr><td colspan="6" class="muted">Nessun evento registrato nel periodo.</td></tr>`;

  const osRows =
    stats.downloadsByOs.length > 0
      ? stats.downloadsByOs
          .map(
            (r) =>
              `<tr><td>${escapeHtml(String(r.os || "other"))}</td><td><strong>${Number(r.count || 0)}</strong></td></tr>`
          )
          .join("")
      : `<tr><td colspan="2" class="muted">Nessun download nel periodo.</td></tr>`;

  const sponsorRows =
    stats.sponsors.length > 0
      ? stats.sponsors
          .map((r) => {
            const i = Number(r.impressions || 0);
            const c = Number(r.clicks || 0);
            const rate = i > 0 ? `${((c / i) * 100).toFixed(2)}%` : "0.00%";
            return `<tr><td class="mono">${escapeHtml(String(r.campaign || "default"))}</td><td>${i}</td><td>${c}</td><td>${rate}</td></tr>`;
          })
          .join("")
      : `<tr><td colspan="4" class="muted">Nessuna impression sponsor nel periodo.</td></tr>`;

  const countryRows =
    stats.countries.length > 0
      ? stats.countries
          .map((r) => `<tr><td class="mono">${escapeHtml(String(r.country || ""))}</td><td>${Number(r.count || 0)}</td></tr>`)
          .join("")
      : `<tr><td colspan="2" class="muted">Nessun dato paese.</td></tr>`;

  const campaignRows =
    stats.campaigns.length > 0
      ? stats.campaigns
          .map(
            (r) =>
              `<tr><td class="mono">${escapeHtml(String(r.utm_source || "—"))}</td><td class="mono">${escapeHtml(String(r.utm_campaign || "—"))}</td><td>${Number(r.views || 0)}</td><td>${Number(r.downloads || 0)}</td><td>${Number(r.sessions || 0)}</td><td><strong>${Number(r.total || 0)}</strong></td></tr>`
          )
          .join("")
      : `<tr><td colspan="6" class="muted">Nessuna visita UTM nel periodo (usa ?utm_source=...&amp;utm_campaign=...).</td></tr>`;

  const referrerRows =
    stats.referrers.length > 0
      ? stats.referrers
          .map((r) => `<tr><td class="mono">${escapeHtml(String(r.referrer || ""))}</td><td>${Number(r.count || 0)}</td></tr>`)
          .join("")
      : `<tr><td colspan="2" class="muted">Nessun sito referrer.</td></tr>`;

  const recentRows =
    stats.recent.length > 0
      ? stats.recent
          .slice(0, 15)
          .map((r) => {
            const d = new Date(Number(r.ts || 0) * 1000).toISOString().slice(5, 16).replace("T", " ");
            return `<tr><td class="mono muted">${escapeHtml(d)}</td><td class="mono">${escapeHtml(String(r.tool || ""))}</td><td class="mono">${escapeHtml(String(r.event || ""))}</td><td>${escapeHtml(String(r.os || ""))}</td><td class="mono">${escapeHtml(String(r.country || ""))}</td><td class="mono muted">${escapeHtml(String(r.meta || "").slice(0, 72))}</td></tr>`;
          })
          .join("")
      : `<tr><td colspan="6" class="muted">Nessun evento recente.</td></tr>`;

  return `<!doctype html>
<html lang="it">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width, initial-scale=1" />
<meta name="robots" content="noindex, nofollow" />
<title>VEROLED · Hub Telemetria Tool & Download</title>
<style>
  :root{--bg:#0b0c0e;--s:#14161a;--b:rgba(255,255,255,.1);--t:#f5f6f8;--m:#9aa2b1;--a:#3b82f6}
  *{box-sizing:border-box}
  body{margin:0;background:var(--bg);color:var(--t);font:14px/1.5 -apple-system,BlinkMacSystemFont,"SF Pro Display",sans-serif;padding:24px 20px 48px}
  .wrap{max-width:1120px;margin:0 auto}
  header{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:24px}
  h1{margin:0;font-size:22px;font-weight:600}
  .sub{color:var(--m);font-size:13px}
  .pills{display:flex;gap:8px;flex-wrap:wrap}
  .pill{padding:6px 12px;border-radius:999px;border:1px solid var(--b);color:var(--t);text-decoration:none;font-size:12px;background:var(--s)}
  .pill.active{background:var(--a);border-color:var(--a);font-weight:600}
  .kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:12px;margin-bottom:20px}
  .kpi{background:var(--s);border:1px solid var(--b);border-radius:14px;padding:16px}
  .kpi span{display:block;color:var(--m);font-size:12px;margin-bottom:6px}
  .kpi strong{font-size:26px;font-variant-numeric:tabular-nums}
  .grid{display:grid;grid-template-columns:2fr 1fr;gap:16px}
  .card{background:var(--s);border:1px solid var(--b);border-radius:14px;padding:18px;margin-bottom:16px}
  .card h2{margin:0 0 12px;font-size:15px}
  table{width:100%;border-collapse:collapse;font-size:13px}
  th,td{text-align:left;padding:8px 6px;border-bottom:1px solid var(--b)}
  th{color:var(--m);font-weight:500;font-size:12px}
  .mono{font-family:ui-monospace,SFMono-Regular,Menlo,monospace}
  .muted{color:var(--m)}
  @media(max-width:820px){.grid{grid-template-columns:1fr}}
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div>
      <h1>Hub Telemetria Unico · VEROLED &amp; VeroTek</h1>
      <div class="sub">Zero cookie · GDPR-clean · D1 live (veroled-telemetry-db)</div>
    </div>
    <div class="pills">
      ${rangeBtn("24h", "24 ore")}
      ${rangeBtn("7d", "7 giorni")}
      ${rangeBtn("30d", "30 giorni")}
      ${rangeBtn("all", "Sempre")}
      <a class="pill" href="/stats?range=${encodeURIComponent(stats.range)}&key=${qKey}">JSON</a>
    </div>
  </header>

  <section class="kpis">
    <div class="kpi"><span>Download totali</span><strong>${Number(t.downloads || 0)}</strong></div>
    <div class="kpi"><span>Utilizzi tool</span><strong>${Number(t.uses || 0)}</strong></div>
    <div class="kpi"><span>Aperture / Visite</span><strong>${Number(t.views || 0)}</strong></div>
    <div class="kpi"><span>Sessioni VeroDesk</span><strong>${Number(t.sessions || 0)}</strong></div>
    <div class="kpi"><span>Nuovi account</span><strong>${Number(t.signups || 0)}</strong></div>
    <div class="kpi"><span>Sponsor VC7 (CTR ${ctr})</span><strong>${clk} / ${imp}</strong></div>
  </section>

  <section class="grid">
    <div>
      <div class="card">
        <h2>Classifica Tool &amp; Prodotti</h2>
        <table>
          <thead><tr><th>Tool</th><th>Visite</th><th>Utilizzi</th><th>Download</th><th>Sessioni</th><th>Totale</th></tr></thead>
          <tbody>${toolRows}</tbody>
        </table>
      </div>
      <div class="card">
        <h2>Campagne &amp; Fonti UTM (LinkedIn · Testate · QR)</h2>
        <table>
          <thead><tr><th>Fonte UTM</th><th>Campagna</th><th>Visite</th><th>Download</th><th>Sessioni</th><th>Totale</th></tr></thead>
          <tbody>${campaignRows}</tbody>
        </table>
      </div>
      <div class="card">
        <h2>Performance Sponsor Nativi</h2>
        <table>
          <thead><tr><th>Campagna</th><th>Impression</th><th>Click</th><th>CTR</th></tr></thead>
          <tbody>${sponsorRows}</tbody>
        </table>
      </div>
      <div class="card">
        <h2>Ultimi 15 eventi live (UTC)</h2>
        <table>
          <thead><tr><th>Data</th><th>Tool</th><th>Evento</th><th>OS</th><th>Paese</th><th>Dettagli / UTM</th></tr></thead>
          <tbody>${recentRows}</tbody>
        </table>
      </div>
    </div>
    <div>
      <div class="card">
        <h2>Download per OS</h2>
        <table>
          <thead><tr><th>OS</th><th>Download</th></tr></thead>
          <tbody>${osRows}</tbody>
        </table>
      </div>
      <div class="card">
        <h2>Siti Referrer</h2>
        <table>
          <thead><tr><th>Dominio</th><th>Eventi</th></tr></thead>
          <tbody>${referrerRows}</tbody>
        </table>
      </div>
      <div class="card">
        <h2>Paesi (Cloudflare)</h2>
        <table>
          <thead><tr><th>Paese</th><th>Eventi</th></tr></thead>
          <tbody>${countryRows}</tbody>
        </table>
      </div>
    </div>
  </section>
</div>
</body>
</html>`;
}

export default {
  async fetch(request: Request, env: Env): Promise<Response> {
    const url = new URL(request.url);
    const cors = corsHeaders(request);

    if (request.method === "OPTIONS") {
      return new Response(null, { status: 204, headers: cors });
    }

    if (url.pathname === "/health" && request.method === "GET") {
      return Response.json({ ok: true, service: "veroled-telemetry", version: "0.1.0" }, { headers: cors });
    }

    if (url.pathname === "/t.js" && request.method === "GET") {
      return new Response(T_JS, {
        status: 200,
        headers: {
          "Content-Type": "application/javascript; charset=utf-8",
          "Cache-Control": "public, max-age=3600",
          "Access-Control-Allow-Origin": "*",
        },
      });
    }

    if (url.pathname === "/t" && request.method === "POST") {
      let body: Record<string, unknown>;
      try {
        const text = await request.text();
        if (!text || text.length > 2048) {
          return new Response(null, { status: 400, headers: cors });
        }
        body = JSON.parse(text) as Record<string, unknown>;
      } catch {
        return new Response(null, { status: 400, headers: cors });
      }

      const tool = cleanSlug(body.tool);
      const event = cleanSlug(body.event);
      if (!tool || !event) {
        return new Response(null, { status: 400, headers: cors });
      }

      const cfCountry = String((request as Request & { cf?: { country?: string } }).cf?.country || "");
      const os = cleanText(body.os, 24);
      const version = cleanText(body.version, 24);
      const lang = cleanText(body.lang, 12);
      const host = cleanText(body.host, 80);
      const path = cleanText(body.path, 160);
      const referrer = cleanText(body.referrer, 80);
      const country = cleanText(body.country || cfCountry, 8).toUpperCase();
      let meta = "";
      if (body.meta && typeof body.meta === "object") {
        meta = JSON.stringify(body.meta).slice(0, 512);
      }

      const ts = Math.floor(Date.now() / 1000);
      await env.DB.prepare(
        `INSERT INTO events (ts, tool, event, os, version, lang, host, path, referrer, country, meta)
         VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
      )
        .bind(ts, tool, event, os, version, lang, host, path, referrer, country, meta)
        .run();

      return new Response(null, { status: 204, headers: cors });
    }

    if (url.pathname === "/stats" && request.method === "GET") {
      if (!isAdminAuthorized(request, env)) {
        return Response.json({ error: "Non autorizzato" }, { status: 401 });
      }
      const range = url.searchParams.get("range") || "30d";
      const stats = await queryStats(env.DB, range);
      return Response.json(stats, {
        headers: { "Cache-Control": "no-store" },
      });
    }

    if (url.pathname === "/dashboard" && request.method === "GET") {
      if (!isAdminAuthorized(request, env)) {
        return new Response("Non autorizzato", { status: 401 });
      }
      const range = url.searchParams.get("range") || "30d";
      const key = url.searchParams.get("key") || "";
      const stats = await queryStats(env.DB, range);
      return new Response(renderDashboardHtml(stats, key), {
        status: 200,
        headers: {
          "Content-Type": "text/html; charset=utf-8",
          "Cache-Control": "no-store",
          "X-Robots-Tag": "noindex, nofollow",
        },
      });
    }

    return new Response("Not found", { status: 404 });
  },
};
