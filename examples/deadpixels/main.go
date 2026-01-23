// Command deadpixels analyzes dark frame images to detect dead pixels
// and optionally configures the camera's defect pixel correction table.
//
// Dead pixels appear as bright spots in images taken in complete darkness.
// This tool counts pixels above a brightness threshold and can apply
// corrections directly to a connected FLIR camera.
//
// Usage:
//
//	deadpixels [flags] <image>
//
// Analysis Examples:
//
//	deadpixels dark_frame.png              # Count dead pixels (threshold 10)
//	deadpixels -threshold 100 dark.png     # Pixels with brightness >= 100
//	deadpixels -threshold 200-255 dark.png # Pixels with brightness 200-255
//	deadpixels -coords dark.png            # Show coordinates of dead pixels
//
// Camera Configuration Examples:
//
//	deadpixels -apply -threshold 200-255 dark.png  # Apply brightest pixels first
//	deadpixels -restore                            # Restore factory default table
//	deadpixels -apply -serial 12345 dark.png       # Apply to specific camera
package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/goccy/go-json"
	"github.com/gurre/spinnaker-sdk-go/spinnaker"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	var (
		thresholdStr string
		showCoords   bool
		apply        bool
		restore      bool
		clear        bool
		listModes    bool
		serial       string
		mode         string
		save         bool
		output       string
		calibrate    bool
		dpc          string
	)

	flag.StringVar(&thresholdStr, "threshold", "10", "brightness threshold: N or MIN-MAX (e.g., 100 or 200-255)")
	flag.BoolVar(&showCoords, "coords", false, "show coordinates of dead pixels")
	flag.BoolVar(&apply, "apply", false, "apply detected pixels to camera defect table")
	flag.BoolVar(&restore, "restore", false, "restore factory default defect table (no image required)")
	flag.BoolVar(&clear, "clear", false, "clear the defect table (no image required)")
	flag.BoolVar(&listModes, "list-modes", false, "list available correction modes from camera")
	flag.StringVar(&serial, "serial", "", "camera serial number (uses first camera if empty)")
	flag.StringVar(&mode, "mode", "Average", "correction mode (use -list-modes to see available)")
	flag.BoolVar(&save, "save", true, "save defect table to non-volatile memory")
	flag.StringVar(&output, "output", "", "output detected pixels to file (csv or json based on extension)")
	flag.BoolVar(&calibrate, "calibrate", false, "automatic calibration: capture dark frames at 1s-30s exposures")
	flag.StringVar(&dpc, "dpc", "", "defect pixel correction: on/off (no image required)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] <image>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Analyze a dark frame to detect dead pixels.\n")
		fmt.Fprintf(os.Stderr, "Optionally apply corrections to a connected FLIR camera.\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Restore factory defaults (no image required)
	if restore {
		return restoreFactoryDefaults(serial)
	}

	// Clear defect table (no image required)
	if clear {
		return clearDefectTable(serial, save)
	}

	// List available correction modes (no image required)
	if listModes {
		return listCorrectionModes(serial)
	}

	// Enable/disable defect correction (no image required)
	if dpc != "" {
		switch strings.ToLower(dpc) {
		case "on", "true", "1":
			return setDefectCorrectionEnabled(serial, true)
		case "off", "false", "0":
			return setDefectCorrectionEnabled(serial, false)
		default:
			return fmt.Errorf("invalid -dpc value: %s (use on/off)", dpc)
		}
	}

	// Automatic calibration mode (no image required)
	if calibrate {
		// Use threshold 50 by default for calibration (catches defects, stacking filters noise)
		calibrateThreshold := 50
		return calibrateCamera(serial, mode, save, calibrateThreshold)
	}

	if flag.NArg() < 1 {
		flag.Usage()
		return fmt.Errorf("image path required")
	}

	// Parse threshold range
	minThresh, maxThresh, err := parseThresholdRange(thresholdStr)
	if err != nil {
		return fmt.Errorf("invalid threshold: %w", err)
	}

	imagePath := flag.Arg(0)

	// Load and analyze image
	deadPixels, err := analyzeImage(imagePath, minThresh, maxThresh, showCoords)
	if err != nil {
		return err
	}

	// Export to file if requested
	if output != "" {
		if err := exportPixels(deadPixels, output); err != nil {
			return fmt.Errorf("export: %w", err)
		}
	}

	// Apply to camera if requested
	if apply {
		if len(deadPixels) == 0 {
			return fmt.Errorf("no dead pixels to apply (threshold %s)", thresholdStr)
		}
		return applyDefectTable(deadPixels, serial, mode, save)
	}

	return nil
}

