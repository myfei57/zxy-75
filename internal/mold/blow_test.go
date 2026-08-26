package mold

import (
	"testing"

	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

func newTestMold(t *testing.T) *Mold {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	return New(st, event.New(), nil)
}

func TestBlowRejectedWhenMoldNotClosed(t *testing.T) {
	m := newTestMold(t)
	if err := m.Blow(nil); err != ErrMoldNotClosed {
		t.Fatalf("blow before close = %v, want ErrMoldNotClosed", err)
	}
	if got := m.BlowCount(); got != 0 {
		t.Fatalf("blow_count = %d, want 0 after rejected blow", got)
	}
}

func TestRetryBlowRejectedWhenMoldNotClosed(t *testing.T) {
	m := newTestMold(t)
	if err := m.RetryBlow(nil); err != ErrMoldNotClosed {
		t.Fatalf("retry blow before close = %v, want ErrMoldNotClosed", err)
	}
}

func TestBlowAllowedWhenMoldClosed(t *testing.T) {
	m := newTestMold(t)
	if err := m.CloseMold(); err != nil {
		t.Fatal(err)
	}
	if err := m.Blow(nil); err != nil {
		t.Fatalf("blow after close = %v, want nil", err)
	}
	if got := m.BlowCount(); got != 1 {
		t.Fatalf("blow_count = %d, want 1", got)
	}
}

func TestBlowRejectedAfterMoldReopened(t *testing.T) {
	m := newTestMold(t)
	if err := m.CloseMold(); err != nil {
		t.Fatal(err)
	}
	if err := m.Blow(nil); err != nil {
		t.Fatalf("blow after close = %v, want nil", err)
	}
	if err := m.OpenMold(); err != nil {
		t.Fatal(err)
	}
	if err := m.Blow(nil); err != ErrMoldNotClosed {
		t.Fatalf("blow after reopen = %v, want ErrMoldNotClosed", err)
	}
}
