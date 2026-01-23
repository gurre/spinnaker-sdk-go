package main

import (
	"math"
	"testing"
)

// TestSortPixelsByCenter verifies that pixels are sorted by distance from center,
// with closest pixels first. This is critical for the calibration feature which
// must prioritize center pixels when limited to 255 corrections.
func TestSortPixelsByCenter(t *testing.T) {
	// Image dimensions: 100x100, center at (50, 50)
	imgWidth, imgHeight := 100, 100

	pixels := []defectPixel{
		{X: 90, Y: 90, Brightness: 200}, // far corner
		{X: 50, Y: 50, Brightness: 100}, // exact center
		{X: 51, Y: 50, Brightness: 150}, // 1 pixel from center
		{X: 10, Y: 10, Brightness: 180}, // far corner opposite
	}

	sorted := sortPixelsByCenter(pixels, imgWidth, imgHeight)

	// First pixel should be at center (distance 0)
	if sorted[0].X != 50 || sorted[0].Y != 50 {
		t.Errorf("first pixel should be at center (50,50), got (%d,%d)", sorted[0].X, sorted[0].Y)
	}
	if sorted[0].CenterDistance != 0 {
		t.Errorf("center pixel distance should be 0, got %f", sorted[0].CenterDistance)
	}

	// Second pixel should be 1 pixel from center
	if sorted[1].X != 51 || sorted[1].Y != 50 {
		t.Errorf("second pixel should be at (51,50), got (%d,%d)", sorted[1].X, sorted[1].Y)
	}
	if sorted[1].CenterDistance != 1 {
		t.Errorf("second pixel distance should be 1, got %f", sorted[1].CenterDistance)
	}

	// Verify ascending order of distances
	for i := 1; i < len(sorted); i++ {
		if sorted[i].CenterDistance < sorted[i-1].CenterDistance {
			t.Errorf("pixels not sorted by distance: [%d]=%f < [%d]=%f",
				i, sorted[i].CenterDistance, i-1, sorted[i-1].CenterDistance)
		}
	}
}

// TestSortPixelsBrightnessTiebreaker verifies that when two pixels have the same
// distance from center, the brighter one comes first.
func TestSortPixelsBrightnessTiebreaker(t *testing.T) {
	imgWidth, imgHeight := 100, 100

	// Two pixels at same distance from center (diagonal)
	pixels := []defectPixel{
		{X: 51, Y: 51, Brightness: 100}, // distance = sqrt(2)
		{X: 49, Y: 49, Brightness: 200}, // distance = sqrt(2), brighter
	}

	sorted := sortPixelsByCenter(pixels, imgWidth, imgHeight)

	// Both should have same distance
	if math.Abs(sorted[0].CenterDistance-sorted[1].CenterDistance) > 0.001 {
		t.Errorf("pixels should have same distance, got %f and %f",
			sorted[0].CenterDistance, sorted[1].CenterDistance)
	}

	// Brighter pixel should come first
	if sorted[0].Brightness != 200 {
		t.Errorf("brighter pixel (200) should come first, got %d", sorted[0].Brightness)
	}
}

// TestSelectTopN verifies that we correctly select the first N pixels.
func TestSelectTopN(t *testing.T) {
	pixels := []defectPixel{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
		{X: 2, Y: 2},
		{X: 3, Y: 3},
		{X: 4, Y: 4},
	}

	selected := selectTopN(pixels, 3)
	if len(selected) != 3 {
		t.Errorf("expected 3 pixels, got %d", len(selected))
	}
	if selected[0].X != 0 || selected[2].X != 2 {
		t.Errorf("selected wrong pixels")
	}
}

// TestSelectTopNExceedsLength verifies selectTopN handles n > len gracefully.
func TestSelectTopNExceedsLength(t *testing.T) {
	pixels := []defectPixel{
		{X: 0, Y: 0},
		{X: 1, Y: 1},
	}

	selected := selectTopN(pixels, 100)
	if len(selected) != 2 {
		t.Errorf("expected 2 pixels (all available), got %d", len(selected))
	}
}

