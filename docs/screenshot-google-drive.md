# Screenshot su Google Drive — configurazione e prova

## Da fare di persona su Google Cloud (una volta sola)

Su <https://console.cloud.google.com/>, nello stesso progetto dell'accesso Google di VeroDesk:

1. **API e servizi → Libreria:** attivare «Google Drive API».
2. **Google Auth Platform → Branding:** nome `VeroDesk`, email di assistenza, home `https://desk.verotek.io/`, privacy `https://desk.verotek.io/privacy/`, dominio autorizzato `verotek.io`.
3. **Accesso ai dati:** aggiungere solo `https://www.googleapis.com/auth/drive.file`. Nessun altro permesso Drive.
4. **Pubblico:** tipo «Esterno», stato «In produzione». In «Test» il collegamento scade dopo 7 giorni.
5. **Client → Crea client → App desktop**, nome `VeroDesk Screenshot`. Non toccare il client web già esistente.
6. Scaricare il JSON del nuovo client e metterlo, senza inviarlo in chat o per email, in:
   - Mac: `~/.config/verodesk/google-desktop.json`
   - Windows (PC di compilazione): `%LOCALAPPDATA%\VeroDesk\google-desktop.json`

**Verifica di Google:** `drive.file` è un permesso non sensibile, quindi non serve la verifica lunga prevista per i permessi sensibili. Per mostrare nome e logo nella schermata di consenso serve la verifica del marchio, più leggera: dominio verificato e informativa online. Fonti Google: [permessi Drive](https://developers.google.com/workspace/drive/api/guides/api-specific-auth), [scadenza in «Test»](https://developers.google.com/identity/protocols/oauth2), [verifica](https://support.google.com/cloud/answer/13463073). L'informativa aggiornata va pubblicata prima di distribuire la funzione.

## Attivarla

In `config.json`: `"screenshot": true`, poi riavviare l'host. Dal menu dell'icona: «Collega Google Drive…».

## Prova senza Google

```bash
cd apps/host-windows
go test ./internal/screenshot
```

Prova a mano: la build con `-tags prova` parla con un finto Google locale (`VERODESK_FINTO_GOOGLE`, `VERODESK_PROVA_GOOGLE`, `VERODESK_PROVA_IMMAGINI`). Non va mai distribuita.

## Da collaudare su Windows

Icona e menu, `Ctrl+Stamp` e `Ctrl+Shift+Stamp`, ritaglio con più schermi e ingrandimenti diversi, immagine incollata in Paint e in una chat, link, avvisi, riavvio di Esplora risorse, funzione accesa durante una sessione remota.
