package fastfetch

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/tidwall/jsonc"
)

type FastfetchModule struct {
	ConfigPath string // path to fastfetch config file
}

func (m *FastfetchModule) Name() string {
	return "fastfetch"
}

// Detect checks if the fastfetch config file exists.
func (m *FastfetchModule) Detect() bool {
	if m.ConfigPath == "" {
		home, _ := os.UserHomeDir()
		m.ConfigPath = filepath.Join(home, ".config", "fastfetch", "config.jsonc")
	}
	_, err := os.Stat(m.ConfigPath)
	return err == nil
}

// Apply updates fastfetch config with the given colors.
// It expects at least 3 colors: first for logo color 1, second for logo color 2,
// third for display.keys/output/separator.
func (m *FastfetchModule) Apply(colors []string) error {
	if len(colors) < 3 {
		return fmt.Errorf("fastfetch module requires at least 3 colors, got %d", len(colors))
	}

	// Read config
	data, err := os.ReadFile(m.ConfigPath)
	if err != nil {
		return fmt.Errorf("failed to read fastfetch config: %w", err)
	}

	// Strip comments
	clean := jsonc.ToJSON(data)

	var cfg map[string]interface{}
	if err := json.Unmarshal(clean, &cfg); err != nil {
		return fmt.Errorf("failed to parse JSON: %w", err)
	}

	// Update logo.color
	logo, ok := cfg["logo"].(map[string]interface{})
	if !ok {
		logo = make(map[string]interface{})
		cfg["logo"] = logo
	}
	logoColor, ok := logo["color"].(map[string]interface{})
	if !ok {
		logoColor = make(map[string]interface{})
		logo["color"] = logoColor
	}
	logoColor["1"] = colors[0]
	logoColor["2"] = colors[1]

	// Update display.color
	display, ok := cfg["display"].(map[string]interface{})
	if !ok {
		display = make(map[string]interface{})
		cfg["display"] = display
	}
	displayColor, ok := display["color"].(map[string]interface{})
	if !ok {
		displayColor = make(map[string]interface{})
		display["color"] = displayColor
	}
	displayColor["keys"] = colors[1]
	displayColor["output"] = colors[2]
	displayColor["separator"] = colors[0]

	// Write back
	out, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}
	return os.WriteFile(m.ConfigPath, out, 0644)
}
