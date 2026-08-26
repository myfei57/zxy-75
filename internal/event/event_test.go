package event

import "testing"

func TestPublishDeliversToSubscribers(t *testing.T) {
	bus := New()
	received := []string{}
	bus.Subscribe(TopicAlarm, func(topic, payload string) {
		received = append(received, payload)
	})
	bus.Publish(TopicAlarm, "overheat")
	if len(received) != 1 || received[0] != "overheat" {
		t.Fatalf("received %v", received)
	}
	if bus.HandlerCount(TopicAlarm) != 1 {
		t.Fatalf("handler count = %d", bus.HandlerCount(TopicAlarm))
	}
}

func TestPublishWithoutSubscribers(t *testing.T) {
	bus := New()
	bus.Publish(TopicAlarmClear, "cleared")
	if bus.HandlerCount(TopicAlarmClear) != 0 {
		t.Fatal("unexpected handler")
	}
}
