package wallpaper

// WallpaperManager defines the methods any wallpaper backend must implement.
type WallpaperManager interface {
	// Name returns the display name of the manager (e.g., "swaybg").
	Name() string

	// GetCurrentPath returns the absolute path to the current wallpaper image.
	GetCurrentPath() (string, error)

	// WatchChanges should start monitoring for wallpaper changes and send
	// the new path on the returned channel. For simple polling, you can
	// implement this by calling GetCurrentPath periodically and comparing.
	// We'll start with polling in the main loop, so this method is optional.
	WatchChanges() (<-chan string, error)
}
