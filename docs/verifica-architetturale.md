# Verifica Architetturale e Geometria Logo (`verodesk`)

> **Data verifica:** 13/12/2026 · **Task:** `verodesk-verodesk-arch-check-b064-r1`  
> **Metodo:** raccolta regole anti-regressione tramite MCP `studio-orchestrator` (`get_contextual_lessons`) e verifica diretta su file canonici e repository su disco.

---

## 1. Corrispondenza sistema ex «Hub ONE» → `VC7 · VEROLED Core` e `VeroHUB`

### Fonti verificate
- MCP `studio-orchestrator` → `get_contextual_lessons`
- `veroled-apps/DECISIONI.md` (§1, §2, §3, §4)
- `veroled-brain/docs/verita-canonica-veroled.md`
- `veroled.com/docs/verifica-architetturale.md`
- `verodesk/apps/web-viewer/campaigns.json`, `apps/web-viewer/index.html`, `apps/telemetry/src/index.ts`

### Esito verificato
| Aspetto | Valore canonico verificato | Stato in `verodesk` |
|---|---|---|
| **Centrale fisica** | **`VC7 · VEROLED Core`** (centrale 7 moduli DIN, architettura **100% SELV / ES1 Classe III**: zero `230 V~` e zero porta DALI a bordo; relè `K1`/`K2` contatti puliti SELV `MAX 24 V DC / 24 V AC · 8 A` su `WAGO 714-106`; transceiver KNX `onsemi NCN5121` + isolatore `ISO7721`; frontale vetro fumé *dead-front* con micro-TFT `1,14"` IPS DC; raffreddamento 100% passivo) | Coerente su `campaigns.json`, `index.html` (Cinema Ad Home, pillola sessione HUD, card fine sessione) e dashboard telemetria (`Sponsor VC7`). Tutti i link CTA puntano a `https://veroled.com/hardware/vc7/`. |
| **App ufficiale** | **`VeroHUB`** (bundle `com.veroled.app`, Team Apple `UYC7L39862`) | Nessun conflitto di naming. |
| **Divieto legale (`EUTM 014713523`)** | Vietato esporre `Hub ONE`, `VEROLED One` o `One Lite` nei testi a vista, UI, PDF, video e documenti pubblici | **0 occorrenze** rilevate nei file sorgente e pubblici di `verodesk`. |
| **Cartelle storiche in `veroled-apps`** | `hardware/hub-one-revB5/` (attiva per `VC7`) e `hardware/hub-one-lite-revA/` (attiva per `VC2`) non si rinominano per retrocompatibilità script | Solo testi visibili aggiornati a `VC7 · VEROLED Core` / `VeroHUB`. |

---

## 2. Verifica Geometria Logo Ufficiale `VERODESK` vs `VEROLED` / `VEROTEK` / `VEROCRM`

### Fonti verificate
- `verodesk/apps/web-viewer/assets/verodesk-logo-white.svg` (`2.879` byte, SHA-256 `90af2b30742fd8f459fa23841700e5eb6b4892bff1cbd1efdfea6dce2bca5589`)
- `verodesk/apps/web-viewer/assets/logo-veroled-white.svg` (`1.189` byte, SHA-256 `97fc9520199ce34d905faf240a78e6d482531fefb62b6034a9d3e831ccce5d4f`)
- `verodesk/apps/web-viewer/favicon.svg` (`1.039` byte, SHA-256 `cb3021ce563acd9c07b61cb43127261be5d2b3c6bc0a32f7953fc739235ca34c`)
- `veroled-agenti/brand/veroled/wordmark-white.svg` (SHA-256 `97fc9520199ce34d905faf240a78e6d482531fefb62b6034a9d3e831ccce5d4f`)
- `veroled-agenti/brand/verotek/verotek-logo-white.svg` (SHA-256 `3352da4913d6beb1cf8b0f20041c97e9fe53e01801df69ec0e2ef227ab6582bb`)
- `veroled-agenti/brand/verocrm/verocrm-logo-white.svg` (SHA-256 `f889191e8bfbc12106e15867d467af8f5428027fcf9de3d43acdf95b162f29d4`)
- `veroled-agenti/brand/brand.lock.json`

### Esito confronto glifo per glifo (`viewBox="0 0 970 133.42"`)
**Verdetto:** **Confermata parità geometrica certificata su `V, E, R, O, D, E, K` + spessore `6.55` sulla `S`**, con una nota tecnica costruttiva sul glifo `S` e la pendenza di registrazione in `veroled-agenti/brand/brand.lock.json`.

