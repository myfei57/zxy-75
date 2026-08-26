package burner

import (
	"strconv"
)

func (b *Burner) OpenAir() error {
	seq := b.st.NextSeq("burner/air")
	if err := b.st.Put("burner/air", "on"); err != nil {
		return err
	}
	return b.st.Put("burner/air-seq", strconv.FormatUint(seq, 10))
}

func (b *Burner) CloseAir() error {
	seq := b.st.NextSeq("burner/air")
	if err := b.st.Put("burner/air", "off"); err != nil {
		return err
	}
	if err := b.st.Put("burner/air-seq", strconv.FormatUint(seq, 10)); err != nil {
		return err
	}
	return b.st.Put("burner/air-off-order", strconv.FormatUint(b.st.NextSeq("shutdown-order"), 10))
}

func (b *Burner) AirOn() bool {
	raw, ok := b.st.Get("burner/air")
	return ok && raw == "on"
}

func (b *Burner) AirEstablished() bool {
	return b.AirOn() && b.st.Seq("burner/air") > 0
}

func (b *Burner) GasGate() bool {
	return b.AirEstablished()
}

func (b *Burner) AirOffOrder() uint64 {
	raw, ok := b.st.Get("burner/air-off-order")
	if !ok {
		return 0
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0
	}
	return value
}
