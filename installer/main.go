package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/fatih/color"
)

//go:embed lite.exe
var liteBinary []byte

func main() {
	color.Cyan("[ArduLite Installer] Starting installation...\n")

	// Check if running as admin, if not restart with admin
	if !isAdmin() {
		color.Yellow("[!] Requesting administrator privileges...")
		runAsAdmin()
		return
	}

	color.Green("[OK] Running with administrator privileges\n")

	// Tentukan folder install
	targetDir := `C:\Program Files\ArduLite`
	if runtime.GOOS != "windows" {
		log.Fatal("Installer hanya untuk Windows")
	}

	// Create installation directory
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		log.Fatal("Gagal buat folder target:", err)
	}
	color.Green("[OK] Created directory: " + targetDir)

	// Copy lite CLI binary ke folder
	litePath := filepath.Join(targetDir, "lite.exe")
	if err := os.WriteFile(litePath, liteBinary, 0755); err != nil {
		log.Fatal("Gagal copy lite.exe:", err)
	}
	color.Green("[OK] ArduLite CLI copied to " + litePath)

	// Cek Scoop
	color.Yellow("\n[*] Checking for Scoop...")
	if !hasCommand("scoop") {
		color.Yellow("[!] Scoop not found. Installing...")
		installScoop()
		color.Green("[OK] Scoop installed successfully")
	} else {
		color.Green("[OK] Scoop detected")
	}

	// Install avr-gcc dan avrdude via Scoop
	color.Yellow("\n[*] Installing AVR toolchain via Scoop...")
	runCommand("scoop", "bucket", "add", "extras")
	runCommand("scoop", "install", "avr-gcc")
	runCommand("scoop", "install", "avrdude")
	color.Green("[OK] AVR toolchain installed successfully")

	// Add Lite folder to User PATH
	color.Yellow("\n[*] Adding ArduLite to PATH...")
	addToUserPath(targetDir)
	color.Green("[OK] Added ArduLite to PATH")

	// Final message
	color.Cyan("\n" + strings.Repeat("=", 50))
	color.Cyan("[ArduLite Installer] Installation complete!")
	color.Cyan(strings.Repeat("=", 50))
	fmt.Println("\n[OK] ArduLite CLI is installed and ready to use")
	fmt.Println("[OK] AVR toolchain (avr-gcc, avrdude) is installed")
	fmt.Println("[OK] ArduLite is added to your PATH\n")
	fmt.Println("Next steps:")
	fmt.Println("1. Restart your terminal or run: $env:Path = [System.Environment]::GetEnvironmentVariable('Path','User')")
	fmt.Println("2. Try: lite --version")
	fmt.Println("3. Create your first project: lite init MyProject\n")
	fmt.Println("Press Enter to exit...")
	fmt.Scanln()
}

// Check if running with admin privileges
func isAdmin() bool {
	cmd := exec.Command("net", "session")
	err := cmd.Run()
	return err == nil
}

// Restart the program with admin privileges using PowerShell
func runAsAdmin() {
	exe, _ := os.Executable()

	psCmd := fmt.Sprintf(`Start-Process -FilePath '%s' -Verb RunAs`, strings.ReplaceAll(exe, `\`, `\\`))
	cmd := exec.Command("powershell", "-NoProfile", "-Command", psCmd)

	if err := cmd.Start(); err != nil {
		log.Fatal("Failed to elevate privileges:", err)
	}
}

func hasCommand(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}

func runCommand(name string, args ...string) {
	c := exec.Command(name, args...)
	c.Stdout = os.Stdout
	c.Stderr = os.Stderr
	if err := c.Run(); err != nil {
		color.Red(fmt.Sprintf("[!] Error running %s: %v", name, err))
		log.Fatal(err)
	}
}

func installScoop() {
	psCmd := `Set-ExecutionPolicy RemoteSigned -Scope CurrentUser -Force; irm get.scoop.sh | iex`
	cmd := exec.Command("powershell", "-NoProfile", "-Command", psCmd)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		color.Red(fmt.Sprintf("[!] Failed to install Scoop: %v", err))
		log.Fatal("Failed to install Scoop:", err)
	}
}

func addToUserPath(folder string) {
	cmd := exec.Command("powershell",
		"-NoProfile",
		"-Command",
		fmt.Sprintf(`[Environment]::SetEnvironmentVariable("PATH", "$env:PATH;%s", "User")`, folder))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		color.Red(fmt.Sprintf("[!] Failed to add ArduLite to PATH: %v", err))
		log.Fatal("Failed to add ArduLite to PATH:", err)
	}
}
