package event

import "sync"

const (
	TopicCharger     = "batch/charger"
	TopicIgnite      = "burner/ignite"
	TopicGate        = "forehearth/gate"
	TopicCut         = "feeder/cut"
	TopicBlow        = "mold/blow"
	TopicAlarm       = "temp/alarm"
	TopicAlarmClear  = "temp/clear"
	TopicTrip        = "temp/trip"
	TopicRebuild     = "furnace/rebuild"
	TopicRecalibrate = "batch/recalibrate"
	TopicDraftStop   = "draft/stop"
	TopicBelt        = "lehr/belt"
	TopicHeater      = "lehr/heater"
)

type Handler func(topic, payload string)

type Bus struct {
	mu       sync.RWMutex
	handlers map[string][]Handler
}

func New() *Bus {
	return &Bus{handlers: map[string][]Handler{}}
}

func (b *Bus) Subscribe(topic string, handler Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], handler)
}

func (b *Bus) Publish(topic, payload string) {
	b.mu.RLock()
	handlers := make([]Handler, 0, len(b.handlers[topic]))
	for _, handler := range b.handlers[topic] {
		handlers = append(handlers, handler)
	}
	b.mu.RUnlock()
	for _, handler := range handlers {
		handler(topic, payload)
	}
}

func (b *Bus) HandlerCount(topic string) int {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return len(b.handlers[topic])
}
