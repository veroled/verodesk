import test, { after } from "node:test";
import assert from "node:assert/strict";
import crypto from "node:crypto";
import fs from "node:fs";
import os from "node:os";
import path from "node:path";
import { stripTypeScriptTypes } from "node:module";
import { fileURLToPath, pathToFileURL } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const tmpDir = fs.mkdtempSync(path.join(os.tmpdir(), "verodesk-worker-test-"));

function loadStrippedTsModule(filename, rewrites = []) {
  let src = fs.readFileSync(path.join(__dirname, filename), "utf8");
  for (const [from, to] of rewrites) {
    src = src.replaceAll(from, to);
  }
  const js = stripTypeScriptTypes(src, { mode: "transform" });
  const outPath = path.join(tmpDir, filename.replace(/\.ts$/, ".mjs"));
  fs.writeFileSync(outPath, js, "utf8");
  return import(pathToFileURL(outPath).href);
}

const authMod = await loadStrippedTsModule("auth.ts");
const workerMod = await loadStrippedTsModule("index.ts", [
  ["from \"./auth\"", "from \"./auth.mjs\""],
  ["AuthEnv,\n", ""],
]);
const worker = workerMod.default;

after(() => {
  fs.rmSync(tmpDir, { recursive: true, force: true });
});

function createMockD1() {
  const devices = new Map(); // key: `${user_id}:${code}` -> row
  const users = new Map(); // key: id -> row

  return {
    devices,
    users,
    prepare(sql) {
      const normalized = sql.replace(/\s+/g, " ").trim();
      return {
        bind(...params) {
          return {
            async first() {
              if (normalized.startsWith("SELECT id, email, display_name FROM users WHERE provider = ? AND provider_sub = ?")) {
                const [provider, sub] = params;
                for (const u of users.values()) {
                  if (u.provider === provider && u.provider_sub === sub) {
                    return { id: u.id, email: u.email, display_name: u.display_name };
                  }
                }
                return null;
              }
              if (normalized.startsWith("SELECT id, code, name, mac, wol_relay_url FROM devices WHERE id = ? AND user_id = ?")) {
                const [id, uid] = params;
                for (const d of devices.values()) {
                  if (d.id === id && d.user_id === uid) return { ...d };
                }
                return null;
              }
              throw new Error(`Query first() non gestita nel mock D1: ${normalized}`);
            },
            async all() {
              if (normalized.startsWith("SELECT id, code, name, os, pin_enc, mac, wol_status, wol_relay_url, created_at FROM devices WHERE user_id = ?")) {
                const [uid] = params;
                const results = [...devices.values()]
                  .filter((r) => r.user_id === uid)
                  .sort((a, b) => b.created_at - a.created_at)
                  .map((r) => ({ ...r }));
                return { results };
              }
              if (normalized.startsWith("SELECT code, name, os FROM devices WHERE user_id = ? AND code != ?")) {
                const [uid, code] = params;
                const results = [...devices.values()]
                  .filter((r) => r.user_id === uid && r.code !== code)
                  .map((r) => ({ code: r.code, name: r.name, os: r.os || "" }));
                return { results };
              }
              throw new Error(`Query all() non gestita nel mock D1: ${normalized}`);
            },
            async run() {
              if (normalized.startsWith("INSERT INTO users")) {
                const [id, provider, provider_sub, email, display_name, avatar_url, created_at, last_login_at] = params;
                users.set(id, { id, provider, provider_sub, email, display_name, avatar_url, created_at, last_login_at });
                return { success: true };
              }
              if (normalized.startsWith("UPDATE users SET")) {
                const [email, display_name, avatar_url, last_login_at, id] = params;
                const prev = users.get(id);
                if (prev) {
                  users.set(id, { ...prev, email, display_name, avatar_url, last_login_at });
                }
                return { success: true };
              }
              if (normalized.includes("ON CONFLICT(user_id, code) DO UPDATE SET name = excluded.name, os = excluded.os, pin_enc = excluded.pin_enc")) {
                const [id, user_id, code, name, osName, pin_enc, mac, wol_status, wol_relay_url, created_at] = params;
                const key = `${user_id}:${code}`;
                const prev = devices.get(key);
                if (prev) {
                  devices.set(key, {
                    ...prev,
                    name,
                    os: osName,
                    pin_enc,
                    mac: mac || prev.mac || "",
                    wol_status: wol_status || prev.wol_status || "",
                    wol_relay_url: wol_relay_url || prev.wol_relay_url || "",
                  });
                } else {
                  devices.set(key, { id, user_id, code, name, os: osName, pin_enc, mac: mac || "", wol_status: wol_status || "", wol_relay_url: wol_relay_url || "", created_at });
                }
                return { success: true };
              }
              if (normalized.includes("ON CONFLICT(user_id, code) DO UPDATE SET name = excluded.name, os = excluded.os")) {
                const [id, user_id, code, name, osName, mac, wol_status, wol_relay_url, created_at] = params;
                const key = `${user_id}:${code}`;
                const prev = devices.get(key);
                if (prev) {
                  devices.set(key, {
                    ...prev,
                    name,
                    os: osName,
                    mac: mac || prev.mac || "",
                    wol_status: wol_status || prev.wol_status || "",
                    wol_relay_url: wol_relay_url || prev.wol_relay_url || "",
                  });
                } else {
                  devices.set(key, { id, user_id, code, name, os: osName, pin_enc: "", mac: mac || "", wol_status: wol_status || "", wol_relay_url: wol_relay_url || "", created_at });
                }
                return { success: true };
              }
              if (normalized.startsWith("UPDATE devices SET mac = COALESCE")) {
                if (params.length === 5) {
                  const [mac, wol_status, wol_relay_url, user_id, code] = params;
                  const prev = devices.get(`${user_id}:${code}`);
                  if (prev) {
                    devices.set(`${user_id}:${code}`, {
                      ...prev,
                      mac: mac || prev.mac || "",
                      wol_status: wol_status || prev.wol_status || "",
                      wol_relay_url,
                    });
                  }
                } else {
                  const [mac, wol_status, user_id, code] = params;
                  const prev = devices.get(`${user_id}:${code}`);
                  if (prev) {
                    devices.set(`${user_id}:${code}`, {
                      ...prev,
                      mac: mac || prev.mac || "",
                      wol_status: wol_status || prev.wol_status || "",
                    });
                  }
                }
                return { success: true };
              }
              if (normalized === "DELETE FROM devices WHERE id = ? AND user_id = ?") {
                const [id, user_id] = params;
                for (const [k, row] of devices.entries()) {
                  if (row.id === id && row.user_id === user_id) {
                    devices.delete(k);
                  }
                }
                return { success: true };
              }
              if (normalized === "DELETE FROM devices WHERE user_id = ?") {
                const [user_id] = params;
                for (const [k, row] of devices.entries()) {
                  if (row.user_id === user_id) {
                    devices.delete(k);
                  }
                }
                return { success: true };
              }
              if (normalized === "DELETE FROM users WHERE id = ?") {
                const [id] = params;
                users.delete(id);
                return { success: true };
              }
              throw new Error(`Query run() non gestita nel mock D1: ${normalized}`);
            },
          };
        },
      };
    },
  };
}

