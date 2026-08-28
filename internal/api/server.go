package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/tigusigalpa/pinecanary/internal/auth"
	"github.com/tigusigalpa/pinecanary/internal/contract"
	"github.com/tigusigalpa/pinecanary/internal/manifest"
	"github.com/tigusigalpa/pinecanary/internal/store"
)

type Server struct {
	Store        *store.Store
	MaxBodyBytes int64
	Limits       contract.Limits
}

func (s Server) Handler() http.Handler { return http.HandlerFunc(s.ingest) }
func (s Server) ingest(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		writeErr(w, http.StatusMethodNotAllowed, "method_not_allowed", "POST required")
		return
	}
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
	if len(parts) != 4 || parts[0] != "v1" || parts[1] != "ingest" || parts[2] == "" || parts[3] == "" {
		writeErr(w, 404, "not_found", "not found")
		return
	}
	v, err := s.Store.Variant(r.Context(), parts[2])
	if err != nil || !auth.Matches(parts[3], v.TokenHash) {
		writeErr(w, 401, "unauthorized", "invalid credentials")
		return
	}
	limit := s.MaxBodyBytes
	if limit == 0 {
		limit = 65536
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeErr(w, 413, "body_too_large", "request body exceeds limit")
			return
		}
		writeErr(w, 400, "invalid_body", "unable to read request")
		return
	}
	o, err := contract.Decode(body, s.Limits)
	if err != nil {
		if strings.HasPrefix(err.Error(), "invalid JSON:") || err.Error() == "trailing JSON" {
			writeErr(w, 400, "invalid_json", err.Error())
		} else {
			writeErr(w, 422, "invalid_observation", err.Error())
		}
		return
	}
	if o.StrategyVersion != v.StrategyVersion || o.ScriptRevision != v.ScriptRevision {
		s.Store.Audit(r.Context(), "manifest_drift", v.ID, map[string]string{"reason": "version_or_revision"})
		writeErr(w, 422, "manifest_drift", "observation does not match variant manifest")
		return
	}
	hash, err := manifest.ConfigHash(o.Config)
	if err != nil || hash != v.ConfigHash {
		s.Store.Audit(r.Context(), "manifest_drift", v.ID, map[string]string{"reason": "config"})
		writeErr(w, 422, "manifest_drift", "observation config does not match variant manifest")
		return
	}
	id, duplicate, err := s.Store.InsertObservation(r.Context(), v, o, body)
	if errors.Is(err, store.ErrDuplicateConflict) {
		writeErr(w, 409, "conflicting_duplicate", "observation key already has different payload")
		return
	}
	if err != nil {
		writeErr(w, 503, "storage_unavailable", "observation could not be committed")
		return
	}
	writeJSON(w, 202, map[string]any{"id": id, "duplicate": duplicate})
}
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeErr(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]string{"code": code, "message": message})
}
