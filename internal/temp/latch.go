package temp

import (
	"strconv"

	"glassmelt/internal/store"
)

type Latch struct {
	st   *store.Store
	name string
}

func NewLatch(st *store.Store, name string) *Latch {
	return &Latch{st: st, name: name}
}

func (l *Latch) Hold() error {
	seq := l.st.NextSeq("temp/latch/" + l.name)
	if err := l.st.Put("temp/latch/"+l.name, "hold"); err != nil {
		return err
	}
	return l.st.Put("temp/latch/"+l.name+"/seq", strconv.FormatUint(seq, 10))
}

func (l *Latch) Release() error {
	seq := l.st.NextSeq("temp/latch/" + l.name)
	if err := l.st.Put("temp/latch/"+l.name, "release"); err != nil {
		return err
	}
	if err := l.st.Put("temp/latch/"+l.name+"/seq", strconv.FormatUint(seq, 10)); err != nil {
		return err
	}
	return l.st.Put("lehr/"+l.name+"-go", "on")
}

func (l *Latch) IsReleased() bool {
	raw, ok := l.st.Get("temp/latch/" + l.name)
	return ok && raw == "release"
}

func (l *Latch) State() string {
	raw, ok := l.st.Get("temp/latch/" + l.name)
	if !ok {
		return "free"
	}
	return raw
}

func (l *Latch) Seq() uint64 {
	return l.st.Seq("temp/latch/" + l.name)
}

func (t *Temp) ReleaseLatches() error {
	// Both the belt and heater latches are held when an alarm is raised, so
	// both must be released when the alarm is cleared. Releasing only the
	// heater latch left the belt latch held, which forced SetSpeed to keep
	// the belt at its slow speed even after the alarm was reset.
	if err := t.BeltLatch.Release(); err != nil {
		return err
	}
	return t.HeaterLatch.Release()
}
