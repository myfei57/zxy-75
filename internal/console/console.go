package console

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"glassmelt/internal/audit"
	"glassmelt/internal/batch"
	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
	"glassmelt/internal/forehearth"
	"glassmelt/internal/furnace"
	"glassmelt/internal/lehr"
	"glassmelt/internal/mold"
	"glassmelt/internal/ns"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

var ErrWebRoot = errors.New("console: web root is not readable")

type Server struct {
	store   *store.Store
	bus     *event.Bus
	ns      *ns.Namespace
	audit   *audit.Audit
	furnace *furnace.Furnace
	batch   *batch.Batch
	burner  *burner.Burner
	temp    *temp.Temp
	fore    *forehearth.Forehearth
	feeder  *feeder.Feeder
	mold    *mold.Mold
	lehr    *lehr.Lehr
	curve   *curve.Curve
	webRoot string
	started string
}

func New(st *store.Store, bus *event.Bus, namespace *ns.Namespace, auditor *audit.Audit, furn *furnace.Furnace, b *batch.Batch, burn *burner.Burner, t *temp.Temp, fore *forehearth.Forehearth, feed *feeder.Feeder, m *mold.Mold, l *lehr.Lehr, c *curve.Curve, webRoot string) (*Server, error) {
	if webRoot == "" {
		return nil, ErrWebRoot
	}
	server := &Server{
		store:   st,
		bus:     bus,
		ns:      namespace,
		audit:   auditor,
		furnace: furn,
		batch:   b,
		burner:  burn,
		temp:    t,
		fore:    fore,
		feeder:  feed,
		mold:    m,
		lehr:    l,
		curve:   c,
		webRoot: webRoot,
		started: time.Now().Format(time.RFC3339),
	}
	server.wire()
	return server, nil
}

func (s *Server) wire() {
	s.bus.Subscribe(event.TopicCharger, func(topic, payload string) { s.audit.Record("charger", payload) })
	s.bus.Subscribe(event.TopicIgnite, func(topic, payload string) { s.audit.Record("ignite", payload) })
	s.bus.Subscribe(event.TopicGate, func(topic, payload string) { s.audit.Record("gate", payload) })
	s.bus.Subscribe(event.TopicCut, func(topic, payload string) { s.audit.Record("cut", payload) })
	s.bus.Subscribe(event.TopicBlow, func(topic, payload string) { s.audit.Record("blow", payload) })
	s.bus.Subscribe(event.TopicTrip, func(topic, payload string) { s.audit.Record("trip", payload) })
	s.bus.Subscribe(event.TopicRecalibrate, func(topic, payload string) { s.audit.Record("recalibrate", payload) })
	s.bus.Subscribe(event.TopicDraftStop, func(topic, payload string) { s.audit.Record("draft", payload) })
	s.bus.Subscribe(event.TopicAlarm, func(topic, payload string) { s.audit.Record("alarm", payload) })
	s.bus.Subscribe(event.TopicAlarmClear, func(topic, payload string) { s.audit.Record("alarm-clear", payload) })
	s.bus.Subscribe(event.TopicBelt, func(topic, payload string) { s.audit.Record("belt", payload) })
	s.bus.Subscribe(event.TopicHeater, func(topic, payload string) { s.audit.Record("heater", payload) })
	s.bus.Subscribe(event.TopicRebuild, func(topic, payload string) {
		s.audit.Record("rebuild", payload)
		s.burner.RefreshMap(splitZones(payload))
	})
}

func splitZones(payload string) []string {
	parts := strings.Split(payload, ",")
	zones := []string{}
	for _, part := range parts {
		if part != "" {
			zones = append(zones, part)
		}
	}
	return zones
}

func (s *Server) NamespaceLabel() string {
	return "glassmelt"
}

func (s *Server) StartedAt() string {
	return s.started
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, req *http.Request) {
		http.Redirect(w, req, "/overview.html", http.StatusFound)
	})
	r.Get("/overview.html", s.servePage("overview.html"))
	r.Get("/operations.html", s.servePage("operations.html"))
	r.Get("/records.html", s.servePage("records.html"))
	r.Get("/api/health", s.health)
	r.Get("/api/meta", s.meta)
	r.Get("/api/state", s.overview)
	r.Get("/api/audit/{kind}", s.auditByKind)
	r.Get("/api/audit", s.auditSummary)
	r.Post("/api/devices/register", s.registerDevice)
	r.Get("/api/devices/{kind}", s.listDevices)
	r.Post("/api/devices/delete", s.deleteDevice)
	r.Get("/api/store/export", s.exportStore)
	r.Post("/api/store/import", s.importStore)
	r.Post("/api/furnace/level", s.confirmLevel)
	r.Post("/api/draft/start", s.startDraft)
	r.Post("/api/furnace/rebuild", s.rebuild)
	r.Post("/api/batch/start", s.batchStart)
	r.Post("/api/batch/resume", s.batchResume)
	r.Post("/api/batch/stop", s.batchStop)
	r.Post("/api/batch/recalibrate", s.recalibrate)
	r.Post("/api/batch/mix", s.mixRecipe)
	r.Post("/api/burner/air", s.openAir)
	r.Post("/api/burner/ignite", s.ignite)
	r.Post("/api/burner/reignite", s.reignite)
	r.Post("/api/burner/zone", s.refreshZones)
	r.Post("/api/temp/trip", s.trip)
	r.Post("/api/shutdown", s.shutdown)
	r.Post("/api/forehearth/stabilize", s.stabilize)
	r.Post("/api/forehearth/gate", s.openGate)
	r.Post("/api/forehearth/reheat", s.reheatGate)
	r.Post("/api/forehearth/close", s.closeGate)
	r.Post("/api/feeder/gob", s.formGob)
	r.Post("/api/feeder/cut", s.cut)
	r.Post("/api/feeder/recovery", s.recoveryCut)
	r.Post("/api/feeder/cycle", s.confirmCycle)
	r.Post("/api/feeder/cycle/clear", s.clearCycle)
	r.Post("/api/mold/close", s.closeMold)
	r.Post("/api/mold/open", s.openMold)
	r.Post("/api/mold/fill", s.confirmFill)
	r.Post("/api/mold/blow", s.blow)
	r.Post("/api/mold/retry", s.retryBlow)
	r.Post("/api/lehr/belt", s.setBelt)
	r.Post("/api/lehr/heater", s.setHeater)
	r.Post("/api/lehr/anneal", s.annealHeater)
	r.Post("/api/temp/alarm", s.raiseAlarm)
	r.Post("/api/temp/clear", s.clearAlarm)
	return r
}
