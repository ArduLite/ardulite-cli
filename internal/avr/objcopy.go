package avr

import (
	"ardulite-cli/internal/color"
	"log"
	"os"
	"os/exec"
)

func BuildHEX() {
	cmd := exec.Command(
		"avr-objcopy",
		"-O", "ihex",
		"build/app.elf",
		"build/app.hex",
	)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	color.Info("Generating HEX...")
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	color.Success("HEX generation completed")
}