function createMockEnv(onlineCodes = new Set()) {
  const DB = createMockD1();
  const env = {
    DB,
    SESSION_SECRET: "verodesk-regression-secret-32-bytes-key",
    GOOGLE_CLIENT_ID: "test-google-client-id",
    GOOGLE_CLIENT_SECRET: "test-google-client-secret",
    APPLE_CLIENT_ID: "io.verotek.desk.web",
    SESSION_ROOM: {
      idFromName(code) {
        return code;
      },
      get(code) {
        return {
          async fetch(reqUrl) {
            if (String(reqUrl).endsWith("/status")) {
              return Response.json({ online: onlineCodes.has(code) });
            }
            if (String(reqUrl).endsWith("/wol")) {
              return Response.json({ sent: onlineCodes.has(code) ? 1 : 0 });
            }
            return new Response("not found", { status: 404 });
          },
        };
      },
    },
    ASSETS: {
      async fetch() {
        return new Response("static", { status: 200 });
      },
    },
    DOWNLOADS: {
      async get() {
        return null;
      },
    },
  };
  return env;
}

async function makeAuthCookie(env, user) {
  const setCookie = await authMod.createSessionCookie(user, env.SESSION_SECRET);
  return setCookie.split(";")[0];
}

function normalizeCode(raw) {
  if (!raw) return null;
  const digits = raw.replace(/\D/g, "");
  return /^\d{9}$/.test(digits) ? digits : null;
}

function parseCookies(header) {
  const out = {};
  if (!header) return out;
  for (const part of header.split(";")) {
    const idx = part.indexOf("=");
    if (idx <= 0) continue;
    out[part.slice(0, idx).trim()] = part.slice(idx + 1).trim();
  }
  return out;
}

function signHmacToken(payload, secret) {
  const body = Buffer.from(JSON.stringify(payload)).toString("base64url");
  const sig = crypto.createHmac("sha256", secret).update(body).digest("base64url");
  return `${body}.${sig}`;
}

function verifyHmacToken(token, secret) {
  const parts = String(token || "").split(".");
  if (parts.length !== 2) return null;
  const [body, sig] = parts;
  const expected = crypto.createHmac("sha256", secret).update(body).digest("base64url");
  const a = Buffer.from(expected);
  const b = Buffer.from(sig);
  if (a.length !== b.length || !crypto.timingSafeEqual(a, b)) return null;
  return JSON.parse(Buffer.from(body, "base64url").toString("utf8"));
}

test("normalizeCode accetta codici a 9 cifre con o senza trattini/spazi", () => {
  assert.equal(normalizeCode("482-917-305"), "482917305");
  assert.equal(normalizeCode("482 917 305"), "482917305");
  assert.equal(normalizeCode("482917305"), "482917305");
  assert.equal(workerMod.normalizeCode("111-222-333"), "111222333");
});

test("normalizeCode rifiuta codici incompleti o non validi", () => {
  assert.equal(normalizeCode("12345"), null);
  assert.equal(normalizeCode("1234567890"), null);
  assert.equal(normalizeCode(""), null);
  assert.equal(normalizeCode(null), null);
  assert.equal(workerMod.normalizeCode("abc-123"), null);
});

test("HMAC session token: firma valida passa e token manomesso viene rifiutato", () => {
  const secret = "test-secret-key-32-bytes-minimum";
  const tok = signHmacToken({ uid: "u_123", provider: "google", exp: 9999999999 }, secret);
  const ok = verifyHmacToken(tok, secret);
  assert.equal(ok.uid, "u_123");
  assert.equal(ok.provider, "google");

  // Token manomesso o secret errato -> null
  assert.equal(verifyHmacToken(tok + "x", secret), null);
  assert.equal(verifyHmacToken(tok, "wrong-secret"), null);
});

test("parseCookies estrae verodesk_sess correttamente", () => {
  const c = parseCookies("foo=1; verodesk_sess=abc.def; bar=2");
  assert.equal(c.verodesk_sess, "abc.def");
  assert.equal(authMod.parseCookies("foo=1; verodesk_sess=abc.def; bar=2").verodesk_sess, "abc.def");
});

