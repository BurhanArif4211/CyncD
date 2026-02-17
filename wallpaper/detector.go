package wallpaper

import (
	"errors"
)

// DetectRunning returns the first wallpaper manager that appears to be running.
func DetectRunning() (WallpaperManager, error) {
	// Try swaybg first
	sway := &Swaybg{}
	if path, err := sway.GetCurrentPath(); err == nil && path != "" {
		return sway, nil
	}

	// In the future, add other managers here (hyprpaper, swww, etc.)

	return nil, errors.New("no supported wallpaper manager found running")
}
