package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"

	"github.com/tigusigalpa/pinecanary/internal/compare"
	"github.com/tigusigalpa/pinecanary/internal/contract"
	"github.com/tigusigalpa/pinecanary/internal/decimal"
	"github.com/tigusigalpa/pinecanary/internal/manifest"
)

//go:embed migrations/001_initial.sql
var initialMigration string

var ErrNotFound = errors.New("not found")
var ErrDuplicateConflict = errors.New("conflicting duplicate")

type Store struct {
	db     *sql.DB
	now    func() time.Time
	nextID func(string) string
}
type Project struct{ ID, Slug, Name string }
type Variant struct{ ID, ProjectID, Name, ManifestJSON, ConfigJSON, ConfigHash, StrategyVersion, ScriptRevision, TokenHash string }
type Run struct {
	ID, ProjectID, BaselineVariantID, CandidateVariantID, State string
	GraceMS                                                     int64
}
type Diff struct {
	SlotID, Symbol, Timeframe, Verdict, BaselineDecision, CandidateDecision string
	BarCloseMS                                                              int64
	Detail                                                                  json.RawMessage
}

func Open(path string) (*Store, error) {
	if path != ":memory:" {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return nil, err
		}
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	for _, p := range []string{"PRAGMA foreign_keys=ON", "PRAGMA journal_mode=WAL", "PRAGMA busy_timeout=5000"} {
		if _, err = db.Exec(p); err != nil {
			db.Close()
			return nil, err
		}
	}
	if _, err = db.Exec(initialMigration); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return &Store{db: db, now: time.Now, nextID: defaultID}, nil
}
func (s *Store) Close() error { return s.db.Close() }
func defaultID(prefix string) string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err == nil {
		return prefix + "_" + hex.EncodeToString(b)
	}
	// crypto/rand failure is exceptionally rare. This fallback is only for
	// opaque database IDs and retains more entropy than the former timestamp ID.
	h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", prefix, time.Now().UnixNano())))
	return prefix + "_" + hex.EncodeToString(h[:16])
}
func (s *Store) ms() int64 { return s.now().UTC().UnixMilli() }

func (s *Store) CreateProject(ctx context.Context, slug, name string) (Project, error) {
	if slug == "" {
		return Project{}, fmt.Errorf("project slug is required")
	}
	if name == "" {
		name = slug
	}
	p := Project{s.nextID("prj"), slug, name}
	_, e := s.db.ExecContext(ctx, "INSERT INTO projects(id,slug,name,created_at_ms) VALUES(?,?,?,?)", p.ID, p.Slug, p.Name, s.ms())
	return p, e
}
func (s *Store) ListProjects(ctx context.Context) ([]Project, error) {
	rows, e := s.db.QueryContext(ctx, "SELECT id,slug,name FROM projects ORDER BY slug")
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var r []Project
	for rows.Next() {
		var p Project
		if e = rows.Scan(&p.ID, &p.Slug, &p.Name); e != nil {
			return nil, e
		}
		r = append(r, p)
	}
	return r, rows.Err()
}
func (s *Store) project(ctx context.Context, slug string) (Project, error) {
	var p Project
	e := s.db.QueryRowContext(ctx, "SELECT id,slug,name FROM projects WHERE slug=?", slug).Scan(&p.ID, &p.Slug, &p.Name)
	if errors.Is(e, sql.ErrNoRows) {
		return p, ErrNotFound
	}
	return p, e
}

