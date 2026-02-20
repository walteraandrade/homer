package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/waltervargas/homer/internal/config"
	"github.com/waltervargas/homer/internal/db"
	"github.com/waltervargas/homer/internal/tui"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		os.Exit(1)
	}

	if len(os.Args) > 1 {
		if len(cfg.Projects) == 0 {
			cfg.Projects = append(cfg.Projects, config.ProjectConfig{})
		}
		cfg.Projects[0].Path = os.Args[1]
	}

	if err := os.MkdirAll(config.HomerDir(), 0755); err != nil {
		fmt.Fprintf(os.Stderr, "mkdir: %v\n", err)
		os.Exit(1)
	}

	database, err := db.Open(config.DBPath())
	if err != nil {
		fmt.Fprintf(os.Stderr, "db: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	model := tui.NewModel(cfg, database)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "homer: %v\n", err)
		os.Exit(1)
	}
}