test("AES-256-GCM cifratura e decifratura password dispositivo", async () => {
  const secret = "test-secret-key-for-aes-gcm";
  const keyBytes = crypto.createHash("sha256").update(`verodesk-pin-v1:${secret}`).digest();
  const iv = crypto.randomBytes(12);
  const cipher = crypto.createCipheriv("aes-256-gcm", keyBytes, iv);
  const ct = Buffer.concat([cipher.update("MiaPass#2026!", "utf8"), cipher.final()]);
  const tag = cipher.getAuthTag();

  const decipher = crypto.createDecipheriv("aes-256-gcm", keyBytes, iv);
  decipher.setAuthTag(tag);
  const pt = Buffer.concat([decipher.update(ct), decipher.final()]).toString("utf8");
  assert.equal(pt, "MiaPass#2026!");

  // Verifica anche la reale implementazione WebCrypto in src/auth.ts
  const enc = await authMod.encryptPin("MiaPass#2026!", secret);
  assert.notEqual(enc, "MiaPass#2026!");
  assert.equal(await authMod.decryptPin(enc, secret), "MiaPass#2026!");
  assert.equal(await authMod.decryptPin(enc, "wrong-secret"), "");
  assert.equal(await authMod.decryptPin("malformed-payload", secret), "");
});

test("Auth & /api/me: sessione valida, scaduta, manomessa e /api/logout", async () => {
  const env = createMockEnv();

  const anonRes = await worker.fetch(new Request("https://desk.verotek.io/api/me"), env);
  assert.equal(anonRes.status, 200);
  const anonJson = await anonRes.json();
  assert.equal(anonJson.authenticated, false);
  assert.equal(anonJson.user, null);
  assert.deepEqual(anonJson.providers, { google: true, apple: true });

  const cookie = await makeAuthCookie(env, {
    uid: "u_paolo",
    provider: "google",
    email: "paolo@veroled.it",
    name: "Paolo",
  });
  const meRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/me", { headers: { Cookie: cookie } }),
    env
  );
  assert.equal(meRes.status, 200);
  const meJson = await meRes.json();
  assert.equal(meJson.authenticated, true);
  assert.equal(meJson.user.id, "u_paolo");
  assert.equal(meJson.user.provider, "google");

  // Token scaduto -> non autenticato
  const expiredTok = await authMod.signToken(
    { uid: "u_paolo", provider: "google", email: "paolo@veroled.it", name: "Paolo", exp: 1 },
    env.SESSION_SECRET
  );
  const expRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/me", {
      headers: { Cookie: `verodesk_sess=${expiredTok}` },
    }),
    env
  );
  assert.equal((await expRes.json()).authenticated, false);

  // Logout cancella il cookie di sessione
  const logoutRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/logout", { method: "POST" }),
    env
  );
  assert.equal(logoutRes.status, 200);
  const setCookie = logoutRes.headers.get("Set-Cookie") || "";
  assert.match(setCookie, /verodesk_sess=/);
  assert.match(setCookie, /Max-Age=0/);
  assert.match(setCookie, /HttpOnly/);
  assert.match(setCookie, /Secure/);
});

test("Auth OAuth state protection: Google start e callback rifiutano state mancante o errato", async () => {
  const env = createMockEnv();

  const startRes = await worker.fetch(new Request("https://desk.verotek.io/auth/google"), env);
  assert.equal(startRes.status, 302);
  assert.match(startRes.headers.get("Location") || "", /^https:\/\/accounts\.google\.com\/o\/oauth2\/v2\/auth/);
  assert.match(startRes.headers.get("Set-Cookie") || "", /verodesk_oauth_state=/);

  const badGoogleCb = await worker.fetch(
    new Request("https://desk.verotek.io/auth/google/callback?code=abc&state=forged"),
    env
  );
  assert.equal(badGoogleCb.status, 302);
  assert.equal(badGoogleCb.headers.get("Location"), "https://desk.verotek.io/?auth_error=invalid_state");

  const appleForm = new FormData();
  appleForm.set("state", "forged");
  appleForm.set("id_token", "a.b.c");
  const badAppleCb = await worker.fetch(
    new Request("https://desk.verotek.io/auth/apple/callback", { method: "POST", body: appleForm }),
    env
  );
  assert.equal(badAppleCb.status, 302);
  assert.equal(badAppleCb.headers.get("Location"), "https://desk.verotek.io/?auth_error=invalid_state");
});

test("/api/devices fail-closed: 401 senza sessione valida e 400 su input non valido", async () => {
  const env = createMockEnv();

  for (const [method, url] of [
    ["GET", "https://desk.verotek.io/api/devices"],
    ["POST", "https://desk.verotek.io/api/devices"],
    ["DELETE", "https://desk.verotek.io/api/devices/dev_123"],
  ]) {
    const res = await worker.fetch(new Request(url, { method }), env);
    assert.equal(res.status, 401, `${method} ${url} deve restituire 401 senza sessione`);
  }

  const cookie = await makeAuthCookie(env, {
    uid: "u_paolo",
    provider: "apple",
    email: "paolo@veroled.it",
    name: "Paolo",
  });

  // JSON non valido -> 400
  const badJsonRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { Cookie: cookie, "Content-Type": "application/json" },
      body: "{not-json",
    }),
    env
  );
  assert.equal(badJsonRes.status, 400);

  // Codice incompleto -> 400
  const badCodeRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { Cookie: cookie, "Content-Type": "application/json" },
      body: JSON.stringify({ code: "12345", name: "MacBook Pro" }),
    }),
    env
  );
  assert.equal(badCodeRes.status, 400);

  // Nome vuoto -> 400
  const emptyNameRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { Cookie: cookie, "Content-Type": "application/json" },
      body: JSON.stringify({ code: "111-222-333", name: "   " }),
    }),
    env
  );
  assert.equal(emptyNameRes.status, 400);
});

