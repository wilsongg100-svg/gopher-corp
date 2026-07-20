package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wilsongg100-svg/gopher-corp/internal/config"
	"github.com/wilsongg100-svg/gopher-corp/internal/tui"
)

func main() {
	cfg, err := config.NewConfig(config.DifficultyNormal, 500, 5, "./saves")
	if err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	m := tui.NewModel(cfg)
	p := tea.NewProgram(m)

	if _, err := p.Run(); err != nil {
		fmt.Println("Error running program:", err)
		os.Exit(1)
	}
}
