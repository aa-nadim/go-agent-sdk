package agent

import "errors"

var (
	// ErrNilHistory indicates a nil history.Buffer was passed to Run.
	ErrNilHistory = errors.New("agent: nil history")
	// ErrNilRegistry indicates the model returned tool calls but no registry was provided.
	ErrNilRegistry = errors.New("agent: nil tools registry")
	// ErrMaxSteps indicates MaxSteps was exceeded without a final assistant text reply.
	ErrMaxSteps = errors.New("agent: max steps exceeded")
)
