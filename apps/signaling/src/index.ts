import {
  AuthEnv,
  clearSessionCookie,
  decryptPin,
  encryptPin,
  getSession,
  handleAppleCallback,
  handleAppleNativeAuth,
  handleAppleStart,
  handleDeleteAccount,
  handleGoogleCallback,
  handleGoogleStart,
  handleIosAuthExchange,
} from "./auth";

export interface Env extends AuthEnv {
  SESSION_ROOM: DurableObjectNamespace;
  ASSETS: Fetcher;
  DOWNLOADS: R2Bucket;
  CF_TURN_TOKEN_ID?: string;
  CF_TURN_API_TOKEN?: string;
  TELEMETRY_ADMIN_TOKEN?: string;
}

export const DEFAULT_ICE_SERVERS = [
  { urls: ["stun:stun.cloudflare.com:3478", "stun:stun.l.google.com:19302"] },
];

const ALIAS_HOSTS = new Set(["desk.veroled.it", "desk.veroled.com"]);

// L'host desktop (Windows/macOS) e l'host browser inviano {"type":"ping"} ogni 25 s.
// Oltre 65 s di silenzio su un host che usa heartbeat il socket ibernato è zombi (PC spento/sospeso/rete caduta).
export const HOST_HEARTBEAT_TIMEOUT_MS = 65_000;
const NO_STORE_HEADERS = { "Cache-Control": "no-store" };

type HostSocketAttachment = {
  connectedAt?: number;
  lastSeen?: number;
  hasPing?: boolean;
  netHash?: string;
};

function isRelayOs(os: string | null | undefined): boolean {
  return String(os || "").trim().toLowerCase() === "relay";
}

async function hashNetIp(ip: string | null): Promise<string> {
  const clean = String(ip || "").trim();
  if (!clean) return "";
  try {
    const digest = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(clean));
    return Array.from(new Uint8Array(digest).slice(0, 8), (b) => b.toString(16).padStart(2, "0")).join("");
  } catch {
    return "";
  }
}

const DOWNLOAD_CONTENT_TYPES: Record<string, string> = {
  "VeroDesk.exe": "application/vnd.microsoft.portable-executable",
  "VeroDesk-Windows-x64.zip": "application/zip",
  "ffmpeg-win64.zip": "application/zip",
  "VeroDesk-macOS.dmg": "application/x-apple-diskimage",
  "VeroDesk-Presentazione-Business.pdf": "application/pdf",
  // VeroCRM Locale e VeroERP: elenchi letti dagli aggiornamenti automatici.
  "VeroCRM-latest.json": "application/json; charset=utf-8",
  "VeroERP-latest.json": "application/json; charset=utf-8",
};

/** Le versioni di VeroCRM Locale e di VeroERP si pubblicano caricando il file, senza toccare il Worker. */
function downloadContentType(key: string): string | undefined {
  if (Object.hasOwn(DOWNLOAD_CONTENT_TYPES, key)) return DOWNLOAD_CONTENT_TYPES[key];
  const m = /^Vero(?:CRM|ERP)-\d{1,4}\.\d{1,4}\.\d{1,4}-(Windows\.exe|macOS\.dmg)$/.exec(key);
  if (!m) return undefined;
  return m[1] === "Windows.exe" ? DOWNLOAD_CONTENT_TYPES["VeroDesk.exe"] : DOWNLOAD_CONTENT_TYPES["VeroDesk-macOS.dmg"];
}

function timingSafeEqualStr(a: string, b: string): boolean {
  if (!a || !b || a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) diff |= a.charCodeAt(i) ^ b.charCodeAt(i);
  return diff === 0;
}

function isAdminAuthorized(request: Request, env: Env): boolean {
  const secret = env.TELEMETRY_ADMIN_TOKEN || "";
  if (!secret) return false;
  const auth = request.headers.get("Authorization") || "";
  if (auth.startsWith("Bearer ") && timingSafeEqualStr(auth.slice(7).trim(), secret)) return true;
  const key = new URL(request.url).searchParams.get("key") || "";
  return timingSafeEqualStr(key, secret);
}

function escapeHtml(s: string): string {
  return s
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;")
    .replace(/'/g, "&#39;");
}

export type PeerRole = "host" | "viewer";

export function normalizeCode(raw: string | null): string | null {
  if (!raw) return null;
  const digits = raw.replace(/\D/g, "");
  return /^\d{9}$/.test(digits) ? digits : null;
}

export function isValidRole(raw: string | null): raw is PeerRole {
  return raw === "host" || raw === "viewer";
}

export function normalizeMac(raw: string | null | undefined): string {
  const hex = String(raw || "").replace(/[^a-fA-F0-9]/g, "").toUpperCase();
  if (hex.length !== 12) return "";
  return hex.match(/.{2}/g)!.join(":");
}

function sanitizeWolRelayUrl(raw: string | null | undefined): string {
  const s = String(raw || "").trim().slice(0, 240);
  if (!s) return "";
  try {
    const parsed = new URL(s);
    if (parsed.protocol !== "https:" && parsed.protocol !== "http:") return "";
    return parsed.toString();
  } catch {
    return "";
  }
}

function safeParseJsonObject(raw: string | null | undefined): Record<string, unknown> | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw);
    return parsed && typeof parsed === "object" && !Array.isArray(parsed) ? (parsed as Record<string, unknown>) : null;
  } catch {
    return null;
  }
}

