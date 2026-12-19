import { GIORNI, MAX_CORPO, MAX_GIORNO_INSTALLAZIONE, leggiLotto } from './schema.js';
import { paginaAccesso, paginaRegistro } from './pagina.js';

const ORIGINI = /^https:\/\/([a-z0-9-]+\.)*(verotek\.io|verotek\.eu|veroled\.it|veroled\.com)$/i;
const SICUREZZA = {
  'Cache-Control': 'no-store',
  'X-Content-Type-Options': 'nosniff',
  'X-Frame-Options': 'DENY',
  'Referrer-Policy': 'same-origin',
  'X-Robots-Tag': 'noindex, nofollow',
};

async function sha(s) {
  return new Uint8Array(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(s)));
}
async function uguali(a, b) {
  const [x, y] = await Promise.all([sha(a), sha(b)]);
  let d = 0;
  for (let i = 0; i < x.length; i++) d |= x[i] ^ y[i];
  return d === 0;
}
const esa = (b) => [...b].map((x) => x.toString(16).padStart(2, '0')).join('');
// Nel cookie va un valore derivato, mai il token.
const valoreCookie = async (env) => esa(await sha(`verotek-log|${env.LOG_ADMIN_TOKEN}`));

async function autorizzato(request, env) {
  if (!env.LOG_ADMIN_TOKEN) return false;
  const h = request.headers.get('Authorization') || '';
  if (h.startsWith('Bearer ')) return uguali(h.slice(7).trim(), env.LOG_ADMIN_TOKEN);
  const c = /(?:^|;\s*)__Host-vtlog=([0-9a-f]{64})/.exec(request.headers.get('Cookie') || '');
  return c ? uguali(c[1], await valoreCookie(env)) : false;
}

const html = (corpo, status = 200, extra = {}) =>
  new Response(corpo, {
    status,
    headers: {
      ...SICUREZZA,
      'Content-Type': 'text/html; charset=utf-8',
      'Content-Security-Policy': "default-src 'none'; style-src 'unsafe-inline'; img-src data:; form-action 'self'; frame-ancestors 'none'; base-uri 'none'",
      ...extra,
    },
  });

async function ricevi(request, env) {
  const origine = request.headers.get('Origin');
  const cors = { ...SICUREZZA, Vary: 'Origin' };
  if (origine) {
    if (!ORIGINI.test(origine)) return Response.json({ ok: false, errore: 'origine' }, { status: 403, headers: cors });
    cors['Access-Control-Allow-Origin'] = origine;
  }
  if (request.method === 'OPTIONS') {
    return new Response(null, { status: 204, headers: { ...cors, 'Access-Control-Allow-Methods': 'POST', 'Access-Control-Allow-Headers': 'Content-Type', 'Access-Control-Max-Age': '86400' } });
  }
  const no = (errore, status) => Response.json({ ok: false, errore }, { status, headers: cors });
  if (request.method !== 'POST') return no('metodo', 405);
  if (Number(request.headers.get('Content-Length') || 0) > MAX_CORPO) return no('dimensione', 413);
  // L'indirizzo serve solo al freno di Cloudflare: non si salva.
  if (env.FRENO) {
    const { success } = await env.FRENO.limit({ key: request.headers.get('CF-Connecting-IP') || 'ignoto' });
    if (!success) return no('frequenza', 429);
  }
  const grezzo = await request.text();
  if (grezzo.length > MAX_CORPO) return no('dimensione', 413);
  let corpo;
  try { corpo = JSON.parse(grezzo); } catch { return no('formato', 400); }
  const { eventi, errore } = await leggiLotto(corpo);
  if (errore) return no(errore, 400);
  const adesso = Date.now();
  const inst = eventi[0].installazione;
  if (inst) {
    const r = await env.DB.prepare('SELECT COUNT(*) AS n FROM eventi WHERE installazione = ? AND ricevuto > ?').bind(inst, adesso - 864e5).first();
    if (Number(r?.n || 0) >= MAX_GIORNO_INSTALLAZIONE) return no('quota', 429);
  }
  const ins = env.DB.prepare(
    `INSERT INTO eventi (id, ricevuto, ts, app, versione, piattaforma, installazione, sessione, livello, codice, messaggio, dettagli, impronta)
     VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(id) DO NOTHING`,
  );
  await env.DB.batch(eventi.map((e) => ins.bind(e.id, adesso, e.ts, e.app, e.versione, e.piattaforma, e.installazione, e.sessione, e.livello, e.codice, e.messaggio, JSON.stringify(e.dettagli), e.impronta)));
  return Response.json({ ok: true, accettati: eventi.length }, { status: 202, headers: cors });
}

