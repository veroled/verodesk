import test from 'node:test';
import assert from 'node:assert/strict';
import { createHash } from 'node:crypto';
import { DatabaseSync } from 'node:sqlite';
import { readFileSync } from 'node:fs';
import worker from './index.js';
import { leggiLotto, ripulisci } from './schema.js';
import { LOGO_BIANCO, LOGO_NERO } from './logo.js';

const uid = (n) => `00000000-0000-4000-8000-${String(n).padStart(12, '0')}`;
function ambiente(extra = {}) {
  const db = new DatabaseSync(':memory:');
  db.exec(readFileSync(new URL('../migrations/0001_eventi.sql', import.meta.url), 'utf8'));
  const prepare = (sql) => {
    const fai = (a) => ({ bind: (...x) => fai(x), run: async () => db.prepare(sql).run(...a), first: async () => db.prepare(sql).get(...a), all: async () => ({ results: db.prepare(sql).all(...a) }), esegui: () => ({ results: /^\s*SELECT/i.test(sql) ? db.prepare(sql).all(...a) : (db.prepare(sql).run(...a), []) }) });
    return fai([]);
  };
  return { db, DB: { prepare, batch: async (l) => l.map((s) => s.esegui()) }, LOG_ADMIN_TOKEN: 'chiave-di-prova', ...extra };
}
const lotto = (eventi, x = {}) => ({ app: 'verodesk-host', versione: '0.5.1', piattaforma: 'windows/amd64', installazione: uid(1), eventi, ...x });
const ev = (n, x = {}) => ({ id: uid(n), livello: 'errore', codice: 'cattura-ferma', messaggio: 'zero frame', ...x });
const post = (env, b, h = {}) => worker.fetch(new Request('https://log.verotek.io/v1/eventi', { method: 'POST', body: typeof b === 'string' ? b : JSON.stringify(b), headers: h }), env);

test('toglie dati personali e segreti dal messaggio', () => {
  const s = ripulisci('pin=123456 Bearer abc.def mario@x.it 192.168.1.20:443 [2606:4700:3035::6815:1884]:443 b4:2e:99:a8:fe:4a 498-288-606 C:\\Users\\Mario\\a.log https://a.it/x?token=zz ' + 'a'.repeat(40), 1000);
  for (const v of ['123456', 'abc.def', 'mario', '192.168', '6815', 'b4:2e', '498-288', 'Mario', 'zz', 'aaaa']) assert.ok(!s.includes(v), `${v} rimasto in: ${s}`);
});
test('salva solo i dettagli previsti', async () => {
  const { eventi } = await leggiLotto(lotto([ev(2, { dettagli: { encoder: 'amf', fps: 1, porta: 'Ingresso', persona: 'Mario' } })]));
  assert.deepEqual(eventi[0].dettagli, { encoder: 'amf', fps: 1 });
});
test('stesso errore con numeri diversi: un solo gruppo', async () => {
  const { eventi } = await leggiLotto(lotto([ev(2, { messaggio: 'uscita 251' }), ev(3, { messaggio: 'uscita 7' })]));
  assert.equal(eventi[0].impronta, eventi[1].impronta);
});
test('reinvio dello stesso evento: nessun doppione', async () => {
  const env = ambiente();
  assert.equal((await post(env, lotto([ev(2)]))).status, 202);
  assert.equal((await post(env, lotto([ev(2)]))).status, 202);
  assert.equal(env.db.prepare('SELECT COUNT(*) n FROM eventi').get().n, 1);
});
test('rifiuta app ignote, corpi enormi, JSON rotto, origini estranee', async () => {
  const env = ambiente();
  assert.equal((await post(env, lotto([ev(2)], { app: 'altro' }))).status, 400);
  assert.equal((await post(env, lotto([ev(2)], { app: 'constructor' }))).status, 400);
  assert.equal((await post(env, 'x'.repeat(40000))).status, 413);
  assert.equal((await post(env, '{'))?.status, 400);
  assert.equal((await post(env, lotto([ev(2)]), { Origin: 'https://verotek.io.male.com' })).status, 403);
  assert.equal((await post(env, lotto([ev(2)]), { Origin: 'https://desk.verotek.io' })).headers.get('Access-Control-Allow-Origin'), 'https://desk.verotek.io');
});
test('freno e quota giornaliera rispondono 429', async () => {
  assert.equal((await post(ambiente({ FRENO: { limit: async () => ({ success: false }) } }), lotto([ev(2)]))).status, 429);
  const env = ambiente();
  for (let i = 0; i < 20; i++) await post(env, lotto(Array.from({ length: 25 }, (_, j) => ev(100 + i * 25 + j))));
  assert.equal((await post(env, lotto([ev(9999)]))).status, 429);
});
test('il registro si legge solo con la chiave e non esegue HTML', async () => {
  const env = ambiente();
  await post(env, lotto([ev(2, { messaggio: '<script>alert(1)</script>' })]));
  const vai = (p, h = {}) => worker.fetch(new Request(`https://log.verotek.io${p}`, { headers: h }), env);
  assert.equal((await vai('/')).status, 401);
  assert.equal((await vai('/v1/registro')).status, 401);
  assert.equal((await vai('/v1/registro', { Authorization: 'Bearer no' })).status, 401);
  const entra = (chiave, Origin = 'https://log.verotek.io') => worker.fetch(new Request('https://log.verotek.io/entra', { method: 'POST', body: new URLSearchParams({ chiave }), headers: { Origin } }), env);
  assert.equal((await entra('sbagliata')).status, 401);
  assert.equal((await entra('chiave-di-prova', 'https://male.com')).status, 403);
  // Con «no-referrer» il browser manda Origin: null dal modulo e nessuno riesce a entrare.
  const pagina = await worker.fetch(new Request('https://log.verotek.io/'), env);
  assert.equal(pagina.headers.get('Referrer-Policy'), 'same-origin');
  assert.doesNotMatch(await pagina.text(), /no-referrer/);
  const r = await entra('chiave-di-prova');
  const cookie = r.headers.get('Set-Cookie');
  assert.ok(/HttpOnly; Secure; SameSite=Strict/.test(cookie) && !cookie.includes('chiave-di-prova'));
  const p = await vai('/', { Cookie: cookie.split(';')[0] });
  const t = await p.text();
  assert.equal(p.status, 200);
  assert.ok(t.includes('&lt;script&gt;') && !t.includes('<script>'));
  assert.equal((await worker.fetch(new Request('https://log.verotek.io/'), { ...env, LOG_ADMIN_TOKEN: undefined })).status, 401);
});
test('la pulizia cancella solo oltre 30 giorni', async () => {
  const env = ambiente();
  await post(env, lotto([ev(2), ev(3)]));
  env.db.prepare('UPDATE eventi SET ricevuto = ? WHERE id = ?').run(Date.now() - 31 * 864e5, uid(2));
  await worker.scheduled({}, env);
  assert.deepEqual(env.db.prepare('SELECT id FROM eventi').all().map((r) => r.id), [uid(3)]);
});
test('loghi identici ai file certificati', () => {
  const h = (u) => createHash('sha256').update(Buffer.from(u.split(',')[1], 'base64')).digest('hex');
  assert.equal(h(LOGO_BIANCO), '3352da4913d6beb1cf8b0f20041c97e9fe53e01801df69ec0e2ef227ab6582bb');
  assert.equal(h(LOGO_NERO), 'a457fb0e97590a363fa542b23bc736a89a5b622ba91dcc9bb48efaa810318b06');
});
