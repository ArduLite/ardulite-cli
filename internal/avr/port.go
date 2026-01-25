package avr

import (
	"ardulite-cli/internal/color"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// DetectPorts mencari semua serial port yang available
func DetectPorts() []string {
	if runtime.GOOS == "windows" {
		return detectPortsWindows()
	} else if runtime.GOOS == "linux" {
		return detectPortsLinux()
	} else if runtime.GOOS == "darwin" {
		return detectPortsDarwin()
	}
	log.Fatal("Unsupported OS for port detection")
	return []string{}
}

// isUSBPort checks if a port is a USB port
func isUSBPort(port string) bool {
	if runtime.GOOS == "windows" {
		// Windows: USB ports usually contain "USB" or "Serial" in device info
		// For simplicity, assume COM ports are potential USB
		// Better detection would require WMI queries
		return true
	} else if runtime.GOOS == "linux" {
		// Linux: USB ports are ttyUSB* and ttyACM*
		return strings.HasPrefix(port, "/dev/ttyUSB") || strings.HasPrefix(port, "/dev/ttyACM")
	} else if runtime.GOOS == "darwin" {
		// macOS: USB ports contain "usbserial"
		return strings.Contains(port, "usbserial")
	}
	return false
}

// prioritizeUSBPorts sorts ports, USB first
func prioritizeUSBPorts(ports []string) []string {
	var usbPorts, otherPorts []string

	for _, port := range ports {
		if isUSBPort(port) {
			usbPorts = append(usbPorts, port)
		} else {
			otherPorts = append(otherPorts, port)
		}
	}

	// Return USB ports first, then others
	return append(usbPorts, otherPorts...)
}

// detectPortsWindows mencari semua COM port di Windows menggunakan PowerShell
func detectPortsWindows() []string {
	var ports []string

	// Gunakan PowerShell untuk get semua available ports dengan device info
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		`Get-WmiObject -Class Win32_SerialPort -ErrorAction SilentlyContinue | Select-Object -ExpandProperty DeviceID`)

	output, err := cmd.Output()
	if err != nil {
		// Fallback: gunakan GetPortNames
		cmd = exec.Command("powershell", "-NoProfile", "-Command",
			"[System.IO.Ports.SerialPort]::GetPortNames()")
		output, _ = cmd.Output()
	}

	// Parse ports
	if len(output) > 0 {
		portList := strings.Split(strings.TrimSpace(string(output)), "\n")
		for _, port := range portList {
			port = strings.TrimSpace(port)
			if port != "" {
				ports = append(ports, port)
			}
		}
	}

	// Fallback: try manual COM3-COM20
	if len(ports) == 0 {
		color.Warning("Could not query ports via PowerShell, trying manual detection...")
		for i := 3; i <= 20; i++ {
			port := fmt.Sprintf("COM%d", i)
			file, err := os.Open(port)
			if err == nil {
				file.Close()
				ports = append(ports, port)
			}
		}
	}

	if len(ports) == 0 {
		log.Fatal("No Arduino detected. Check connection and try manual port in lite.json")
	}

	// Prioritize USB ports
	ports = prioritizeUSBPorts(ports)
	color.Infof("Detected %d port(s): %v", len(ports), ports)
	return ports
}

// detectPortsLinux mencari semua /dev/ttyUSB* atau /dev/ttyACM* di Linux
func detectPortsLinux() []string {
	var ports []string
	patterns := []string{"/dev/ttyUSB*", "/dev/ttyACM*"}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err == nil {
			ports = append(ports, matches...)
		}
	}

	if len(ports) == 0 {
		log.Fatal("No Arduino detected. Check connection and try manual port in lite.json")
	}

	// Sort by USB priority (already prioritized by pattern order)
	ports = prioritizeUSBPorts(ports)
	color.Infof("Detected %d port(s): %v", len(ports), ports)
	return ports
}

// detectPortsDarwin mencari semua /dev/cu.* di macOS
func detectPortsDarwin() []string {
	var ports []string
	pattern := "/dev/cu.*"
	matches, err := filepath.Glob(pattern)
	if err != nil || len(matches) == 0 {
		log.Fatal("No Arduino detected. Check connection and try manual port in lite.json")
	}

	// Filter out Bluetooth ports
	for _, port := range matches {
		if !strings.Contains(port, "Bluetooth") {
			ports = append(ports, port)
		}
	}

	if len(ports) == 0 {
		log.Fatal("No Arduino detected. Check connection and try manual port in lite.json")
	}

	// Prioritize USB ports
	ports = prioritizeUSBPorts(ports)
	color.Infof("Detected %d port(s): %v", len(ports), ports)
	return ports
}

// GetPort returns port from config or auto-detect single port (prioritize USB)
func GetPort(configPort string) string {
	if configPort != "" && isValidPort(configPort) {
		return configPort
	}

	color.Info("Port not specified, auto-detecting...")
	ports := DetectPorts()
	if len(ports) > 0 {
		// Ports are already prioritized by DetectPorts
		selectedPort := ports[0]
		if isUSBPort(selectedPort) {
			color.Successf("Selected USB port: %s", selectedPort)
		} else {
			color.Infof("Selected port: %s", selectedPort)
		}
		return selectedPort
	}
	log.Fatal("No ports detected")
	return ""
}

// GetPorts returns ports from config or auto-detect multiple ports (USB first)
func GetPorts(configPort string) []string {
	if configPort != "" && isValidPort(configPort) {
		return []string{configPort}
	}

	color.Info("Port not specified, auto-detecting...")
	return DetectPorts()
}

// isValidPort checks if port format is valid
func isValidPort(port string) bool {
	if runtime.GOOS == "windows" {
		// COM1-COM999
		matched, _ := regexp.MatchString(`^COM\d+$`, port)
		return matched
	}
	// Unix-like
	matched, _ := regexp.MatchString(`^/dev/tty.*`, port)
	return matched
}

// ListPorts returns available ports without printing to stdout
func ListPorts() []string {
	if runtime.GOOS == "windows" {
		return listPortsWindows()
	} else if runtime.GOOS == "linux" {
		return listPortsLinux()
	} else if runtime.GOOS == "darwin" {
		return listPortsDarwin()
	}
	return []string{}
}

// listPortsWindows returns available COM ports
func listPortsWindows() []string {
	var ports []string
	cmd := exec.Command("powershell", "-NoProfile", "-Command",
		"[System.IO.Ports.SerialPort]::GetPortNames()")

	output, err := cmd.Output()
	if err != nil {
		return []string{}
	}

	portList := strings.Split(strings.TrimSpace(string(output)), "\n")
	for _, port := range portList {
		port = strings.TrimSpace(port)
		if port != "" {
			ports = append(ports, port)
		}
	}
	return ports
}

// listPortsLinux returns available /dev/ttyUSB* or /dev/ttyACM*
func listPortsLinux() []string {
	var ports []string
	patterns := []string{"/dev/ttyUSB*", "/dev/ttyACM*"}

	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err == nil {
			ports = append(ports, matches...)
		}
	}
	return ports
}

// listPortsDarwin returns available /dev/cu.* ports
func listPortsDarwin() []string {
	var ports []string
	pattern := "/dev/cu.*"
	matches, err := filepath.Glob(pattern)
	if err != nil {
		return []string{}
	}

	// Filter out Bluetooth ports
	for _, port := range matches {
		if !strings.Contains(port, "Bluetooth") {
			ports = append(ports, port)
		}
	}
	return ports
}
