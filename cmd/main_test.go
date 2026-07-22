package main

import "testing"

func TestNewAppConfig_IsValid(t *testing.T) {
	cfg, err := newAppConfig()
	if err != nil {
		t.Fatalf("app's default configuration is invalid: %v", err)
	}
	if cfg == nil {
		t.Fatal("expected a non-nil config")
	}
}
