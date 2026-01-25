package avr

import (
	"ardulite-cli/internal/color"
	"ardulite-cli/internal/config"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

func BuildELF(cfg config.Config) {
	_ = os.MkdirAll("build", 0755)

	// Build args
	args := []string{
		"-mmcu=" + cfg.MCU,
		"-DF_CPU=16000000UL",
		"-Os",
		"-ffreestanding",
		"-fdata-sections",
		"-ffunction-sections",
		"-Wl,--gc-sections",
		"-I.",
		"-I./core",
		"-o", "build/app.elf",
		"src/main.cpp",
	}

	// Add core .cpp files
	coreFiles, _ := filepath.Glob("core/*.cpp")
	args = append(args, coreFiles...)

	cmd := exec.Command("avr-gcc", args...)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	color.Info("Building ELF...")
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	color.Success("ELF build completed")
}
