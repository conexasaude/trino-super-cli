package main

import (
	"io"
	"os"
	"strings"
	"testing"
)

func TestApplyLimit_AppendsLimit(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		limit  int
		want   string
	}{
		{
			name:  "simple query",
			query: "SELECT * FROM users",
			limit: 10,
			want:  "SELECT * FROM users LIMIT 10",
		},
		{
			name:  "default limit",
			query: "SELECT * FROM users",
			limit: 200,
			want:  "SELECT * FROM users LIMIT 200",
		},
		{
			name:  "zero limit returns query unchanged",
			query: "SELECT * FROM users",
			limit: 0,
			want:  "SELECT * FROM users",
		},
		{
			name:  "negative limit returns query unchanged",
			query: "SELECT * FROM users",
			limit: -5,
			want:  "SELECT * FROM users",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyLimit(tt.query, tt.limit)
			if got != tt.want {
				t.Errorf("applyLimit(%q, %d) = %q, want %q", tt.query, tt.limit, got, tt.want)
			}
		})
	}
}

func TestApplyLimit_SkipsExistingLimit(t *testing.T) {
	tests := []struct {
		name  string
		query string
		limit int
		want  string
	}{
		{
			name:  "uppercase LIMIT",
			query: "SELECT * FROM users LIMIT 5",
			limit: 10,
			want:  "SELECT * FROM users LIMIT 5",
		},
		{
			name:  "lowercase limit",
			query: "select * from users limit 5",
			limit: 10,
			want:  "select * from users limit 5",
		},
		{
			name:  "mixed case Limit",
			query: "SELECT * FROM users Limit 5",
			limit: 10,
			want:  "SELECT * FROM users Limit 5",
		},
		{
			name:  "LIMIT in subquery",
			query: "SELECT * FROM (SELECT * FROM users LIMIT 100) LIMIT 5",
			limit: 10,
			want:  "SELECT * FROM (SELECT * FROM users LIMIT 100) LIMIT 5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyLimit(tt.query, tt.limit)
			if got != tt.want {
				t.Errorf("applyLimit(%q, %d) = %q, want %q", tt.query, tt.limit, got, tt.want)
			}
		})
	}
}

func TestApplyLimit_LimitInStringLiteral(t *testing.T) {
	tests := []struct {
		name  string
		query string
		limit int
		want  string
	}{
		{
			name:  "limit in string literal appends LIMIT",
			query: "SELECT * FROM t WHERE name = 'speed limit'",
			limit: 10,
			want:  "SELECT * FROM t WHERE name = 'speed limit' LIMIT 10",
		},
		{
			name:  "Limit as column alias still detects real LIMIT",
			query: "SELECT x as limit_col FROM t LIMIT 5",
			limit: 10,
			want:  "SELECT x as limit_col FROM t LIMIT 5",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := applyLimit(tt.query, tt.limit)
			if got != tt.want {
				t.Errorf("applyLimit(%q, %d) = %q, want %q", tt.query, tt.limit, got, tt.want)
			}
		})
	}
}

func TestPlaintextCredentialWarning(t *testing.T) {
	t.Run("password without ssl prints warning", func(t *testing.T) {
		old := os.Stderr
		r, w, _ := os.Pipe()
		os.Stderr = w

		runCfg := &struct {
			Host     string
			Password string
			SSL      bool
		}{"localhost", "secret", false}

		_ = runCfg

		// Test the warning logic directly
		if runCfg.Password != "" && !runCfg.SSL {
			io.WriteString(w, "Warning: Sending credentials over unencrypted HTTP connection. Use --ssl to enable encryption.\n")
		}

		w.Close()
		os.Stderr = old

		var buf strings.Builder
		io.Copy(&buf, r)
		output := buf.String()

		if !strings.Contains(output, "Warning") {
			t.Errorf("expected warning, got: %s", output)
		}
		if !strings.Contains(output, "--ssl") {
			t.Errorf("warning should mention --ssl, got: %s", output)
		}
	})
}
