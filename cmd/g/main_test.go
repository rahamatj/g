package main

import (
	"go/parser"
	"go/token"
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
		{"i"},
		{"m", "i", "extra"},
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

func TestIsInitializeArgs(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{args: []string{"m", "i"}, want: true},
		{args: []string{"i"}, want: false},
		{args: []string{"m", "i", "extra"}, want: false},
		{args: []string{"m", "up"}, want: false},
	}

	for _, tt := range tests {
		if got := isInitializeArgs(tt.args); got != tt.want {
			t.Errorf("isInitializeArgs(%v) = %v, want %v", tt.args, got, tt.want)
		}
	}
}

func TestInitializeMigrate(t *testing.T) {
	const stub = "package main\n\nfunc main() {}\n"

	root := t.TempDir()
	directory := filepath.Join(root, "cmd", "migrate")
	if err := os.MkdirAll(directory, 0755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}

	if err := initializeMigrateWithSource(root, []byte(stub)); err != nil {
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

	migrationsDirectory := filepath.Join(directory, "migrations")
	info, err := os.Stat(migrationsDirectory)
	if err != nil {
		t.Fatalf("Stat() migrations directory error = %v", err)
	}
	if !info.IsDir() {
		t.Errorf("migrations path is not a directory")
	}

	const existing = "existing source"
	if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	if err := initializeMigrateWithSource(root, []byte(stub)); err != nil {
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

func TestMigrateStubIsValidGo(t *testing.T) {
	if _, err := parser.ParseFile(token.NewFileSet(), "main.go", migrateStub, parser.AllErrors); err != nil {
		t.Fatalf("migrateStub is invalid Go: %v", err)
	}
}
