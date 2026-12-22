package main

import (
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
