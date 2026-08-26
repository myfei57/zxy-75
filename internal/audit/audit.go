package audit

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"glassmelt/internal/store"
)

var ErrEmptyKind = errors.New("audit: kind must not be empty")

type Record struct {
	ID     string `json:"id"`
	Kind   string `json:"kind"`
	Detail string `json:"detail"`
	At     string `json:"at"`
}

type Audit struct {
	st *store.Store
}

func New(st *store.Store) *Audit {
	return &Audit{st: st}
}

func (a *Audit) Record(kind, detail string) (string, error) {
	if kind == "" {
		return "", ErrEmptyKind
	}
	record := Record{
		ID:     uuid.NewString(),
		Kind:   kind,
		Detail: detail,
		At:     time.Now().Format(time.RFC3339),
	}
	raw, err := store.EncodeJSON(record)
	if err != nil {
		return "", err
	}
	if err := a.st.Put("audit/"+record.ID, raw); err != nil {
		return "", err
	}
	return record.ID, nil
}
