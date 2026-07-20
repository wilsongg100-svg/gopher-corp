package config

import (
	"errors"
	"strings"
)

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyNormal Difficulty = "normal"
	DifficultyHard   Difficulty = "hard"
)

var (
	ErrConfigNegativeStartingCash = errors.New("starting cash cannot be negative")
	ErrConfigNegativeTickInterval = errors.New("tick interval must be greater than 0")
	ErrConfigInvalidDifficulty    = errors.New("invalid difficulty setting")
)

type Config struct {
	Difficulty          Difficulty
	StartingCash        int
	TickIntervalSeconds int
	SavePath            string
}

func (c *Config) Validate() error {
	if c.StartingCash < 0 {
		return ErrConfigNegativeStartingCash
	}
	if c.TickIntervalSeconds <= 0 {
		return ErrConfigNegativeTickInterval
	}

	switch c.Difficulty {
	case DifficultyEasy, DifficultyNormal, DifficultyHard:
		// Valid
	default:
		return ErrConfigInvalidDifficulty
	}
	return nil
}

func ParseDifficulty(s string) Difficulty {
	switch strings.ToLower(s) {
	case "easy":
		return DifficultyEasy
	case "normal":
		return DifficultyNormal
	case "hard":
		return DifficultyHard
	default:
		return DifficultyNormal
	}
}

func Default() *Config {
	return &Config{
		Difficulty:          DifficultyNormal,
		StartingCash:        100,
		TickIntervalSeconds: 10,
		SavePath:            "./saves",
	}
}

func NewConfig(difficulty Difficulty, startingCash, tickIntervalSeconds int, savePath string) (*Config, error) {
	cfg := &Config{
		Difficulty:          difficulty,
		StartingCash:        startingCash,
		TickIntervalSeconds: tickIntervalSeconds,
		SavePath:            savePath,
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
