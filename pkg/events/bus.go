package events

import (
	"encoding/json"
	"sync"
	"time"
)

// EventType 事件类型
type EventType string

const (
	EventTypeProcessStarted  EventType = "process_started"
	EventTypeProcessStopped  EventType = "process_stopped"
	EventTypeProcessFailed   EventType = "process_failed"
	EventTypeProcessRestarted EventType = "process_restarted"
	EventTypeLogEntry       EventType = "log_entry"
	EventTypeTerminal       EventType = "terminal"
)

// Event 事件结构
type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Source    string                 `json:"source"`
	Timestamp time.Time              `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
}

// EventHandler 事件处理器
type EventHandler func(event *Event)

// EventBus 事件总线
type EventBus struct {
	handlers map[EventType][]EventHandler
	mu       sync.RWMutex
}

// NewEventBus 创建新的事件总线
func NewEventBus() *EventBus {
	return &EventBus{
		handlers: make(map[EventType][]EventHandler),
	}
}

// Subscribe 订阅事件
func (eb *EventBus) Subscribe(eventType EventType, handler EventHandler) {
	eb.mu.Lock()
	defer eb.mu.Unlock()
	
	eb.handlers[eventType] = append(eb.handlers[eventType], handler)
}


// Publish 发布事件
func (eb *EventBus) Publish(event *Event) {
	eb.mu.RLock()
	defer eb.mu.RUnlock()
	
	if handlers, ok := eb.handlers[event.Type]; ok {
		for _, handler := range handlers {
			go handler(event)
		}
	}
}

// NewEvent 创建新事件
func NewEvent(eventType EventType, source string) *Event {
	return &Event{
		ID:        generateEventID(),
		Type:      eventType,
		Source:    source,
		Timestamp: time.Now(),
		Data:      make(map[string]interface{}),
	}
}

// generateEventID 生成事件 ID
func generateEventID() string {
	return "evt_" + time.Now().Format("20060102150405") + "_" + 
		time.Now().Format("000000")
}

// ToJSON 转换为 JSON
func (e *Event) ToJSON() ([]byte, error) {
	return json.Marshal(e)
}

// FromJSON 从 JSON 创建事件
func FromJSON(data []byte) (*Event, error) {
	var event Event
	err := json.Unmarshal(data, &event)
	if err != nil {
		return nil, err
	}
	return &event, nil
}