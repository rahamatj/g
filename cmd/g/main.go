package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func main() {
	args := os.Args[1:]
	if isInitializeArgs(args) {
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

func isInitializeArgs(args []string) bool {
	return len(args) == 2 && args[0] == "m" && args[1] == "i"
}

func initializeMigrate(root string) error {
	return initializeMigrateWithSource(root, []byte(migrateStub))
}

func initializeMigrateWithSource(root string, source []byte) error {
	directory := filepath.Join(root, "cmd", "migrate")
	migrationsDirectory := filepath.Join(directory, "migrations")
	if err := os.MkdirAll(migrationsDirectory, 0755); err != nil {
		return fmt.Errorf("create migration directory: %w", err)
	}

	path := filepath.Join(directory, "main.go")
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !os.IsNotExist(err) {
		return fmt.Errorf("check migration entry point: %w", err)
	}

	if err := os.WriteFile(path, source, 0644); err != nil {
		return fmt.Errorf("create migration entry point: %w", err)
	}
	return nil
}

func commandForArgs(args []string) (*exec.Cmd, error) {
	if len(args) == 0 || args[0] != "m" {
		return nil, fmt.Errorf("usage: g m <up|down|c|i> [name]")
	}

	migrationArgs := args[1:]
	if len(migrationArgs) == 0 {
		return nil, fmt.Errorf("usage: g m <up|down|c|i> [name]")
	}

	switch migrationArgs[0] {
	case "i":
		if len(migrationArgs) != 1 {
			return nil, fmt.Errorf("usage: g m i")
		}
		return nil, fmt.Errorf("m i must be handled by main")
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
			"unknown migration command %q; usage: g m <up|down|c|i> [name]",
			migrationArgs[0],
		)
	}
}
