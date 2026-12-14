export interface AuthEnv {
  DB: D1Database;
  SESSION_SECRET?: string;
  GOOGLE_CLIENT_ID?: string;
  GOOGLE_CLIENT_SECRET?: string;
  APPLE_CLIENT_ID?: string;
}

export interface SessionPayload {
  uid: string;
  provider: "google" | "apple";
  email: string;
  name: string;
  exp: number;
}

const SESSION_COOKIE = "verodesk_sess";
const STATE_COOKIE = "verodesk_oauth_state";
const SESSION_TTL_SEC = 60 * 60 * 24 * 30; // 30 giorni

function b64urlEncode(bytes: Uint8Array): string {
  let bin = "";
  for (let i = 0; i < bytes.length; i++) {
    bin += String.fromCharCode(bytes[i]);
  }
  return btoa(bin).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/g, "");
}

function b64urlDecode(str: string): Uint8Array {
  const padded = str.replace(/-/g, "+").replace(/_/g, "/") + "===".slice((str.length + 3) % 4);
  const bin = atob(padded);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) {
    out[i] = bin.charCodeAt(i);
  }
  return out;
}

function timingSafeEqual(a: Uint8Array, b: Uint8Array): boolean {
  if (a.length !== b.length) return false;
  let diff = 0;
  for (let i = 0; i < a.length; i++) {
    diff |= a[i] ^ b[i];
  }
  return diff === 0;
}

async function hmacSign(secret: string, data: string): Promise<Uint8Array> {
  const key = await crypto.subtle.importKey(
    "raw",
    new TextEncoder().encode(secret),
    { name: "HMAC", hash: "SHA-256" },
    false,
    ["sign"]
  );
  const sig = await crypto.subtle.sign("HMAC", key, new TextEncoder().encode(data));
  return new Uint8Array(sig);
}

export async function signToken(payload: object, secret: string): Promise<string> {
  const body = b64urlEncode(new TextEncoder().encode(JSON.stringify(payload)));
  const sig = b64urlEncode(await hmacSign(secret, body));
  return `${body}.${sig}`;
}

export async function verifyToken<T>(token: string, secret: string): Promise<T | null> {
  if (!token || !secret) return null;
  const parts = token.split(".");
  if (parts.length !== 2) return null;
  const [body, sigStr] = parts;
  try {
    const expected = await hmacSign(secret, body);
    const provided = b64urlDecode(sigStr);
    if (!timingSafeEqual(expected, provided)) return null;
    const json = new TextDecoder().decode(b64urlDecode(body));
    return JSON.parse(json) as T;
  } catch {
    return null;
  }
}

export function parseCookies(header: string | null): Record<string, string> {
  const out: Record<string, string> = {};
  if (!header) return out;
  for (const part of header.split(";")) {
    const idx = part.indexOf("=");
    if (idx <= 0) continue;
    const k = part.slice(0, idx).trim();
    const v = part.slice(idx + 1).trim();
    out[k] = v;
  }
  return out;
}

export async function getSession(request: Request, env: AuthEnv): Promise<SessionPayload | null> {
  if (!env.SESSION_SECRET) return null;
  const authHeader = request.headers.get("Authorization") || "";
  let raw = "";
  if (authHeader.startsWith("Bearer ")) {
    raw = authHeader.slice(7).trim();
  } else {
    const cookies = parseCookies(request.headers.get("Cookie"));
    raw = cookies[SESSION_COOKIE] || "";
  }
  if (!raw) return null;
  const payload = await verifyToken<SessionPayload>(raw, env.SESSION_SECRET);
  if (!payload || !payload.uid || payload.exp < Math.floor(Date.now() / 1000)) {
    return null;
  }
  return payload;
}

export async function createSessionToken(payload: Omit<SessionPayload, "exp">, secret: string): Promise<string> {
  const full: SessionPayload = {
    ...payload,
    exp: Math.floor(Date.now() / 1000) + SESSION_TTL_SEC,
  };
  return signToken(full, secret);
}

export async function createSessionCookie(payload: Omit<SessionPayload, "exp">, secret: string): Promise<string> {
  const full: SessionPayload = {
    ...payload,
    exp: Math.floor(Date.now() / 1000) + SESSION_TTL_SEC,
  };
  const tok = await signToken(full, secret);
  return `${SESSION_COOKIE}=${tok}; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=${SESSION_TTL_SEC}`;
}

