CREATE TABLE IF NOT EXISTS events (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  ts INTEGER NOT NULL,
  tool TEXT NOT NULL,
  event TEXT NOT NULL,
  os TEXT DEFAULT '',
  version TEXT DEFAULT '',
  lang TEXT DEFAULT '',
  host TEXT DEFAULT '',
  path TEXT DEFAULT '',
  referrer TEXT DEFAULT '',
  country TEXT DEFAULT '',
  meta TEXT DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_events_ts ON events(ts);
CREATE INDEX IF NOT EXISTS idx_events_tool_event ON events(tool, event, ts);
CREATE INDEX IF NOT EXISTS idx_events_event_ts ON events(event, ts);