async function dispatchWolToHostRoom(env: Env, hostCode: string, mac: string): Promise<boolean> {
  try {
    const id = env.SESSION_ROOM.idFromName(hostCode);
    const stub = env.SESSION_ROOM.get(id);
    const res = await stub.fetch("https://room.internal/wol", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ mac }),
    });
    if (!res.ok) return false;
    const data = (await res.json()) as { sent?: number };
    return Number(data.sent || 0) > 0;
  } catch {
    return false;
  }
}

const ALLOWED_TYPES = new Set([
  "hello",
  "auth",
  "auth_pending",
  "auth_ok",
  "auth_fail",
  "access_request",
  "access_grant",
  "access_deny",
  "offer",
  "answer",
  "ice",
  "bye",
  "ping",
  "pong",
]);

function randomDeviceId(): string {
  const b = new Uint8Array(10);
  crypto.getRandomValues(b);
  return "dev_" + Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
}

async function isHostOnline(env: Env, code: string): Promise<boolean> {
  try {
    const id = env.SESSION_ROOM.idFromName(code);
    const stub = env.SESSION_ROOM.get(id);
    const res = await stub.fetch("https://room.internal/status");
    if (!res.ok) return false;
    const data = (await res.json()) as { online?: boolean };
    return Boolean(data.online);
  } catch {
    return false;
  }
}

