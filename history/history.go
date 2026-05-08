// Package history stores conversation turns ([]message.Message) for agent-style loops.
package history

import "github.com/aa-nadim/go-agent-sdk/message"

// History is mutable conversation state used by applications and future agents.
type History interface {
	Append(m message.Message)
	Messages() []message.Message
}

// Buffer is an in-memory slice-backed History with defensive copies on read.
type Buffer struct {
	msgs []message.Message
}

// NewBuffer returns an empty Buffer.
func NewBuffer() *Buffer {
	return &Buffer{msgs: make([]message.Message, 0)}
}

// Append adds a message to the transcript.
func (b *Buffer) Append(m message.Message) {
	b.msgs = append(b.msgs, m)
}

// Messages returns a copy of stored messages.
func (b *Buffer) Messages() []message.Message {
	out := make([]message.Message, len(b.msgs))
	copy(out, b.msgs)
	return out
}

// Len returns the number of stored messages.
func (b *Buffer) Len() int {
	return len(b.msgs)
}

// Clear removes all messages but keeps capacity (reuse-safe).
func (b *Buffer) Clear() {
	b.msgs = b.msgs[:0]
}
