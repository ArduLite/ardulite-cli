package main

import (
	"fmt"
	"os"

	"ardulite-cli/cmd"

	"github.com/fatih/color"
)

func main() {
	if len(os.Args) < 2 {
		help()
		return
	}

	switch os.Args[1] {
	case "build":
		cmd.Build()
	case "upload":
		cmd.Upload()
	case "monitor":
		cmd.Monitor()
	case "size":
		cmd.Size()
	case "init":
		projName := ""
		boardType := "uno"
		openVSCode := false

		if len(os.Args) >= 3 {
			projName = os.Args[2]
		}
		if len(os.Args) >= 4 {
			// Check if arg 4 is board type or "open" flag
			arg4 := os.Args[3]
			if arg4 == "open" || arg4 == "--open" || arg4 == "-o" {
				openVSCode = true
			} else {
				boardType = arg4
			}
		}
		if len(os.Args) >= 5 {
			// Check if arg 5 is "open" flag
			arg5 := os.Args[4]
			if arg5 == "open" || arg5 == "--open" || arg5 == "-o" {
				openVSCode = true
			}
		}
		cmd.Init(projName, boardType, openVSCode)
	case "port":
		if len(os.Args) >= 3 && os.Args[2] == "list" {
			cmd.PortList()
		} else {
			help()
		}
	default:
		help()
	}
}

func help() {
	color.Cyan("ArduLite CLI")
	fmt.Println("")
	color.Yellow("Usage:")
	fmt.Println("  lite build")
	fmt.Println("  lite upload")
	fmt.Println("  lite monitor")
	fmt.Println("  lite size")
	fmt.Println("  lite init <project-name> [board-type] [open]")
	fmt.Println("  lite port list")
	fmt.Println("")
	color.Yellow("Board types (for init):")
	fmt.Println("  uno         - Arduino UNO (default)")
	fmt.Println("  nano        - Arduino Nano (new bootloader)")
	fmt.Println("  nano-old    - Arduino Nano (old bootloader)")
	fmt.Println("")
	color.Yellow("Options (for init):")
	fmt.Println("  open, --open, -o  - Open VS Code after init")
}
