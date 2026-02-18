package color

import (
	"fmt"
	"github.com/EdlinOrg/prominentcolor"
	"github.com/lucasb-eyer/go-colorful"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
)

// DominantColors returns up to `count` prominent hex colors (always 6‑digit).
func DominantColors(path string, count int) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	colors, err := prominentcolor.Kmeans(img)
	if err != nil {
		log.Println(colors)
		return nil, err
	}
	if len(colors) == 0 {
		return nil, fmt.Errorf("no colors extracted")
	}

	if len(colors) > count {
		colors = colors[:count]
	}

	hexs := make([]string, len(colors))
	for i, c := range colors {
		hexs[i] = fmt.Sprintf("#%02x%02x%02x",
			int(c.Color.R), int(c.Color.G), int(c.Color.B))
	}
	return hexs, nil
}

// luminance computes the relative luminance of a color as defined by WCAG.
// Input color components are expected to be in sRGB space [0,1].
func luminance(c colorful.Color) float64 {
	// Apply the sRGB transfer function to get linear values.
	linearize := func(v float64) float64 {
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r := linearize(c.R)
	g := linearize(c.G)
	b := linearize(c.B)

	// Relative luminance formula (WCAG)
	return 0.2126*r + 0.7152*g + 0.0722*b
}

// contrastRatio computes the WCAG contrast ratio between two colors.
func contrastRatio(c1, c2 colorful.Color) float64 {
	l1 := luminance(c1)
	l2 := luminance(c2)
	if l1 > l2 {
		return (l1 + 0.05) / (l2 + 0.05)
	}
	return (l2 + 0.05) / (l1 + 0.05)
}

// AdjustForDarkBackground ensures the color has sufficient contrast against a dark background.
// bg is the background color (e.g., "#1e1e2e"). If contrast < 4.5, we lighten the color.
func AdjustForDarkBackground(hex string, bg string) (string, error) {
	fg, err := colorful.Hex(hex)
	if err != nil {
		return "", err
	}
	background, err := colorful.Hex(bg)
	if err != nil {
		return "", err
	}

	// Check contrast
	if contrastRatio(fg, background) >= 4.5 {
		return hex, nil // already good
	}

	// Lighten gradually until contrast >= 4.5
	h, s, l := fg.Hsl()
	for l < 1.0 {
		l += 0.01 // increment lightness
		if l > 1.0 {
			l = 1.0
		}
		lightened := colorful.Hsl(h, s, l)
		if contrastRatio(lightened, background) >= 4.5 {
			return lightened.Hex(), nil
		}
	}
	// If we reach pure white, return white
	return "#ffffff", nil
}

// EnsureReadable takes a slice of colors and returns a new slice where each
// color intended for text (e.g., keys, values) has been adjusted for readability.
// For now, we assume all colors except maybe the first are used as text.
// But we adjust all for safety.
func EnsureReadable(colors []string, bg string) ([]string, error) {
	if len(colors) == 0 {
		return colors, nil
	}
	result := make([]string, len(colors))
	for i, c := range colors {
		adj, err := AdjustForDarkBackground(c, bg)
		if err != nil {
			return nil, err
		}
		result[i] = adj
	}
	return result, nil
}