// parseThresholdRange parses threshold as single value "N" or range "MIN-MAX".
// Returns min and max thresholds (inclusive).
func parseThresholdRange(s string) (min, max int, err error) {
	if strings.Contains(s, "-") {
		parts := strings.SplitN(s, "-", 2)
		if len(parts) != 2 {
			return 0, 0, fmt.Errorf("invalid range format: %s", s)
		}
		min, err = strconv.Atoi(strings.TrimSpace(parts[0]))
		if err != nil {
			return 0, 0, fmt.Errorf("invalid min value: %s", parts[0])
		}
		max, err = strconv.Atoi(strings.TrimSpace(parts[1]))
		if err != nil {
			return 0, 0, fmt.Errorf("invalid max value: %s", parts[1])
		}
		if min > max {
			return 0, 0, fmt.Errorf("min (%d) cannot be greater than max (%d)", min, max)
		}
	} else {
		min, err = strconv.Atoi(strings.TrimSpace(s))
		if err != nil {
			return 0, 0, fmt.Errorf("invalid threshold: %s", s)
		}
		max = 255 // No upper limit when single value
	}

	if min < 0 || min > 255 || max < 0 || max > 255 {
		return 0, 0, fmt.Errorf("threshold must be 0-255")
	}

	return min, max, nil
}

type pixel struct {
	x, y  int
	value uint8
}

// analyzeImage loads an image and detects dead pixels within the brightness range.
// Returns the list of detected pixels sorted by brightness (brightest first).
func analyzeImage(imagePath string, minThresh, maxThresh int, showCoords bool) ([]pixel, error) {
	img, err := loadImage(imagePath)
	if err != nil {
		return nil, fmt.Errorf("load image: %w", err)
	}

	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	totalPixels := width * height

	fmt.Printf("Image: %s (%dx%d, %d pixels)\n", imagePath, width, height, totalPixels)

	var deadPixels []pixel
	var maxBrightness uint8

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			brightness := getBrightness(img, x, y)

			if brightness > maxBrightness {
				maxBrightness = brightness
			}

			if int(brightness) >= minThresh && int(brightness) <= maxThresh {
				deadPixels = append(deadPixels, pixel{x: x, y: y, value: brightness})
			}
		}
	}

	// Sort by brightness (brightest first)
	sort.Slice(deadPixels, func(i, j int) bool {
		return deadPixels[i].value > deadPixels[j].value
	})

	// Display threshold info
	if minThresh == maxThresh {
		fmt.Printf("Threshold: %d\n", minThresh)
	} else if maxThresh == 255 {
		fmt.Printf("Threshold: >= %d\n", minThresh)
	} else {
		fmt.Printf("Threshold: %d-%d\n", minThresh, maxThresh)
	}
	fmt.Printf("Max brightness: %d\n", maxBrightness)
	fmt.Printf("Dead pixels: %d (%.4f%%)\n", len(deadPixels), float64(len(deadPixels))*100/float64(totalPixels))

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

	return deadPixels, nil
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
	switch m := img.(type) {
	case *image.Gray:
		return m.GrayAt(x, y).Y
	case *image.Gray16:
		return uint8(m.Gray16At(x, y).Y >> 8)
	case *image.RGBA:
		c := m.RGBAAt(x, y)
		return uint8((299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)) / 1000)
	case *image.NRGBA:
		c := m.NRGBAAt(x, y)
		return uint8((299*uint32(c.R) + 587*uint32(c.G) + 114*uint32(c.B)) / 1000)
	default:
		r, g, b, _ := img.At(x, y).RGBA()
		return uint8((299*(r>>8) + 587*(g>>8) + 114*(b>>8)) / 1000)
	}
}

