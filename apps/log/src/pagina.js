import { APP, GIORNI } from './schema.js';
import { LOGO_BIANCO, LOGO_NERO } from './logo.js';

const esc = (s) => String(s ?? '').replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
const ora = (t) => new Intl.DateTimeFormat('it-IT', { timeZone: 'Europe/Rome', day: '2-digit', month: '2-digit', hour: '2-digit', minute: '2-digit', second: '2-digit' }).format(new Date(Number(t)));
const nome = (a) => APP[a] || a;

// Colori di veroled-ui 2.1 (scuro e chiaro).
const CSS = `:root{color-scheme:dark light;--bg:#161618;--s1:#222225;--line:#3a3a3e;--text:#f5f5f7;--mute:#a1a1a6;--azione:#4da3ff;--errore:#ff8a80;--avviso:#ffd60a;--pieno:#f5f5f7;--pieno-t:#161618}
@media(prefers-color-scheme:light){:root{--bg:#fff;--s1:#f5f5f7;--line:#d2d2d7;--text:#1d1d1f;--mute:#6e6e73;--azione:#0066cc;--errore:#b3261e;--avviso:#7a5200;--pieno:#1d1d1f;--pieno-t:#fff}.b{display:none}}
@media(prefers-color-scheme:dark){.n{display:none}}
*{box-sizing:border-box}body{margin:0;background:var(--bg);color:var(--text);font:15px/1.5 "Google Sans Flex","Google Sans",system-ui,sans-serif}
main{max-width:1180px;margin:0 auto;padding:28px 20px 64px}header{display:flex;flex-wrap:wrap;gap:16px;align-items:center;justify-content:space-between;margin-bottom:28px}
header img{height:18px;width:auto;display:block}.b,.n{height:18px}h1{font-size:28px;line-height:1.2;font-weight:600;margin:0 0 6px}h2{font-size:18px;font-weight:600;margin:36px 0 12px}p{margin:0;color:var(--mute)}
nav{display:flex;gap:4px;background:var(--s1);border-radius:999px;padding:4px}nav a{padding:10px 16px;border-radius:999px;color:var(--text);text-decoration:none}nav a[aria-current]{background:var(--pieno);color:var(--pieno-t)}
.schede{display:grid;grid-template-columns:repeat(auto-fill,minmax(230px,1fr));gap:12px;margin-top:24px}.scheda{display:block;background:var(--s1);border-radius:16px;padding:18px;color:inherit;text-decoration:none;border:1px solid transparent}.scheda[aria-current]{border-color:var(--azione)}
.scheda strong{display:block;font-size:26px;font-weight:600;font-variant-numeric:tabular-nums}.scheda span{color:var(--mute);font-size:13px}
.riga{display:grid;grid-template-columns:96px 1fr auto;gap:4px 16px;padding:14px 0;border-top:1px solid var(--line);color:inherit;text-decoration:none}.riga small{color:var(--mute);font-size:13px;overflow-wrap:anywhere}.riga div{min-width:0;overflow-wrap:anywhere}
.l{font-size:13px;color:var(--mute)}.errore,.fatale{color:var(--errore)}.avviso{color:var(--avviso)}.num{font-variant-numeric:tabular-nums;text-align:right;white-space:nowrap}a.tutti{color:var(--azione)}
form{max-width:360px;margin:16vh auto 0}label{display:block;margin:24px 0 8px}input{width:100%;height:48px;border-radius:12px;border:1px solid var(--line);background:var(--s1);color:var(--text);padding:0 14px;font:inherit}button{width:100%;height:48px;margin-top:12px;border:0;border-radius:12px;background:var(--pieno);color:var(--pieno-t);font:inherit;font-weight:600;cursor:pointer}:focus-visible{outline:2px solid var(--azione);outline-offset:2px}
@media(max-width:600px){.riga{grid-template-columns:1fr auto}.riga .l{grid-column:1/-1}h1{font-size:24px}}`;

