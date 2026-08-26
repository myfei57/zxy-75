package batch

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

var ErrInvalidOffset = errors.New("batch: calibration offset out of range")

type calibrationRecord struct {
	Offset float64 `json:"offset"`
	Seq    uint64  `json:"seq"`
	At     string  `json:"at"`
}

type Scale struct {
	st  *store.Store
	bus *event.Bus
}

func NewScale(st *store.Store, bus *event.Bus) *Scale {
	return &Scale{st: st, bus: bus}
}

func (s *Scale) Recalibrate(offset float64) error {
	if offset < -50 || offset > 50 {
		return ErrInvalidOffset
	}
	seq := s.st.NextSeq("batch/baseline")
	record := calibrationRecord{
		Offset: offset,
		Seq:    seq,
		At:     time.Now().Format(time.RFC3339),
	}
	raw, err := store.EncodeJSON(record)
	if err != nil {
		return err
	}
	if err := s.st.Put("batch/baseline", raw); err != nil {
		return err
	}
	if err := s.st.Put("batch/baseline-seq", strconv.FormatUint(seq, 10)); err != nil {
		return err
	}
	s.bus.Publish(event.TopicRecalibrate, fmt.Sprintf("%.2f", offset))
	return nil
}

func (s *Scale) Current() (float64, uint64, bool) {
	raw, ok := s.st.Get("batch/baseline")
	if !ok {
		return 0, 0, false
	}
	var record calibrationRecord
	if err := store.DecodeJSON(raw, &record); err != nil {
		return 0, 0, false
	}
	return record.Offset, record.Seq, true
}

func (s *Scale) Offset() float64 {
	offset, _, _ := s.Current()
	return offset
}

func (s *Scale) Seq() uint64 {
	return s.st.Seq("batch/baseline")
}