// restoreFactoryDefaults resets the camera's defect table to factory calibration.
func restoreFactoryDefaults(serial string) (retErr error) {
	fmt.Println("Restoring factory default defect table...")

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	restoreNode, err := nm.Node("DefectTableFactoryRestore")
	if err != nil {
		return fmt.Errorf("node DefectTableFactoryRestore: %w", err)
	}

	err = restoreNode.Execute()
	if err != nil {
		return fmt.Errorf("execute DefectTableFactoryRestore: %w", err)
	}
	fmt.Println("Factory default defect table restored")

	// Enable defect correction
	enableNode, err := nm.Node("DefectCorrectStaticEnable")
	if err != nil {
		return fmt.Errorf("node DefectCorrectStaticEnable: %w", err)
	}
	err = enableNode.SetBool(true)
	if err != nil {
		return fmt.Errorf("enable DefectCorrectStaticEnable: %w", err)
	}
	fmt.Println("Defect correction enabled")

	return nil
}

// clearDefectTable clears the camera's defect pixel table.
func clearDefectTable(serial string, save bool) (retErr error) {
	fmt.Println("Clearing defect table...")

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	// Get pixel count node
	countNode, err := nm.Node("DefectTablePixelCount")
	if err != nil {
		return fmt.Errorf("node DefectTablePixelCount: %w", err)
	}

	// Get current and min values
	currentCount, err := countNode.GetInt()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount: %w", err)
	}

	minCount, _, _, err := countNode.IntRange()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount range: %w", err)
	}

	fmt.Printf("Current table size: %d pixels\n", currentCount)

	// Clear by setting to minimum
	err = countNode.SetInt(minCount)
	if err != nil {
		return fmt.Errorf("clear DefectTablePixelCount: %w", err)
	}

	// Apply changes
	applyNode, err := nm.Node("DefectTableApply")
	if err != nil {
		return fmt.Errorf("node DefectTableApply: %w", err)
	}
	err = applyNode.Execute()
	if err != nil {
		return fmt.Errorf("execute DefectTableApply: %w", err)
	}
	fmt.Println("Defect table cleared")

	// Save to non-volatile memory if requested
	if save {
		saveNode, err := nm.Node("DefectTableSave")
		if err != nil {
			return fmt.Errorf("node DefectTableSave: %w", err)
		}
		err = saveNode.Execute()
		if err != nil {
			return fmt.Errorf("execute DefectTableSave: %w", err)
		}
		fmt.Println("Defect table saved to non-volatile memory")
	}

	return nil
}

// exportPixels writes detected pixels to a CSV or JSON file based on extension.
func exportPixels(pixels []pixel, filename string) error {
	lower := strings.ToLower(filename)

	if strings.HasSuffix(lower, ".json") {
		return exportJSON(pixels, filename)
	}
	return exportCSV(pixels, filename)
}

func exportJSON(pixels []pixel, filename string) error {
	type exportPixel struct {
		X          int `json:"x"`
		Y          int `json:"y"`
		Brightness int `json:"brightness"`
	}

	data := make([]exportPixel, len(pixels))
	for i, p := range pixels {
		data[i] = exportPixel{X: p.x, Y: p.y, Brightness: int(p.value)}
	}

	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(data); err != nil {
		return err
	}

	fmt.Printf("Exported %d pixels to %s\n", len(pixels), filename)
	return nil
}

func exportCSV(pixels []pixel, filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	w := csv.NewWriter(f)
	defer w.Flush()

	// Write header
	if err := w.Write([]string{"x", "y", "brightness"}); err != nil {
		return err
	}

	// Write data
	for _, p := range pixels {
		record := []string{
			strconv.Itoa(p.x),
			strconv.Itoa(p.y),
			strconv.Itoa(int(p.value)),
		}
		if err := w.Write(record); err != nil {
			return err
		}
	}

	fmt.Printf("Exported %d pixels to %s\n", len(pixels), filename)
	return nil
}

