package message

import "errors"

var (
	// ErrInvalidRole indicates Role is not one of the defined constants.
	ErrInvalidRole = errors.New("message: invalid role")
	// ErrEmptyContent indicates Content is empty where not allowed.
	ErrEmptyContent = errors.New("message: empty content")
	// ErrToolIdentityRequired indicates RoleTool messages must set ToolCallID or Name.
	ErrToolIdentityRequired = errors.New("message: tool message requires tool_call_id or name")
	// ErrToolNameRequired is an alias for ErrToolIdentityRequired (deprecated name).
	ErrToolNameRequired = ErrToolIdentityRequired
)
