package queue

import (
	"context"
	"sync"
	"time"
)

// Message is one notification waiting to be dispatched.
type Message struct {
	ID         string
	Channel    string
	TemplateID string
	Recipient  string
	Variables  map[string]interface{}
	Priority   string
	Attempt    int
}

// Queue is an in-process channel-backed queue. Production swaps this for
// SQS — same Publish/Consume interface, different transport.
type Queue struct {
	ch       chan Message
	deadLetter chan Message
	mu       sync.Mutex
}

func New() *Queue {
	return &Queue{
		ch:         make(chan Message, 1000),
		deadLetter: make(chan Message, 100),
	}
}

func (q *Queue) Publish(m Message) {
	q.ch <- m
}

func (q *Queue) Consume() <-chan Message {
	return q.ch
}

// Retry re-publishes a failed message with exponential backoff. After 5
// attempts, the message lands in the dead-letter channel.
func (q *Queue) Retry(m Message) {
	m.Attempt++
	if m.Attempt > 5 {
		q.deadLetter <- m
		return
	}
	backoff := time.Duration(1<<m.Attempt) * time.Second
	go func() {
		time.Sleep(backoff)
		q.ch <- m
	}()
}

func (q *Queue) Drain(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-q.ch:
			// drop in-flight on shutdown; SQS retries cover this in prod.
		default:
			return
		}
	}
}