// listCorrectionModes queries the camera for available DefectCorrectionMode values.
func listCorrectionModes(serial string) (retErr error) {
	fmt.Println("Querying available correction modes...")

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	modeNode, err := nm.Node("DefectCorrectionMode")
	if err != nil {
		return fmt.Errorf("node DefectCorrectionMode: %w", err)
	}

	currentMode, err := modeNode.GetEnumValue()
	if err != nil {
		return fmt.Errorf("get current mode: %w", err)
	}

	entries, err := modeNode.EnumEntries()
	if err != nil {
		return fmt.Errorf("get enum entries: %w", err)
	}

	fmt.Printf("Available correction modes:\n")
	for _, entry := range entries {
		if entry == currentMode {
			fmt.Printf("  %s (current)\n", entry)
		} else {
			fmt.Printf("  %s\n", entry)
		}
	}

	return nil
}

// setDefectCorrectionEnabled enables or disables defect pixel correction.
func setDefectCorrectionEnabled(serial string, enabled bool) (retErr error) {
	action := "Disabling"
	if enabled {
		action = "Enabling"
	}
	fmt.Printf("%s defect pixel correction...\n", action)

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	enableNode, err := nm.Node("DefectCorrectStaticEnable")
	if err != nil {
		return fmt.Errorf("node DefectCorrectStaticEnable: %w", err)
	}

	err = enableNode.SetBool(enabled)
	if err != nil {
		return fmt.Errorf("set DefectCorrectStaticEnable: %w", err)
	}

	if enabled {
		fmt.Println("Defect pixel correction enabled")
	} else {
		fmt.Println("Defect pixel correction disabled")
	}

	return nil
}

