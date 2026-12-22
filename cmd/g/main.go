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

const migrateMainSource = `package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/sqlite3"
	"github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Please provide a migration direction: 'up' or 'down'")
	}

	direction := os.Args[1]

	db, err := sql.Open("sqlite3", "./crud.db")
	if err != nil {
		log.Fatal(fmt.Errorf("open database: %w", err))
	}
	defer db.Close()

	instance, err := sqlite3.WithInstance(db, &sqlite3.Config{})
	if err != nil {
		log.Fatal(fmt.Errorf("initialize database: %w", err))
	}

	fSrc, err := (&file.File{}).Open("cmd/migrate/migrations")
	if err != nil {
		log.Fatal(fmt.Errorf("open migrations: %w", err))
	}

	m, err := migrate.NewWithInstance("file", fSrc, "sqlite3", instance)
	if err != nil {
		log.Fatal(fmt.Errorf("initialize migrate: %w", err))
	}

	switch direction {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(fmt.Errorf("apply migrations: %w", err))
		}
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(fmt.Errorf("revert migrations: %w", err))
		}
	default:
		log.Fatal("Invalid direction. Use 'up' or 'down'")
	}
}
`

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

	if err := os.WriteFile(path, []byte(migrateMainSource), 0644); err != nil {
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