export function clearSessionCookie(): string {
  return `${SESSION_COOKIE}=; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=0`;
}

async function deriveAesKey(secret: string): Promise<CryptoKey> {
  const hash = await crypto.subtle.digest("SHA-256", new TextEncoder().encode(`verodesk-pin-v1:${secret}`));
  return crypto.subtle.importKey("raw", hash, { name: "AES-GCM" }, false, ["encrypt", "decrypt"]);
}

export async function encryptPin(pin: string, secret: string): Promise<string> {
  if (!pin) return "";
  const key = await deriveAesKey(secret);
  const iv = new Uint8Array(12);
  crypto.getRandomValues(iv);
  const ct = await crypto.subtle.encrypt({ name: "AES-GCM", iv }, key, new TextEncoder().encode(pin));
  return `${b64urlEncode(iv)}.${b64urlEncode(new Uint8Array(ct))}`;
}

export async function decryptPin(enc: string, secret: string): Promise<string> {
  if (!enc || !secret) return "";
  const parts = enc.split(".");
  if (parts.length !== 2) return "";
  try {
    const key = await deriveAesKey(secret);
    const iv = b64urlDecode(parts[0]);
    const ct = b64urlDecode(parts[1]);
    const pt = await crypto.subtle.decrypt({ name: "AES-GCM", iv }, key, ct);
    return new TextDecoder().decode(pt);
  } catch {
    return "";
  }
}

function randomHex(bytesLen = 16): string {
  const b = new Uint8Array(bytesLen);
  crypto.getRandomValues(b);
  return Array.from(b, (x) => x.toString(16).padStart(2, "0")).join("");
}

function redirectWithCookies(location: string, cookies: string[]): Response {
  const headers = new Headers({ Location: location });
  for (const c of cookies) {
    headers.append("Set-Cookie", c);
  }
  return new Response(null, { status: 302, headers });
}

interface OAuthStatePayload {
  state: string;
  nonce: string;
  provider: "google" | "apple";
  client?: "web" | "ios";
  exp: number;
}

interface IosExchangePayload {
  typ: "ios_exchange";
  uid: string;
  provider: "google" | "apple";
  email: string;
  name: string;
  exp: number;
}

async function upsertUser(
  db: D1Database,
  provider: "google" | "apple",
  sub: string,
  email: string,
  displayName: string,
  avatarUrl: string
): Promise<{ id: string; email: string; name: string }> {
  const now = Math.floor(Date.now() / 1000);
  const existing = await db
    .prepare("SELECT id, email, display_name FROM users WHERE provider = ? AND provider_sub = ?")
    .bind(provider, sub)
    .first<{ id: string; email: string; display_name: string }>();

  if (existing) {
    const nextEmail = email || existing.email;
    const nextName = displayName || existing.display_name || nextEmail.split("@")[0] || "Utente";
    await db
      .prepare("UPDATE users SET email = ?, display_name = ?, avatar_url = ?, last_login_at = ? WHERE id = ?")
      .bind(nextEmail, nextName, avatarUrl, now, existing.id)
      .run();
    return { id: existing.id, email: nextEmail, name: nextName };
  }

  const id = `u_${randomHex(12)}`;
  const cleanName = displayName || (email ? email.split("@")[0] : "Utente VeroDesk");
  await db
    .prepare(
      "INSERT INTO users (id, provider, provider_sub, email, display_name, avatar_url, created_at, last_login_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)"
    )
    .bind(id, provider, sub, email, cleanName, avatarUrl, now, now)
    .run();
  try {
    await fetch("https://telemetry.veroled.com/t", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        tool: "verodesk",
        event: "account_signup",
        host: "desk.verotek.io",
        path: `/auth/${provider}`,
        meta: { provider },
      }),
    }).catch(() => {});
  } catch {
    // non-blocking telemetry
  }
  return { id, email, name: cleanName };
}

