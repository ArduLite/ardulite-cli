package cmd

import (
	"ardulite-cli/internal/avr"
	"ardulite-cli/internal/color"
	"fmt"
)

func PortList() {
	ports := avr.ListPorts()

	if len(ports) == 0 {
		color.Warning("No serial ports found")
		return
	}

	color.Success("Available ports:")
	for i, port := range ports {
		fmt.Printf("  %d. %s\n", i+1, port)
	}
}