test("/api/devices flusso completo: salvataggio cifrato, keepExistingPin, stato online e isolamento multi-tenant", async () => {
  const env = createMockEnv(new Set(["111222333"]));
  const cookieA = await makeAuthCookie(env, {
    uid: "u_alice",
    provider: "google",
    email: "alice@example.com",
    name: "Alice",
  });
  const cookieB = await makeAuthCookie(env, {
    uid: "u_altro",
    provider: "google",
    email: "altro@example.com",
    name: "Altro",
  });

  // 1. Salvataggio dispositivo con PIN cifrato AES-256-GCM
  const saveRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { Cookie: cookieA, "Content-Type": "application/json" },
      body: JSON.stringify({
        code: "111-222-333",
        name: "MacBook Pro",
        os: "macOS",
        pin: "774411",
      }),
    }),
    env
  );
  assert.equal(saveRes.status, 201);
  const savedJson = await saveRes.json();
  assert.equal(savedJson.ok, true);
  assert.equal(savedJson.device.code, "111222333");
  assert.equal(savedJson.device.online, true);
  assert.equal(savedJson.device.hasPin, true);

  // Nel DB il PIN deve essere cifrato e mai in chiaro
  const storedRow = env.DB.devices.get("u_alice:111222333");
  assert.ok(storedRow);
  assert.ok(storedRow.pin_enc.length > 0);
  assert.notEqual(storedRow.pin_enc, "774411");

  // 2. Aggiornamento nome con keepExistingPin: true e pin vuoto non deve cancellare pin_enc
  const keepRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { Cookie: cookieA, "Content-Type": "application/json" },
      body: JSON.stringify({
        code: "111222333",
        name: "MacBook Pro Studio",
        os: "macOS",
        pin: "",
        keepExistingPin: true,
      }),
    }),
    env
  );
  assert.equal(keepRes.status, 201);

  // 3. GET /api/devices decifra correttamente il PIN preservato e rileva stato online
  const listARes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", { headers: { Cookie: cookieA } }),
    env
  );
  assert.equal(listARes.status, 200);
  const listA = await listARes.json();
  assert.equal(listA.devices.length, 1);
  assert.equal(listA.devices[0].name, "MacBook Pro Studio");
  assert.equal(listA.devices[0].pin, "774411");
  assert.equal(listA.devices[0].hasPin, true);
  assert.equal(listA.devices[0].online, true);

  // 4. Isolamento multi-tenant: utente B non vede ne puo eliminare il dispositivo di utente A
  const listBRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", { headers: { Cookie: cookieB } }),
    env
  );
  assert.equal((await listBRes.json()).devices.length, 0);

  await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${encodeURIComponent(listA.devices[0].id)}`, {
      method: "DELETE",
      headers: { Cookie: cookieB },
    }),
    env
  );
  assert.equal(env.DB.devices.size, 1);

  // 5. Utente A elimina il proprio dispositivo correttamente
  const delARes = await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${encodeURIComponent(listA.devices[0].id)}`, {
      method: "DELETE",
      headers: { Cookie: cookieA },
    }),
    env
  );
  assert.equal(delARes.status, 200);
  assert.equal(env.DB.devices.size, 0);
});

test("/api/online normalizza codici, deduplica e filtra input non validi", async () => {
  const env = createMockEnv(new Set(["111222333"]));
  const res = await worker.fetch(
    new Request("https://desk.verotek.io/api/online?codes=111-222-333,111222333,444-555-666,invalid"),
    env
  );
  assert.equal(res.status, 200);
  const data = await res.json();
  assert.deepEqual(data.status, {
    "111222333": true,
    "444555666": false,
  });
});

test("Auth iOS nativa: Authorization Bearer su /api/me e /api/devices + fail-closed su /api/auth/apple-native", async () => {
  const env = createMockEnv(new Set(["444555666"]));
  const bearer = await authMod.createSessionToken(
    {
      uid: "u_ios_alice",
      provider: "apple",
      email: "alice@example.com",
      name: "Alice iOS",
    },
    env.SESSION_SECRET
  );

  // /api/me accetta Authorization: Bearer <token>
  const meRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/me", {
      headers: { Authorization: `Bearer ${bearer}` },
    }),
    env
  );
  assert.equal(meRes.status, 200);
  const meJson = await meRes.json();
  assert.equal(meJson.authenticated, true);
  assert.equal(meJson.user.id, "u_ios_alice");
  assert.equal(meJson.user.provider, "apple");

  // /api/devices funziona con Bearer senza cookie
  const saveRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: {
        Authorization: `Bearer ${bearer}`,
        "Content-Type": "application/json",
      },
      body: JSON.stringify({
        code: "444-555-666",
        name: "PC Studio Windows",
        os: "Windows",
        pin: "998877",
      }),
    }),
    env
  );
  assert.equal(saveRes.status, 201);

  const listRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      headers: { Authorization: `Bearer ${bearer}` },
    }),
    env
  );
  assert.equal(listRes.status, 200);
  const listJson = await listRes.json();
  assert.equal(listJson.devices.length, 1);
  assert.equal(listJson.devices[0].code, "444555666");
  assert.equal(listJson.devices[0].pin, "998877");
  assert.equal(listJson.devices[0].online, true);

  // /api/auth/apple-native rifiuta payload non valido o identityToken mancante/malformato
  const badJsonRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/auth/apple-native", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: "{bad",
    }),
    env
  );
  assert.equal(badJsonRes.status, 400);

  const missingTokRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/auth/apple-native", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({}),
    }),
    env
  );
  assert.equal(missingTokRes.status, 400);

  const forgedTokRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/auth/apple-native", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ identityToken: "not.a.valid.jwt" }),
    }),
    env
  );
  assert.equal(forgedTokRes.status, 401);
});

