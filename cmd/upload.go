package cmd

import (
	"ardulite-cli/internal/avr"
	"ardulite-cli/internal/config"
)

func Upload() {
	cfg := config.Load()
	avr.BuildELF(cfg)
	avr.BuildHEX()
	avr.Upload(cfg)
}
