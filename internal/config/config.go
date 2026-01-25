package config

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	Board       string `json:"board"`
	Port        string `json:"port"`
	Baud        int    `json:"baud"`
	BaudMonitor int    `json:"baudMonitor"`
	Programmer  string `json:"programmer"`
	MCU         string `json:"mcu"`
	Source      string `json:"source"`
}

func Load() Config {
	file, err := os.ReadFile("lite.json")
	if err != nil {
		log.Fatal("lite.json not found")
	}

	var cfg Config
	if err := json.Unmarshal(file, &cfg); err != nil {
		log.Fatal("invalid lite.json")
	}

	// Parse metadata from source code
	metadata := ParseSourceMetadata(cfg.Source)
	if len(metadata) > 0 {
		MergeMetadata(&cfg, metadata)
	}

	return cfg
}

// SavePort updates the port field in lite.json
func SavePort(port string) error {
	cfg := Load()
	cfg.Port = port

	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile("lite.json", data, 0644)
}
