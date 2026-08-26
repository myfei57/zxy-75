package store

import "testing"

func TestPutGetDelete(t *testing.T) {
	st, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put("a", "1"); err != nil {
		t.Fatal(err)
	}
	if value, ok := st.Get("a"); !ok || value != "1" {
		t.Fatalf("unexpected value %q", value)
	}
	if err := st.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, ok := st.Get("a"); ok {
		t.Fatal("key should be gone")
	}
}

func TestSnapshotRestore(t *testing.T) {
	st, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if err := st.Put("x", "1"); err != nil {
		t.Fatal(err)
	}
	if err := st.Put("y", "2"); err != nil {
		t.Fatal(err)
	}
	snapshot := st.Snapshot()
	if err := st.Delete("x"); err != nil {
		t.Fatal(err)
	}
	if err := st.Restore(snapshot); err != nil {
		t.Fatal(err)
	}
	if value, ok := st.Get("x"); !ok || value != "1" {
		t.Fatalf("restore failed: %q", value)
	}
}

func TestNextSeq(t *testing.T) {
	st, err := New("")
	if err != nil {
		t.Fatal(err)
	}
	if got := st.NextSeq("demo"); got != 1 {
		t.Fatalf("first seq = %d", got)
	}
	if got := st.NextSeq("demo"); got != 2 {
		t.Fatalf("second seq = %d", got)
	}
	if got := st.Seq("demo"); got != 2 {
		t.Fatalf("read seq = %d", got)
	}
}
