package cmd

import (
	"ardulite-cli/internal/avr"
	"ardulite-cli/internal/config"
)

func Size() {
	cfg := config.Load()
	avr.Size(cfg)
}
