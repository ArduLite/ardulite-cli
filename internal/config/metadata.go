package config

import (
	"ardulite-cli/internal/color"
	"bufio"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// ParseSourceMetadata membaca metadata dari comment di source code
// Format: // LITE: key=value, key=value
func ParseSourceMetadata(sourceFile string) map[string]interface{} {
	metadata := make(map[string]interface{})

	file, err := os.Open(sourceFile)
	if err != nil {
		return metadata
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		// Cari pattern: // LITE: key=value, key=value
		if strings.Contains(line, "// LITE:") {
			// Extract key-value pairs
			pattern := `// LITE:\s*(.*)`
			re := regexp.MustCompile(pattern)
			matches := re.FindStringSubmatch(line)
			if len(matches) > 1 {
				kvString := matches[1]
				pairs := strings.Split(kvString, ",")
				for _, pair := range pairs {
					pair = strings.TrimSpace(pair)
					kv := strings.Split(pair, "=")
					if len(kv) == 2 {
						key := strings.TrimSpace(kv[0])
						value := strings.TrimSpace(kv[1])

						// Type conversion
						switch key {
						case "port":
							metadata["port"] = value
						case "baud":
							if baud, err := strconv.Atoi(value); err == nil {
								metadata["baud"] = baud
							}
						case "mcu":
							metadata["mcu"] = value
						case "programmer":
							metadata["programmer"] = value
						}
					}
				}
			}
		}
	}

	if len(metadata) > 0 {
		color.Successf("Found metadata in source code: %v", metadata)
	}

	return metadata
}

// MergeMetadata merges source code metadata into config
// Source metadata takes precedence
func MergeMetadata(cfg *Config, metadata map[string]interface{}) {
	if port, ok := metadata["port"].(string); ok && port != "" {
		cfg.Port = port
	}
	if baud, ok := metadata["baud"].(int); ok && baud > 0 {
		cfg.Baud = baud
	}
	if mcu, ok := metadata["mcu"].(string); ok && mcu != "" {
		cfg.MCU = mcu
	}
	if programmer, ok := metadata["programmer"].(string); ok && programmer != "" {
		cfg.Programmer = programmer
	}
}
