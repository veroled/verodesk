CREATE TABLE IF NOT EXISTS eventi (
  id TEXT PRIMARY KEY,
  ricevuto INTEGER NOT NULL,
  ts INTEGER NOT NULL,
  app TEXT NOT NULL,
  versione TEXT NOT NULL DEFAULT '',
  piattaforma TEXT NOT NULL DEFAULT '',
  installazione TEXT NOT NULL DEFAULT '',
  sessione TEXT NOT NULL DEFAULT '',
  livello TEXT NOT NULL,
  codice TEXT NOT NULL,
  messaggio TEXT NOT NULL DEFAULT '',
  dettagli TEXT NOT NULL DEFAULT '{}',
  impronta TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS eventi_ricevuto ON eventi (ricevuto);
CREATE INDEX IF NOT EXISTS eventi_gruppo ON eventi (app, impronta, ricevuto);
CREATE INDEX IF NOT EXISTS eventi_installazione ON eventi (installazione, ricevuto);