// TestSortPixelsRealisticScenario tests with a realistic 3072x2048 image
// and verifies center-first ordering works at scale.
func TestSortPixelsRealisticScenario(t *testing.T) {
	imgWidth, imgHeight := 3072, 2048
	centerX, centerY := float64(imgWidth)/2, float64(imgHeight)/2

	// Create pixels at various distances from center
	pixels := []defectPixel{
		{X: 0, Y: 0, Brightness: 100},                                 // corner, far
		{X: 3071, Y: 2047, Brightness: 100},                           // opposite corner
		{X: int(centerX), Y: int(centerY), Brightness: 100},           // center
		{X: int(centerX) + 10, Y: int(centerY), Brightness: 100},      // 10px from center
		{X: int(centerX) + 100, Y: int(centerY), Brightness: 100},     // 100px from center
		{X: int(centerX) - 50, Y: int(centerY) + 50, Brightness: 100}, // ~70px from center
	}

	sorted := sortPixelsByCenter(pixels, imgWidth, imgHeight)

	// First pixel should be at/near center
	if sorted[0].CenterDistance > 1 {
		t.Errorf("first pixel should be at center, distance=%f", sorted[0].CenterDistance)
	}

	// Select top 3 - should be the three closest to center
	top3 := selectTopN(sorted, 3)
	for _, p := range top3 {
		if p.CenterDistance > 75 { // 10px and ~70px should be included
			t.Errorf("top 3 should not include pixel at distance %f", p.CenterDistance)
		}
	}

	// Corners should be at the end
	lastDist := sorted[len(sorted)-1].CenterDistance
	expectedCornerDist := math.Sqrt(centerX*centerX + centerY*centerY)
	if math.Abs(lastDist-expectedCornerDist) > 1 {
		t.Errorf("last pixel should be corner at distance ~%f, got %f", expectedCornerDist, lastDist)
	}
}

// TestSortPixelsEmptySlice verifies empty input doesn't panic.
func TestSortPixelsEmptySlice(t *testing.T) {
	var pixels []defectPixel
	sorted := sortPixelsByCenter(pixels, 100, 100)
	if len(sorted) != 0 {
		t.Errorf("expected empty slice, got %d", len(sorted))
	}
}

// TestSortPixelsBySeverity verifies that pixels are sorted by first exposure,
// then by center distance, then by brightness.
func TestSortPixelsBySeverity(t *testing.T) {
	imgWidth, imgHeight := 100, 100

	pixels := []defectPixel{
		{X: 50, Y: 50, Brightness: 100, FirstExposure: 3}, // center, late detection
		{X: 90, Y: 90, Brightness: 200, FirstExposure: 0}, // corner, early detection
		{X: 51, Y: 50, Brightness: 150, FirstExposure: 0}, // near center, early detection
		{X: 10, Y: 10, Brightness: 180, FirstExposure: 2}, // corner, medium detection
	}

	sorted := sortPixelsBySeverity(pixels, imgWidth, imgHeight)

	// First should be early detection (FirstExposure=0) near center
	if sorted[0].FirstExposure != 0 || sorted[0].X != 51 {
		t.Errorf("first pixel should be early detection near center, got FirstExposure=%d, X=%d",
			sorted[0].FirstExposure, sorted[0].X)
	}

	// Second should be early detection (FirstExposure=0) at corner
	if sorted[1].FirstExposure != 0 || sorted[1].X != 90 {
		t.Errorf("second pixel should be early detection at corner, got FirstExposure=%d, X=%d",
			sorted[1].FirstExposure, sorted[1].X)
	}

	// Third should be medium detection (FirstExposure=2)
	if sorted[2].FirstExposure != 2 {
		t.Errorf("third pixel should have FirstExposure=2, got %d", sorted[2].FirstExposure)
	}

	// Last should be late detection (FirstExposure=3)
	if sorted[3].FirstExposure != 3 {
		t.Errorf("last pixel should have FirstExposure=3, got %d", sorted[3].FirstExposure)
	}
}

