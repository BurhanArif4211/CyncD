package waybar

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

type WaybarModule struct {
	ConfigPath string // path to style.css (default ~/.config/waybar/style.css)
}

func (m *WaybarModule) Name() string {
	return "waybar"
}

// Detect checks if the waybar style.css exists.
func (m *WaybarModule) Detect() bool {
	if m.ConfigPath == "" {
		home, _ := os.UserHomeDir()
		m.ConfigPath = filepath.Join(home, ".config", "waybar", "style.css")
	}
	_, err := os.Stat(m.ConfigPath)
	return err == nil
}

func restartWaybar() error {
	// Kill the existing Waybar instance
	if err := exec.Command("pkill", "waybar").Run(); err != nil {
		return fmt.Errorf("failed to kill Waybar: %w", err)
	}

	// Start a new Waybar instance (adjust the path if necessary)
	cmd := exec.Command("waybar")
	return cmd.Start()
}

// Apply updates the waybar CSS file with the given colors.
// It expects at least 2 colors: first for accent, second for surface.
// The file is expected to contain lines like:
//
//	@define-color accent #ffffff;
//	@define-color surface #313244;
//
// We replace the hex values in place.
func (m *WaybarModule) Apply(colors []string) error {
	if len(colors) < 2 {
		return fmt.Errorf("waybar module requires at least 2 colors, got %d", len(colors))
	}

	// Read the file
	file, err := os.Open(m.ConfigPath)
	if err != nil {
		return fmt.Errorf("failed to open waybar style.css: %w", err)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	// Regex to match @define-color lines and capture the variable name and hex value.
	// Example: @define-color accent #ffaa00;
	re := regexp.MustCompile(`^\s*@define-color\s+([a-zA-Z0-9_-]+)\s+(#[0-9a-fA-F]{6}|#[0-9a-fA-F]{3})\s*;`)

	for scanner.Scan() {
		line := scanner.Text()
		matches := re.FindStringSubmatch(line)
		if len(matches) == 3 {
			varName := matches[1]
			// oldHex := matches[2] // not used
			switch varName {
			case "accent":
				line = strings.Replace(line, matches[2], colors[0], 1)
			case "surface":
				line = strings.Replace(line, matches[2], colors[1], 1)
			case "bg":
				line = strings.Replace(line, matches[2], colors[2], 1)
			}
		}
		lines = append(lines, line)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	// Write back
	out, err := os.Create(m.ConfigPath)
	if err != nil {
		return fmt.Errorf("failed to write style.css: %w", err)
	}
	defer out.Close()

	writer := bufio.NewWriter(out)
	for _, line := range lines {
		fmt.Fprintln(writer, line)
	}
	// reload waybar
	restartWaybar()
	return writer.Flush()
}
