package cmd

import (
	"ardulite-cli/internal/avr"
	"ardulite-cli/internal/config"
)

func Build() {
	cfg := config.Load()
	avr.BuildELF(cfg)
	avr.BuildHEX()
}
