package console

import (
	"net/http"
)

func (s *Server) confirmLevel(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Confirmed bool `json:"confirmed"`
		LevelMM   int  `json:"level_mm"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	var err error
	if body.Confirmed {
		err = s.furnace.Probe.Confirm(body.LevelMM)
	} else {
		err = s.furnace.Probe.Clear()
	}
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"confirmed": body.Confirmed})
}

func (s *Server) startDraft(w http.ResponseWriter, req *http.Request) {
	if err := s.furnace.Draft.Start(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"draft_on": true})
}

func (s *Server) rebuild(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Zones []string `json:"zones"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.furnace.Rebuild(body.Zones); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"zones": s.furnace.Zones()})
}

func (s *Server) batchStart(w http.ResponseWriter, req *http.Request) {
	if err := s.batch.Charger.Start(s.furnace.Probe); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"charging": true})
}

func (s *Server) batchResume(w http.ResponseWriter, req *http.Request) {
	if err := s.batch.Charger.Resume(s.furnace.Probe); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"resumed": true})
}

func (s *Server) batchStop(w http.ResponseWriter, req *http.Request) {
	if err := s.batch.Charger.Stop(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"charging": false})
}

func (s *Server) recalibrate(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Offset float64 `json:"offset"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.batch.Scale.Recalibrate(body.Offset); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]float64{"offset": s.batch.Scale.Offset()})
}

func (s *Server) mixRecipe(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Recipe map[string]float64 `json:"recipe"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.furnace.Mixer.SaveRecipe(body.Recipe); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	weights, err := s.furnace.Mixer.Mix(body.Recipe)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, weights)
}

func (s *Server) openAir(w http.ResponseWriter, req *http.Request) {
	if err := s.burner.OpenAir(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"air_on": s.burner.AirOn()})
}

func (s *Server) ignite(w http.ResponseWriter, req *http.Request) {
	if err := s.burner.Ignite(s.furnace.Gas); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ignited": true})
}

func (s *Server) reignite(w http.ResponseWriter, req *http.Request) {
	if err := s.burner.ReIgnite(s.furnace.Gas); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"ignited": true})
}

func (s *Server) refreshZones(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Zones []string `json:"zones"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.burner.RefreshMap(body.Zones); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string][]string{"zones": s.burner.ZoneMap()})
}

func (s *Server) trip(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Zone string `json:"zone"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.temp.Tripper.Trip(body.Zone); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"tripped": s.burner.Tripped()})
}

func (s *Server) shutdown(w http.ResponseWriter, req *http.Request) {
	if err := s.burner.Shutdown(s.furnace.Gas, s.furnace.Draft); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"state": s.burner.ShutdownState()})
}

func (s *Server) stabilize(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Target int `json:"target"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.fore.Stabilize(body.Target); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"stable": s.fore.Status().Stable})
}

func (s *Server) openGate(w http.ResponseWriter, req *http.Request) {
	if err := s.fore.OpenGate(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"gate": s.fore.Gate()})
}

func (s *Server) reheatGate(w http.ResponseWriter, req *http.Request) {
	if err := s.fore.ReheatOpen(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"gate": s.fore.Gate()})
}

func (s *Server) closeGate(w http.ResponseWriter, req *http.Request) {
	if err := s.fore.CloseGate(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"gate": s.fore.Gate()})
}

func (s *Server) formGob(w http.ResponseWriter, req *http.Request) {
	if err := s.feeder.FormGob(); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"gob_formed": true})
}

func (s *Server) cut(w http.ResponseWriter, req *http.Request) {
	if err := s.feeder.Cut(s.mold); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"cut_count": s.feeder.CutCount()})
}

func (s *Server) recoveryCut(w http.ResponseWriter, req *http.Request) {
	if err := s.feeder.RecoveryCut(s.mold); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"recovered": true})
}

func (s *Server) confirmCycle(w http.ResponseWriter, req *http.Request) {
	if !s.mold.Closed() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "mold is not closed"})
		return
	}
	if err := s.feeder.ConfirmCycle(s.mold.ClosedSeq()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"cycle": s.feeder.CycleState()})
}

func (s *Server) clearCycle(w http.ResponseWriter, req *http.Request) {
	if err := s.feeder.ClearCycle(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"cycle": s.feeder.CycleState()})
}

func (s *Server) closeMold(w http.ResponseWriter, req *http.Request) {
	if err := s.mold.CloseMold(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": s.mold.Closed()})
}

func (s *Server) openMold(w http.ResponseWriter, req *http.Request) {
	if err := s.mold.OpenMold(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"closed": s.mold.Closed()})
}

func (s *Server) confirmFill(w http.ResponseWriter, req *http.Request) {
	if !s.feeder.GobFormed() {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "gob is not formed"})
		return
	}
	if err := s.mold.ConfirmFill(s.feeder.GobSeq()); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"fill_confirmed": s.mold.FillConfirmed()})
}

func (s *Server) blow(w http.ResponseWriter, req *http.Request) {
	if err := s.mold.Blow(s.feeder); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"blow_count": s.mold.BlowCount()})
}

func (s *Server) retryBlow(w http.ResponseWriter, req *http.Request) {
	if err := s.mold.RetryBlow(s.feeder); err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"retried": true})
}

func (s *Server) setBelt(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Speed int `json:"speed"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	speed, err := s.lehr.Belt.SetSpeed(body.Speed)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"speed": speed})
}

func (s *Server) setHeater(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Power int `json:"power"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	power, err := s.lehr.Heater.SetPower(body.Power)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"power": power})
}

func (s *Server) annealHeater(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Elapsed int `json:"elapsed"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	power := s.lehr.Heater.AnnealPower(body.Elapsed)
	actual, err := s.lehr.Heater.SetPower(power)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]int{"power": actual})
}

func (s *Server) raiseAlarm(w http.ResponseWriter, req *http.Request) {
	var body struct {
		Kind string `json:"kind"`
	}
	if !decodeJSON(w, req, &body) {
		return
	}
	if err := s.temp.RaiseAlarm(body.Kind); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"alarm": s.temp.Status().Alarm})
}

func (s *Server) clearAlarm(w http.ResponseWriter, req *http.Request) {
	if err := s.temp.ClearAlarm(); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"cleared": true})
}
