package neofetch

import (
	"fmt"
	"os"
	"path/filepath"
)

type NeofetchModule struct {
	ConfigPath string // typically ~/.config/neofetch/config.conf
}

func (m *NeofetchModule) Name() string {
	return "neofetch"
}

func (m *NeofetchModule) Detect() bool {
	if m.ConfigPath == "" {
		home, _ := os.UserHomeDir()
		m.ConfigPath = filepath.Join(home, ".config", "neofetch", "config.conf")
	}
	_, err := os.Stat(m.ConfigPath)
	return err == nil
}

func (m *NeofetchModule) Apply(colors []string) error {
	// TODO: Implement neofetch config update.
	// Neofetch uses a shell script config; we'd need to parse and modify variables.
	// For now, just print.
	fmt.Println("Neofetch module not yet implemented")
	return nil
}