export default {
  async fetch(request: Request, env: Env, ctx: ExecutionContext): Promise<Response> {
    const url = new URL(request.url);

    if (ALIAS_HOSTS.has(url.hostname.toLowerCase())) {
      const target = new URL(url.pathname + url.search, "https://desk.verotek.io");
      return new Response(null, {
        status: 301,
        headers: {
          Location: target.toString(),
          "Cache-Control": "public, max-age=3600",
        },
      });
    }

    if (url.pathname === "/.well-known/assetlinks.json" && (request.method === "GET" || request.method === "HEAD")) {
      const assetLinks = [
        {
          relation: ["delegate_permission/common.handle_all_urls"],
          target: {
            namespace: "android_app",
            package_name: "io.verotek.desk",
            sha256_cert_fingerprints: [
              "A8:BE:9E:A3:45:B0:DF:F0:E3:33:F2:37:CA:4A:70:39:DE:71:05:13:95:84:C4:62:B5:A8:47:AC:70:85:D3:55",
            ],
          },
        },
      ];
      return new Response(request.method === "HEAD" ? null : JSON.stringify(assetLinks, null, 2), {
        status: 200,
        headers: {
          "Content-Type": "application/json; charset=utf-8",
          "Cache-Control": "public, max-age=3600",
        },
      });
    }

    if (url.pathname === "/health") {
      return Response.json({
        ok: true,
        service: "verodesk-signaling",
        version: "0.2.0",
      });
    }

    // OAuth Google & Sign in with Apple
    if (url.pathname === "/auth/google" && request.method === "GET") {
      return handleGoogleStart(request, env);
    }
    if (url.pathname === "/auth/google/callback" && request.method === "GET") {
      return handleGoogleCallback(request, env);
    }
    if (url.pathname === "/auth/apple" && request.method === "GET") {
      return handleAppleStart(request, env);
    }
    if (url.pathname === "/auth/apple/callback" && request.method === "POST") {
      return handleAppleCallback(request, env);
    }
    if (url.pathname === "/api/auth/apple-native" && request.method === "POST") {
      return handleAppleNativeAuth(request, env);
    }
    if (url.pathname === "/api/auth/ios-exchange" && request.method === "POST") {
      return handleIosAuthExchange(request, env);
    }
    if (url.pathname === "/api/account" && request.method === "DELETE") {
      return handleDeleteAccount(request, env);
    }

    // API Account & Rubrica Dispositivi (multi-tenant WHERE user_id = ?)
    if (url.pathname === "/api/me" && request.method === "GET") {
      const sess = await getSession(request, env);
      return Response.json(
        {
          authenticated: Boolean(sess),
          user: sess
            ? { id: sess.uid, email: sess.email, name: sess.name, provider: sess.provider }
            : null,
          providers: {
            google: Boolean(env.GOOGLE_CLIENT_ID && env.GOOGLE_CLIENT_SECRET && env.SESSION_SECRET),
            apple: Boolean(env.APPLE_CLIENT_ID && env.SESSION_SECRET),
          },
        },
        { headers: NO_STORE_HEADERS }
      );
    }

    if (url.pathname === "/api/logout" && request.method === "POST") {
      return new Response(JSON.stringify({ ok: true }), {
        status: 200,
        headers: {
          "Content-Type": "application/json",
          "Set-Cookie": clearSessionCookie(),
        },
      });
    }

    if (url.pathname === "/api/online" && request.method === "GET") {
      const raw = (url.searchParams.get("codes") || "").split(",").slice(0, 20);
      const valid = [...new Set(raw.map((c) => normalizeCode(c)).filter((c): c is string => Boolean(c)))];
      const status: Record<string, boolean> = {};
      await Promise.all(
        valid.map(async (c) => {
          status[c] = await isHostOnline(env, c);
        })
      );
      return Response.json({ status }, { headers: NO_STORE_HEADERS });
    }

    if (url.pathname === "/api/ice-servers" && request.method === "GET") {
      const noStore = { "Cache-Control": "no-store" };
      const tokenId = (env.CF_TURN_TOKEN_ID || "").trim();
      const apiToken = (env.CF_TURN_API_TOKEN || "").trim();
      if (!tokenId || !apiToken) {
        return Response.json({ iceServers: DEFAULT_ICE_SERVERS, relay: false }, { headers: noStore });
      }
      try {
        const res = await fetch(
          `https://rtc.live.cloudflare.com/v1/turn/keys/${encodeURIComponent(tokenId)}/credentials/generate-ice-servers`,
          {
            method: "POST",
            headers: {
              Authorization: `Bearer ${apiToken}`,
              "Content-Type": "application/json",
            },
            body: JSON.stringify({ ttl: 3600 }),
          }
        );
        if (!res.ok) {
          return Response.json({ iceServers: DEFAULT_ICE_SERVERS, relay: false, fallback: true }, { headers: noStore });
        }
        const data = (await res.json()) as { iceServers?: unknown };
        const turnEntries = Array.isArray(data.iceServers)
          ? data.iceServers
          : data.iceServers && typeof data.iceServers === "object"
            ? [data.iceServers]
            : [];
        if (turnEntries.length === 0) {
          return Response.json({ iceServers: DEFAULT_ICE_SERVERS, relay: false, fallback: true }, { headers: noStore });
        }
        return Response.json(
          { iceServers: [...DEFAULT_ICE_SERVERS, ...turnEntries], relay: true, ttl: 3600 },
          { headers: noStore }
        );
      } catch {
        return Response.json({ iceServers: DEFAULT_ICE_SERVERS, relay: false, fallback: true }, { headers: noStore });
      }
    }

    if (url.pathname === "/api/devices" && request.method === "GET") {
      const sess = await getSession(request, env);
      if (!sess) {
        return Response.json({ error: "Autenticazione richiesta" }, { status: 401 });
      }
      const rows = await env.DB.prepare(
        "SELECT id, code, name, os, pin_enc, mac, wol_status, wol_relay_url, created_at FROM devices WHERE user_id = ? ORDER BY created_at DESC"
      )
        .bind(sess.uid)
        .all<{
          id: string;
          code: string;
          name: string;
          os: string;
          pin_enc: string;
          mac?: string;
          wol_status?: string;
          wol_relay_url?: string;
          created_at: number;
        }>();

      const list = rows.results || [];
      const secret = env.SESSION_SECRET || "";
      const enriched = await Promise.all(
        list.map(async (d) => {
          const pin = d.pin_enc && secret ? await decryptPin(d.pin_enc, secret) : "";
          return {
            id: d.id,
            code: d.code,
            name: d.name,
            os: d.os,
            pin,
            hasPin: Boolean(pin),
            mac: normalizeMac(d.mac),
            wolStatus: safeParseJsonObject(d.wol_status),
            wolRelayUrl: d.wol_relay_url || "",
            created_at: d.created_at,
            online: await isHostOnline(env, d.code),
          };
        })
      );
      return Response.json({ devices: enriched }, { headers: NO_STORE_HEADERS });
    }

    if (url.pathname === "/api/devices" && request.method === "POST") {
      const sess = await getSession(request, env);
      if (!sess) {
        return Response.json({ error: "Autenticazione richiesta" }, { status: 401 });
      }
      let body: {
        code?: string;
        name?: string;
        os?: string;
        pin?: string;
        keepExistingPin?: boolean;
        mac?: string;
        wolRelayUrl?: string;
        wolStatus?: Record<string, unknown>;
      };
      try {
        body = (await request.json()) as typeof body;
      } catch {
        return Response.json({ error: "JSON non valido" }, { status: 400 });
      }
      const code = normalizeCode(body.code || null);
      const name = String(body.name || "").trim().slice(0, 60);
      const os = String(body.os || "").trim().slice(0, 30);
      const pinRaw = typeof body.pin === "string" ? body.pin.slice(0, 64) : "";
      const mac = normalizeMac(body.mac);
      const wolRelayUrl = sanitizeWolRelayUrl(body.wolRelayUrl);
      const wolStatusJson =
        body.wolStatus && typeof body.wolStatus === "object"
          ? JSON.stringify(body.wolStatus).slice(0, 1500)
          : "";
      if (!code || !name) {
        return Response.json({ error: "Inserisci un nome valido e un codice a 9 cifre" }, { status: 400 });
      }

      const secret = env.SESSION_SECRET || "";
      const pinEnc = pinRaw && secret ? await encryptPin(pinRaw, secret) : "";
      const id = randomDeviceId();
      const now = Math.floor(Date.now() / 1000);

      if (body.keepExistingPin && !pinRaw) {
        await env.DB.prepare(
          `INSERT INTO devices (id, user_id, code, name, os, pin_enc, mac, wol_status, wol_relay_url, created_at)
           VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?)
           ON CONFLICT(user_id, code) DO UPDATE SET
             name = excluded.name,
             os = excluded.os,
             mac = COALESCE(NULLIF(excluded.mac, ''), devices.mac),
             wol_status = COALESCE(NULLIF(excluded.wol_status, ''), devices.wol_status),
             wol_relay_url = COALESCE(NULLIF(excluded.wol_relay_url, ''), devices.wol_relay_url)`
        )
          .bind(id, sess.uid, code, name, os, mac, wolStatusJson, wolRelayUrl, now)
          .run();
      } else {
        await env.DB.prepare(
          `INSERT INTO devices (id, user_id, code, name, os, pin_enc, mac, wol_status, wol_relay_url, created_at)
           VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
           ON CONFLICT(user_id, code) DO UPDATE SET
             name = excluded.name,
             os = excluded.os,
             pin_enc = excluded.pin_enc,
             mac = COALESCE(NULLIF(excluded.mac, ''), devices.mac),
             wol_status = COALESCE(NULLIF(excluded.wol_status, ''), devices.wol_status),
             wol_relay_url = COALESCE(NULLIF(excluded.wol_relay_url, ''), devices.wol_relay_url)`
        )
          .bind(id, sess.uid, code, name, os, pinEnc, mac, wolStatusJson, wolRelayUrl, now)
          .run();
      }

      const online = await isHostOnline(env, code);
      return Response.json(
        { ok: true, device: { id, code, name, os, hasPin: Boolean(pinRaw), mac, wolRelayUrl, online } },
        { status: 201 }
      );
    }

    if (url.pathname === "/api/devices/wol-meta" && request.method === "PATCH") {
      const sess = await getSession(request, env);
      if (!sess) {
        return Response.json({ error: "Autenticazione richiesta" }, { status: 401 });
      }
      let body: { code?: string; mac?: string; wolStatus?: Record<string, unknown>; wolRelayUrl?: string };
      try {
        body = (await request.json()) as typeof body;
      } catch {
        return Response.json({ error: "JSON non valido" }, { status: 400 });
      }
      const code = normalizeCode(body.code || null);
      if (!code) {
        return Response.json({ error: "Codice dispositivo non valido" }, { status: 400 });
      }
      const mac = normalizeMac(body.mac);
      const wolStatusJson =
        body.wolStatus && typeof body.wolStatus === "object"
          ? JSON.stringify(body.wolStatus).slice(0, 1500)
          : "";
      const hasRelayField = typeof body.wolRelayUrl === "string";
      const wolRelayUrl = hasRelayField ? sanitizeWolRelayUrl(body.wolRelayUrl) : "";

      if (hasRelayField) {
        await env.DB.prepare(
          `UPDATE devices
           SET mac = COALESCE(NULLIF(?, ''), mac),
               wol_status = COALESCE(NULLIF(?, ''), wol_status),
               wol_relay_url = ?
           WHERE user_id = ? AND code = ?`
        )
          .bind(mac, wolStatusJson, wolRelayUrl, sess.uid, code)
          .run();
      } else {
        await env.DB.prepare(
          `UPDATE devices
           SET mac = COALESCE(NULLIF(?, ''), mac),
               wol_status = COALESCE(NULLIF(?, ''), wol_status)
           WHERE user_id = ? AND code = ?`
        )
          .bind(mac, wolStatusJson, sess.uid, code)
          .run();
      }
      return Response.json({ ok: true, code, mac });
    }

    if (url.pathname.startsWith("/api/devices/") && url.pathname.endsWith("/wol") && request.method === "POST") {
      const sess = await getSession(request, env);
      if (!sess) {
        return Response.json({ error: "Autenticazione richiesta" }, { status: 401 });
      }
      const devId = url.pathname.slice("/api/devices/".length, -"/wol".length).trim();
      if (!devId) {
        return Response.json({ error: "ID dispositivo mancante" }, { status: 400 });
      }
      const target = await env.DB.prepare(
        "SELECT id, code, name, mac, wol_relay_url FROM devices WHERE id = ? AND user_id = ?"
      )
        .bind(devId, sess.uid)
        .first<{ id: string; code: string; name: string; mac?: string; wol_relay_url?: string }>();
      if (!target) {
        return Response.json({ ok: false, error: "Dispositivo non trovato" }, { status: 404 });
      }
      const mac = normalizeMac(target.mac);
      if (!mac) {
        return Response.json(
          {
            ok: false,
            code: "NO_MAC",
            error: "MAC address mancante: collegati una volta al PC acceso per rilevarlo automaticamente oppure inseriscilo nella scheda dispositivo.",
          },
          { status: 400 }
        );
      }

      if (await isHostOnline(env, target.code)) {
        return Response.json({ ok: true, alreadyOnline: true, mac, sentVia: [] });
      }

      const sentVia: string[] = [];
      let method: "http_relay" | "nas_relay" | "peer_relay" | "none" = "none";
      let usedDedicatedRelay = false;

      const relayUrl = sanitizeWolRelayUrl(target.wol_relay_url);
      if (relayUrl) {
        try {
          const r = await fetch(relayUrl, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: JSON.stringify({ target: target.name, mac, broadcastAddr: "255.255.255.255" }),
            signal: AbortSignal.timeout(5000),
          });
          if (r.ok) {
            sentVia.push(`Relay ${new URL(relayUrl).host}`);
            method = "http_relay";
            usedDedicatedRelay = true;
          }
        } catch {
          // fallback ai peer host online dello stesso account
        }
      }

      const peersRes = await env.DB.prepare(
        "SELECT code, name, os FROM devices WHERE user_id = ? AND code != ?"
      )
        .bind(sess.uid, target.code)
        .all<{ code: string; name: string; os?: string }>();
      const sortedPeers = [...(peersRes.results || [])].sort(
        (a, b) => Number(isRelayOs(b.os)) - Number(isRelayOs(a.os))
      );
      for (const peer of sortedPeers) {
        if (await dispatchWolToHostRoom(env, peer.code, mac)) {
          sentVia.push(peer.name || peer.code);
          if (isRelayOs(peer.os)) {
            usedDedicatedRelay = true;
            if (method === "none" || method === "peer_relay") method = "nas_relay";
          } else if (method === "none") {
            method = "peer_relay";
          }
        }
      }

      if (sentVia.length === 0) {
        return Response.json(
          {
            ok: false,
            code: "NO_RELAY_ONLINE",
            mac,
            error:
              "Nessun altro dispositivo VeroDesk acceso nella stessa rete (né relay NAS configurato) per inviare il Magic Packet al PC spento.",
          },
          { status: 503 }
        );
      }

      const warning =
        !usedDedicatedRelay && method === "peer_relay"
          ? "Nessun relay NAS attivo: Magic Packet inviato tramite un altro computer (funziona solo se si trova nella stessa rete locale del PC spento)."
          : "";
      return Response.json(warning ? { ok: true, mac, method, sentVia, warning } : { ok: true, mac, method, sentVia });
    }

    if (url.pathname.startsWith("/api/devices/") && request.method === "DELETE") {
      const sess = await getSession(request, env);
      if (!sess) {
        return Response.json({ error: "Autenticazione richiesta" }, { status: 401 });
      }
      const devId = url.pathname.slice("/api/devices/".length).trim();
      if (!devId) {
        return Response.json({ error: "ID dispositivo mancante" }, { status: 400 });
      }
      await env.DB.prepare("DELETE FROM devices WHERE id = ? AND user_id = ?")
        .bind(devId, sess.uid)
        .run();
      return Response.json({ ok: true });
    }

    if (url.pathname.startsWith("/media/") && (request.method === "GET" || request.method === "HEAD")) {
      const file = url.pathname.slice("/media/".length);
      if (!/^[a-z0-9._-]+\.(mp4|webm|webp|png|jpg)$/i.test(file)) {
        return new Response("File non trovato", { status: 404 });
      }
      const key = `media/${file}`;
      const rangeHeader = request.headers.get("Range");
      const obj = await env.DOWNLOADS.get(key, rangeHeader ? { range: request.headers } : undefined);
      if (!obj) {
        return new Response("Media non trovato", { status: 404 });
      }
      const headers = new Headers();
      obj.writeHttpMetadata(headers);
      if (!headers.get("content-type")) {
        const ext = file.split(".").pop()?.toLowerCase();
        headers.set(
          "content-type",
          ext === "mp4" ? "video/mp4" : ext === "webm" ? "video/webm" : ext === "webp" ? "image/webp" : "application/octet-stream"
        );
      }
      headers.set("etag", obj.httpEtag);
      headers.set("accept-ranges", "bytes");
      headers.set("cache-control", "public, max-age=86400, immutable");
      if (rangeHeader && obj.range && "offset" in obj.range) {
        const start = obj.range.offset ?? 0;
        const len = obj.range.length ?? obj.size - start;
        const end = start + len - 1;
        headers.set("content-range", `bytes ${start}-${end}/${obj.size}`);
        headers.set("content-length", String(len));
        return new Response(request.method === "HEAD" ? null : obj.body, { status: 206, headers });
      }
      headers.set("content-length", String(obj.size));
      return new Response(request.method === "HEAD" ? null : obj.body, { status: 200, headers });
    }

    if (url.pathname === "/api/admin/users" && request.method === "GET") {
      if (!isAdminAuthorized(request, env)) {
        return Response.json({ error: "Non autorizzato" }, { status: 401 });
      }
      const now = Math.floor(Date.now() / 1000);
      const since7d = now - 86400 * 7;
      const [summary, rows] = await Promise.all([
        env.DB.prepare(
          `SELECT
            (SELECT COUNT(*) FROM users) AS total_users,
            (SELECT COUNT(*) FROM users WHERE created_at >= ?) AS new_users_7d,
            (SELECT COUNT(*) FROM users WHERE last_login_at >= ?) AS active_users_7d,
            (SELECT COUNT(*) FROM devices) AS total_devices`
        )
          .bind(since7d, since7d)
          .first<Record<string, number>>(),
        env.DB.prepare(
          `SELECT u.id, u.provider, u.email, u.display_name, u.created_at, u.last_login_at,
            COUNT(d.id) AS devices_count
           FROM users u
           LEFT JOIN devices d ON d.user_id = u.id
           GROUP BY u.id
           ORDER BY u.last_login_at DESC
           LIMIT 100`
        ).all<Record<string, unknown>>(),
      ]);

      const users = rows.results || [];
      if (url.searchParams.get("format") === "html") {
        const keyParam = encodeURIComponent(url.searchParams.get("key") || "");
        const fmtTs = (v: unknown) => {
          const n = Number(v || 0);
          return n > 0 ? new Date(n * 1000).toISOString().slice(0, 16).replace("T", " ") : "—";
        };
        const tr =
          users.length > 0
            ? users
                .map(
                  (u) =>
                    `<tr><td><strong>${escapeHtml(String(u.display_name || ""))}</strong></td><td class="mono">${escapeHtml(String(u.email || "—"))}</td><td class="mono">${escapeHtml(String(u.provider || ""))}</td><td>${Number(u.devices_count || 0)}</td><td class="mono muted">${escapeHtml(fmtTs(u.created_at))}</td><td class="mono muted">${escapeHtml(fmtTs(u.last_login_at))}</td></tr>`
                )
                .join("")
            : `<tr><td colspan="6" class="muted">Nessun utente registrato.</td></tr>`;
        const html = `<!doctype html><html lang="it"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex,nofollow"><title>VeroDesk · Utenti Registrati</title><style>body{margin:0;background:#0b0c0e;color:#f5f6f8;font:14px/1.5 -apple-system,BlinkMacSystemFont,sans-serif;padding:24px}.wrap{max-width:1080px;margin:0 auto}header{display:flex;justify-content:space-between;align-items:center;gap:12px;flex-wrap:wrap;margin-bottom:20px}h1{margin:0;font-size:22px}.pill{padding:6px 12px;border-radius:999px;border:1px solid rgba(255,255,255,.14);color:#f5f6f8;text-decoration:none;font-size:12px;background:#14161a}.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(160px,1fr));gap:12px;margin-bottom:20px}.kpi{background:#14161a;border:1px solid rgba(255,255,255,.1);border-radius:14px;padding:16px}.kpi span{display:block;color:#9aa2b1;font-size:12px;margin-bottom:6px}.kpi strong{font-size:26px}.card{background:#14161a;border:1px solid rgba(255,255,255,.1);border-radius:14px;padding:18px;overflow-x:auto}table{width:100%;border-collapse:collapse;font-size:13px}th,td{text-align:left;padding:9px 8px;border-bottom:1px solid rgba(255,255,255,.1)}th{color:#9aa2b1;font-size:12px}.mono{font-family:ui-monospace,Menlo,monospace}.muted{color:#9aa2b1}</style></head><body><div class="wrap"><header><div><h1>VeroDesk · Utenti Registrati &amp; Flotta</h1><div class="muted">Dati live D1 verodesk-db (Google / Apple Sign-In)</div></div><div><a class="pill" href="https://telemetry.veroled.com/dashboard?key=${keyParam}">Hub Telemetria &amp; UTM →</a> <a class="pill" href="/api/admin/users?key=${keyParam}">JSON</a></div></header><section class="kpis"><div class="kpi"><span>Utenti totali</span><strong>${Number(summary?.total_users || 0)}</strong></div><div class="kpi"><span>Nuovi (7 gg)</span><strong>${Number(summary?.new_users_7d || 0)}</strong></div><div class="kpi"><span>Attivi (7 gg)</span><strong>${Number(summary?.active_users_7d || 0)}</strong></div><div class="kpi"><span>PC salvati</span><strong>${Number(summary?.total_devices || 0)}</strong></div></section><div class="card"><table><thead><tr><th>Nome</th><th>Email</th><th>Provider</th><th>PC salvati</th><th>Registrato (UTC)</th><th>Ultimo accesso (UTC)</th></tr></thead><tbody>${tr}</tbody></table></div></div></body></html>`;
        return new Response(html, {
          status: 200,
          headers: {
            "Content-Type": "text/html; charset=utf-8",
            "Cache-Control": "no-store",
            "X-Robots-Tag": "noindex, nofollow",
          },
        });
      }

      return Response.json(
        { summary: summary || {}, users },
        { headers: { "Cache-Control": "no-store" } }
      );
    }

    if (url.pathname.startsWith("/download/")) {
      const key = url.pathname.slice("/download/".length);
      const contentType = downloadContentType(key);
      if (!contentType) {
        return new Response("File non trovato", { status: 404 });
      }
      const obj = await env.DOWNLOADS.get(key);
      if (!obj) {
        return new Response("Pacchetto non ancora caricato", { status: 404 });
      }
      const headers = new Headers();
      obj.writeHttpMetadata(headers);
      headers.set("etag", obj.httpEtag);
      headers.set("content-type", contentType);
      const disposition = contentType === "application/pdf" ? "inline" : "attachment";
      headers.set("content-disposition", `${disposition}; filename="${key}"`);
      headers.set("cache-control", "no-cache, must-revalidate");
      const ua = request.headers.get("User-Agent") || "";
      const os = /Mac OS X|Macintosh/i.test(ua)
        ? "macOS"
        : /Windows/i.test(ua)
          ? "Windows"
          : /Android/i.test(ua)
            ? "Android"
            : /iPhone|iPad/i.test(ua)
              ? "iOS"
              : "other";
      const country = String((request as Request & { cf?: { country?: string } }).cf?.country || "");
      const refHeader = request.headers.get("Referer") || "";
      let refHost = "";
      try {
        if (refHeader) refHost = new URL(refHeader).hostname;
      } catch {
        // ignore
      }
      const utmSource = (url.searchParams.get("utm_source") || "").slice(0, 48);
      const utmCampaign = (url.searchParams.get("utm_campaign") || "").slice(0, 64);
      const meta: Record<string, string> = { file: key, source: "server" };
      if (utmSource) meta.utm_source = utmSource;
      if (utmCampaign) meta.utm_campaign = utmCampaign;
      ctx.waitUntil(
        fetch("https://telemetry.veroled.com/t", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({
            tool: "verodesk",
            event: "download",
            os,
            version: "0.2.0",
            host: url.hostname,
            path: url.pathname,
            referrer: refHost,
            country,
            meta,
          }),
        }).catch(() => {})
      );
      return new Response(obj.body, { headers });
    }

    if (url.pathname === "/ws") {
      if (request.headers.get("Upgrade") !== "websocket") {
        return new Response("Expected WebSocket upgrade", { status: 426 });
      }
      const code = normalizeCode(url.searchParams.get("code"));
      const role = url.searchParams.get("role");
      if (!code || !isValidRole(role)) {
        return new Response("Parametri code (9 cifre) o role (host|viewer) non validi", {
          status: 400,
        });
      }

      const id = env.SESSION_ROOM.idFromName(code);
      const stub = env.SESSION_ROOM.get(id);
      return stub.fetch(request);
    }

    return env.ASSETS.fetch(request);
  },
};

