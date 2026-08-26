package temp

import (
	"errors"
	"strconv"

	"glassmelt/internal/event"
)

var ErrEmptyAlarmKind = errors.New("temp: alarm kind must not be empty")

func (t *Temp) RaiseAlarm(kind string) error {
	if kind == "" {
		return ErrEmptyAlarmKind
	}
	seq := t.st.NextSeq("temp/alarm")
	if err := t.st.Put("temp/alarm", kind); err != nil {
		return err
	}
	if err := t.st.Put("temp/alarm-seq", strconv.FormatUint(seq, 10)); err != nil {
		return err
	}
	if err := t.BeltLatch.Hold(); err != nil {
		return err
	}
	if err := t.HeaterLatch.Hold(); err != nil {
		return err
	}
	t.bus.Publish(event.TopicAlarm, kind)
	return nil
}

func (t *Temp) ClearAlarm() error {
	if err := t.ReleaseLatches(); err != nil {
		return err
	}
	seq := t.st.NextSeq("temp/alarm")
	if err := t.st.Put("temp/alarm", "cleared"); err != nil {
		return err
	}
	if err := t.st.Put("temp/alarm-seq", strconv.FormatUint(seq, 10)); err != nil {
		return err
	}
	t.bus.Publish(event.TopicAlarmClear, "cleared")
	return nil
}

func (t *Temp) Alarm() (string, uint64, bool) {
	raw, ok := t.st.Get("temp/alarm")
	if !ok || raw == "cleared" {
		return "", t.st.Seq("temp/alarm"), false
	}
	return raw, t.st.Seq("temp/alarm"), true
}

func (t *Temp) AlarmSeq() uint64 {
	return t.st.Seq("temp/alarm")
}
