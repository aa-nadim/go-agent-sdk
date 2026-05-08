// Package message defines chat roles and message types shared across model providers.
package message

// Role identifies who produced a message in a conversation.
type Role string

const (
	RoleSystem    Role = "system"
	RoleUser      Role = "user"
	RoleAssistant Role = "assistant"
	RoleTool      Role = "tool"
)

// ToolCall is a single tool invocation requested by the assistant (OpenAI-style shape).
// Providers map this to their wire format when tool calling is enabled.
type ToolCall struct {
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"` // JSON object as string
}

// Message is one turn in a chat.
type Message struct {
	Role    Role
	Content string
	// Name is optional; for RoleTool it can identify the tool when ToolCallID is unused.
	Name string
	// ToolCallID links a RoleTool message to the assistant ToolCall (OpenAI tool_call_id).
	ToolCallID string
	// ToolCalls is set on RoleAssistant when the model asks to call tools.
	ToolCalls []ToolCall `json:"tool_calls,omitempty"`
}

// Validate returns an error if the message is invalid for use with ChatModel.
func (m Message) Validate() error {
	switch m.Role {
	case RoleSystem, RoleUser, RoleAssistant, RoleTool:
	default:
		return ErrInvalidRole
	}
	switch m.Role {
	case RoleSystem, RoleUser:
		if m.Content == "" {
			return ErrEmptyContent
		}
	case RoleAssistant:
		// Content may be empty; ToolCalls optional for future tool-calling flows.
	case RoleTool:
		if m.ToolCallID == "" && m.Name == "" {
			return ErrToolIdentityRequired
		}
	}
	return nil
}
