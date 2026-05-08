package message

import "testing"

func TestMessage_Validate(t *testing.T) {
	tests := []struct {
		name    string
		m       Message
		wantErr bool
	}{
		{"system ok", Message{Role: RoleSystem, Content: "hi"}, false},
		{"user ok", Message{Role: RoleUser, Content: "hi"}, false},
		{"assistant empty ok", Message{Role: RoleAssistant, Content: ""}, false},
		{"invalid role", Message{Role: "x", Content: "hi"}, true},
		{"tool without name", Message{Role: RoleTool, Content: "{}", Name: ""}, true},
		{"tool with name", Message{Role: RoleTool, Content: "{}", Name: "fn"}, false},
		{"tool with tool_call_id", Message{Role: RoleTool, Content: "{}", ToolCallID: "call_1"}, false},
		{"assistant tool_calls only", Message{Role: RoleAssistant, ToolCalls: []ToolCall{{ID: "1", Name: "x", Arguments: "{}"}}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.m.Validate()
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