export class SessionRoom implements DurableObject {
  private readonly state: DurableObjectState;

  constructor(state: DurableObjectState) {
    this.state = state;
  }

  async fetch(request: Request): Promise<Response> {
    const url = new URL(request.url);
    if (url.pathname === "/status") {
      return Response.json({
        online: this.getLiveHostSockets().length > 0,
      });
    }

    if (url.pathname === "/wol" && request.method === "POST") {
      let body: { mac?: string; broadcast?: string };
      try {
        body = (await request.json()) as { mac?: string; broadcast?: string };
      } catch {
        return Response.json({ sent: 0 }, { status: 400 });
      }
      const mac = normalizeMac(body.mac);
      if (!mac) {
        return Response.json({ sent: 0 }, { status: 400 });
      }
      const hosts = this.getLiveHostSockets();
      for (const h of hosts) {
        this.safeSend(h, {
          type: "wol_send",
          mac,
          broadcast: typeof body.broadcast === "string" ? body.broadcast.slice(0, 64) : "",
        });
      }
      return Response.json({ sent: hosts.length, mac });
    }

    const role = url.searchParams.get("role");
    if (!isValidRole(role)) {
      return new Response("Ruolo non valido", { status: 400 });
    }

    if (role === "host" || role === "viewer") {
      for (const existing of this.state.getWebSockets(role)) {
        try {
          existing.close(4001, `Sostituito da nuova sessione ${role}`);
        } catch {
          // ignore
        }
      }
    }

    const pair = new WebSocketPair();
    const [client, server] = Object.values(pair);
    this.state.acceptWebSocket(server, [role]);
    if (role === "host") {
      const now = Date.now();
      const netHash = await hashNetIp(request.headers.get("CF-Connecting-IP"));
      this.writeAttachment(server, { connectedAt: now, lastSeen: now, hasPing: false, netHash });
    }

    const otherRole: PeerRole = role === "host" ? "viewer" : "host";
    const others = otherRole === "host" ? this.getLiveHostSockets() : this.state.getWebSockets(otherRole);

    if (others.length > 0) {
      this.safeSend(server, { type: "peer_ready", peer: otherRole });
      for (const peer of others) {
        this.safeSend(peer, { type: "peer_joined", peer: role });
      }
    } else if (role === "viewer") {
      this.safeSend(server, { type: "host_offline" });
    }

    return new Response(null, { status: 101, webSocket: client });
  }

