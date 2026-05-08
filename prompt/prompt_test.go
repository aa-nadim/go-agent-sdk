package prompt

import "testing"

func TestRender(t *testing.T) {
	s, err := Render("Hello, {{.Name}}!", map[string]any{"Name": "world"})
	if err != nil {
		t.Fatal(err)
	}
	if s != "Hello, world!" {
		t.Fatalf("got %q", s)
	}
}
