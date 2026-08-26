package forehearth

import (
	"strconv"
)

func (f *Forehearth) Stabilize(target int) error {
	if err := f.temp.Stabilize(target); err != nil {
		return err
	}
	seq := f.st.NextSeq("forehearth/target")
	if err := f.st.Put("forehearth/target", strconv.Itoa(target)); err != nil {
		return err
	}
	return f.st.Put("forehearth/target-seq", strconv.FormatUint(seq, 10))
}

func (f *Forehearth) Target() int {
	raw, ok := f.st.Get("forehearth/target")
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}

func (f *Forehearth) StableGate() bool {
	if !f.temp.Stable() {
		return false
	}
	targetSeq := f.st.Seq("forehearth/target")
	stableSeq := f.st.Seq("temp/stable")
	if targetSeq == 0 || stableSeq < targetSeq {
		return false
	}
	raw, ok := f.st.Get("forehearth/target")
	return ok && raw != ""
}
