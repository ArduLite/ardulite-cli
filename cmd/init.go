package cmd

import (
	"ardulite-cli/internal/color"
	"embed"
	"encoding/json"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

// Board configuration presets
type BoardConfig struct {
	Board       string `json:"board"`
	MCU         string `json:"mcu"`
	Programmer  string `json:"programmer"`
	Baud        int    `json:"baud"`
	BaudMonitor int    `json:"baudMonitor"`
}

var boardConfigs = map[string]BoardConfig{
	"uno": {
		Board:       "arduino:avr:uno",
		MCU:         "atmega328p",
		Programmer:  "arduino",
		Baud:        115200,
		BaudMonitor: 9600,
	},
	"nano": {
		Board:       "arduino:avr:nano",
		MCU:         "atmega328p",
		Programmer:  "arduino",
		Baud:        115200,
		BaudMonitor: 9600,
	},
	"nano-old": {
		Board:       "arduino:avr:nano:cpu=atmega328old",
		MCU:         "atmega328p",
		Programmer:  "arduino",
		Baud:        57600,
		BaudMonitor: 9600,
	},
}

// ----- EMBED TEMPLATE FILES -----
//
//go:embed templates/src/main.cpp
var mainCpp []byte

//go:embed templates/lite.json
var liteJSON []byte

//go:embed templates/README.md
var readmeMD []byte

//go:embed templates/core
var coreFS embed.FS

func Init(projName string, boardType string, openVSCode bool) {
	if projName == "" {
		log.Fatal("Usage: lite init <project-name> [board-type] [open]")
	}

	// Validate board type
	if boardType == "" {
		boardType = "uno"
	}
	boardCfg, ok := boardConfigs[boardType]
	if !ok {
		color.Errorf("Unknown board type: %s", boardType)
		color.Info("Available boards: uno, nano, nano-old")
		log.Fatal("Invalid board type")
	}

	color.Infof("Initializing %s project for %s", projName, boardType)

	targetDir := filepath.Join(".", projName)
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		log.Fatal("Gagal buat folder proyek:", err)
	}
	color.Success("Project folder created: " + targetDir)

	// Create folder structure
	folders := []string{"src", "lib", "core"}
	for _, folder := range folders {
		folderPath := filepath.Join(targetDir, folder)
		if err := os.MkdirAll(folderPath, 0755); err != nil {
			log.Fatal("Gagal buat folder", folder, ":", err)
		}
		color.Success("Created folder: " + folder)
	}

	// Create files
	files := map[string][]byte{
		"src/main.cpp": mainCpp,
		"README.md":    readmeMD,
	}

	for name, data := range files {
		path := filepath.Join(targetDir, name)
		if err := os.WriteFile(path, data, 0644); err != nil {
			log.Fatal("Gagal buat file", name, ":", err)
		}
		color.Success("Created file: " + name)
	}

	// Create lite.json with board-specific config
	liteJsonPath := filepath.Join(targetDir, "lite.json")
	configData := map[string]interface{}{
		"board":       boardCfg.Board,
		"mcu":         boardCfg.MCU,
		"port":        "",
		"baud":        boardCfg.Baud,
		"baudMonitor": boardCfg.BaudMonitor,
		"programmer":  boardCfg.Programmer,
		"source":      "src/main.cpp",
	}

	jsonData, jsonErr := json.MarshalIndent(configData, "", "  ")
	if jsonErr != nil {
		log.Fatal("Gagal generate lite.json:", jsonErr)
	}
	if writeErr := os.WriteFile(liteJsonPath, jsonData, 0644); writeErr != nil {
		log.Fatal("Gagal buat file lite.json:", writeErr)
	}
	color.Success("Created file: lite.json")

	// Copy core folder files
	corePath := filepath.Join(targetDir, "core")
	err := fs.WalkDir(coreFS, "templates/core", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel("templates/core", path)
		targetPath := filepath.Join(corePath, relPath)

		if d.IsDir() {
			return os.MkdirAll(targetPath, 0755)
		}

		// Read file from embedded FS
		data, err := fs.ReadFile(coreFS, path)
		if err != nil {
			return err
		}

		if err := os.WriteFile(targetPath, data, 0644); err != nil {
			return err
		}
		color.Success("Copied: " + filepath.Join("core", relPath))
		return nil
	})
	if err != nil {
		log.Fatal("Gagal copy core files:", err)
	}

	color.Header("\n[Lite] Project " + projName + " initialized successfully!")

	// Open VS Code if requested
	if openVSCode {
		color.Info("Opening project in VS Code...")
		cmd := exec.Command("code", targetDir)
		if err := cmd.Start(); err != nil {
			color.Warning("Could not open VS Code. Make sure 'code' command is available.")
			color.Info("You can open it manually with: code " + projName)
		} else {
			color.Success("VS Code opened!")
		}
	}
}
