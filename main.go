package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"salarycalc/db"
	"salarycalc/tui"

	tea "github.com/charmbracelet/bubbletea"
)

func main() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("Cannot get home dir: %v", err)
	}

	configDir := filepath.Join(home, ".config", "salarycalc")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		log.Fatalf("Cannot create config dir: %v", err)
	}

	dbPath := filepath.Join(configDir, "salarycalc.db")
	if err := db.Init(dbPath); err != nil {
		log.Fatalf("Cannot init database: %v", err)
	}

	fmt.Print("\033[H\033[2J")

	p := tea.NewProgram(tui.NewModel(), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		log.Fatalf("Error running program: %v", err)
	}
}
