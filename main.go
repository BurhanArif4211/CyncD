package main

import (
	"flag"
	"log"
	"time"

	"github.com/burhanarif4211/cyncd/color"
	"github.com/burhanarif4211/cyncd/config"
	"github.com/burhanarif4211/cyncd/wallpaper"
)

func main() {
	var (
		oneshot  = flag.Bool("oneshot", false, "Run once and exit")
		daemon   = flag.Bool("daemon", false, "Run as daemon (poll for changes)")
		interval = flag.Int("interval", 5, "Polling interval in seconds (daemon mode)")
		//		configPath  = flag.String("config", "~/.config/fastfetch/config.jsonc", "Fastfetch config file")
	)
	flag.Parse()

	// If a positional argument is given, treat it as a wallpaper path (oneshot)
	var wallpaperPath string
	if flag.NArg() > 0 {
		wallpaperPath = flag.Arg(0)
		*oneshot = true
	}

	// Mode selection
	if *oneshot {
		// If no path was given on command line, try to detect it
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
		// Run one-shot update
		if err := updateFromPath(wallpaperPath); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *daemon {
		// Daemon mode: detect manager and poll for changes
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
				if err := updateFromPath(currentPath); err != nil {
					log.Printf("Update failed: %v", err)
				} else {
					lastPath = currentPath
				}
			}
			time.Sleep(time.Duration(*interval) * time.Second)
		}
	}

	// No mode specified – show usage
	flag.Usage()
}

// updateFromPath extracts dominant colors from the image and updates fastfetch config.
func updateFromPath(path string) error {
	// Get up to 3 dominant colors
	colors, err := color.DominantColors(path, 3)
	if err != nil {
		return err
	}
	log.Printf("Extracted colors: %v", colors)

	// Pass to config editor (placeholder)
	return config.UpdateFastfetch(colors)
}

//package main
//
//import (
//	"errors"
//	"fmt"
//	"os"
//	"os/exec"
//	"strings"
//)
//
//func getSwaybgPath() (string, error) {
//	cmd := exec.Command("pgrep", "swaybg")
//	pid, err := cmd.Output()
//	if err != nil {
//		return "", err
//	}
//	cmdline, _ := os.ReadFile(fmt.Sprintf("/proc/%s/cmdline", strings.TrimSpace(string(pid))))
//	parts := strings.Split(string(cmdline), "\x00")
//	for i, part := range parts {
//		if part == "-i" && i+1 < len(parts) {
//			return parts[i+1], nil
//		}
//	}
//	return "", errors.New("no -i argument found")
//}
//func main() {
//	s, e := getSwaybgPath()
//	if e != nil {
//		return
//	}
//	fmt.Println(s)
//}
