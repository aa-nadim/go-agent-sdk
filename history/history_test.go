package history

import (
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
)

func TestBuffer(t *testing.T) {
	b := NewBuffer()
	b.Append(message.Message{Role: message.RoleUser, Content: "a"})
	if b.Len() != 1 {
		t.Fatal(b.Len())
	}
	ms := b.Messages()
	ms[0].Content = "mutated"
	if b.msgs[0].Content != "a" {
		t.Fatal("internal slice mutated")
	}
	b.Clear()
	if b.Len() != 0 {
		t.Fatal(b.Len())
	}
}