async function consulta(env, url) {
  const ore = { '24h': 24, '7g': 168, '30g': 720 }[url.searchParams.get('periodo')] || 168;
  const periodo = url.searchParams.get('periodo') in { '24h': 1, '7g': 1, '30g': 1 } ? url.searchParams.get('periodo') : '7g';
  const app = (url.searchParams.get('app') || '').slice(0, 48);
  const gruppo = (url.searchParams.get('gruppo') || '').replace(/[^0-9a-f]/g, '').slice(0, 16);
  const da = Date.now() - ore * 36e5;
  const [programmi, gruppi, eventi] = await env.DB.batch([
    env.DB.prepare(`SELECT app, COUNT(*) AS totale, SUM(livello IN ('errore','fatale')) AS errori, COUNT(DISTINCT NULLIF(installazione,'')) AS installazioni, MAX(ts) AS ultimo FROM eventi WHERE ricevuto > ? GROUP BY app ORDER BY errori DESC, totale DESC`).bind(da),
    env.DB.prepare(`SELECT impronta, app, codice, MAX(messaggio) AS messaggio, COUNT(*) AS volte, COUNT(DISTINCT NULLIF(installazione,'')) AS installazioni, MAX(ts) AS ultimo, MAX(CASE livello WHEN 'fatale' THEN 3 WHEN 'errore' THEN 2 WHEN 'avviso' THEN 1 ELSE 0 END) AS gravita FROM eventi WHERE ricevuto > ? AND (? = '' OR app = ?) GROUP BY app, impronta ORDER BY gravita DESC, volte DESC LIMIT 60`).bind(da, app, app),
    env.DB.prepare(`SELECT ts, app, versione, piattaforma, sessione, livello, codice, messaggio, dettagli FROM eventi WHERE ricevuto > ? AND (? = '' OR app = ?) AND (? = '' OR impronta = ?) ORDER BY ts DESC LIMIT 100`).bind(da, app, app, gruppo, gruppo),
  ]);
  return { periodo, app, gruppo, programmi: programmi.results, gruppi: gruppi.results, eventi: eventi.results };
}

export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    if (url.pathname === '/v1/eventi') return ricevi(request, env);
    if (url.pathname === '/salute') return Response.json({ ok: true, servizio: 'verotek-log', versione: '1.0.0' }, { headers: SICUREZZA });
    if (url.pathname === '/robots.txt') return new Response('User-agent: *\nDisallow: /\n', { headers: SICUREZZA });
    if (url.pathname === '/entra' && request.method === 'POST') {
      if (request.headers.get('Origin') !== url.origin) return html(paginaAccesso('Richiesta non valida.'), 403);
      if (env.FRENO_ACCESSO) {
        const { success } = await env.FRENO_ACCESSO.limit({ key: request.headers.get('CF-Connecting-IP') || 'ignoto' });
        if (!success) return html(paginaAccesso('Troppi tentativi. Riprovi tra un minuto.'), 429);
      }
      const f = await request.formData().catch(() => null);
      const chiave = String(f?.get('chiave') || '').trim();
      if (!env.LOG_ADMIN_TOKEN || !(await uguali(chiave, env.LOG_ADMIN_TOKEN))) return html(paginaAccesso('Chiave non corretta.'), 401);
      return new Response(null, { status: 303, headers: { ...SICUREZZA, Location: '/', 'Set-Cookie': `__Host-vtlog=${await valoreCookie(env)}; Path=/; Max-Age=2592000; HttpOnly; Secure; SameSite=Strict` } });
    }
    if (request.method === 'GET' && (url.pathname === '/' || url.pathname === '/v1/registro')) {
      const ok = await autorizzato(request, env);
      if (url.pathname === '/') return ok ? html(paginaRegistro(await consulta(env, url))) : html(paginaAccesso(), 401);
      return ok ? Response.json(await consulta(env, url), { headers: SICUREZZA }) : Response.json({ ok: false }, { status: 401, headers: SICUREZZA });
    }
    return new Response('Non trovato', { status: 404, headers: SICUREZZA });
  },
  async scheduled(_evento, env) {
    await env.DB.prepare('DELETE FROM eventi WHERE ricevuto < ?').bind(Date.now() - GIORNI * 864e5).run();
  },
};