test("/api/ice-servers: fallback STUN senza segreti TURN, merge TURN con Cloudflare Calls e fallback su errore", async () => {
  const envNoTurn = createMockEnv();
  const resDefault = await worker.fetch(new Request("https://desk.verotek.io/api/ice-servers"), envNoTurn);
  assert.equal(resDefault.status, 200);
  assert.equal(resDefault.headers.get("cache-control"), "no-store");
  const jsonDefault = await resDefault.json();
  assert.equal(jsonDefault.relay, false);
  assert.ok(Array.isArray(jsonDefault.iceServers) && jsonDefault.iceServers.length >= 1);
  assert.ok(jsonDefault.iceServers[0].urls.includes("stun:stun.cloudflare.com:3478"));

  // Con credenziali TURN configurate: merge TURN + STUN
  const origFetch = globalThis.fetch;
  try {
    let calledUrl = "";
    globalThis.fetch = async (url) => {
      calledUrl = String(url);
      return new Response(
        JSON.stringify({
          iceServers: {
            urls: ["turn:turn.cloudflare.com:3478?transport=udp", "turns:turn.cloudflare.com:5349?transport=tcp"],
            username: "u-turn-demo",
            credential: "p-turn-demo",
          },
        }),
        { status: 201, headers: { "Content-Type": "application/json" } }
      );
    };
    const envWithTurn = {
      ...createMockEnv(),
      CF_TURN_TOKEN_ID: "turn-key-123",
      CF_TURN_API_TOKEN: "secret-token-xyz",
    };
    const resTurn = await worker.fetch(new Request("https://desk.verotek.io/api/ice-servers"), envWithTurn);
    assert.equal(resTurn.status, 200);
    assert.match(calledUrl, /rtc\.live\.cloudflare\.com\/v1\/turn\/keys\/turn-key-123\/credentials\/generate-ice-servers/);
    const jsonTurn = await resTurn.json();
    assert.equal(jsonTurn.relay, true);
    assert.equal(jsonTurn.ttl, 3600);
    assert.equal(jsonTurn.iceServers.length, 2);
    assert.equal(jsonTurn.iceServers[1].username, "u-turn-demo");

    // Errore upstream -> graceful fallback STUN senza 500
    globalThis.fetch = async () => new Response("upstream error", { status: 502 });
    const resFail = await worker.fetch(new Request("https://desk.verotek.io/api/ice-servers"), envWithTurn);
    assert.equal(resFail.status, 200);
    const jsonFail = await resFail.json();
    assert.equal(jsonFail.relay, false);
    assert.equal(jsonFail.fallback, true);
    assert.equal(jsonFail.iceServers.length, 1);
  } finally {
    globalThis.fetch = origFetch;
  }
});

test("/download/: consente VeroDesk.exe, VeroDesk-Windows-x64.zip, ffmpeg-win64.zip e VeroDesk-macOS.dmg e blocca altri file", async () => {
  const r2Objects = new Map([
    [
      "VeroDesk-macOS.dmg",
      {
        httpEtag: '"etag-dmg-1"',
        body: new Uint8Array([1, 2, 3, 4]),
        writeHttpMetadata() {},
      },
    ],
    [
      "VeroDesk.exe",
      {
        httpEtag: '"etag-exe-1"',
        body: new Uint8Array([77, 90, 0, 0]),
        writeHttpMetadata() {},
      },
    ],
    [
      "VeroCRM-1.4.0-Windows.exe",
      { httpEtag: '"etag-crm-1"', body: new Uint8Array([77, 90, 0, 0]), writeHttpMetadata() {} },
    ],
    [
      "ffmpeg-win64.zip",
      {
        httpEtag: '"etag-ff-1"',
        body: new Uint8Array([80, 75, 3, 4]),
        writeHttpMetadata() {},
      },
    ],
  ]);
  const env = {
    ...createMockEnv(),
    DOWNLOADS: {
      async get(key) {
        return r2Objects.get(key) || null;
      },
    },
  };
  const ctx = { waitUntil() {} };

  const dmgRes = await worker.fetch(
    new Request("https://desk.verotek.io/download/VeroDesk-macOS.dmg", {
      headers: { "User-Agent": "Mozilla/5.0 (Macintosh; Intel Mac OS X 15_0)" },
    }),
    env,
    ctx
  );
  assert.equal(dmgRes.status, 200);
  assert.equal(dmgRes.headers.get("content-type"), "application/x-apple-diskimage");
  assert.match(dmgRes.headers.get("content-disposition") || "", /VeroDesk-macOS\.dmg/);

  const exeRes = await worker.fetch(new Request("https://desk.verotek.io/download/VeroDesk.exe"), env, ctx);
  assert.equal(exeRes.status, 200);
  assert.equal(exeRes.headers.get("content-type"), "application/vnd.microsoft.portable-executable");
  assert.match(exeRes.headers.get("content-disposition") || "", /VeroDesk\.exe/);

  const ffRes = await worker.fetch(new Request("https://desk.verotek.io/download/ffmpeg-win64.zip"), env, ctx);
  assert.equal(ffRes.status, 200);
  assert.equal(ffRes.headers.get("content-type"), "application/zip");

  const crmRes = await worker.fetch(new Request("https://desk.verotek.io/download/VeroCRM-1.4.0-Windows.exe"), env, ctx);
  assert.equal(crmRes.status, 200);
  assert.match(crmRes.headers.get("content-disposition") || "", /attachment; filename="VeroCRM-1\.4\.0-Windows\.exe"/);

  for (const nome of ["VeroCRM-1.4-Windows.exe", "VeroCRM-1.4.0-Windows.exe.bak", "VeroCRM-1.4.0-Linux.exe", "toString"]) {
    assert.equal((await worker.fetch(new Request(`https://desk.verotek.io/download/${nome}`), env, ctx)).status, 404);
  }
  const badRes = await worker.fetch(new Request("https://desk.verotek.io/download/altro.exe"), env, ctx);
  assert.equal(badRes.status, 404);
});