export async function handleGoogleStart(request: Request, env: AuthEnv): Promise<Response> {
  const reqUrl = new URL(request.url);
  const origin = reqUrl.origin;
  const client: "web" | "ios" = reqUrl.searchParams.get("client") === "ios" ? "ios" : "web";
  if (!env.GOOGLE_CLIENT_ID || !env.GOOGLE_CLIENT_SECRET || !env.SESSION_SECRET) {
    if (client === "ios") {
      return Response.redirect("verodesk://auth/callback?error=google_not_configured", 302);
    }
    return Response.redirect(`${origin}/?auth_error=google_not_configured`, 302);
  }
  const state = randomHex(16);
  const nonce = randomHex(16);
  const stateTok = await signToken(
    { state, nonce, provider: "google", client, exp: Math.floor(Date.now() / 1000) + 600 } satisfies OAuthStatePayload,
    env.SESSION_SECRET
  );
  const redirectUri = `${origin}/auth/google/callback`;
  const authUrl = new URL("https://accounts.google.com/o/oauth2/v2/auth");
  authUrl.searchParams.set("client_id", env.GOOGLE_CLIENT_ID);
  authUrl.searchParams.set("redirect_uri", redirectUri);
  authUrl.searchParams.set("response_type", "code");
  authUrl.searchParams.set("scope", "openid email profile");
  authUrl.searchParams.set("state", state);
  authUrl.searchParams.set("nonce", nonce);
  authUrl.searchParams.set("prompt", "select_account");

  return redirectWithCookies(authUrl.toString(), [
    `${STATE_COOKIE}=${stateTok}; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=600`,
  ]);
}

export async function handleGoogleCallback(request: Request, env: AuthEnv): Promise<Response> {
  const url = new URL(request.url);
  const origin = url.origin;
  if (!env.GOOGLE_CLIENT_ID || !env.GOOGLE_CLIENT_SECRET || !env.SESSION_SECRET) {
    return Response.redirect(`${origin}/?auth_error=google_not_configured`, 302);
  }

  const code = url.searchParams.get("code");
  const state = url.searchParams.get("state");
  const cookies = parseCookies(request.headers.get("Cookie"));
  const saved = await verifyToken<OAuthStatePayload>(cookies[STATE_COOKIE] || "", env.SESSION_SECRET);
  const isIos = saved?.client === "ios";
  const failRedirect = (errCode: string) =>
    isIos
      ? redirectWithCookies(`verodesk://auth/callback?error=${encodeURIComponent(errCode)}`, [
          `${STATE_COOKIE}=; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=0`,
        ])
      : Response.redirect(`${origin}/?auth_error=${encodeURIComponent(errCode)}`, 302);

  if (!code || !state || !saved || saved.provider !== "google" || saved.state !== state || saved.exp < Math.floor(Date.now() / 1000)) {
    return failRedirect("invalid_state");
  }

  const tokenRes = await fetch("https://oauth2.googleapis.com/token", {
    method: "POST",
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    body: new URLSearchParams({
      code,
      client_id: env.GOOGLE_CLIENT_ID,
      client_secret: env.GOOGLE_CLIENT_SECRET,
      redirect_uri: `${origin}/auth/google/callback`,
      grant_type: "authorization_code",
    }),
  });
  if (!tokenRes.ok) {
    return failRedirect("google_token_failed");
  }
  const tokenJson = (await tokenRes.json()) as { access_token?: string };
  if (!tokenJson.access_token) {
    return failRedirect("google_token_failed");
  }

  const userRes = await fetch("https://openidconnect.googleapis.com/v1/userinfo", {
    headers: { Authorization: `Bearer ${tokenJson.access_token}` },
  });
  if (!userRes.ok) {
    return failRedirect("google_userinfo_failed");
  }
  const profile = (await userRes.json()) as { sub?: string; email?: string; name?: string; picture?: string };
  if (!profile.sub) {
    return failRedirect("google_profile_invalid");
  }

  const u = await upsertUser(
    env.DB,
    "google",
    profile.sub,
    profile.email || "",
    profile.name || "",
    profile.picture || ""
  );

  if (isIos) {
    const ticket = await signToken(
      {
        typ: "ios_exchange",
        uid: u.id,
        provider: "google",
        email: u.email,
        name: u.name,
        exp: Math.floor(Date.now() / 1000) + 120,
      } satisfies IosExchangePayload,
      env.SESSION_SECRET
    );
    return redirectWithCookies(`verodesk://auth/callback?ticket=${encodeURIComponent(ticket)}`, [
      `${STATE_COOKIE}=; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=0`,
    ]);
  }

  const sessCookie = await createSessionCookie(
    { uid: u.id, provider: "google", email: u.email, name: u.name },
    env.SESSION_SECRET
  );
  return redirectWithCookies(`${origin}/`, [
    sessCookie,
    `${STATE_COOKIE}=; Path=/; HttpOnly; Secure; SameSite=Lax; Max-Age=0`,
  ]);
}

