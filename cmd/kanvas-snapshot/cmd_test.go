package cmd

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestIsValidEmail(t *testing.T) {
	tests := []struct {
		name  string
		email string
		want  bool
	}{
		{"lowercase", "user@example.com", true},
		{"uppercase local part", "User@example.com", true},
		{"uppercase domain", "user@EXAMPLE.COM", true},
		{"mixed case", "First.Last+Tag@Example-Domain.COM", true},
		{"subdomain", "user@mail.example.co.in", true},
		{"missing at sign", "userexample.com", false},
		{"missing domain", "user@", false},
		{"missing tld", "user@example", false},
		{"empty", "", false},
		{"spaces", "user @example.com", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidEmail(tt.email); got != tt.want {
				t.Errorf("isValidEmail(%q) = %v, want %v", tt.email, got, tt.want)
			}
		})
	}
}

func TestDispatchSnapshotWorkflow(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantErr    bool
		wantInErr  string
	}{
		{"success no content", http.StatusNoContent, "", false, ""},
		{"success ok", http.StatusOK, "ok", false, ""},
		{"unauthorized", http.StatusUnauthorized, "bad credentials", true, "bad credentials"},
		{"forbidden", http.StatusForbidden, "forbidden", true, "forbidden"},
		{"not found", http.StatusNotFound, "not found", true, "404"},
		{"validation failed", http.StatusUnprocessableEntity, "validation failed", true, "422"},
		{"server error", http.StatusInternalServerError, "boom", true, "500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotPayload string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				gotPayload = string(b)
				w.WriteHeader(tt.statusCode)
				fmt.Fprint(w, tt.body)
			}))
			defer srv.Close()

			err := dispatchSnapshotWorkflow(srv.URL, "design-123", "https://example.com/s.png", "User@Example.com", "token")
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for status %d, got nil (previous code panicked here)", tt.statusCode)
				}
				if tt.wantInErr != "" && !strings.Contains(err.Error(), tt.wantInErr) {
					t.Errorf("error %q does not contain %q", err.Error(), tt.wantInErr)
				}
			} else if err != nil {
				t.Fatalf("expected nil error for status %d, got %v", tt.statusCode, err)
			}
			if !strings.Contains(gotPayload, "design-123") {
				t.Errorf("dispatch payload %q missing contentID", gotPayload)
			}
		})
	}
}