test("alias host desk.veroled.it e desk.veroled.com fanno 301 verso desk.verotek.io preservando path e UTM", async () => {
  const env = createMockEnv();
  const ctx = { waitUntil() {} };

  const itRes = await worker.fetch(
    new Request("https://desk.veroled.it/?utm_source=linkedin&utm_campaign=test"),
    env,
    ctx
  );
  assert.equal(itRes.status, 301);
  assert.equal(
    itRes.headers.get("location"),
    "https://desk.verotek.io/?utm_source=linkedin&utm_campaign=test"
  );

  const comRes = await worker.fetch(
    new Request("https://desk.veroled.com/download/VeroDesk-Presentazione-Business.pdf?utm_source=pr"),
    env,
    ctx
  );
  assert.equal(comRes.status, 301);
  assert.equal(
    comRes.headers.get("location"),
    "https://desk.verotek.io/download/VeroDesk-Presentazione-Business.pdf?utm_source=pr"
  );
});

test("Google OAuth iOS (?client=ios) rilascia ticket scambiabile via /api/auth/ios-exchange e DELETE /api/account rimuove utente e dispositivi", async () => {
  const env = createMockEnv();
  const origFetch = globalThis.fetch;
  try {
    // 1. Start OAuth con client=ios
    const startRes = await worker.fetch(new Request("https://desk.verotek.io/auth/google?client=ios"), env);
    assert.equal(startRes.status, 302);
    const loc = new URL(startRes.headers.get("location"));
    assert.equal(loc.origin, "https://accounts.google.com");
    const state = loc.searchParams.get("state");
    const stateCookie = (startRes.headers.get("set-cookie") || "").split(";")[0];
    assert.ok(state && stateCookie.startsWith("verodesk_oauth_state="));

    // 2. Callback Google mockato -> redirect verodesk://auth/callback?ticket=...
    globalThis.fetch = async (url) => {
      const s = String(url);
      if (s.includes("oauth2.googleapis.com/token")) {
        return new Response(JSON.stringify({ access_token: "g-access-123" }), { status: 200 });
      }
      if (s.includes("openidconnect.googleapis.com/v1/userinfo")) {
        return new Response(
          JSON.stringify({ sub: "gsub-999", email: "ios@veroled.it", name: "Paolo iOS", picture: "" }),
          { status: 200 }
        );
      }
      return new Response("ok", { status: 200 });
    };

    const cbRes = await worker.fetch(
      new Request(`https://desk.verotek.io/auth/google/callback?code=abc&state=${encodeURIComponent(state)}`, {
        headers: { Cookie: stateCookie },
      }),
      env
    );
    assert.equal(cbRes.status, 302);
    const appRedirect = cbRes.headers.get("location") || "";
    assert.ok(appRedirect.startsWith("verodesk://auth/callback?ticket="), `Redirect inatteso: ${appRedirect}`);
    const ticket = new URL(appRedirect).searchParams.get("ticket");
    assert.ok(ticket);

    // 3. Exchange ticket -> Bearer token
    const exRes = await worker.fetch(
      new Request("https://desk.verotek.io/api/auth/ios-exchange", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ ticket }),
      }),
      env
    );
    assert.equal(exRes.status, 200);
    const exJson = await exRes.json();
    assert.equal(exJson.ok, true);
    assert.equal(exJson.user.provider, "google");
    assert.equal(exJson.user.email, "ios@veroled.it");
    assert.ok(exJson.token);

    // Ticket invalido -> 401
    const badEx = await worker.fetch(
      new Request("https://desk.verotek.io/api/auth/ios-exchange", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ ticket: "invalid.ticket" }),
      }),
      env
    );
    assert.equal(badEx.status, 401);

    // 4. Salva un dispositivo e poi elimina account (Guideline 5.1.1(v))
    const addDev = await worker.fetch(
      new Request("https://desk.verotek.io/api/devices", {
        method: "POST",
        headers: { "Content-Type": "application/json", Authorization: `Bearer ${exJson.token}` },
        body: JSON.stringify({ code: "482-917-305", name: "PC Test", os: "Windows", pin: "1234" }),
      }),
      env
    );
    assert.equal(addDev.status, 201);
    assert.equal(env.DB.devices.size, 1);
    assert.equal(env.DB.users.size, 1);

    // Delete senza auth -> 401
    const unauthDel = await worker.fetch(
      new Request("https://desk.verotek.io/api/account", { method: "DELETE" }),
      env
    );
    assert.equal(unauthDel.status, 401);

    // Delete con Bearer -> 200 e rimozione completa
    const delRes = await worker.fetch(
      new Request("https://desk.verotek.io/api/account", {
        method: "DELETE",
        headers: { Authorization: `Bearer ${exJson.token}` },
      }),
      env
    );
    assert.equal(delRes.status, 200);
    const delJson = await delRes.json();
    assert.equal(delJson.deleted, true);
    assert.equal(env.DB.devices.size, 0);
    assert.equal(env.DB.users.size, 0);
  } finally {
    globalThis.fetch = origFetch;
  }
});