// applyDefectTable configures the camera's defect pixel correction table
// with the detected dead pixel coordinates.
func applyDefectTable(pixels []pixel, serial, mode string, save bool) (retErr error) {
	fmt.Printf("\nConfiguring camera defect table with %d pixels...\n", len(pixels))

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	// Set correction mode (Average, Highlight, or Zero)
	modeNode, err := nm.Node("DefectCorrectionMode")
	if err != nil {
		return fmt.Errorf("node DefectCorrectionMode: %w", err)
	}
	err = modeNode.SetEnumValue(mode)
	if err != nil {
		return fmt.Errorf("set DefectCorrectionMode to %s: %w", mode, err)
	}
	fmt.Printf("Correction mode: %s\n", mode)

	// Enable defect correction
	enableNode, err := nm.Node("DefectCorrectStaticEnable")
	if err != nil {
		return fmt.Errorf("node DefectCorrectStaticEnable: %w", err)
	}
	err = enableNode.SetBool(true)
	if err != nil {
		return fmt.Errorf("enable DefectCorrectStaticEnable: %w", err)
	}
	fmt.Println("Defect correction enabled")

	// Get pixel count node first
	countNode, err := nm.Node("DefectTablePixelCount")
	if err != nil {
		return fmt.Errorf("node DefectTablePixelCount: %w", err)
	}

	// Get table limits from camera
	_, maxCount, _, err := countNode.IntRange()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount range: %w", err)
	}

	// Read current table size
	currentCount, err := countNode.GetInt()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount: %w", err)
	}
	fmt.Printf("Current defect table size: %d pixels (camera max: %d)\n", currentCount, maxCount)

	// Clear the table by setting count to 0
	fmt.Printf("Clearing existing table...\n")
	err = countNode.SetInt(0)
	if err != nil {
		return fmt.Errorf("clear DefectTablePixelCount: %w", err)
	}

	// Limit to camera's max capacity
	pixelsToAdd := pixels
	if int64(len(pixels)) > maxCount {
		fmt.Printf("WARNING: Only adding first %d of %d pixels (camera limit)\n", maxCount, len(pixels))
		pixelsToAdd = pixels[:maxCount]
	}

	if len(pixelsToAdd) == 0 {
		return fmt.Errorf("no pixels to add")
	}

	// Add pixels one at a time (camera requires incrementing count by 1 for each new pixel)
	// Note: DefectTableIndex, CoordinateX, CoordinateY nodes are only available when count > 0
	fmt.Printf("Adding %d pixels to defect table...\n", len(pixelsToAdd))

	var indexNode, xNode, yNode *spinnaker.Node
	for i, p := range pixelsToAdd {
		// Increment pixel count by 1 to add a new slot
		newCount := int64(i) + 1
		err = countNode.SetInt(newCount)
		if err != nil {
			return fmt.Errorf("add pixel %d: %w", i, err)
		}

		// Get coordinate nodes after first slot is created (they require count > 0)
		if i == 0 {
			indexNode, err = nm.Node("DefectTableIndex")
			if err != nil {
				return fmt.Errorf("node DefectTableIndex: %w", err)
			}
			xNode, err = nm.Node("DefectTableCoordinateX")
			if err != nil {
				return fmt.Errorf("node DefectTableCoordinateX: %w", err)
			}
			yNode, err = nm.Node("DefectTableCoordinateY")
			if err != nil {
				return fmt.Errorf("node DefectTableCoordinateY: %w", err)
			}
		}

		// Set index to the newly added slot (last position)
		newIndex := int64(i)
		err = indexNode.SetInt(newIndex)
		if err != nil {
			return fmt.Errorf("set DefectTableIndex to %d: %w", newIndex, err)
		}

		err = xNode.SetInt(int64(p.x))
		if err != nil {
			return fmt.Errorf("set DefectTableCoordinateX to %d at index %d: %w", p.x, newIndex, err)
		}

		err = yNode.SetInt(int64(p.y))
		if err != nil {
			return fmt.Errorf("set DefectTableCoordinateY to %d at index %d: %w", p.y, newIndex, err)
		}

		// Progress every 100 pixels
		if (i+1)%100 == 0 || i == len(pixelsToAdd)-1 {
			fmt.Printf("  Progress: %d/%d pixels (%.1f%%)\n", i+1, len(pixelsToAdd), float64(i+1)*100/float64(len(pixelsToAdd)))
		}
	}

	// Apply table to volatile memory
	applyNode, err := nm.Node("DefectTableApply")
	if err != nil {
		return fmt.Errorf("node DefectTableApply: %w", err)
	}
	err = applyNode.Execute()
	if err != nil {
		return fmt.Errorf("execute DefectTableApply: %w", err)
	}
	fmt.Println("Defect table applied to camera")

	// Save to non-volatile memory if requested
	if save {
		saveNode, err := nm.Node("DefectTableSave")
		if err != nil {
			return fmt.Errorf("node DefectTableSave: %w", err)
		}
		err = saveNode.Execute()
		if err != nil {
			return fmt.Errorf("execute DefectTableSave: %w", err)
		}
		fmt.Println("Defect table saved to non-volatile memory")
	}

	fmt.Printf("\nSuccessfully programmed %d pixels\n", len(pixelsToAdd))
	return nil
}

// calibratedPixel tracks a defective pixel with its first detection exposure and occurrence count.
type calibratedPixel struct {
	x, y          int
	maxBrightness uint8
	firstExposure int // Index of first exposure where pixel was detected
	occurrences   int // How many frames this pixel appeared in (from firstExposure onward)
}

