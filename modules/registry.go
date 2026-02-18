package modules

var registry []Module

// Register adds a module to the global registry.
func Register(m Module) {
	registry = append(registry, m)
}

// GetAll returns all registered modules.
func GetAll() []Module {
	return registry
}

// DetectActive returns a slice of modules that are active (Detect() == true).
func DetectActive() []Module {
	var active []Module
	for _, m := range registry {
		if m.Detect() {
			active = append(active, m)
		}
	}
	return active
}
