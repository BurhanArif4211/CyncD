package color

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/EdlinOrg/prominentcolor"
)

// DominantColors returns up to `count` most prominent colors in the image at `path`.
// Each color is returned as a hex string like "#rrggbb".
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

	// Use k-means with the default number of clusters = count
	// prominentcolor.Kmeans returns []prominentcolor.Color
	colors, err := prominentcolor.Kmeans(img)
	if err != nil {
		return nil, err
	}
	if len(colors) == 0 {
		return nil, fmt.Errorf("no colors extracted")
	}

	// Limit to requested count
	if len(colors) > count {
		colors = colors[:count]
	}

	hexs := make([]string, len(colors))
	for i, c := range colors {

		// prominentcolor.Color has R, G, B as floats 0-1
		hexs[i] = fmt.Sprintf("#%02x%02x%02x",
			int(c.Color.R*255), int(c.Color.G*255), int(c.Color.B*255))
	}
	return hexs, nil
}