// TestSortPixelsBySeverityCenterTiebreaker verifies that when two pixels have the same
// first exposure, the one closer to center comes first.
func TestSortPixelsBySeverityCenterTiebreaker(t *testing.T) {
	imgWidth, imgHeight := 100, 100

	pixels := []defectPixel{
		{X: 90, Y: 90, Brightness: 200, FirstExposure: 1}, // far from center
		{X: 51, Y: 50, Brightness: 100, FirstExposure: 1}, // near center
	}

	sorted := sortPixelsBySeverity(pixels, imgWidth, imgHeight)

	// Same FirstExposure, so near-center should come first
	if sorted[0].X != 51 {
		t.Errorf("pixel near center should come first, got X=%d", sorted[0].X)
	}
}

// TestSortPixelsBySeverityBrightnessTiebreaker verifies that when two pixels have
// the same first exposure and center distance, the brighter one comes first.
func TestSortPixelsBySeverityBrightnessTiebreaker(t *testing.T) {
	imgWidth, imgHeight := 100, 100

	// Two pixels at same distance from center (diagonal)
	pixels := []defectPixel{
		{X: 51, Y: 51, Brightness: 100, FirstExposure: 2}, // distance = sqrt(2)
		{X: 49, Y: 49, Brightness: 200, FirstExposure: 2}, // distance = sqrt(2), brighter
	}

	sorted := sortPixelsBySeverity(pixels, imgWidth, imgHeight)

	// Same FirstExposure and distance, brighter should come first
	if sorted[0].Brightness != 200 {
		t.Errorf("brighter pixel (200) should come first, got %d", sorted[0].Brightness)
	}
}

// TestSortPixelsBySeverityRealisticScenario tests with realistic calibration data
// where pixels are detected at different exposure levels.
func TestSortPixelsBySeverityRealisticScenario(t *testing.T) {
	imgWidth, imgHeight := 3072, 2048
	centerX, centerY := imgWidth/2, imgHeight/2

	pixels := []defectPixel{
		// Severe defects (visible at 1s exposure, index 0)
		{X: centerX, Y: centerY, Brightness: 255, FirstExposure: 0},       // center, worst
		{X: centerX + 100, Y: centerY, Brightness: 240, FirstExposure: 0}, // 100px from center
		// Medium defects (visible at 4s exposure, index 2)
		{X: centerX + 10, Y: centerY, Brightness: 200, FirstExposure: 2}, // near center
		{X: 0, Y: 0, Brightness: 180, FirstExposure: 2},                  // corner
		// Mild defects (visible at 30s exposure, index 5)
		{X: centerX + 5, Y: centerY, Brightness: 150, FirstExposure: 5}, // very near center
		{X: 3071, Y: 2047, Brightness: 100, FirstExposure: 5},           // opposite corner
	}

	sorted := sortPixelsBySeverity(pixels, imgWidth, imgHeight)

	// Verify order: severe (0) -> medium (2) -> mild (5)
	// Within each group: by center distance
	expectedOrder := []struct {
		firstExposure int
		description   string
	}{
		{0, "severe at center"},
		{0, "severe 100px from center"},
		{2, "medium near center"},
		{2, "medium at corner"},
		{5, "mild very near center"},
		{5, "mild at corner"},
	}

	for i, expected := range expectedOrder {
		if sorted[i].FirstExposure != expected.firstExposure {
			t.Errorf("pixel %d (%s): expected FirstExposure=%d, got %d",
				i, expected.description, expected.firstExposure, sorted[i].FirstExposure)
		}
	}

	// Select top 3 - should all be severe defects
	top3 := selectTopN(sorted, 3)
	for i, p := range top3 {
		if p.FirstExposure > 2 {
			t.Errorf("top 3 should not include mild defects, got FirstExposure=%d at index %d",
				p.FirstExposure, i)
		}
	}
}