const logo = `<span class="b"><img src="${LOGO_BIANCO}" alt="VEROTEK"></span><span class="n"><img src="${LOGO_NERO}" alt="VEROTEK"></span>`;
const guscio = (c) => `<!doctype html><html lang="it"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="robots" content="noindex"><title>Registro eventi · VEROTEK</title><style>${CSS}</style></head><body><main>${c}</main></body></html>`;

export const paginaAccesso = (errore = '') =>
  guscio(`<form method="post" action="/entra">${logo}<h1 style="margin-top:28px">Registro eventi</h1><p>Errori e avvisi di tutti i programmi.</p><label for="chiave">Chiave di accesso</label><input id="chiave" name="chiave" type="password" autocomplete="current-password" required autofocus>${errore ? `<p class="errore" role="alert" style="margin-top:8px">${esc(errore)}</p>` : ''}<button>Entra</button></form>`);

export function paginaRegistro(d) {
  const link = (o) => `/?${new URLSearchParams(Object.entries({ periodo: d.periodo, app: d.app, ...o }).filter(([, v]) => v))}`;
  const periodi = [['24h', '24 ore'], ['7g', '7 giorni'], ['30g', '30 giorni']].map(([k, t]) => `<a href="${esc(link({ periodo: k }))}"${k === d.periodo ? ' aria-current="page"' : ''}>${t}</a>`).join('');
  const schede = d.programmi.map((p) => `<a class="scheda" href="${esc(link({ app: p.app === d.app ? '' : p.app }))}"${p.app === d.app ? ' aria-current="true"' : ''}>${esc(nome(p.app))}<strong>${Number(p.errori)}</strong><span>${Number(p.errori) === 1 ? 'errore' : 'errori'} su ${Number(p.totale)} eventi</span></a>`).join('');
  const liv = ['info', 'avviso', 'errore', 'fatale'];
  const gruppi = d.gruppi.map((g) => `<a class="riga" href="${esc(link({ gruppo: g.impronta }))}#eventi"><span class="l ${liv[g.gravita]}">${liv[g.gravita]}</span><div>${esc(g.messaggio || g.codice)}<br><small>${esc(nome(g.app))} · ${esc(g.codice)} · ultimo ${ora(g.ultimo)}</small></div><span class="num">${Number(g.volte)} ${Number(g.volte) === 1 ? 'volta' : 'volte'}</span></a>`).join('');
  const eventi = d.eventi.map((e) => {
    let det = {};
    try { det = JSON.parse(e.dettagli); } catch {}
    const x = Object.entries(det).map(([k, v]) => `${k.replaceAll('_', ' ')}: ${v}`).join(' · ');
    return `<div class="riga"><span class="l ${esc(e.livello)}">${esc(e.livello)}</span><div>${esc(e.messaggio || e.codice)}<br><small>${esc([nome(e.app), e.versione, e.piattaforma, e.sessione && `sessione ${e.sessione.slice(0, 8)}`, x].filter(Boolean).join(' · '))}</small></div><span class="num l">${ora(e.ts)}</span></div>`;
  }).join('');
  return guscio(`<header>${logo}<nav aria-label="Periodo">${periodi}</nav></header><h1>Registro eventi</h1><p>Errori e avvisi inviati dai programmi. Si cancellano dopo ${GIORNI} giorni.</p>
${schede ? `<div class="schede">${schede}</div><h2>Problemi, dal più grave</h2>${gruppi}<h2 id="eventi">${d.gruppo ? 'Eventi di questo problema' : 'Ultimi eventi'}</h2>${d.gruppo ? `<p style="margin-bottom:12px"><a class="tutti" href="${esc(link({}))}">Mostra tutti</a></p>` : ''}${eventi || '<p>Nessun evento.</p>'}` : '<h2>Nessun evento in questo periodo</h2><p>Gli eventi compaiono qui quando un programma collegato segnala un errore.</p>'}`);
}