1. **`V, E, R, O`** (`x = 0 .. 490.65`, `y = 0 .. 133.42`): poligoni e path **identici al centesimo di coordinata** alle sorgenti certificate di `VEROLED`, `VEROTEK` e `VEROCRM`.
2. **`D`** (`translate(-218.54, 0)` → `x = 518.00 .. 623.35`): path `fill-rule="evenodd"` **identico** alla `D` certificata di `brand/veroled/wordmark-white.svg`.
3. **`E`** (`translate(26.00, 0)` → `x = 652.00 .. 739.02`): 3 barre stencil orizzontali (`y = 1.12 / 63.44 / 125.56`, larghezze `85.89 / 80.09 / 87.02`, altezze `6.55 / 6.36 / 6.55`) **identiche** alla `E` certificata di `brand/verotek/verotek-logo-white.svg` (e `brand/veroled/wordmark-white.svg`).
4. **`S`** (`x = 767.4 .. 850.8`, spessore **`6.55`**): curva Bezier cubica con `fill="none" stroke="#ffffff" stroke-width="6.55" stroke-linecap="butt"`, allineata in altezza (`0.025 .. 133.375`) a `O`/`D` e con identico spessore tratto `6.55`. **Nota tecnica:** diversamente da tutti gli altri glifi di `VEROLED`/`VEROTEK`/`VEROCRM` (tutti contorni chiusi riempiti via `fill`), la `S` usa `stroke="#ffffff"` hardcoded. Nella generazione della variante nera (`brand/verodesk/verodesk-logo-black.svg`) o `currentColor` nel repo `veroled-agenti`, occorre aggiornare anche `stroke` oppure espandere il tratto in contorno chiuso `fill-rule="evenodd"`.
5. **`K`** (`translate(142.00, 0)` → `x = 880.00 .. 968.04`): asta verticale `6.55×130.99` + 2 bracci obliqui poligonali **identici** alla `K` certificata di `brand/verotek/verotek-logo-white.svg`.
6. **Asset brand secondari in `verodesk`:**
   - `apps/web-viewer/assets/logo-veroled-white.svg` coincide byte-per-byte con `veroled-agenti/brand/veroled/wordmark-white.svg`.
   - `apps/web-viewer/favicon.svg` è l'icona di VeroDesk (simbolo e colore suoi) con la `V` certificata di `veroled-agenti/brand/veroled/v-mark-mono.svg`; si genera con `veroled-apps/scripts/icone-app/genera.py --verodesk`.

---

## 3. Posizione Confermata del Worker della Telemetria Unica su Cloudflare D1

### Confronto architetturale: `veroled.com/workers/telemetry` vs `verodesk/apps/telemetry`
**Verdetto:** **Confermata la posizione in `apps/telemetry/` dentro `verodesk`** (e NON in `workers/telemetry/` dentro `veroled.com`).

1. **Perché NON in `veroled.com/workers/telemetry/`:**
   - `veroled.com` è un sito statico Cloudflare Pages (`veroled-com`), privo di cartella `workers/`, di `wrangler.toml` e di binding D1 propri (espone solo 2 Pages Functions leggere: `functions/api/preventivo.ts` e `functions/api/[[rotta]].ts`).
   - Le pagine tool di `veroled.com` inviano già gli eventi telemetrici via `assets/studio.js` verso `https://telemetry.veroled.com/t` senza richiedere il Worker nel repo del sito statico.
   - Accoppiare migrazioni D1 e deploy Worker al repo statico vetrina introdurrebbe attrito di release e dipendenze Node/Wrangler superflue.
2. **Perché confermato in `verodesk/apps/telemetry/`:**
   - Il Worker `veroled-telemetry` è già operativo e completo in `apps/telemetry/` (`wrangler.toml`, `migrations/0001_telemetry.sql`, `src/index.ts`, `src/telemetry.test.mjs`, `package.json`, `tsconfig.json`).
   - Custom domain: `telemetry.veroled.com` · D1 binding: `DB` → `veroled-telemetry-db` (`database_id = "295f3256-19ea-4944-9dc2-fcf8ab1f9b1a"`).
   - Serve in modo unificato e disaccoppiato tutti i domini autorizzati in CORS (`*.veroled.com`, `*.verotek.io`, `*.veroled.it`, `*.veroledsrl.com`), incluse le chiamate client (`apps/web-viewer/index.html` → `/t.js`) e server-side (`apps/signaling/src/index.ts` → `POST /t` su `/download/`).
   - Rispetta tutti i requisiti privacy e sicurezza: script `t.js` `< 1 KB` (`navigator.sendBeacon`), zero cookie, zero `localStorage`, zero salvataggio IP (`CF-Connecting-IP` e `X-Forwarded-For` mai letti), autenticazione admin fail-closed a tempo costante (`timingSafeEqualStr`) su `/stats` e `/dashboard`.
3. **Evoluzione futura (fuori scope attuale):**
   - Solo quando la telemetria diventerà dipendenza infrastrutturale trasversale a tutta l'azienda (oltre VeroDesk e i web tool), potrà essere estratta in micro-servizio cloud dedicato (`veroled-apps/cloud/veroled-telemetry/`), preservando identici `name`, custom domain e `database_id`.

---

## 4. Regole Anti-Regressione e Validazione

- Raccolte tramite `get_contextual_lessons`: divieto vecchie sedi chiuse (`Via Galileo Ferraris 20/29`, `Isola 5, Lotto 554`), coerenza design system e copy, protezione `brand/verodesk/verodesk-logo-black.svg`, validazione rigorosa payload su Worker D1.
- Presidiate automaticamente da:
  - `apps/signaling/src/protocol.test.mjs` (auth, OAuth state, AES-256-GCM, multi-tenant D1, `/api/online`)
  - `apps/telemetry/src/telemetry.test.mjs` (vincoli `< 1 KB`, privacy/no-IP, CORS, handler HTTP end-to-end su mock D1, auth admin fail-closed)
  - `tests/arch-verification.test.mjs` (geometria SVG `VERODESK`, SHA-256 brand asset, zero termini `EUTM 014713523`, configurazione `apps/telemetry` e coerenza `VC7 · VEROLED Core`)
  - `apps/host-windows` (`go test ./...`)
