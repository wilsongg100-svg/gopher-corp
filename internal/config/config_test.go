package config_test

import (
	"errors"
	"testing"

	"github.com/wilsongg100-svg/gopher-corp/internal/config"
)

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name    string
		config  config.Config
		wantErr error
	}{
		{
			name: "valid configuration",
			config: config.Config{
				Difficulty:          config.DifficultyNormal,
				StartingCash:        100,
				TickIntervalSeconds: 10,
				SavePath:            "./saves",
			},
			wantErr: nil,
		},
		{
			name: "negative starting cash triggers error",
			config: config.Config{
				Difficulty:          config.DifficultyNormal,
				StartingCash:        -1,
				TickIntervalSeconds: 10,
			},
			wantErr: config.ErrConfigNegativeStartingCash,
		},
		{
			name: "zero tick interval triggers error",
			config: config.Config{
				Difficulty:          config.DifficultyNormal,
				StartingCash:        100,
				TickIntervalSeconds: 0,
			},
			wantErr: config.ErrConfigNegativeTickInterval,
		},
		{
			name: "negative tick interval triggers error",
			config: config.Config{
				Difficulty:          config.DifficultyNormal,
				StartingCash:        100,
				TickIntervalSeconds: -5,
			},
			wantErr: config.ErrConfigNegativeTickInterval,
		},
		{
			name: "invalid difficulty value triggers error",
			config: config.Config{
				Difficulty:          config.Difficulty("invalid_val"),
				StartingCash:        100,
				TickIntervalSeconds: 10,
			},
			wantErr: config.ErrConfigInvalidDifficulty,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewConfig(t *testing.T) {
	t.Run("successful initialization", func(t *testing.T) {
		cfg, err := config.NewConfig(config.DifficultyHard, 500, 5, "./custom_saves")
		if err != nil {
			t.Fatalf("NewConfig failed unexpectedly: %v", err)
		}

		if cfg.Difficulty != config.DifficultyHard {
			t.Errorf("Expected difficulty %v, got %v", config.DifficultyHard, cfg.Difficulty)
		}
		if cfg.StartingCash != 500 {
			t.Errorf("Expected starting cash 500, got %d", cfg.StartingCash)
		}
		if cfg.TickIntervalSeconds != 5 {
			t.Errorf("Expected tick interval 5, got %d", cfg.TickIntervalSeconds)
		}
		if cfg.SavePath != "./custom_saves" {
			t.Errorf("Expected save path './custom_saves', got %q", cfg.SavePath)
		}
	})

	t.Run("failed initialization due to invalid data", func(t *testing.T) {
		cfg, err := config.NewConfig(config.DifficultyNormal, -100, 10, "./saves")
		if cfg != nil {
			t.Error("Expected nil config when validation fails, got a valid pointer")
		}
		if !errors.Is(err, config.ErrConfigNegativeStartingCash) {
			t.Errorf("Expected error %v, got %v", config.ErrConfigNegativeStartingCash, err)
		}
	})
}

func TestDefault(t *testing.T) {
	cfg := config.Default()
	if cfg == nil {
		t.Fatal("Default() returned nil pointer")
	}

	// Ensure default configurations pass their own validation rules
	if err := cfg.Validate(); err != nil {
		t.Errorf("Default configuration failed validation checks: %v", err)
	}

	if cfg.Difficulty != config.DifficultyNormal {
		t.Errorf("Expected default difficulty to be normal, got %s", cfg.Difficulty)
	}
}

func TestParseDifficulty(t *testing.T) {
	tests := []struct {
		input    string
		expected config.Difficulty
	}{
		{"easy", config.DifficultyEasy},
		{"EASY", config.DifficultyEasy},
		{"normal", config.DifficultyNormal},
		{"Normal", config.DifficultyNormal},
		{"hard", config.DifficultyHard},
		{"HARD", config.DifficultyHard},
		{"unknown", config.DifficultyNormal}, // fallback behavior
		{"", config.DifficultyNormal},        // empty string handling
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := config.ParseDifficulty(tt.input)
			if got != tt.expected {
				t.Errorf("ParseDifficulty(%q) = %s; want %s", tt.input, got, tt.expected)
			}
		})
	}
}
