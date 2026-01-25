package cmd

import (
	"ardulite-cli/internal/avr"
	"ardulite-cli/internal/config"
)

func Monitor() {
	cfg := config.Load()
	avr.Monitor(cfg)
}
