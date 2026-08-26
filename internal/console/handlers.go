package console

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"glassmelt/internal/state"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}

func decodeJSON(w http.ResponseWriter, req *http.Request, dst any) bool {
	if err := json.NewDecoder(req.Body).Decode(dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return false
	}
	return true
}

func (s *Server) health(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   s.StartedAt(),
	})
}

func (s *Server) meta(w http.ResponseWriter, req *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"name":          s.NamespaceLabel(),
		"started_at":    s.StartedAt(),
		"namespace":     s.ns.Prefix(),
		"devices":       s.ns.Count("cavity") + s.ns.Count("burner-zone"),
		"audit_records": len(s.store.Keys()) - s.ns.Count("cavity") - s.ns.Count("burner-zone"),
		"curve_name":    s.curve.Name,
		"curve_duration": s.curve.Duration(),
		"web_pages": []string{
			s.PagePath("overview.html"),
			s.PagePath("operations.html"),
			s.PagePath("records.html"),
		},
		"subscribers": map[string]int{
			"alarm":  s.bus.HandlerCount("temp/alarm"),
			"clear":  s.bus.HandlerCount("temp/clear"),
			"rebuild": s.bus.HandlerCount("furnace/rebuild"),
		},
	})
}

func (s *Server) overview(w http.ResponseWriter, req *http.Request) {
	view, err := state.Collect(s.store, s.furnace, s.batch, s.burner, s.temp, s.fore, s.feeder, s.mold, s.lehr)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, view.Render())
}

func (s *Server) auditByKind(w http.ResponseWriter, req *http.Request) {
	kind := chi.URLParam(req, "kind")
	records, err := s.audit.Query(kind)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (s *Server) auditSummary(w http.ResponseWriter, req *http.Request) {
	summary, err := s.audit.Summary()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, summary)
}

func (s *Server) registerDevice(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Kind string `json:"kind"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	id, err := s.ns.Register(body.Kind)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id})
}

func (s *Server) listDevices(w http.ResponseWriter, req *http.Request) {
	kind := chi.URLParam(req, "kind")
	writeJSON(w, http.StatusOK, s.ns.List(kind))
}

func (s *Server) deleteDevice(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Kind string `json:"kind"`
		ID   string `json:"id"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if !s.ns.Lookup(body.Kind, body.ID) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "device not found"})
		return
	}
	if err := s.ns.Delete(body.Kind, body.ID); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *Server) exportStore(w http.ResponseWriter, req *http.Request) {
	raw, err := s.store.Export()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Write([]byte(raw))
}

func (s *Server) importStore(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Snapshot string `json:"snapshot"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.store.Import(body.Snapshot); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"imported": true})
}
