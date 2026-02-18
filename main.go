package main

import (
	"flag"
	"log"
	"time"

	"github.com/burhanarif4211/cyncd/color"
	"github.com/burhanarif4211/cyncd/modules"
	"github.com/burhanarif4211/cyncd/modules/fastfetch"
	"github.com/burhanarif4211/cyncd/modules/neofetch"
	"github.com/burhanarif4211/cyncd/modules/waybar"
	"github.com/burhanarif4211/cyncd/wallpaper"
)

// Register all built-in modules.
func init() {
	modules.Register(&fastfetch.FastfetchModule{})
	modules.Register(&neofetch.NeofetchModule{})
	modules.Register(&waybar.WaybarModule{})
}

func main() {
	var (
		oneshot     = flag.Bool("oneshot", false, "Run once and exit")
		daemon      = flag.Bool("daemon", false, "Run as daemon (poll for changes)")
		interval    = flag.Int("interval", 5, "Polling interval in seconds (daemon mode)")
		bgColor     = flag.String("bg", "#1e1e2e", "Terminal background color for contrast adjustment")
		modulesFlag = flag.String("modules", "all", "Comma-separated list of modules to enable (default: all detected)")
	)
	flag.Parse()

	// If a positional argument is given, treat it as a wallpaper path (oneshot)
	var wallpaperPath string
	if flag.NArg() > 0 {
		wallpaperPath = flag.Arg(0)
		*oneshot = true
	}

	// Determine which modules to run
	var activeModules []modules.Module
	if *modulesFlag == "all" {
		activeModules = modules.DetectActive()
	} else {
		// TODO: parse comma list and filter from registry
		log.Fatal("Module selection not yet implemented")
	}
	if len(activeModules) == 0 {
		log.Println("No supported modules detected. Exiting.")
		return
	}
	log.Printf("Active modules: %v", moduleNames(activeModules))

	// Mode selection
	if *oneshot {
		if wallpaperPath == "" {
			mgr, err := wallpaper.DetectRunning()
			if err != nil {
				log.Fatalf("No wallpaper path provided and no running manager detected: %v", err)
			}
			wallpaperPath, err = mgr.GetCurrentPath()
			if err != nil {
				log.Fatalf("Failed to get current wallpaper from %s: %v", mgr.Name(), err)
			}
			log.Printf("Detected wallpaper from %s: %s", mgr.Name(), wallpaperPath)
		}
		if err := updateFromPath(wallpaperPath, *bgColor, activeModules); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *daemon {
		mgr, err := wallpaper.DetectRunning()
		if err != nil {
			log.Fatalf("No supported wallpaper manager running: %v", err)
		}
		log.Printf("Starting daemon, monitoring %s", mgr.Name())

		var lastPath string
		for {
			currentPath, err := mgr.GetCurrentPath()
			if err != nil {
				log.Printf("Error getting wallpaper path: %v", err)
			} else if currentPath != lastPath {
				log.Printf("Wallpaper changed: %s", currentPath)
				if err := updateFromPath(currentPath, *bgColor, activeModules); err != nil {
					log.Printf("Update failed: %v", err)
				} else {
					lastPath = currentPath
				}
			}
			time.Sleep(time.Duration(*interval) * time.Second)
		}
	}

	flag.Usage()
}

// updateFromPath extracts colors, adjusts them for readability, and applies to modules.
func updateFromPath(path, bg string, modules []modules.Module) error {
	// Extract up to 3 dominant colors
	rawColors, err := color.DominantColors(path, 3)
	if err != nil {
		return err
	}
	log.Printf("Extracted colors: %v", rawColors)

	// Adjust for readability on dark background
	adjusted, err := color.EnsureReadable(rawColors, bg)
	if err != nil {
		return err
	}
	log.Printf("Adjusted colors: %v", adjusted)

	// Apply to each module
	for _, m := range modules {
		if err := m.Apply(adjusted); err != nil {
			log.Printf("Error applying to %s: %v", m.Name(), err)
		} else {
			log.Printf("Successfully updated %s", m.Name())
		}
	}
	return nil
}

func moduleNames(modules []modules.Module) []string {
	names := make([]string, len(modules))
	for i, m := range modules {
		names[i] = m.Name()
	}
	return names
}
