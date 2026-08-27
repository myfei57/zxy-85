package event

import "sync"

const (
	TopicTempCurveDurable = "temp.curve.durable"
	TopicAlarmRaised      = "temp.alarm.raised"
	TopicAlarmCleared     = "temp.alarm.cleared"
	TopicZoneMapChanged   = "temp.zone.map.changed"
	TopicSectionExtended  = "kiln.section.extended"
	TopicGainChanged      = "roller.gain.changed"
	TopicBurnerIgnited    = "burner.ignited"
	TopicDryerDone        = "dryer.done"
	TopicGlazeStarted     = "glaze.started"
	TopicFeedMoved        = "conv.feed.moved"
)

type Bus struct {
	mu       sync.Mutex
	handlers map[string][]func(string, any)
}

func New() *Bus {
	return &Bus{handlers: make(map[string][]func(string, any))}
}

func (b *Bus) Subscribe(topic string, fn func(string, any)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.handlers[topic] = append(b.handlers[topic], fn)
}

func (b *Bus) Publish(topic string, payload any) {
	b.mu.Lock()
	handlers := make([]func(string, any), 0, 4)
	for _, fn := range b.handlers[topic] {
		handlers = append(handlers, fn)
	}
	b.mu.Unlock()
	for _, fn := range handlers {
		fn(topic, payload)
	}
}
