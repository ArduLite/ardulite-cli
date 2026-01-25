package color

import (
	"fmt"

	"github.com/fatih/color"
)

var (
	// Color functions
	Green   = color.New(color.FgGreen).SprintFunc()
	Red     = color.New(color.FgRed).SprintFunc()
	Yellow  = color.New(color.FgYellow).SprintFunc()
	Blue    = color.New(color.FgBlue).SprintFunc()
	Cyan    = color.New(color.FgCyan).SprintFunc()
	Magenta = color.New(color.FgMagenta).SprintFunc()

	// Bold + Color
	GreenBold  = color.New(color.FgGreen, color.Bold).SprintFunc()
	RedBold    = color.New(color.FgRed, color.Bold).SprintFunc()
	YellowBold = color.New(color.FgYellow, color.Bold).SprintFunc()
	BlueBold   = color.New(color.FgBlue, color.Bold).SprintFunc()
	CyanBold   = color.New(color.FgCyan, color.Bold).SprintFunc()
)

// Info prints info message in blue
func Info(msg string) {
	fmt.Println(Blue("[*] " + msg))
}

// Success prints success message in green
func Success(msg string) {
	fmt.Println(Green("[OK] " + msg))
}

// Error prints error message in red
func Error(msg string) {
	fmt.Println(Red("[ERROR] " + msg))
}

// Warning prints warning message in yellow
func Warning(msg string) {
	fmt.Println(Yellow("[WARN] " + msg))
}

// Infof prints formatted info message in blue
func Infof(format string, args ...interface{}) {
	fmt.Printf(Blue("[*] "+format+"\n"), args...)
}

// Successf prints formatted success message in green
func Successf(format string, args ...interface{}) {
	fmt.Printf(Green("[OK] "+format+"\n"), args...)
}

// Errorf prints formatted error message in red
func Errorf(format string, args ...interface{}) {
	fmt.Printf(Red("[ERROR] "+format+"\n"), args...)
}

// Warningf prints formatted warning message in yellow
func Warningf(format string, args ...interface{}) {
	fmt.Printf(Yellow("[WARN] "+format+"\n"), args...)
}

// Header prints header message in cyan bold
func Header(msg string) {
	fmt.Println(CyanBold(msg))
}
