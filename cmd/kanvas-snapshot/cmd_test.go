package cmd

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestMain runs the plugin instead of the tests when TestExitCode starts this binary again.
func TestMain(m *testing.M) {
	if os.Getenv("RUN_PLUGIN") == "1" {
		Main("token", "http://127.0.0.1:0", "http://127.0.0.1:0", "token")
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestExitCode(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantOutput string
	}{
		{"missing file flag", nil, 1, `required flag(s) "file" not set`},
		{"unknown flag", []string{"-f", "chart.tgz", "--bogus"}, 1, "unknown flag: --bogus"},
		{"flag without a value", []string{"-f"}, 1, "flag needs an argument"},
		{"help", []string{"--help"}, 0, "Usage:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.Command(os.Args[0], tt.args...)
			cmd.Env = append(os.Environ(), "RUN_PLUGIN=1")
			out, err := cmd.CombinedOutput()
			var exitErr *exec.ExitError
			if err != nil && !errors.As(err, &exitErr) {
				t.Fatalf("could not run the plugin: %v", err)
			}
			if got := cmd.ProcessState.ExitCode(); got != tt.wantCode {
				t.Errorf("exit code = %d, want %d", got, tt.wantCode)
			}
			if !strings.Contains(string(out), tt.wantOutput) {
				t.Errorf("output %q does not contain %q", out, tt.wantOutput)
			}
		})
	}
}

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
