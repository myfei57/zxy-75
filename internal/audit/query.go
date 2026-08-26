package audit

import (
	"sort"

	"glassmelt/internal/store"
)

func (a *Audit) Query(kind string) ([]Record, error) {
	records := []Record{}
	for _, key := range a.st.Keys() {
		if len(key) <= len("audit/") || key[:len("audit/")] != "audit/" {
			continue
		}
		raw, ok := a.st.Get(key)
		if !ok {
			continue
		}
		var record Record
		if err := store.DecodeJSON(raw, &record); err != nil {
			return nil, err
		}
		if kind != "" && record.Kind != kind {
			continue
		}
		records = append(records, record)
	}
	sort.Slice(records, func(i, j int) bool {
		return records[i].At > records[j].At
	})
	return records, nil
}

func (a *Audit) Summary() (map[string]int, error) {
	summary := map[string]int{}
	records, err := a.Query("")
	if err != nil {
		return nil, err
	}
	for _, record := range records {
		summary[record.Kind]++
	}
	return summary, nil
}
