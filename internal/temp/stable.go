package temp

import (
	"errors"
	"strconv"
)

var ErrTargetInvalid = errors.New("temp: target temperature is invalid")

func (t *Temp) Stabilize(target int) error {
	if target < 100 || target > 2000 {
		return ErrTargetInvalid
	}
	seq := t.st.NextSeq("temp/stable")
	if err := t.st.Put("temp/target", strconv.Itoa(target)); err != nil {
		return err
	}
	if err := t.st.Put("temp/stable", "on"); err != nil {
		return err
	}
	return t.st.Put("temp/stable-seq", strconv.FormatUint(seq, 10))
}

func (t *Temp) Stable() bool {
	raw, ok := t.st.Get("temp/stable")
	if !ok || raw != "on" {
		return false
	}
	return t.Target() > 0
}

func (t *Temp) Target() int {
	raw, ok := t.st.Get("temp/target")
	if !ok {
		return 0
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return value
}
