package utility

import "testing"

func TestEnsureSSLModeOnlyDefaultsLocalHosts(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "local without sslmode",
			in:   "postgres://user:pass@localhost:5432/db",
			want: "postgres://user:pass@localhost:5432/db?sslmode=disable",
		},
		{
			name: "loopback without sslmode",
			in:   "postgres://user:pass@127.0.0.1:5432/db",
			want: "postgres://user:pass@127.0.0.1:5432/db?sslmode=disable",
		},
		{
			name: "local with explicit sslmode",
			in:   "postgres://user:pass@localhost:5432/db?sslmode=require",
			want: "postgres://user:pass@localhost:5432/db?sslmode=require",
		},
		{
			name: "remote without sslmode is unchanged",
			in:   "postgres://user:pass@db.example.com:5432/db",
			want: "postgres://user:pass@db.example.com:5432/db",
		},
		{
			name: "remote with explicit sslmode is unchanged",
			in:   "postgres://user:pass@db.example.com:5432/db?sslmode=require",
			want: "postgres://user:pass@db.example.com:5432/db?sslmode=require",
		},
		{
			name: "non-url is unchanged",
			in:   "not a url",
			want: "not a url",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ensureSSLMode(tt.in); got != tt.want {
				t.Errorf("ensureSSLMode(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestNormalizeDBURLTrimsWhitespace(t *testing.T) {
	got := normalizeDBURL("  postgres://user:pass@localhost:5432/db  ")
	want := "postgres://user:pass@localhost:5432/db?sslmode=disable"
	if got != want {
		t.Errorf("normalizeDBURL = %q, want %q", got, want)
	}
}
