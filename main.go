package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	sqlitePath := flag.String("sqlite", "", "path to SQLite database file")
	redisAddr := flag.String("redis", "", "Redis address (host:port, e.g. localhost:6379)")
	flag.Parse()

	// Also accept a positional arg as SQLite path for backwards compat.
	if *sqlitePath == "" && *redisAddr == "" && flag.NArg() > 0 {
		*sqlitePath = flag.Arg(0)
	}

	if *sqlitePath == "" && *redisAddr == "" {
		fmt.Fprintln(os.Stderr, "usage: erl-dashboard --sqlite <path>  OR  erl-dashboard --redis <host:port>")
		os.Exit(1)
	}
	if *sqlitePath != "" && *redisAddr != "" {
		fmt.Fprintln(os.Stderr, "error: specify either --sqlite or --redis, not both")
		os.Exit(1)
	}

	var (
		reader CounterReader
		err    error
	)

	if *redisAddr != "" {
		reader, err = NewRedisReader(*redisAddr)
	} else {
		reader, err = NewSQLiteReader(*sqlitePath)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
	defer reader.Close()

	p := tea.NewProgram(newModel(reader), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
