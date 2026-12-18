package database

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

func TestBuildKeyValueConnStrOnlyDisablesSSLForLocalHosts(t *testing.T) {
	local := buildKeyValueConnStr("localhost", "5432", "user", "pass", "db")
	wantLocal := "host=localhost port=5432 user=user password=pass dbname=db sslmode=disable"
	if local != wantLocal {
		t.Errorf("local connStr = %q, want %q", local, wantLocal)
	}

	remote := buildKeyValueConnStr("db.example.com", "5432", "user", "pass", "db")
	wantRemote := "host=db.example.com port=5432 user=user password=pass dbname=db"
	if remote != wantRemote {
		t.Errorf("remote connStr = %q, want %q", remote, wantRemote)
	}
}