test("SessionRoom sostituisce viewer stantii senza inviare peer_left alla nuova sessione", async () => {
  const { SessionRoom } = workerMod;
  const socketsByTag = new Map([
    ["host", []],
    ["viewer", []],
  ]);
  const makeFakeWs = (label) => {
    const sent = [];
    const closed = [];
    return {
      label,
      sent,
      closed,
      send(data) {
        sent.push(JSON.parse(data));
      },
      close(code, reason) {
        closed.push({ code, reason });
      },
    };
  };

  const hostWs = makeFakeWs("host");
  const oldViewerWs = makeFakeWs("viewer-old");
  const newViewerWs = makeFakeWs("viewer-new");
  socketsByTag.get("host").push(hostWs);
  socketsByTag.get("viewer").push(oldViewerWs);

  const mockState = {
    getWebSockets(tag) {
      return [...(socketsByTag.get(tag) || [])];
    },
    acceptWebSocket(ws, tags) {
      const role = tags[0];
      socketsByTag.get(role).push(ws);
    },
    getTags(ws) {
      if (ws === hostWs) return ["host"];
      return ["viewer"];
    },
  };

  const room = new SessionRoom(mockState);
  // Simuliamo la chiusura del vecchio viewer quando il nuovo viewer e' gia' presente
  socketsByTag.get("viewer").push(newViewerWs);
  await room.webSocketClose(oldViewerWs);
  assert.equal(
    hostWs.sent.some((m) => m.type === "peer_left"),
    false,
    "Non deve inviare peer_left all'host se un nuovo viewer e' gia' attivo"
  );

  // Quando anche l'ultimo viewer chiude, deve notificare peer_left all'host
  socketsByTag.set("viewer", [newViewerWs]);
  await room.webSocketClose(newViewerWs);
  assert.equal(
    hostWs.sent.some((m) => m.type === "peer_left"),
    true,
    "Deve inviare peer_left all'host quando l'ultimo viewer si disconnette"
  );
});

test("POST /api/devices/:id/wol e PATCH /api/devices/wol-meta: multi-tenant fail-closed e peer relay", async () => {
  const env = createMockEnv(new Set(["651505783"])); // Mac online, PC 498288606 offline
  const cookieA = await makeAuthCookie(env, { uid: "u_a", email: "a@veroled.it", name: "Paolo", provider: "google" });
  const cookieB = await makeAuthCookie(env, { uid: "u_b", email: "b@veroled.it", name: "Altro", provider: "google" });

  // Aggiunge PC offline con MAC e Mac online come peer relay
  const rPc = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookieA },
      body: JSON.stringify({ code: "498288606", name: "PC Ufficio", os: "Windows", pin: "246810", mac: "b4-2e-99-a8-fe-4a" }),
    }),
    env
  );
  assert.equal(rPc.status, 201);
  const pcDev = (await rPc.json()).device;
  assert.equal(pcDev.mac, "B4:2E:99:A8:FE:4A");

  await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookieA },
      body: JSON.stringify({ code: "651505783", name: "MacBook Pro", os: "macOS", pin: "246810" }),
    }),
    env
  );

  // Senza auth -> 401
  const noAuth = await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${pcDev.id}/wol`, { method: "POST" }),
    env
  );
  assert.equal(noAuth.status, 401);

  // Altro tenant -> 404 (isolamento multi-tenant)
  const crossTenant = await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${pcDev.id}/wol`, {
      method: "POST",
      headers: { Cookie: cookieB },
    }),
    env
  );
  assert.equal(crossTenant.status, 404);

  // Proprietario -> 200 via peer_relay (MacBook Pro online!) con warning perché manca un relay NAS
  const okWol = await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${pcDev.id}/wol`, {
      method: "POST",
      headers: { Cookie: cookieA },
    }),
    env
  );
  assert.equal(okWol.status, 200);
  const wolJson = await okWol.json();
  assert.equal(wolJson.ok, true);
  assert.equal(wolJson.method, "peer_relay");
  assert.equal(wolJson.mac, "B4:2E:99:A8:FE:4A");
  assert.ok(wolJson.sentVia.includes("MacBook Pro"));
  assert.ok(String(wolJson.warning || "").includes("stessa rete locale"));

  // Aggiungiamo un relay NAS dedicato (os="relay") online -> priorita' nas_relay senza warning
  const envNas = createMockEnv(new Set(["749182635", "651505783"]));
  const cookieNas = await makeAuthCookie(envNas, { uid: "u_a", email: "a@veroled.it", name: "Paolo", provider: "google" });
  const rPc2 = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookieNas },
      body: JSON.stringify({ code: "498288606", name: "PC Ufficio", os: "Windows", pin: "246810", mac: "b4-2e-99-a8-fe-4a" }),
    }),
    envNas
  );
  const pcDev2 = (await rPc2.json()).device;
  await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookieNas },
      body: JSON.stringify({ code: "651505783", name: "MacBook Pro", os: "macOS", pin: "246810" }),
    }),
    envNas
  );
  await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", {
      method: "POST",
      headers: { "Content-Type": "application/json", Cookie: cookieNas },
      body: JSON.stringify({ code: "749182635", name: "NAS Ufficio (Relay WoL)", os: "relay" }),
    }),
    envNas
  );
  const okNasWol = await worker.fetch(
    new Request(`https://desk.verotek.io/api/devices/${pcDev2.id}/wol`, {
      method: "POST",
      headers: { Cookie: cookieNas },
    }),
    envNas
  );
  assert.equal(okNasWol.status, 200);
  const nasWolJson = await okNasWol.json();
  assert.equal(nasWolJson.ok, true);
  assert.equal(nasWolJson.method, "nas_relay");
  assert.equal(nasWolJson.sentVia[0], "NAS Ufficio (Relay WoL)");
  assert.equal(nasWolJson.warning, undefined);

  // PATCH wol-meta aggiorna stato BIOS/NIC senza perdere il MAC
  const patchRes = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices/wol-meta", {
      method: "PATCH",
      headers: { "Content-Type": "application/json", Cookie: cookieA },
      body: JSON.stringify({ code: "498288606", wolStatus: { ready: true, isEthernet: true, boardVendor: "GIGABYTE" } }),
    }),
    env
  );
  assert.equal(patchRes.status, 200);
});

