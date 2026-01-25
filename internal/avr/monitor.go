package avr

import (
	"ardulite-cli/internal/color"
	"ardulite-cli/internal/config"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/tarm/serial"
)

func Monitor(cfg config.Config) {
	// Get port to use
	port := GetPort(cfg.Port)

	// Use BaudMonitor if set, otherwise default to 9600
	baud := cfg.BaudMonitor
	if baud == 0 {
		baud = 9600
	}

	// Open serial port
	c := &serial.Config{
		Name:        port,
		Baud:        baud,
		ReadTimeout: time.Second * 1,
	}

	s, err := serial.OpenPort(c)
	if err != nil {
		log.Fatalf("Failed to open port %s: %v\n", port, err)
	}
	defer s.Close()

	color.Successf("Connected to %s at %d baud", port, baud)
	color.Info("Press Ctrl+C to exit")
	fmt.Println("---")

	// Handle Ctrl+C gracefully
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Read from serial port
	buf := make([]byte, 128)
	for {
		select {
		case <-sigChan:
			fmt.Println("\n---")
			color.Success("Monitor closed")
			return
		default:
		}

		n, err := s.Read(buf)
		if err != nil {
			// Ignore read timeout errors
			if err.Error() != "EOF" {
				// Continue reading
			}
			continue
		}

		if n > 0 {
			fmt.Print(string(buf[:n]))
		}
	}
}