  async webSocketMessage(ws: WebSocket, rawMessage: string | ArrayBuffer): Promise<void> {
    if (typeof rawMessage !== "string" || rawMessage.length > 65536) {
      return;
    }

    let msg: { type?: string; [key: string]: unknown };
    try {
      msg = JSON.parse(rawMessage);
    } catch {
      return;
    }

    if (!msg || typeof msg.type !== "string" || !ALLOWED_TYPES.has(msg.type)) {
      return;
    }

    const tags = this.state.getTags(ws);
    const senderRole: PeerRole = tags[0] === "host" ? "host" : "viewer";
    const now = Date.now();

    if (senderRole === "host") {
      const prev = this.readAttachment(ws);
      this.writeAttachment(ws, {
        connectedAt: Number(prev?.connectedAt || now),
        lastSeen: now,
        hasPing: Boolean(prev?.hasPing || msg.type === "ping"),
        netHash: prev?.netHash || "",
      });
    }

    if (msg.type === "ping") {
      this.safeSend(ws, { type: "pong", ts: now });
      return;
    }

    const targetRole: PeerRole = senderRole === "host" ? "viewer" : "host";
    const peers = targetRole === "host" ? this.getLiveHostSockets(now) : this.state.getWebSockets(targetRole);

    for (const peer of peers) {
      this.safeSend(peer, msg);
    }
  }

