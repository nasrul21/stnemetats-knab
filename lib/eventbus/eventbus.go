package eventbus

import "sync"

type EventBus struct {
	mu          sync.Mutex
	subscribers map[string][]chan interface{}
}

func NewEventBus() *EventBus {
	return &EventBus{
		subscribers: make(map[string][]chan interface{}),
	}
}

func (e *EventBus) Subscribe(topic string) chan interface{} {
	e.mu.Lock()
	defer e.mu.Unlock()

	ch := make(chan interface{}, 10)
	e.subscribers[topic] = append(e.subscribers[topic], ch)
	return ch
}

func (e *EventBus) Publish(topic string, data interface{}) {
	e.mu.Lock()
	defer e.mu.Unlock()

	if subs, found := e.subscribers[topic]; found {
		for _, ch := range subs {
			// Publish asynchronously
			go func(c chan interface{}) {
				c <- data
			}(ch)
		}
	}
}