async function verifyAppleIdToken(idToken: string, expectedClientId: string, expectedNonce: string): Promise<{ sub: string; email: string } | null> {
  const parts = idToken.split(".");
  if (parts.length !== 3) return null;
  const [hdrB64, payB64, sigB64] = parts;
  let header: { kid?: string; alg?: string };
  let payload: { iss?: string; aud?: string; exp?: number; sub?: string; email?: string; nonce?: string };
  try {
    header = JSON.parse(new TextDecoder().decode(b64urlDecode(hdrB64)));
    payload = JSON.parse(new TextDecoder().decode(b64urlDecode(payB64)));
  } catch {
    return null;
  }

  if (header.alg !== "RS256" || !header.kid) return null;
  if (payload.iss !== "https://appleid.apple.com" || payload.aud !== expectedClientId) return null;
  if (!payload.sub || !payload.exp || payload.exp < Math.floor(Date.now() / 1000)) return null;
  if (expectedNonce && payload.nonce !== expectedNonce) return null;

  const jwksRes = await fetch("https://appleid.apple.com/auth/keys");
  if (!jwksRes.ok) return null;
  const jwks = (await jwksRes.json()) as { keys?: Array<JsonWebKey & { kid?: string }> };
  const jwk = jwks.keys?.find((k) => k.kid === header.kid);
  if (!jwk) return null;

  const key = await crypto.subtle.importKey(
    "jwk",
    jwk,
    { name: "RSASSA-PKCS1-v1_5", hash: "SHA-256" },
    false,
    ["verify"]
  );
  const valid = await crypto.subtle.verify(
    "RSASSA-PKCS1-v1_5",
    key,
    b64urlDecode(sigB64),
    new TextEncoder().encode(`${hdrB64}.${payB64}`)
  );
  if (!valid) return null;
  return { sub: payload.sub, email: payload.email || "" };
}

export async function handleAppleStart(request: Request, env: AuthEnv): Promise<Response> {
  const origin = new URL(request.url).origin;
  if (!env.APPLE_CLIENT_ID || !env.SESSION_SECRET) {
    return Response.redirect(`${origin}/?auth_error=apple_not_configured`, 302);
  }
  const state = randomHex(16);
  const nonce = randomHex(16);
  const stateTok = await signToken(
    { state, nonce, provider: "apple", exp: Math.floor(Date.now() / 1000) + 600 } satisfies OAuthStatePayload,
    env.SESSION_SECRET
  );
  const authUrl = new URL("https://appleid.apple.com/auth/authorize");
  authUrl.searchParams.set("client_id", env.APPLE_CLIENT_ID);
  authUrl.searchParams.set("redirect_uri", `${origin}/auth/apple/callback`);
  authUrl.searchParams.set("response_type", "code id_token");
  authUrl.searchParams.set("response_mode", "form_post");
  authUrl.searchParams.set("scope", "name email");
  authUrl.searchParams.set("state", state);
  authUrl.searchParams.set("nonce", nonce);

  // Apple form_post arriva cross-site da appleid.apple.com: SameSite=None richiesto sul solo cookie di state
  return redirectWithCookies(authUrl.toString(), [
    `${STATE_COOKIE}=${stateTok}; Path=/; HttpOnly; Secure; SameSite=None; Max-Age=600`,
  ]);
}

