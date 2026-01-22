// Command deadpixels analyzes a dark frame image to detect dead pixels.
//
// Dead pixels appear as bright spots in images taken in complete darkness.
// This tool counts pixels above a brightness threshold.
//
// Usage:
//
//	deadpixels [flags] <image>
//
// Examples:
//
//	deadpixels dark_frame.png              # Count dead pixels (threshold 10)
//	deadpixels -threshold 20 dark.png      # Use higher threshold
//	deadpixels -coords dark.png            # Show coordinates of dead pixels
//	deadpixels -hot 50 dark.png            # Also show hot pixels (threshold 50)
package main

import (
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sort"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		threshold  int
		hotThresh  int
		showCoords bool
	)

	flag.IntVar(&threshold, "threshold", 10, "brightness threshold for dead pixels (0-255)")
	flag.IntVar(&hotThresh, "hot", 0, "threshold for hot pixels (brighter than dead)")
	flag.BoolVar(&showCoords, "coords", false, "show coordinates of dead pixels")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <image>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Analyze a dark frame to detect dead pixels.\n")
		fmt.Fprintf(os.Stderr, "Dead pixels appear bright in images taken in complete darkness.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if flag.NArg() < 1 {
		flag.Usage()
		return fmt.Errorf("image path required")
	}

	imagePath := flag.Arg(0)

	// Load image
	img, err := loadImage(imagePath)
	if err != nil {
		return fmt.Errorf("load image: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	totalPixels := width * height

	fmt.Printf("Image: %s (%dx%d, %d pixels)\n", imagePath, width, height, totalPixels)

	// Analyze pixels
	var deadPixels []pixel
	var hotPixels []pixel
	var maxBrightness uint8

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			brightness := getBrightness(img, x, y)

			if brightness > maxBrightness {
				maxBrightness = brightness
			}

			if int(brightness) >= threshold {
				deadPixels = append(deadPixels, pixel{x: x, y: y, value: brightness})
			}

			if hotThresh > 0 && int(brightness) >= hotThresh {
				hotPixels = append(hotPixels, pixel{x: x, y: y, value: brightness})
			}
		}
	}

	// Sort by brightness (brightest first)
	sort.Slice(deadPixels, func(i, j int) bool {
		return deadPixels[i].value > deadPixels[j].value
	})

	// Report results
	fmt.Printf("Threshold: %d\n", threshold)
	fmt.Printf("Max brightness: %d\n", maxBrightness)
	fmt.Printf("Dead pixels: %d (%.4f%%)\n", len(deadPixels), float64(len(deadPixels))*100/float64(totalPixels))

	if hotThresh > 0 {
		fmt.Printf("Hot pixels (>=%d): %d\n", hotThresh, len(hotPixels))
	}

	if showCoords && len(deadPixels) > 0 {
		fmt.Printf("\nDead pixel coordinates (sorted by brightness):\n")
		limit := len(deadPixels)
		if limit > 100 {
			limit = 100
			fmt.Printf("(showing first 100 of %d)\n", len(deadPixels))
		}
		for i := 0; i < limit; i++ {
			p := deadPixels[i]
			fmt.Printf("  (%d, %d) = %d\n", p.x, p.y, p.value)
		}
	}

	return nil
}

type pixel struct {
	x, y  int
	value uint8
}

func loadImage(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}

	return img, nil
}

func getBrightness(img image.Image, x, y int) uint8 {
	// Handle different image types efficiently
	switch m := img.(type) {
	case *image.Gray:
		return m.GrayAt(x, y).Y
	case *image.Gray16:
		return uint8(m.Gray16At(x, y).Y >> 8)
	case *image.RGBA:
		c := m.RGBAAt(x, y)
		// Luminance formula: 0.299*R + 0.587*G + 0.114*B
		return uint8((299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)) / 1000)
	case *image.NRGBA:
		c := m.NRGBAAt(x, y)
		return uint8((299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)) / 1000)
	default:
		// Fallback for other image types
		r, g, b, _ := img.At(x, y).RGBA()
		// RGBA returns 16-bit values, scale to 8-bit
		return uint8((299*(r>>8) + 587*(g>>8) + 114*(b>>8)) / 1000)
	}
}
