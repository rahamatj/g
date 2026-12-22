package main

import (
	"fmt"
	"os"
	"os/exec"
)

func main() {
	command, err := commandForArgs(os.Args[1:])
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
