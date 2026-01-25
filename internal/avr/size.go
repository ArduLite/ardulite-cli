package avr

import (
	"ardulite-cli/internal/color"
	"ardulite-cli/internal/config"
	"log"
	"os"
	"os/exec"
)

func Size(cfg config.Config) {
	cmd := exec.Command(
		"avr-size",
		"build/app.elf",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	color.Info("Checking code size...")
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
}
