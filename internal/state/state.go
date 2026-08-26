package state

import (
	"glassmelt/internal/batch"
	"glassmelt/internal/burner"
	"glassmelt/internal/feeder"
	"glassmelt/internal/forehearth"
	"glassmelt/internal/furnace"
	"glassmelt/internal/lehr"
	"glassmelt/internal/mold"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

type Overview struct {
	Furnace    furnace.Status     `json:"furnace"`
	Batch      batch.Status       `json:"batch"`
	Burner     burner.Status      `json:"burner"`
	Temp       temp.Status        `json:"temp"`
	Forehearth forehearth.Status  `json:"forehearth"`
	Feeder     feeder.Status      `json:"feeder"`
	Mold       mold.Status        `json:"mold"`
	Lehr       lehr.Status        `json:"lehr"`
	KeyCount   int                `json:"key_count"`
	Alarms     int                `json:"alarms"`
}

func Collect(st *store.Store, furn *furnace.Furnace, b *batch.Batch, burn *burner.Burner, t *temp.Temp, fore *forehearth.Forehearth, feed *feeder.Feeder, m *mold.Mold, l *lehr.Lehr) (Overview, error) {
	overview := Overview{
		Furnace:    furn.Status(),
		Batch:      b.Status(),
		Burner:     burn.Status(),
		Temp:       t.Status(),
		Forehearth: fore.Status(),
		Feeder:     feed.Status(),
		Mold:       m.Status(),
		Lehr:       l.Status(),
		KeyCount:   st.Size(),
	}
	overview.Alarms = overview.AlarmCount()
	return overview, nil
}

func (o Overview) Render() map[string]any {
	return map[string]any{
		"furnace":    o.Furnace,
		"batch":      o.Batch,
		"burner":     o.Burner,
		"temp":       o.Temp,
		"forehearth": o.Forehearth,
		"feeder":     o.Feeder,
		"mold":       o.Mold,
		"lehr":       o.Lehr,
		"key_count":  o.KeyCount,
		"alarms":     o.Alarms,
	}
}

func (o Overview) AlarmCount() int {
	if o.Temp.Alarm != "" {
		return 1
	}
	return 0
}
