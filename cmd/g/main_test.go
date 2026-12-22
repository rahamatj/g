package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestCommandForArgs(t *testing.T) {
	tests := []struct {
		name string
		args []string
		want []string
	}{
		{
			name: "migrate up",
			args: []string{"m", "up"},
			want: []string{"go", "run", "./cmd/migrate/main.go", "up"},
		},
		{
			name: "migrate down",
			args: []string{"m", "down"},
			want: []string{"go", "run", "./cmd/migrate/main.go", "down"},
		},
		{
			name: "create migration",
			args: []string{"m", "c", "add_users"},
			want: []string{
				"migrate",
				"create",
				"-ext", "sql",
				"-dir", "./cmd/migrate/migrations",
				"-seq", "add_users",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			command, err := commandForArgs(tt.args)
			if err != nil {
				t.Fatalf("commandForArgs() error = %v", err)
			}
			if !reflect.DeepEqual(command.Args, tt.want) {
				t.Errorf("commandForArgs() args = %v, want %v", command.Args, tt.want)
			}
		})
	}
}

func TestCommandForArgsRejectsInvalidArguments(t *testing.T) {
	tests := [][]string{
		nil,
		{"m"},
		{"m", "up", "extra"},
		{"m", "c"},
		{"m", "c", "add_users", "extra"},
		{"m", "unknown"},
		{"unknown", "m", "up"},
	}

	for _, args := range tests {
		if _, err := commandForArgs(args); err == nil {
			t.Errorf("commandForArgs(%v) returned nil error", args)
		}
	}
}

func TestInitializeMigrate(t *testing.T) {
	const stub = "package main\n\nfunc main() {}\n"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/main.go.stub" {
			t.Errorf("request path = %q, want /main.go.stub", r.URL.Path)
		}
		fmt.Fprint(w, stub)
	}))
	defer server.Close()

	root := t.TempDir()
	directory := filepath.Join(root, "cmd", "migrate")
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := initializeMigrateFrom(root, server.URL+"/main.go.stub"); err != nil {
		t.Fatalf("initializeMigrate() error = %v", err)
	}

	path := filepath.Join(directory, "main.go")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) != stub {
		t.Errorf("generated main.go does not match migration stub")
	}

	const existing = "existing source"
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := initializeMigrateFrom(root, server.URL+"/main.go.stub"); err != nil {
		t.Fatalf("initializeMigrate() second call error = %v", err)
	}

	got, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() second call error = %v", err)
	}
	if string(got) != existing {
		t.Errorf("initializeMigrate() replaced existing main.go")
	}
}
