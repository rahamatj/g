package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	args := os.Args[1:]
	if len(args) == 1 && args[0] == "i" {
		if err := initializeMigrate("."); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	command, err := commandForArgs(args)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
	if err := command.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func initializeMigrate(root string) error {
	directory := filepath.Join(root, "cmd", "migrate")
	if err := os.MkdirAll(directory, 0755); err != nil {
		return fmt.Errorf("create migration directory: %w", err)
	}

	path := filepath.Join(directory, "main.go")
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check migration entry point: %w", err)
	}

	stubPath := filepath.Join(directory, "main.go.stub")
	source, err := os.ReadFile(stubPath)
	if err != nil {
		return fmt.Errorf("read migration stub: %w", err)
	}

	if err := os.WriteFile(path, source, 0644); err != nil {
		return fmt.Errorf("create migration entry point: %w", err)
	}
	return nil
}

func commandForArgs(args []string) (*exec.Cmd, error) {
	if len(args) == 0 || args[0] != "m" {
		return nil, fmt.Errorf("usage: g m <up|down|c> [name]")
	}

	migrationArgs := args[1:]
	if len(migrationArgs) == 0 {
		return nil, fmt.Errorf("usage: g m <up|down|c> [name]")
	}

	switch migrationArgs[0] {
	case "up", "down":
		if len(migrationArgs) != 1 {
			return nil, fmt.Errorf("usage: g m <up|down>")
		}
		return exec.Command("go", "run", "./cmd/migrate/main.go", migrationArgs[0]), nil
	case "c":
		if len(migrationArgs) != 2 {
			return nil, fmt.Errorf("usage: g m c <name>")
		}
		return exec.Command(
			"migrate",
			"create",
			"-ext", "sql",
			"-dir", "./cmd/migrate/migrations",
			"-seq", migrationArgs[1],
		), nil
	default:
		return nil, fmt.Errorf(
			"unknown migration command %q; usage: g m <up|down|c> [name]",
			migrationArgs[0],
		)
	}
}
