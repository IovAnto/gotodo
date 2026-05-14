package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/IovAnto/gotodo/internal/storage"
	"github.com/IovAnto/gotodo/internal/ui"
)

func main() {
	store, err := storage.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not initialize storage: %v\n", err)
		os.Exit(1)
	}

	todos, err := store.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not load todos: %v\n", err)
		os.Exit(1)
	}

	deleted, err := store.LoadDeleted()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: could not load deleted todos: %v\n", err)
		os.Exit(1)
	}

	m := ui.New(todos, deleted, store)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}
