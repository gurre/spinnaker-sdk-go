// Command takepicture captures images from a Spinnaker-compatible camera.
//
// Usage:
//
//	takepicture [flags] [output]
//
// Examples:
//
//	takepicture                        # Save to picture.png
//	takepicture -n 5 frame.png         # Save 5 frames as frame_0000.png, frame_0001.png, ...
//	takepicture -exposure 20ms out.png # 20ms exposure
//	takepicture -exposure 2s out.png   # 2 second exposure
//	takepicture -serial 12345678 x.png # Use specific camera
//	takepicture -format rgb out.png    # Save as RGB instead of grayscale
//	takepicture -list                  # List available cameras
package main

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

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
		serial      string
		exposure    time.Duration
		gain        float64
		numFrames   int
		timeout     time.Duration
		format      string
		listCameras bool
	)

	flag.StringVar(&serial, "serial", "", "camera serial number (default: first available)")
	flag.DurationVar(&exposure, "exposure", 0, "exposure time (e.g., 10ms, 1s) (default: camera default)")
	flag.Float64Var(&gain, "gain", -1, "gain in dB (default: camera default)")
	flag.IntVar(&numFrames, "n", 1, "number of frames to capture")
	flag.DurationVar(&timeout, "timeout", 5*time.Second, "image acquisition timeout")
	flag.StringVar(&format, "format", "gray", "output format: gray, rgb")
	flag.BoolVar(&listCameras, "list", false, "list available cameras and exit")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [flags] [output]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Capture images from a Spinnaker-compatible camera.\n\n")
		fmt.Fprintf(os.Stderr, "Arguments:\n")
		fmt.Fprintf(os.Stderr, "  output    output filename (default: picture.png)\n")
		fmt.Fprintf(os.Stderr, "            for multiple frames, use %%04d or similar format specifier\n\n")
		fmt.Fprintf(os.Stderr, "Flags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Ensure timeout is at least as long as exposure plus margin for readout.
	// Long exposures need extra margin for sensor readout and processing.
	if exposure > 0 {
		minTimeout := exposure*2 + 5*time.Second
		if timeout < minTimeout {
			timeout = minTimeout
		}
	}

	// Determine output path
	output := "picture.png"
	if flag.NArg() > 0 {
		output = flag.Arg(0)
	}

	// Initialize system
	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("init system: %w", err)
	}
	defer func() { _ = sys.Close() }()

	// List cameras mode
	if listCameras {
		return listAvailableCameras(sys)
	}

	// Get camera
	cam, err := getCamera(sys, serial)
	if err != nil {
		return err
	}
	defer func() { _ = cam.Close() }()

	fmt.Printf("Using camera: %s\n", cam.Serial())

	// Initialize camera
	if err := cam.Init(); err != nil {
		return fmt.Errorf("init camera: %w", err)
	}
	defer func() { _ = cam.DeInit() }()

	// Configure camera
	if err := configureCamera(cam, exposure, gain); err != nil {
		return fmt.Errorf("configure camera: %w", err)
	}

	// Ensure camera is not already streaming (cleanup from previous run)
	if cam.IsStreaming() {
		_ = cam.EndAcquisition()
	}

	// Begin acquisition
	if err := cam.BeginAcquisition(); err != nil {
		return fmt.Errorf("begin acquisition: %w", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	// Capture frames
	for i := 0; i < numFrames; i++ {
		filename := formatFilename(output, i, numFrames)
		if err := captureAndSave(cam, filename, format, timeout); err != nil {
			if spinnaker.IsTimeout(err) {
				fmt.Fprintf(os.Stderr, "frame %d: timeout\n", i)
				continue
			}
			return fmt.Errorf("frame %d: %w", i, err)
		}
		fmt.Printf("Saved: %s\n", filename)
	}

	return nil
}

func listAvailableCameras(sys *spinnaker.System) error {
	cameras, err := sys.Cameras()
	if err != nil {
		return fmt.Errorf("get cameras: %w", err)
	}

	if len(cameras) == 0 {
		fmt.Println("No cameras found")
		return nil
	}

	fmt.Printf("Found %d camera(s):\n", len(cameras))
	for i, cam := range cameras {
		deviceID, _ := cam.DeviceID()
		fmt.Printf("  [%d] Serial: %s  Device: %s\n", i, cam.Serial(), deviceID)
		_ = cam.Close()
	}

	return nil
}

func getCamera(sys *spinnaker.System, serial string) (*spinnaker.Camera, error) {
	if serial != "" {
		cam, err := sys.CameraBySerial(serial)
		if err != nil {
			return nil, fmt.Errorf("camera %s: %w", serial, err)
		}
		return cam, nil
	}

	cameras, err := sys.Cameras()
	if err != nil {
		return nil, fmt.Errorf("get cameras: %w", err)
	}

	if len(cameras) == 0 {
		return nil, fmt.Errorf("no cameras found")
	}

	// Close extra cameras
	for i := 1; i < len(cameras); i++ {
		_ = cameras[i].Close()
	}

	return cameras[0], nil
}

func configureCamera(cam *spinnaker.Camera, exposure time.Duration, gain float64) error {
	nm, err := cam.NodeMap()
	if err != nil {
		return err
	}

	// Set continuous acquisition mode
	if acqMode, err := nm.Node("AcquisitionMode"); err == nil && acqMode.IsWritable() {
		_ = acqMode.SetEnumValue("Continuous")
	}

	// Set exposure time
	if exposure > 0 {
		// Disable auto exposure first
		if autoExp, err := nm.Node("ExposureAuto"); err == nil && autoExp.IsWritable() {
			_ = autoExp.SetEnumValue("Off")
		}
		if expNode, err := nm.Node("ExposureTime"); err == nil && expNode.IsWritable() {
			exposureUs := float64(exposure.Microseconds())
			if err := expNode.SetFloat(exposureUs); err != nil {
				return fmt.Errorf("set exposure: %w", err)
			}
			fmt.Printf("Exposure: %v\n", exposure)
		}
	}

	// Set gain (negative value means use camera default)
	if gain >= 0 {
		// Disable auto gain first
		if autoGain, err := nm.Node("GainAuto"); err == nil && autoGain.IsWritable() {
			_ = autoGain.SetEnumValue("Off")
		}
		if gainNode, err := nm.Node("Gain"); err == nil && gainNode.IsWritable() {
			if err := gainNode.SetFloat(gain); err != nil {
				return fmt.Errorf("set gain: %w", err)
			}
			fmt.Printf("Gain: %.1f dB\n", gain)
		}
	}

	return nil
}

func captureAndSave(cam *spinnaker.Camera, filename, format string, timeout time.Duration) error {
	img, err := cam.NextImage(timeout)
	if err != nil {
		return err
	}
	defer func() { _ = img.Release() }()

	if img.IsIncomplete() {
		return fmt.Errorf("incomplete image (status: %d)", img.Status())
	}

	// Convert to Go image
	var goImg image.Image
	switch strings.ToLower(format) {
	case "gray", "mono":
		goImg, err = img.ToGray()
	case "rgb", "rgba", "color":
		goImg, err = img.ToRGBA()
	default:
		return fmt.Errorf("unknown format: %s (use gray or rgb)", format)
	}
	if err != nil {
		return fmt.Errorf("convert image: %w", err)
	}

	// Save to file
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("create file: %w", err)
	}
	defer func() { _ = f.Close() }()

	if err := png.Encode(f, goImg); err != nil {
		return fmt.Errorf("encode png: %w", err)
	}

	return nil
}

func formatFilename(output string, index, total int) string {
	// If only one frame, use output as-is
	if total == 1 {
		return output
	}

	// Check if output contains a format specifier
	if strings.Contains(output, "%") {
		return fmt.Sprintf(output, index)
	}

	// Insert index before extension
	ext := filepath.Ext(output)
	base := strings.TrimSuffix(output, ext)
	return fmt.Sprintf("%s_%04d%s", base, index, ext)
}