export async function handleAppleCallback(request: Request, env: AuthEnv): Promise<Response> {
  const origin = new URL(request.url).origin;
  if (!env.APPLE_CLIENT_ID || !env.SESSION_SECRET) {
    return Response.redirect(`${origin}/?auth_error=apple_not_configured`, 302);
  }

  let form: FormData;
  try {
    form = await request.formData();
  } catch {
    return Response.redirect(`${origin}/?auth_error=apple_invalid_post`, 302);
  }

  const state = String(form.get("state") || "");
  const idToken = String(form.get("id_token") || "");
  const userJsonRaw = String(form.get("user") || "");

  const cookies = parseCookies(request.headers.get("Cookie"));
  const saved = await verifyToken<OAuthStatePayload>(cookies[STATE_COOKIE] || "", env.SESSION_SECRET);
  if (!idToken || !state || !saved || saved.provider !== "apple" || saved.state !== state || saved.exp < Math.floor(Date.now() / 1000)) {
    return Response.redirect(`${origin}/?auth_error=invalid_state`, 302);
  }

  const verified = await verifyAppleIdToken(idToken, env.APPLE_CLIENT_ID, saved.nonce);
  if (!verified) {
    return Response.redirect(`${origin}/?auth_error=apple_token_invalid`, 302);
  }

  let displayName = "";
  if (userJsonRaw) {
    try {
      const parsed = JSON.parse(userJsonRaw) as { name?: { firstName?: string; lastName?: string } };
      displayName = [parsed.name?.firstName, parsed.name?.lastName].filter(Boolean).join(" ").trim();
    } catch {
      // ignore
    }
  }

  const u = await upsertUser(env.DB, "apple", verified.sub, verified.email, displayName, "");
  const sessCookie = await createSessionCookie(
    { uid: u.id, provider: "apple", email: u.email, name: u.name },
    env.SESSION_SECRET
  );
  return redirectWithCookies(`${origin}/`, [
    sessCookie,
    `${STATE_COOKIE}=; Path=/; HttpOnly; Secure; SameSite=None; Max-Age=0`,
  ]);
}

const NATIVE_APPLE_BUNDLE_ID = "io.verotek.desk";

export async function handleAppleNativeAuth(request: Request, env: AuthEnv): Promise<Response> {
  if (!env.SESSION_SECRET) {
    return Response.json({ error: "Servizio auth non configurato" }, { status: 503 });
  }
  let body: { identityToken?: string; nonce?: string; fullName?: string };
  try {
    body = (await request.json()) as { identityToken?: string; nonce?: string; fullName?: string };
  } catch {
    return Response.json({ error: "JSON non valido" }, { status: 400 });
  }
  const idToken = String(body.identityToken || "").trim();
  if (!idToken) {
    return Response.json({ error: "identityToken mancante" }, { status: 400 });
  }
  const verified = await verifyAppleIdToken(idToken, NATIVE_APPLE_BUNDLE_ID, String(body.nonce || ""));
  if (!verified) {
    return Response.json({ error: "Token Apple non valido o scaduto" }, { status: 401 });
  }
  const displayName = String(body.fullName || "").trim().slice(0, 80);
  const u = await upsertUser(env.DB, "apple", verified.sub, verified.email, displayName, "");
  const token = await createSessionToken(
    { uid: u.id, provider: "apple", email: u.email, name: u.name },
    env.SESSION_SECRET
  );
  return Response.json({
    ok: true,
    token,
    user: { id: u.id, email: u.email, name: u.name, provider: "apple" },
  });
}

export async function handleIosAuthExchange(request: Request, env: AuthEnv): Promise<Response> {
  if (!env.SESSION_SECRET) {
    return Response.json({ error: "Servizio auth non configurato" }, { status: 503 });
  }
  let body: { ticket?: string };
  try {
    body = (await request.json()) as { ticket?: string };
  } catch {
    return Response.json({ error: "JSON non valido" }, { status: 400 });
  }
  const rawTicket = String(body.ticket || "").trim();
  if (!rawTicket) {
    return Response.json({ error: "Ticket di accesso mancante" }, { status: 400 });
  }
  const payload = await verifyToken<IosExchangePayload>(rawTicket, env.SESSION_SECRET);
  if (!payload || payload.typ !== "ios_exchange" || !payload.uid || payload.exp < Math.floor(Date.now() / 1000)) {
    return Response.json({ error: "Ticket scaduto o non valido" }, { status: 401 });
  }
  const token = await createSessionToken(
    { uid: payload.uid, provider: payload.provider, email: payload.email, name: payload.name },
    env.SESSION_SECRET
  );
  return Response.json({
    ok: true,
    token,
    user: { id: payload.uid, email: payload.email, name: payload.name, provider: payload.provider },
  });
}

export async function handleDeleteAccount(request: Request, env: AuthEnv): Promise<Response> {
  const sess = await getSession(request, env);
  if (!sess) {
    return Response.json({ error: "Accesso richiesto" }, { status: 401 });
  }
  await env.DB.prepare("DELETE FROM devices WHERE user_id = ?").bind(sess.uid).run();
  await env.DB.prepare("DELETE FROM users WHERE id = ?").bind(sess.uid).run();
  return new Response(JSON.stringify({ ok: true, deleted: true }), {
    status: 200,
    headers: {
      "Content-Type": "application/json",
      "Set-Cookie": clearSessionCookie(),
    },
  });
}