// calibrateCamera performs automatic calibration by capturing frames with increasing
// exposure times to identify defects by severity. Pixels visible at lower exposures
// are more severe defects and are prioritized for correction.
//
// Exposure sequence: 1s, 2s, 4s, 8s, 16s, 30s
// Priority order: FirstExposure (lower=worse), CenterDistance, Brightness
func calibrateCamera(serial, mode string, save bool, threshold int) (retErr error) {
	// Fixed exposure sequence from short to long
	exposures := []time.Duration{
		1 * time.Second,
		2 * time.Second,
		4 * time.Second,
		8 * time.Second,
		16 * time.Second,
		30 * time.Second,
	}
	frameCount := len(exposures)

	fmt.Println("=== Automatic Defect Pixel Calibration ===")
	fmt.Printf("Exposures: ")
	for i, exp := range exposures {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%v", exp)
	}
	fmt.Printf("\nThreshold: >=%d\n", threshold)
	fmt.Println("IMPORTANT: Ensure the camera lens is completely covered!")
	fmt.Println()

	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	err = cam.Init()
	if err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap: %w", err)
	}

	// Track pixel occurrences across all frames: key = "x,y" -> calibratedPixel
	pixelOccurrences := make(map[string]*calibratedPixel)
	var imgWidth, imgHeight int

	// Configure stream buffer handling - NewestOnly keeps single buffer, avoids stale frames
	tlStreamNM, tlErr := cam.TLStreamNodeMap()
	if tlErr == nil {
		if bufMode, nodeErr := tlStreamNM.Node("StreamBufferHandlingMode"); nodeErr == nil && bufMode.IsWritable() {
			_ = bufMode.SetEnumValue("NewestOnly")
		}
	}

	// Configure camera for continuous acquisition
	if acqMode, nodeErr := nm.Node("AcquisitionMode"); nodeErr == nil && acqMode.IsWritable() {
		_ = acqMode.SetEnumValue("Continuous")
	}
	if autoExp, nodeErr := nm.Node("ExposureAuto"); nodeErr == nil && autoExp.IsWritable() {
		_ = autoExp.SetEnumValue("Off")
	}

	// Disable auto gain and set gain to minimum to reduce noise during calibration
	if autoGain, nodeErr := nm.Node("GainAuto"); nodeErr == nil && autoGain.IsWritable() {
		_ = autoGain.SetEnumValue("Off")
	}
	if gainNode, nodeErr := nm.Node("Gain"); nodeErr == nil && gainNode.IsWritable() {
		minGain, _, _ := gainNode.FloatRange()
		_ = gainNode.SetFloat(minGain)
		fmt.Printf("Gain: %.1f dB (minimum)\n", minGain)
	}

	// Get exposure node for adjusting between frames
	expNode, err := nm.Node("ExposureTime")
	if err != nil {
		return fmt.Errorf("node ExposureTime: %w", err)
	}

	// Begin acquisition once (following Spinnaker pattern)
	err = cam.BeginAcquisition()
	if err != nil {
		return fmt.Errorf("begin acquisition: %w", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	// Capture frames with increasing exposure
	fmt.Printf("Capturing %d dark frames with increasing exposure...\n", frameCount)
	for i, exposure := range exposures {
		// Set exposure for this frame
		expUs := float64(exposure.Microseconds())
		err = expNode.SetFloat(expUs)
		if err != nil {
			return fmt.Errorf("set exposure to %v: %w", exposure, err)
		}

		// Calculate timeout with margin for long exposure
		timeout := exposure*2 + 5*time.Second

		fmt.Printf("  Frame %d/%d: exposure=%v ", i+1, frameCount, exposure)

		img, imgErr := cam.NextImage(timeout)
		if imgErr != nil {
			return fmt.Errorf("capture frame %d: %w", i+1, imgErr)
		}

		if img.IsIncomplete() {
			_ = img.Release()
			return fmt.Errorf("frame %d incomplete (status: %d)", i+1, img.Status())
		}

		// Convert to grayscale for analysis
		grayImg, convErr := img.ToGray()
		_ = img.Release()
		if convErr != nil {
			return fmt.Errorf("convert frame %d: %w", i+1, convErr)
		}

		// Store dimensions from first frame
		bounds := grayImg.Bounds()
		if i == 0 {
			imgWidth = bounds.Dx()
			imgHeight = bounds.Dy()
		}

		// Find defective pixels in this frame
		frameDefects := 0
		newDefects := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				brightness := grayImg.GrayAt(x, y).Y
				if int(brightness) >= threshold {
					key := fmt.Sprintf("%d,%d", x, y)
					if p, exists := pixelOccurrences[key]; exists {
						// Existing pixel - increment occurrence count
						p.occurrences++
						if brightness > p.maxBrightness {
							p.maxBrightness = brightness
						}
					} else {
						// New pixel - record first exposure index
						pixelOccurrences[key] = &calibratedPixel{
							x:             x,
							y:             y,
							maxBrightness: brightness,
							firstExposure: i,
							occurrences:   1,
						}
						newDefects++
					}
					frameDefects++
				}
			}
		}
		fmt.Printf("found %d defects (+%d new)\n", frameDefects, newDefects)
	}

	// End acquisition before programming defect table
	_ = cam.EndAcquisition()

	// Get fresh nodemap for defect table programming
	nm, err = cam.NodeMap()
	if err != nil {
		return fmt.Errorf("get nodemap for defect table: %w", err)
	}

	// Filter for permanent defects
	// A pixel is permanent if it appears in ALL frames from its firstExposure onward
	// e.g., pixel first seen at frame 2 (4s) must appear in frames 2,3,4,5 (4 frames total)
	var defects []defectPixel
	severityCounts := make(map[int]int) // exposure index -> count of permanent defects

	for _, p := range pixelOccurrences {
		expectedOccurrences := frameCount - p.firstExposure
		if p.occurrences >= expectedOccurrences {
			defects = append(defects, defectPixel{
				X:             p.x,
				Y:             p.y,
				Brightness:    p.maxBrightness,
				FirstExposure: p.firstExposure,
			})
			severityCounts[p.firstExposure]++
		}
	}

	fmt.Printf("\nAnalysis complete:\n")
	fmt.Printf("  Total unique defects detected: %d\n", len(pixelOccurrences))
	fmt.Printf("  Permanent defects: %d\n", len(defects))
	fmt.Printf("  By severity:\n")
	for i, exposure := range exposures {
		if count, ok := severityCounts[i]; ok && count > 0 {
			fmt.Printf("    %v: %d defects\n", exposure, count)
		}
	}

	if len(defects) == 0 {
		fmt.Println("No permanent defects found. Calibration not needed.")
		return nil
	}

	// Sort by severity (first exposure, then center distance, then brightness)
	sortedDefects := sortPixelsBySeverity(defects, imgWidth, imgHeight)

	// Show severity info
	first := sortedDefects[0]
	fmt.Printf("  Most severe: (%d,%d) at %v, dist=%.1f\n",
		first.X, first.Y, exposures[first.FirstExposure], first.CenterDistance)

	// Convert to pixel slice for programming
	pixels := make([]pixel, len(sortedDefects))
	for i, p := range sortedDefects {
		pixels[i] = pixel{x: p.X, y: p.Y, value: p.Brightness}
	}

	// Program to camera
	fmt.Printf("\nProgramming %d permanent defects to camera...\n", len(pixels))

	// Set correction mode
	modeNode, err := nm.Node("DefectCorrectionMode")
	if err != nil {
		return fmt.Errorf("node DefectCorrectionMode: %w", err)
	}
	err = modeNode.SetEnumValue(mode)
	if err != nil {
		return fmt.Errorf("set DefectCorrectionMode to %s: %w", mode, err)
	}
	fmt.Printf("Correction mode: %s\n", mode)

	// Enable defect correction
	enableNode, err := nm.Node("DefectCorrectStaticEnable")
	if err != nil {
		return fmt.Errorf("node DefectCorrectStaticEnable: %w", err)
	}
	err = enableNode.SetBool(true)
	if err != nil {
		return fmt.Errorf("enable DefectCorrectStaticEnable: %w", err)
	}
	fmt.Println("Defect correction enabled")

	// Get pixel count node
	countNode, err := nm.Node("DefectTablePixelCount")
	if err != nil {
		return fmt.Errorf("node DefectTablePixelCount: %w", err)
	}

	// Get table limits from camera
	_, maxCount, _, err := countNode.IntRange()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount range: %w", err)
	}

	currentCount, err := countNode.GetInt()
	if err != nil {
		return fmt.Errorf("get DefectTablePixelCount: %w", err)
	}
	fmt.Printf("Current defect table size: %d pixels (camera max: %d)\n", currentCount, maxCount)

	// Clear the table
	fmt.Printf("Clearing existing table...\n")
	err = countNode.SetInt(0)
	if err != nil {
		return fmt.Errorf("clear DefectTablePixelCount: %w", err)
	}

	// Limit to camera's max capacity
	pixelsToAdd := pixels
	if int64(len(pixels)) > maxCount {
		fmt.Printf("WARNING: Only adding first %d of %d pixels (camera limit)\n", maxCount, len(pixels))
		pixelsToAdd = pixels[:maxCount]
	}

	// Add pixels one at a time
	fmt.Printf("Adding %d pixels to defect table (severity-first priority)...\n", len(pixelsToAdd))

	var indexNode, xNode, yNode *spinnaker.Node
	addedCount := 0
	for i, p := range pixelsToAdd {
		newCount := int64(addedCount) + 1
		err = countNode.SetInt(newCount)
		if err != nil {
			return fmt.Errorf("add pixel %d: %w", i, err)
		}

		if addedCount == 0 {
			indexNode, err = nm.Node("DefectTableIndex")
			if err != nil {
				return fmt.Errorf("node DefectTableIndex: %w", err)
			}
			xNode, err = nm.Node("DefectTableCoordinateX")
			if err != nil {
				return fmt.Errorf("node DefectTableCoordinateX: %w", err)
			}
			yNode, err = nm.Node("DefectTableCoordinateY")
			if err != nil {
				return fmt.Errorf("node DefectTableCoordinateY: %w", err)
			}
		}

		newIndex := int64(addedCount)
		err = indexNode.SetInt(newIndex)
		if err != nil {
			return fmt.Errorf("set DefectTableIndex to %d: %w", newIndex, err)
		}

		err = xNode.SetInt(int64(p.x))
		if err != nil {
			return fmt.Errorf("set DefectTableCoordinateX to %d at index %d: %w", p.x, newIndex, err)
		}

		err = yNode.SetInt(int64(p.y))
		if err != nil {
			return fmt.Errorf("set DefectTableCoordinateY to %d at index %d: %w", p.y, newIndex, err)
		}

		addedCount++
		if addedCount%50 == 0 || i == len(pixelsToAdd)-1 {
			fmt.Printf("  Progress: %d/%d pixels (%.1f%%)\n", addedCount, len(pixelsToAdd), float64(addedCount)*100/float64(len(pixelsToAdd)))
		}
	}

	// Apply table
	applyNode, err := nm.Node("DefectTableApply")
	if err != nil {
		return fmt.Errorf("node DefectTableApply: %w", err)
	}
	err = applyNode.Execute()
	if err != nil {
		return fmt.Errorf("execute DefectTableApply: %w", err)
	}
	fmt.Println("Defect table applied to camera")

	// Save to non-volatile memory if requested
	if save {
		saveNode, err := nm.Node("DefectTableSave")
		if err != nil {
			return fmt.Errorf("node DefectTableSave: %w", err)
		}
		err = saveNode.Execute()
		if err != nil {
			return fmt.Errorf("execute DefectTableSave: %w", err)
		}
		fmt.Println("Defect table saved to non-volatile memory")
	}

	fmt.Printf("\n=== Calibration Complete ===\n")
	fmt.Printf("Programmed %d permanent defects (severity-first priority)\n", len(pixelsToAdd))
	return nil
}

// getCamera returns a camera by serial number, or the first available camera.
func getCamera(sys *spinnaker.System, serial string) (*spinnaker.Camera, error) {
	cameras, err := sys.Cameras()
	if err != nil {
		return nil, fmt.Errorf("get cameras: %w", err)
	}

	if len(cameras) == 0 {
		return nil, fmt.Errorf("no cameras found")
	}

	// Find by serial if specified
	if serial != "" {
		for _, cam := range cameras {
			if cam.Serial() == serial {
				fmt.Printf("Using camera: %s\n", serial)
				return cam, nil
			}
		}
		// List available cameras
		fmt.Fprintf(os.Stderr, "Camera %s not found. Available cameras:\n", serial)
		for _, cam := range cameras {
			fmt.Fprintf(os.Stderr, "  %s\n", cam.Serial())
		}
		return nil, fmt.Errorf("camera %s not found", serial)
	}

	// Use first camera
	cam := cameras[0]
	fmt.Printf("Using camera: %s\n", cam.Serial())
	return cam, nil
}
