package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const migrateStubURL = "https://raw.githubusercontent.com/rahamatj/g/main/cmd/migrate/main.go.stub"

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
	return initializeMigrateFrom(root, migrateStubURL)
}

func initializeMigrateFrom(root, stubURL string) error {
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

	source, err := downloadMigrateStub(stubURL)
	if err != nil {
		return err
	}

	if err := os.WriteFile(path, source, 0644); err != nil {
		return fmt.Errorf("create migration entry point: %w", err)
	}
	return nil
}

func downloadMigrateStub(stubURL string) ([]byte, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	response, err := client.Get(stubURL)
	if err != nil {
		return nil, fmt.Errorf("download migration stub: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download migration stub: unexpected HTTP status %s", response.Status)
	}

	source, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read migration stub: %w", err)
	}
	return source, nil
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
