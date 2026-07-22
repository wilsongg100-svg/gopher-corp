package main

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/wilsongg100-svg/gopher-corp/internal/config"
	"github.com/wilsongg100-svg/gopher-corp/internal/tui"
)

func newAppConfig() (*config.Config, error) {
	return config.NewConfig(config.DifficultyNormal, 500, 5, "./saves")
}

func main() {
	cfg, err := newAppConfig()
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