  async webSocketClose(ws: WebSocket): Promise<void> {
    const tags = this.state.getTags(ws);
    const senderRole = tags[0] === "host" ? "host" : "viewer";
    const remainingSameRole = this.state.getWebSockets(senderRole).filter((s) => s !== ws);
    if (remainingSameRole.length > 0) {
      return;
    }
    const targetRole: PeerRole = senderRole === "host" ? "viewer" : "host";
    for (const peer of this.state.getWebSockets(targetRole)) {
      this.safeSend(peer, { type: "peer_left", peer: senderRole });
    }
  }

  async webSocketError(ws: WebSocket): Promise<void> {
    try {
      ws.close(1011, "Errore WebSocket");
    } catch {
      // ignore
    }
    await this.webSocketClose(ws);
  }

  private readAttachment(ws: WebSocket): HostSocketAttachment | null {
    try {
      const fn = (ws as WebSocket & { deserializeAttachment?: () => unknown }).deserializeAttachment;
      if (typeof fn !== "function") return null;
      const raw = fn.call(ws);
      if (!raw || typeof raw !== "object" || Array.isArray(raw)) return null;
      return raw as HostSocketAttachment;
    } catch {
      return null;
    }
  }

  private writeAttachment(ws: WebSocket, att: HostSocketAttachment): void {
    try {
      const fn = (ws as WebSocket & { serializeAttachment?: (v: unknown) => void }).serializeAttachment;
      if (typeof fn === "function") {
        fn.call(ws, att);
      }
    } catch {
      // ignore
    }
  }

  private isHostSocketStale(ws: WebSocket, now: number): boolean {
    const att = this.readAttachment(ws);
    if (!att || !att.hasPing) return false;
    const lastSeen = Number(att.lastSeen || 0);
    return lastSeen > 0 && now - lastSeen > HOST_HEARTBEAT_TIMEOUT_MS;
  }

  private getLiveHostSockets(now = Date.now()): WebSocket[] {
    const allHosts = this.state.getWebSockets("host");
    const live: WebSocket[] = [];
    let reapedAny = false;
    for (const ws of allHosts) {
      if (this.isHostSocketStale(ws, now)) {
        reapedAny = true;
        try {
          ws.close(4008, "Heartbeat host scaduto");
        } catch {
          // ignore
        }
      } else {
        live.push(ws);
      }
    }
    if (reapedAny && live.length === 0) {
      for (const viewer of this.state.getWebSockets("viewer")) {
        this.safeSend(viewer, { type: "peer_left", peer: "host" });
      }
    }
    return live;
  }

  private safeSend(ws: WebSocket, payload: unknown): void {
    try {
      ws.send(JSON.stringify(payload));
    } catch {
      // socket already closed
    }
  }
}
