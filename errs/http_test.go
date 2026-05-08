package errs

import (
	"errors"
	"strings"
	"testing"
)

func TestHTTPError_As(t *testing.T) {
	e := NewHTTPError("openai", 401, `{"x":1}`, "bad token")
	if !strings.Contains(e.Error(), "401") || !strings.Contains(e.Error(), "bad token") {
		t.Fatal(e.Error())
	}
	var he *HTTPError
	if !errors.As(e, &he) {
		t.Fatal("errors.As failed")
	}
	if he.StatusCode != 401 || he.Provider != "openai" {
		t.Fatal(he)
	}
}
