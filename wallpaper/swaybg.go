package wallpaper

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Swaybg struct{}

func (s *Swaybg) Name() string {
	return "swaybg"
}

// GetCurrentPath reads the command line of the running swaybg process
// and extracts the path after the -i flag.
func (s *Swaybg) GetCurrentPath() (string, error) {
	// Find swaybg PID
	cmd := exec.Command("pgrep", "swaybg")
	pidBytes, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("swaybg not running: %w", err)
	}
	pid := strings.TrimSpace(string(pidBytes))

	// Read /proc/<pid>/cmdline
	cmdline, err := os.ReadFile(fmt.Sprintf("/proc/%s/cmdline", pid))
	if err != nil {
		return "", fmt.Errorf("failed to read cmdline: %w", err)
	}

	// cmdline is null-separated
	parts := bytes.Split(cmdline, []byte{0})
	for i, part := range parts {
		if string(part) == "-i" && i+1 < len(parts) {
			return string(parts[i+1]), nil
		}
	}
	return "", fmt.Errorf("no -i argument found in swaybg cmdline")
}

// WatchChanges not implemented; we'll use polling in main.
func (s *Swaybg) WatchChanges() (<-chan string, error) {
	return nil, fmt.Errorf("WatchChanges not implemented for swaybg")
}
