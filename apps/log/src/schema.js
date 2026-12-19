// Regole del registro eventi comune: cosa si accetta e cosa si toglie prima di salvare.
export const APP = {
  'verodesk-host': 'VeroDesk · PC controllato',
  'verodesk-web': 'VeroDesk · browser',
  'verodesk-ios': 'VeroDesk · iPhone e iPad',
  'access-hud': 'UniFi Access HUD',
  verocms: 'VeroCMS',
  vhealth: 'VHealth',
  'player-android': 'Player Android',
  jarvis: 'Jarvis',
  'rete-watch': 'VeroTek Watch',
};
export const LIVELLI = ['info', 'avviso', 'errore', 'fatale'];
export const MAX_CORPO = 32 * 1024;
export const MAX_EVENTI = 25;
export const MAX_GIORNO_INSTALLAZIONE = 500;
export const GIORNI = 30;

// Solo questi dettagli vengono salvati: una chiave non prevista si scarta, non si ripulisce.
const DETTAGLI = new Set([
  'encoder', 'input', 'fps', 'rtt_ms', 'pacchetti', 'fotogrammi', 'tentativo', 'durata_ms', 'stato',
  'stato_ice', 'codice_errore', 'cpu_pct', 'os_remoto', 'versione_remota', 'elevato', 'finestra_elevata',
  'monitor', 'relay', 'fase', 'riga', 'colonna', 'file', 'conteggio',
]);

const testo = (v, max) => String(v ?? '').replace(/[\x00-\x1f\x7f]+/g, ' ').trim().slice(0, max);

export function ripulisci(v, max = 300) {
  return testo(v, 2000)
    .replace(/\b(bearer|basic)\s+\S+/gi, '$1 [tolto]')
    .replace(/\b(pin|token|password|secret|api[_-]?key|credential|username)(["']?\s*[:=]\s*["']?)[^\s"',;&]+/gi, '$1$2[tolto]')
    .replace(/[\w.+-]+@[\w-]+(\.[\w-]+)+/g, '[email]')
    .replace(/\b(https?|wss?):\/\/([^\s/"'?#]+)[^\s"']*/gi, '$1://[host]')
    .replace(/\b([0-9a-f]{2}[:-]){5}[0-9a-f]{2}\b/gi, '[mac]')
    .replace(/\[?\b(?:[0-9a-f]{1,4}:){3,}[0-9a-f:]*\]?/gi, '[ip]')
    .replace(/\b\d{1,3}(\.\d{1,3}){3}(:\d+)?\b/g, '[ip]')
    .replace(/([A-Za-z]:\\Users\\|\/Users\/|\/home\/)[^\\/\s"']+/g, '$1[utente]')
    .replace(/\b\d{3}[- ]\d{3}[- ]\d{3}\b/g, '[id]')
    .replace(/\b[A-Za-z0-9_-]{32,}\b/g, '[tolto]')
    .replace(/\b\d{6,}\b/g, '[numero]')
    .slice(0, max);
}

const etichetta = (v, max = 48) => {
  const s = testo(v, max).toLowerCase();
  return /^[a-z0-9][a-z0-9._-]*$/.test(s) ? s : '';
};
const idCasuale = (v) => {
  const s = testo(v, 40).toLowerCase();
  return /^[0-9a-f-]{16,40}$/.test(s) ? s : '';
};

async function impronta(app, codice, messaggio) {
  const base = `${app}|${codice}|${messaggio.replace(/0x[0-9a-f]+/gi, '#').replace(/\d+/g, '#')}`;
  const d = await crypto.subtle.digest('SHA-256', new TextEncoder().encode(base));
  return [...new Uint8Array(d)].slice(0, 8).map((b) => b.toString(16).padStart(2, '0')).join('');
}

export async function leggiLotto(corpo, adesso = Date.now()) {
  if (!corpo || typeof corpo !== 'object' || Array.isArray(corpo)) return { errore: 'formato' };
  const app = etichetta(corpo.app);
  if (!Object.hasOwn(APP, app)) return { errore: 'app' };
  if (!Array.isArray(corpo.eventi) || !corpo.eventi.length || corpo.eventi.length > MAX_EVENTI) return { errore: 'eventi' };
  const comune = {
    app,
    versione: ripulisci(corpo.versione, 24),
    piattaforma: ripulisci(corpo.piattaforma, 40),
    installazione: idCasuale(corpo.installazione),
    sessione: idCasuale(corpo.sessione),
  };
  const eventi = [];
  for (const e of corpo.eventi) {
    const id = idCasuale(e?.id);
    const codice = etichetta(e?.codice);
    if (!id || !codice || !LIVELLI.includes(e.livello)) continue;
    const dettagli = {};
    for (const [k, v] of Object.entries(e.dettagli && typeof e.dettagli === 'object' ? e.dettagli : {})) {
      if (!DETTAGLI.has(k)) continue;
      if (typeof v === 'boolean' || (typeof v === 'number' && Number.isFinite(v))) dettagli[k] = v;
      else if (typeof v === 'string') dettagli[k] = ripulisci(v, 120);
    }
    const messaggio = ripulisci(e.messaggio);
    const t = Number(e.ts);
    // Un orologio sbagliato sul PC non deve falsare la lettura.
    const ts = Number.isFinite(t) && t > adesso - 7 * 864e5 && t < adesso + 3e5 ? Math.round(t) : adesso;
    eventi.push({ ...comune, id, ts, livello: e.livello, codice, messaggio, dettagli, impronta: await impronta(app, codice, messaggio) });
  }
  return eventi.length ? { eventi } : { errore: 'eventi' };
}
