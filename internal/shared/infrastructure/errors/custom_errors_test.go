package customerrors

import (
	"errors"
	"net/http"
	"testing"
)

func TestWrapInternalServerErrorPreservesCauseAndHidesItFromHTTPMessage(t *testing.T) {
	cause := errors.New("database connection details")
	wrapped := WrapInternalServerError("save invitation", cause)

	if !errors.Is(wrapped, cause) {
		t.Fatal("wrapped error does not preserve its cause")
	}
	if wrapped.Code != http.StatusInternalServerError {
		t.Fatalf("Code = %d, want %d", wrapped.Code, http.StatusInternalServerError)
	}
	if wrapped.Message != "internal server error" {
		t.Fatalf("Message = %q, want generic internal server message", wrapped.Message)
	}
	if got, want := wrapped.Error(), "save invitation: database connection details"; got != want {
		t.Fatalf("Error() = %q, want %q", got, want)
	}
}