test("SessionRoom rileva host offline su heartbeat ping scaduto, chiude socket zombi (4008) e notifica peer_left", async () => {
  const { SessionRoom, HOST_HEARTBEAT_TIMEOUT_MS } = workerMod;
  const socketsByTag = new Map([
    ["host", []],
    ["viewer", []],
  ]);
  const makeFakeWs = (label) => {
    const sent = [];
    const closed = [];
    let attachment = null;
    return {
      label,
      sent,
      closed,
      send(data) {
        sent.push(JSON.parse(data));
      },
      close(code, reason) {
        closed.push({ code, reason });
      },
      serializeAttachment(val) {
        attachment = val;
      },
      deserializeAttachment() {
        return attachment;
      },
    };
  };

  const hostWs = makeFakeWs("host");
  const viewerWs = makeFakeWs("viewer");
  socketsByTag.get("host").push(hostWs);
  socketsByTag.get("viewer").push(viewerWs);

  const mockState = {
    getWebSockets(tag) {
      return [...(socketsByTag.get(tag) || [])];
    },
    acceptWebSocket(ws, tags) {
      socketsByTag.get(tags[0]).push(ws);
    },
    getTags(ws) {
      return ws === hostWs ? ["host"] : ["viewer"];
    },
  };

  const room = new SessionRoom(mockState);

  // 1) Host invia ping -> risponde pong e salva lastSeen/hasPing
  await room.webSocketMessage(hostWs, JSON.stringify({ type: "ping" }));
  assert.equal(hostWs.sent.at(-1)?.type, "pong");
  const att = hostWs.deserializeAttachment();
  assert.equal(att?.hasPing, true);
  assert.ok(att?.lastSeen > 0);

  // 2) Finche' il ping e' fresco -> /status risponde online: true
  const resFresh = await room.fetch(new Request("https://room.internal/status"));
  assert.deepEqual(await resFresh.json(), { online: true });
  assert.equal(hostWs.closed.length, 0);

  // 3) Simuliamo un host zombi (ultimo ping oltre HOST_HEARTBEAT_TIMEOUT_MS)
  hostWs.serializeAttachment({
    connectedAt: Date.now() - HOST_HEARTBEAT_TIMEOUT_MS - 10_000,
    lastSeen: Date.now() - HOST_HEARTBEAT_TIMEOUT_MS - 1_000,
    hasPing: true,
  });

  const resStale = await room.fetch(new Request("https://room.internal/status"));
  assert.deepEqual(await resStale.json(), { online: false });
  assert.equal(hostWs.closed.length, 1);
  assert.equal(hostWs.closed[0].code, 4008);
  assert.equal(
    viewerWs.sent.some((m) => m.type === "peer_left" && m.peer === "host"),
    true,
    "Deve notificare peer_left al viewer quando l'host zombi viene chiuso"
  );
});

test("SessionRoom mantiene retrocompatibilita per host senza ping e gestisce webSocketError", async () => {
  const { SessionRoom, HOST_HEARTBEAT_TIMEOUT_MS } = workerMod;
  const socketsByTag = new Map([
    ["host", []],
    ["viewer", []],
  ]);
  const makeFakeWs = (label) => {
    const sent = [];
    const closed = [];
    let attachment = null;
    return {
      label,
      sent,
      closed,
      send(data) {
        sent.push(JSON.parse(data));
      },
      close(code, reason) {
        closed.push({ code, reason });
      },
      serializeAttachment(val) {
        attachment = val;
      },
      deserializeAttachment() {
        return attachment;
      },
    };
  };

  const legacyHostWs = makeFakeWs("legacy-host");
  const viewerWs = makeFakeWs("viewer");
  legacyHostWs.serializeAttachment({
    connectedAt: Date.now() - HOST_HEARTBEAT_TIMEOUT_MS - 60_000,
    lastSeen: Date.now() - HOST_HEARTBEAT_TIMEOUT_MS - 60_000,
    hasPing: false,
  });
  socketsByTag.get("host").push(legacyHostWs);
  socketsByTag.get("viewer").push(viewerWs);

  const mockState = {
    getWebSockets(tag) {
      return [...(socketsByTag.get(tag) || [])];
    },
    acceptWebSocket(ws, tags) {
      socketsByTag.get(tags[0]).push(ws);
    },
    getTags(ws) {
      return ws === legacyHostWs ? ["host"] : ["viewer"];
    },
  };

  const room = new SessionRoom(mockState);
  // Host senza ping (es. BroadcastExtension iOS 1.1.0) non viene buttato fuori
  const res = await room.fetch(new Request("https://room.internal/status"));
  assert.deepEqual(await res.json(), { online: true });
  assert.equal(legacyHostWs.closed.length, 0);

  // Su webSocketError chiude e notifica peer_left al viewer
  await room.webSocketError(legacyHostWs);
  assert.equal(legacyHostWs.closed.length, 1);
  assert.equal(
    viewerWs.sent.some((m) => m.type === "peer_left" && m.peer === "host"),
    true
  );
});

test("/api/online, /api/devices e /api/me restituiscono Cache-Control: no-store", async () => {
  const env = createMockEnv(new Set(["651505783"]));
  const cookie = await makeAuthCookie(env, { uid: "u_cache", email: "c@veroled.it", name: "Test", provider: "google" });

  const rOnline = await worker.fetch(new Request("https://desk.verotek.io/api/online?codes=651505783"), env);
  assert.equal(rOnline.headers.get("Cache-Control"), "no-store");

  const rDevices = await worker.fetch(
    new Request("https://desk.verotek.io/api/devices", { headers: { Cookie: cookie } }),
    env
  );
  assert.equal(rDevices.headers.get("Cache-Control"), "no-store");

  const rMe = await worker.fetch(
    new Request("https://desk.verotek.io/api/me", { headers: { Cookie: cookie } }),
    env
  );
  assert.equal(rMe.headers.get("Cache-Control"), "no-store");
});
