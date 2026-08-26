package ns

import (
	"errors"
	"strings"

	"github.com/google/uuid"

	"glassmelt/internal/store"
)

var ErrUnknownKind = errors.New("ns: unknown device kind")

type Namespace struct {
	st   *store.Store
	kind string
}

func New(st *store.Store) *Namespace {
	return &Namespace{st: st, kind: "glf"}
}

func (n *Namespace) Register(kind string) (string, error) {
	if kind == "" {
		return "", ErrUnknownKind
	}
	id := "GLF-" + strings.ToUpper(kind[:1]) + "-" + strings.ToUpper(uuid.NewString()[:8])
	if err := n.st.Put("ns/"+kind+"/"+id, id); err != nil {
		return "", err
	}
	return id, nil
}

func (n *Namespace) Prefix() string {
	return n.kind
}
