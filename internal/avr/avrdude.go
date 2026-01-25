package avr

import (
	"ardulite-cli/internal/color"
	"ardulite-cli/internal/config"
	"context"
	"log"
	"os"
	"os/exec"
	"strconv"
	"time"
)

func Upload(cfg config.Config) {
	// Get ports to try
	ports := GetPorts(cfg.Port)

	var lastErr error
	for i, port := range ports {
		color.Infof("Trying port %d/%d: %s", i+1, len(ports), port)

		// Set timeout untuk avrdude - 15 detik per port
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)

		cmd := exec.CommandContext(ctx,
			"avrdude",
			"-p", cfg.MCU,
			"-c", cfg.Programmer,
			"-P", port,
			"-b", strconv.Itoa(cfg.Baud),
			"-D",
			"-U", "flash:w:build/app.hex:i",
		)

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		log.Println("[lite] upload")
		err := cmd.Run()
		cancel()

		if err == nil {
			// Success! Save port to config
			color.Successf("Upload successful on %s!", port)
			if cfg.Port == "" {
				// Only save if port was auto-detected
				if err := config.SavePort(port); err != nil {
					color.Warningf("Could not save port to lite.json: %v", err)
				} else {
					color.Success("Port saved to lite.json")
				}
			}
			return
		}
		lastErr = err
		color.Errorf("Failed on %s, trying next port...", port)
	}

	// All ports failed
	color.Errorf("Upload failed on all %d port(s)", len(ports))
	if lastErr != nil {
		log.Fatal(lastErr)
	}
}
