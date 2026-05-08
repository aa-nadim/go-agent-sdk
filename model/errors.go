package model

import "errors"

// Sentinel errors returned by ChatModel and validation helpers. Use errors.Is(err, model.ErrEmptyModel).
var (
	// ErrEmptyModel indicates Options.Model was not set.
	ErrEmptyModel = errors.New("model: empty model name")
	// ErrNoMessages indicates the messages slice was empty.
	ErrNoMessages = errors.New("model: no messages")
	// ErrInvalidMessage indicates a message failed validation.
	ErrInvalidMessage = errors.New("model: invalid message")
)