func (s *Store) CreateVariant(ctx context.Context, projectSlug, name string, m manifest.Manifest, tokenHash string) (Variant, error) {
	p, e := s.project(ctx, projectSlug)
	if e != nil {
		return Variant{}, e
	}
	if m.Project != projectSlug || m.Variant != name {
		return Variant{}, fmt.Errorf("manifest project and variant must match command context")
	}
	cfg, e := manifest.ConfigJSON(m.Inputs)
	if e != nil {
		return Variant{}, e
	}
	hash, e := manifest.ConfigHash(m.Inputs)
	if e != nil {
		return Variant{}, e
	}
	mj, _ := json.Marshal(m)
	v := Variant{s.nextID("var"), p.ID, name, string(mj), string(cfg), hash, m.StrategyVersion, m.ScriptRevision, tokenHash}
	_, e = s.db.ExecContext(ctx, "INSERT INTO variants(id,project_id,name,manifest_json,config_json,config_hash,strategy_version,script_revision,token_hash,created_at_ms) VALUES(?,?,?,?,?,?,?,?,?,?)", v.ID, v.ProjectID, v.Name, v.ManifestJSON, v.ConfigJSON, v.ConfigHash, v.StrategyVersion, v.ScriptRevision, v.TokenHash, s.ms())
	return v, e
}
func (s *Store) ListVariants(ctx context.Context, slug string) ([]Variant, error) {
	p, e := s.project(ctx, slug)
	if e != nil {
		return nil, e
	}
	rows, e := s.db.QueryContext(ctx, "SELECT id,project_id,name,manifest_json,config_json,config_hash,strategy_version,script_revision,token_hash FROM variants WHERE project_id=? ORDER BY name", p.ID)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var vs []Variant
	for rows.Next() {
		var v Variant
		if e = rows.Scan(&v.ID, &v.ProjectID, &v.Name, &v.ManifestJSON, &v.ConfigJSON, &v.ConfigHash, &v.StrategyVersion, &v.ScriptRevision, &v.TokenHash); e != nil {
			return nil, e
		}
		vs = append(vs, v)
	}
	return vs, rows.Err()
}
func (s *Store) Variant(ctx context.Context, id string) (Variant, error) {
	var v Variant
	e := s.db.QueryRowContext(ctx, "SELECT id,project_id,name,manifest_json,config_json,config_hash,strategy_version,script_revision,token_hash FROM variants WHERE id=?", id).Scan(&v.ID, &v.ProjectID, &v.Name, &v.ManifestJSON, &v.ConfigJSON, &v.ConfigHash, &v.StrategyVersion, &v.ScriptRevision, &v.TokenHash)
	if errors.Is(e, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, e
}
func (s *Store) FindVariant(ctx context.Context, projectSlug, ref string) (Variant, error) {
	p, e := s.project(ctx, projectSlug)
	if e != nil {
		return Variant{}, e
	}
	var v Variant
	e = s.db.QueryRowContext(ctx, "SELECT id,project_id,name,manifest_json,config_json,config_hash,strategy_version,script_revision,token_hash FROM variants WHERE project_id=? AND (id=? OR name=?)", p.ID, ref, ref).Scan(&v.ID, &v.ProjectID, &v.Name, &v.ManifestJSON, &v.ConfigJSON, &v.ConfigHash, &v.StrategyVersion, &v.ScriptRevision, &v.TokenHash)
	if errors.Is(e, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, e
}
func (s *Store) FindVariantAny(ctx context.Context, ref string) (Variant, error) {
	v, e := s.Variant(ctx, ref)
	if e == nil {
		return v, nil
	}
	e = s.db.QueryRowContext(ctx, "SELECT id,project_id,name,manifest_json,config_json,config_hash,strategy_version,script_revision,token_hash FROM variants WHERE name=?", ref).Scan(&v.ID, &v.ProjectID, &v.Name, &v.ManifestJSON, &v.ConfigJSON, &v.ConfigHash, &v.StrategyVersion, &v.ScriptRevision, &v.TokenHash)
	if errors.Is(e, sql.ErrNoRows) {
		return v, ErrNotFound
	}
	return v, e
}
func (s *Store) RotateToken(ctx context.Context, variantID, hash string) error {
	r, e := s.db.ExecContext(ctx, "UPDATE variants SET token_hash=? WHERE id=?", hash, variantID)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) StartRun(ctx context.Context, projectSlug, baseRef, candRef string, grace time.Duration) (Run, error) {
	p, e := s.project(ctx, projectSlug)
	if e != nil {
		return Run{}, e
	}
	b, e := s.FindVariant(ctx, projectSlug, baseRef)
	if e != nil {
		return Run{}, e
	}
	c, e := s.FindVariant(ctx, projectSlug, candRef)
	if e != nil {
		return Run{}, e
	}
	if b.ID == c.ID {
		return Run{}, fmt.Errorf("baseline and candidate must differ")
	}
	r := Run{s.nextID("run"), p.ID, b.ID, c.ID, "active", grace.Milliseconds()}
	_, e = s.db.ExecContext(ctx, "INSERT INTO runs(id,project_id,baseline_variant_id,candidate_variant_id,grace_ms,state,created_at_ms) VALUES(?,?,?,?,?,?,?)", r.ID, r.ProjectID, r.BaselineVariantID, r.CandidateVariantID, r.GraceMS, r.State, s.ms())
	return r, e
}
func (s *Store) StopRun(ctx context.Context, id string) error {
	r, e := s.db.ExecContext(ctx, "UPDATE runs SET state='stopped',stopped_at_ms=? WHERE id=? AND state='active'", s.ms(), id)
	if e != nil {
		return e
	}
	n, _ := r.RowsAffected()
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
func (s *Store) Run(ctx context.Context, ref string) (Run, error) {
	q := "SELECT id,project_id,baseline_variant_id,candidate_variant_id,state,grace_ms FROM runs WHERE id=?"
	if ref == "latest" {
		q = "SELECT id,project_id,baseline_variant_id,candidate_variant_id,state,grace_ms FROM runs ORDER BY created_at_ms DESC LIMIT 1"
	}
	var r Run
	e := s.db.QueryRowContext(ctx, q, ref).Scan(&r.ID, &r.ProjectID, &r.BaselineVariantID, &r.CandidateVariantID, &r.State, &r.GraceMS)
	if errors.Is(e, sql.ErrNoRows) {
		return r, ErrNotFound
	}
	return r, e
}

// Audit records an event without untrusted request secrets.
func (s *Store) Audit(ctx context.Context, kind, variantID string, detail any) {
	b, _ := json.Marshal(detail)
	_, _ = s.db.ExecContext(ctx, "INSERT INTO audit_events(id,kind,variant_id,created_at_ms,detail_json) VALUES(?,?,?,?,?)", s.nextID("aud"), kind, variantID, s.ms(), string(b))
}

// InsertObservation commits an observation and, in the same transaction, updates
// every active run that includes its variant.
func (s *Store) InsertObservation(ctx context.Context, v Variant, o contract.Observation, payload []byte) (string, bool, error) {
	h := sha256.Sum256(payload)
	payloadHash := hex.EncodeToString(h[:])
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return "", false, err
	}
	defer tx.Rollback()
	var previousID, previousHash string
	err = tx.QueryRowContext(ctx, "SELECT id,payload_hash FROM observations WHERE variant_id=? AND symbol=? AND timeframe=? AND bar_close_ms=?", v.ID, o.Symbol, o.Timeframe, o.BarClose).Scan(&previousID, &previousHash)
	if err == nil {
		if previousHash == payloadHash {
			return previousID, true, nil
		}
		s.auditTX(ctx, tx, "conflicting_duplicate", v.ID, map[string]string{"symbol": o.Symbol, "timeframe": o.Timeframe})
		return "", false, ErrDuplicateConflict
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return "", false, err
	}
	metricsRaw, _ := json.Marshal(o.Metrics)
	canonical := make(map[string]string, len(o.MetricValues))
	for k, v := range o.MetricValues {
		canonical[k] = v.Canonical
	}
	metricsCanonical, _ := json.Marshal(canonical)
	id := s.nextID("obs")
	_, err = tx.ExecContext(ctx, "INSERT INTO observations(id,variant_id,symbol,timeframe,bar_open_ms,bar_close_ms,evaluated_at_ms,decision,signal,price_raw,price_canonical,metrics_raw_json,metrics_canonical_json,payload_hash,received_at_ms) VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)", id, v.ID, o.Symbol, o.Timeframe, o.BarOpen, o.BarClose, o.EvaluatedAt, o.Decision, o.Signal, o.Price, o.PriceValue.Canonical, string(metricsRaw), string(metricsCanonical), payloadHash, s.ms())
	if err != nil {
		return "", false, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT id,baseline_variant_id,candidate_variant_id FROM runs WHERE state='active' AND (baseline_variant_id=? OR candidate_variant_id=?)", v.ID, v.ID)
	if err != nil {
		return "", false, err
	}
	type rr struct{ id, b, c string }
	var runs []rr
	for rows.Next() {
		var r rr
		if err = rows.Scan(&r.id, &r.b, &r.c); err != nil {
			rows.Close()
			return "", false, err
		}
		runs = append(runs, r)
	}
	rows.Close()
	for _, r := range runs {
		if err = s.pairTX(ctx, tx, r.id, r.b, r.c, id, v.ID, o); err != nil {
			return "", false, err
		}
	}
	if err = tx.Commit(); err != nil {
		return "", false, err
	}
	return id, false, nil
}
func (s *Store) auditTX(ctx context.Context, tx *sql.Tx, kind, variantID string, detail any) {
	b, _ := json.Marshal(detail)
	_, _ = tx.ExecContext(ctx, "INSERT INTO audit_events(id,kind,variant_id,created_at_ms,detail_json) VALUES(?,?,?,?,?)", s.nextID("aud"), kind, variantID, s.ms(), string(b))
}
func (s *Store) pairTX(ctx context.Context, tx *sql.Tx, runID, baseID, candID, obsID, variantID string, o contract.Observation) error {
	column := "baseline_observation_id"
	if variantID == candID {
		column = "candidate_observation_id"
	}
	slotID := s.nextID("slot")
	q := fmt.Sprintf("INSERT INTO comparison_slots(id,run_id,symbol,timeframe,bar_close_ms,%s,created_at_ms) VALUES(?,?,?,?,?,?,?) ON CONFLICT(run_id,symbol,timeframe,bar_close_ms) DO UPDATE SET %s=excluded.%s", column, column, column)
	if _, err := tx.ExecContext(ctx, q, slotID, runID, o.Symbol, o.Timeframe, o.BarClose, obsID, s.ms()); err != nil {
		return err
	}
	var id, baseObs, candObs string
	var verdict sql.NullString
	err := tx.QueryRowContext(ctx, "SELECT id,COALESCE(baseline_observation_id,''),COALESCE(candidate_observation_id,''),current_verdict FROM comparison_slots WHERE run_id=? AND symbol=? AND timeframe=? AND bar_close_ms=?", runID, o.Symbol, o.Timeframe, o.BarClose).Scan(&id, &baseObs, &candObs, &verdict)
	if err != nil {
		return err
	}
	if baseObs == "" || candObs == "" || verdict.Valid {
		return nil
	}
	b, err := loadObservationTX(ctx, tx, baseObs)
	if err != nil {
		return err
	}
	c, err := loadObservationTX(ctx, tx, candObs)
	if err != nil {
		return err
	}
	result := compare.Classify(b, c)
	if _, err = tx.ExecContext(ctx, "INSERT INTO comparison_revisions(id,slot_id,revision,verdict,detail_json,created_at_ms) VALUES(?,?,?,?,?,?)", s.nextID("rev"), id, 1, result.Verdict, string(result.Detail), s.ms()); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "UPDATE comparison_slots SET current_verdict=? WHERE id=?", result.Verdict, id)
	return err
}
func loadObservationTX(ctx context.Context, tx *sql.Tx, id string) (contract.Observation, error) {
	var o contract.Observation
	var metrics string
	err := tx.QueryRowContext(ctx, "SELECT symbol,timeframe,bar_open_ms,bar_close_ms,evaluated_at_ms,decision,signal,price_raw,metrics_raw_json FROM observations WHERE id=?", id).Scan(&o.Symbol, &o.Timeframe, &o.BarOpen, &o.BarClose, &o.EvaluatedAt, &o.Decision, &o.Signal, &o.Price, &metrics)
	if err != nil {
		return o, err
	}
	if err = json.Unmarshal([]byte(metrics), &o.Metrics); err != nil {
		return o, err
	}
	o.PriceValue, err = decimal.Parse(o.Price)
	if err != nil {
		return o, err
	}
	o.MetricValues = map[string]decimal.Value{}
	for k, v := range o.Metrics {
		x, e := decimal.Parse(v)
		if e != nil {
			return o, e
		}
		o.MetricValues[k] = x
	}
	return o, nil
}

func (s *Store) ListDiffs(ctx context.Context, runRef, verdict string, limit int) ([]Diff, error) {
	r, err := s.Run(ctx, runRef)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 100
	}
	q := `SELECT s.id,s.symbol,s.timeframe,s.bar_close_ms,s.current_verdict,COALESCE(b.decision,''),COALESCE(c.decision,''),COALESCE(cr.detail_json,'{}') FROM comparison_slots s LEFT JOIN observations b ON b.id=s.baseline_observation_id LEFT JOIN observations c ON c.id=s.candidate_observation_id LEFT JOIN comparison_revisions cr ON cr.slot_id=s.id AND cr.revision=1 WHERE s.run_id=? AND s.current_verdict IS NOT NULL`
	args := []any{r.ID}
	if verdict != "" {
		q += " AND s.current_verdict=?"
		args = append(args, verdict)
	}
	q += " ORDER BY s.bar_close_ms DESC LIMIT ?"
	args = append(args, limit)
	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ds []Diff
	for rows.Next() {
		var d Diff
		var detail string
		if err = rows.Scan(&d.SlotID, &d.Symbol, &d.Timeframe, &d.BarCloseMS, &d.Verdict, &d.BaselineDecision, &d.CandidateDecision, &detail); err != nil {
			return nil, err
		}
		d.Detail = json.RawMessage(detail)
		ds = append(ds, d)
	}
	return ds, rows.Err()
}
func (s *Store) Diff(ctx context.Context, slotID string) (Diff, error) {
	var d Diff
	var detail string
	err := s.db.QueryRowContext(ctx, `SELECT s.id,s.symbol,s.timeframe,s.bar_close_ms,s.current_verdict,COALESCE(b.decision,''),COALESCE(c.decision,''),cr.detail_json FROM comparison_slots s LEFT JOIN observations b ON b.id=s.baseline_observation_id LEFT JOIN observations c ON c.id=s.candidate_observation_id JOIN comparison_revisions cr ON cr.slot_id=s.id AND cr.revision=1 WHERE s.id=?`, slotID).Scan(&d.SlotID, &d.Symbol, &d.Timeframe, &d.BarCloseMS, &d.Verdict, &d.BaselineDecision, &d.CandidateDecision, &detail)
	if errors.Is(err, sql.ErrNoRows) {
		return d, ErrNotFound
	}
	d.Detail = json.RawMessage(detail)
	return d, err
}
func (s *Store) ListObservations(ctx context.Context, variantRef string, limit int) ([]map[string]any, error) {
	if limit <= 0 {
		limit = 50
	}
	q := "SELECT id,variant_id,symbol,timeframe,bar_close_ms,decision,signal,price_raw,price_canonical FROM observations"
	args := []any{}
	if variantRef != "" {
		q += " WHERE variant_id=?"
		args = append(args, variantRef)
	}
	q += " ORDER BY received_at_ms DESC LIMIT ?"
	args = append(args, limit)
	rows, e := s.db.QueryContext(ctx, q, args...)
	if e != nil {
		return nil, e
	}
	defer rows.Close()
	var result []map[string]any
	for rows.Next() {
		var id, v, sym, tf, d, sg, raw, canon string
		var close int64
		if e = rows.Scan(&id, &v, &sym, &tf, &close, &d, &sg, &raw, &canon); e != nil {
			return nil, e
		}
		result = append(result, map[string]any{"id": id, "variant_id": v, "symbol": sym, "timeframe": tf, "bar_close_ms": close, "decision": d, "signal": sg, "price_raw": raw, "price_canonical": canon})
	}
	return result, rows.Err()
}
