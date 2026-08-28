CREATE TABLE IF NOT EXISTS projects (
  id TEXT PRIMARY KEY, slug TEXT NOT NULL UNIQUE, name TEXT NOT NULL, created_at_ms INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS variants (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), name TEXT NOT NULL,
  manifest_json TEXT NOT NULL, config_json TEXT NOT NULL, config_hash TEXT NOT NULL,
  strategy_version TEXT NOT NULL, script_revision TEXT NOT NULL, token_hash TEXT NOT NULL,
  created_at_ms INTEGER NOT NULL, UNIQUE(project_id, name)
);
CREATE TABLE IF NOT EXISTS runs (
  id TEXT PRIMARY KEY, project_id TEXT NOT NULL REFERENCES projects(id), baseline_variant_id TEXT NOT NULL REFERENCES variants(id),
  candidate_variant_id TEXT NOT NULL REFERENCES variants(id), grace_ms INTEGER NOT NULL, state TEXT NOT NULL, created_at_ms INTEGER NOT NULL, stopped_at_ms INTEGER
);
CREATE TABLE IF NOT EXISTS observations (
  id TEXT PRIMARY KEY, variant_id TEXT NOT NULL REFERENCES variants(id), symbol TEXT NOT NULL, timeframe TEXT NOT NULL,
  bar_open_ms INTEGER NOT NULL, bar_close_ms INTEGER NOT NULL, evaluated_at_ms INTEGER NOT NULL, decision TEXT NOT NULL, signal TEXT NOT NULL,
  price_raw TEXT NOT NULL, price_canonical TEXT NOT NULL, metrics_raw_json TEXT NOT NULL, metrics_canonical_json TEXT NOT NULL,
  payload_hash TEXT NOT NULL, received_at_ms INTEGER NOT NULL, UNIQUE(variant_id, symbol, timeframe, bar_close_ms)
);
CREATE TABLE IF NOT EXISTS comparison_slots (
  id TEXT PRIMARY KEY, run_id TEXT NOT NULL REFERENCES runs(id), symbol TEXT NOT NULL, timeframe TEXT NOT NULL, bar_close_ms INTEGER NOT NULL,
  baseline_observation_id TEXT REFERENCES observations(id), candidate_observation_id TEXT REFERENCES observations(id), current_verdict TEXT, created_at_ms INTEGER NOT NULL,
  UNIQUE(run_id, symbol, timeframe, bar_close_ms)
);
CREATE TABLE IF NOT EXISTS comparison_revisions (
  id TEXT PRIMARY KEY, slot_id TEXT NOT NULL REFERENCES comparison_slots(id), revision INTEGER NOT NULL, verdict TEXT NOT NULL, detail_json TEXT NOT NULL, created_at_ms INTEGER NOT NULL,
  UNIQUE(slot_id, revision)
);
CREATE TABLE IF NOT EXISTS audit_events (
  id TEXT PRIMARY KEY, kind TEXT NOT NULL, variant_id TEXT, created_at_ms INTEGER NOT NULL, detail_json TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_observations_variant_received ON observations(variant_id, received_at_ms DESC);
CREATE INDEX IF NOT EXISTS idx_slots_run_close ON comparison_slots(run_id, bar_close_ms DESC);
