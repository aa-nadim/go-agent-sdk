package model

import (
	"testing"

	"github.com/aa-nadim/go-agent-sdk/message"
)

func TestValidateMessages(t *testing.T) {
	err := ValidateMessages([]message.Message{
		{Role: message.RoleUser, Content: "x"},
	})
	if err != nil {
		t.Fatal(err)
	}
	err = ValidateMessages([]message.Message{
		{Role: message.Role("nope"), Content: "x"},
	})
	if err == nil {
		t.Fatal("expected error")
	}
}
