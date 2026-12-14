# VeroDesk — Scheda App Store & Note per il Revisore (iOS / iPadOS)

> App Store Connect → **VeroDesk** · Bundle ID `io.verotek.desk` (registrato su Apple Developer, ID `N5Z7GWKU65`, capability `Sign in with Apple` attiva) · Team `VEROLED SRL` (`UYC7L39862`). Lingua principale: italiano (`it`).

## 1. Informazioni sull'app

| Campo | Valore |
|---|---|
| **Nome** | VeroDesk |
| **Sottotitolo** *(max 30 caratteri)* | Controllo remoto P2P 60 fps |
| **SKU** | `VERODESK-IOS-2026` |
| **Bundle ID** | `io.verotek.desk` |
| **Categoria principale** | Utilità (Utilities) |
| **Categoria secondaria** | Produttività (Productivity) |
| **URL Privacy** | `https://desk.verotek.io/privacy/` |
| **URL Assistenza** | `https://desk.verotek.io/privacy/#supporto` |
| **URL Marketing** | `https://desk.verotek.io/` |
| **Copyright** | `2026 VEROLED S.R.L.` |
| **Prezzo** | Gratuita (zero IAP, zero abbonamenti) |
| **Classificazione età** | 4+ |
| **Pubblicazione** | Manuale dopo approvazione (o automatica su conferma titolare) |

## 2. Testo promozionale *(max 170 caratteri)*

Controlla PC Windows e Mac da iPhone e iPad a 60 fps in P2P cifrato end-to-end. Zero limiti di tempo, rubrica sincronizzata con Apple o Google, clipboard condivisa.

*(166 caratteri)*

## 3. Descrizione

VeroDesk è l'app gratuita di controllo remoto ad alte prestazioni sviluppata da VEROLED S.R.L. per collegarti ai tuoi PC Windows e Mac da iPhone e iPad, in rete locale o via Internet, senza limiti di durata.

PERCHÉ VERODESK
• Streaming WebRTC P2P a 60 fps: bassa latenza con codifica hardware e connessione diretta peer-to-peer cifrata end-to-end (DTLS / SRTP). I fotogrammi dello schermo non passano mai dai server di signaling.
• Controllo preciso su touch e iPad: cursore fluido, click sinistro/destro, doppio click, scorrimento, tastiera completa con tasti funzione e scorciatoie Windows/macOS.
• Appunti bidirezionali: copia e incolla testo istantaneamente tra iPhone/iPad e il PC Windows o Mac collegato.
• Accesso rapido 1-tap: salva i tuoi computer preferiti nel Portachiavi iOS oppure accedi con Apple o Google per sincronizzare la rubrica cifrata (AES-256-GCM) tra tutti i tuoi dispositivi.
• Modalità senza account: puoi collegarti subito inserendo l'ID VeroDesk a 9 cifre e il PIN opzionale, senza alcuna registrazione obbligatoria.
• Privacy ed eliminazione immediata: nessun tracciamento pubblicitario, zero cookie e pulsante «Elimina account» sempre disponibile in app.

COME INIZIARE
1. Scarica gratuitamente l'host VeroDesk per Windows o macOS da https://desk.verotek.io/
2. Annota il codice a 9 cifre mostrato sull'host.
3. Inseriscilo in VeroDesk su iPhone o iPad e tocca «Connetti al PC».

Supporto tecnico: info@veroled.it · +39 081 1802 5300

## 4. Parole chiave *(max 100 caratteri, separate da virgola senza spazi)*

remote desktop,controllo remoto,anydesk,rdp,pc remoto,screen sharing,webrtc,windows,mac,assistenza

*(98 caratteri)*

## 5. App Privacy (App Store Connect Privacy Nutrition Label)

- **Tracking:** No (`NSPrivacyTracking = false`, nessun IDFA).
- **Dati raccolti (solo se l'utente sceglie di accedere con Apple o Google):**
  - *Contact Info → Email Address* & *Name* — Purpose: App Functionality, Linked to user, NOT used for tracking.
  - *Identifiers → User ID* — Purpose: App Functionality, Linked to user, NOT used for tracking.
- **Dati non collegati all'utente:**
  - *Usage Data → Product Interaction* (solo contatori aggregati di apertura app senza cookie né IP) — Purpose: Analytics, NOT linked to user, NOT used for tracking.

## 6. Note per il revisore (App Review Information → Notes)

Contatto: **VEROLED S.R.L.** · `info@veroled.it` · `+39 081 1802 5300`.

> **VeroDesk** is a free remote desktop client (WebRTC P2P E2E encrypted, DTLS/SRTP) developed by VEROLED S.R.L. It connects iPhone and iPad to Windows and macOS computers running the free VeroDesk Host agent available at https://desk.verotek.io/.
>
> **No account required to use the app:**
> - Reviewers can use the app immediately without signing in: add/edit/remove devices in the local Keychain address book ("I miei dispositivi") or enter a 9-digit VeroDesk ID + optional PIN in "Connessione diretta".
> - Optional Sign in with Apple and Sign in with Google synchronize saved devices (with AES-256-GCM encrypted PINs) across Web (`https://desk.verotek.io`) and iOS.
> - **Account Deletion (Guideline 5.1.1(v)):** Once signed in, the account card immediately displays the **Elimina account** button with confirmation dialog, which permanently deletes the user record and all associated devices via `DELETE https://desk.verotek.io/api/account`.
> - **Testing a live remote session:** Install the free macOS or Windows Host from `https://desk.verotek.io/#download` (or test locally in LAN), read the 9-digit ID, and connect directly from the iOS app.
> - **Monetization & Compliance:** Completely free, zero In-App Purchases, zero external digital checkout, zero ad tracking (`NSPrivacyTracking = false`). The static informational card in the home screen links to physical hardware manufactured by VEROLED S.R.L.
