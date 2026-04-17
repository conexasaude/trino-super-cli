package main

import (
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
