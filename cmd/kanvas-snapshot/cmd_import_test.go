package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateMesheryDesign_ReplyShapes(t *testing.T) {
	designFile := filepath.Join(t.TempDir(), "design.yaml")
	if err := os.WriteFile(designFile, []byte("name: test\n"), 0o600); err != nil {
		t.Fatalf("write temp design: %v", err)
	}

	tests := []struct {
		name    string
		body    string
		wantID  string
		wantErr string
	}{
		{
			name:   "array response",
			body:   `[{"id":"design-123","name":"d"}]`,
			wantID: "design-123",
		},
		{
			name:   "object response",
			body:   `{"id":"design-456","name":"d"}`,
			wantID: "design-456",
		},
		{
			name:    "empty array",
			body:    `[]`,
			wantErr: "failed to extract design ID",
		},
		{
			name:    "error object",
			body:    `{"error":"unauthorized"}`,
			wantErr: "unauthorized",
		},
		{
			name:    "non-JSON body",
			body:    `<html>bad gateway</html>`,
			wantErr: "<html>bad gateway</html>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer srv.Close()

			origURL := MesheryAPIBaseURL
			MesheryAPIBaseURL = srv.URL
			defer func() { MesheryAPIBaseURL = origURL }()

			id, err := CreateMesheryDesign(designFile, "test-design", "test@example.com")
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want substring %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if id != tt.wantID {
				t.Fatalf("id = %q, want %q", id, tt.wantID)
			}
		})
	}
}
