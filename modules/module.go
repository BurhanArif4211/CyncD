package modules

// Module defines the interface for all configuration updaters.
type Module interface {
	// Name returns the display name of the tool (e.g., "fastfetch").
	Name() string

	// Apply updates the tool's configuration with the given colors.
	// colors is a slice of hex strings (at least 3).
	Apply(colors []string) error

	// Detect returns true if the tool appears to be installed/configured.
	Detect() bool
}
