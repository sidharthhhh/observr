package observer

import (
	"sync"
)

// Event represents a single API request metric event
type Event struct {
	Service     string      `json:"service"`
	Environment string      `json:"environment"`
	Timestamp   int64       `json:"timestamp"` // Unix nanoseconds
	LatencyMs   float64     `json:"latency_ms"`
	HTTP        HTTPDetails `json:"http"`
	Error       ErrorInfo   `json:"error"`
}

// HTTPDetails contains HTTP request details
type HTTPDetails struct {
	Method     string `json:"method"`
	Route      string `json:"route"`
	StatusCode int    `json:"status_code"`
}

// ErrorInfo contains error information
type ErrorInfo struct {
	IsError    bool   `json:"is_error"`
	ErrorClass string `json:"error_class,omitempty"`
}

// Buffer is a thread-safe ring buffer for events
// When full, oldest events are dropped (fail-open design)
type Buffer struct {
	mu     sync.Mutex
	events []*Event
	size   int
	head   int
	count  int
}

// NewBuffer creates a new event buffer
func NewBuffer(size int) *Buffer {
	return &Buffer{
		events: make([]*Event, size),
		size:   size,
		head:   0,
		count:  0,
	}
}

// Add adds an event to the buffer
// If buffer is full, oldest event is dropped
func (b *Buffer) Add(event *Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	// Add event at head position
	b.events[b.head] = event
	b.head = (b.head + 1) % b.size

	if b.count < b.size {
		b.count++
	}
}

// Flush returns all buffered events and clears the buffer
func (b *Buffer) Flush() []*Event {
	b.mu.Lock()
	defer b.mu.Unlock()

	if b.count == 0 {
		return nil
	}

	// Collect events in order
	result := make([]*Event, 0, b.count)

	if b.count < b.size {
		// Buffer not yet full, return from start to head
		for i := 0; i < b.count; i++ {
			if b.events[i] != nil {
				result = append(result, b.events[i])
			}
		}
	} else {
		// Buffer is full, return from head to end, then start to head
		for i := 0; i < b.size; i++ {
			idx := (b.head + i) % b.size
			if b.events[idx] != nil {
				result = append(result, b.events[idx])
			}
		}
	}

	// Clear buffer
	b.events = make([]*Event, b.size)
	b.head = 0
	b.count = 0

	return result
}

// Len returns the current number of buffered events
func (b *Buffer) Len() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.count
}
