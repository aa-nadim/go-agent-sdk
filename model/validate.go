package model

import (
	"fmt"

	"github.com/aa-nadim/go-agent-sdk/message"
)

// ValidateMessages runs message.Validate on each message and returns ErrInvalidMessage on failure.
func ValidateMessages(msgs []message.Message) error {
	for i := range msgs {
		if err := msgs[i].Validate(); err != nil {
			return fmt.Errorf("%w at index %d: %w", ErrInvalidMessage, i, err)
		}
	}
	return nil
}
