package main

import (
	"math"
	"sort"
)

// defectPixel represents a detected defective pixel with its location and properties.
type defectPixel struct {
	X              int
	Y              int
	Brightness     uint8
	CenterDistance float64
	FirstExposure  int // Index of first exposure where pixel was detected (lower = worse defect)
}

// sortPixelsByCenter sorts pixels by distance from image center (ascending),
// with brightness as tiebreaker (descending). Returns the sorted slice.
func sortPixelsByCenter(pixels []defectPixel, imgWidth, imgHeight int) []defectPixel {
	centerX := float64(imgWidth) / 2
	centerY := float64(imgHeight) / 2

	// Calculate center distance for each pixel
	for i := range pixels {
		pixels[i].CenterDistance = math.Sqrt(
			math.Pow(float64(pixels[i].X)-centerX, 2) +
				math.Pow(float64(pixels[i].Y)-centerY, 2),
		)
	}

	// Sort by center distance (ascending), then brightness (descending)
	sort.Slice(pixels, func(i, j int) bool {
		if pixels[i].CenterDistance < pixels[j].CenterDistance {
			return true
		}
		if pixels[i].CenterDistance > pixels[j].CenterDistance {
			return false
		}
		return pixels[i].Brightness > pixels[j].Brightness
	})

	return pixels
}

// selectTopN returns the first n pixels from a sorted slice.
// If n exceeds the slice length, returns the entire slice.
func selectTopN(pixels []defectPixel, n int) []defectPixel {
	if n >= len(pixels) {
		return pixels
	}
	return pixels[:n]
}

// sortPixelsBySeverity sorts pixels by defect severity for calibration.
// Priority order: FirstExposure (ascending), CenterDistance (ascending), Brightness (descending).
// Pixels visible at lower exposures are more severe defects and should be corrected first.
func sortPixelsBySeverity(pixels []defectPixel, imgWidth, imgHeight int) []defectPixel {
	centerX := float64(imgWidth) / 2
	centerY := float64(imgHeight) / 2

	// Calculate center distance for each pixel
	for i := range pixels {
		pixels[i].CenterDistance = math.Sqrt(
			math.Pow(float64(pixels[i].X)-centerX, 2) +
				math.Pow(float64(pixels[i].Y)-centerY, 2),
		)
	}

	// Sort by severity: first exposure, then center distance, then brightness
	sort.Slice(pixels, func(i, j int) bool {
		// Primary: first exposure (lower = more severe)
		if pixels[i].FirstExposure < pixels[j].FirstExposure {
			return true
		}
		if pixels[i].FirstExposure > pixels[j].FirstExposure {
			return false
		}
		// Secondary: center distance (closer to center = higher priority)
		if pixels[i].CenterDistance < pixels[j].CenterDistance {
			return true
		}
		if pixels[i].CenterDistance > pixels[j].CenterDistance {
			return false
		}
		// Tertiary: brightness (brighter = higher priority)
		return pixels[i].Brightness > pixels[j].Brightness
	})

	return pixels
}
