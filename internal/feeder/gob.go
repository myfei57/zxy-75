package feeder

import (
	"errors"
	"strconv"
)

var (
	ErrGateClosed   = errors.New("feeder: forehearth gate is closed")
	ErrGobNotFormed = errors.New("feeder: gob is not fully formed")
)

func (f *Feeder) FormGob() error {
	if !f.fore.IsOpen() {
		return ErrGateClosed
	}
	seq := f.st.NextSeq("feeder/gob")
	if err := f.st.Put("feeder/gob", "formed"); err != nil {
		return err
	}
	return f.st.Put("feeder/gob-seq", strconv.FormatUint(seq, 10))
}

func (f *Feeder) GobFormed() bool {
	raw, ok := f.st.Get("feeder/gob")
	return ok && raw == "formed"
}

func (f *Feeder) GobSeq() uint64 {
	return f.st.Seq("feeder/gob")
}
