// Package main demonstrates basic usage of the spinnaker-sdk-go library.
//
// This example:
//  1. Initializes the Spinnaker system
//  2. Lists available cameras
//  3. Captures 10 frames from the first camera
//  4. Converts each frame to an image.Gray and saves to PNG
package main

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/gurre/spinnaker-sdk-go/spinnaker"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (retErr error) {
	// Initialize the Spinnaker system
	sys, err := spinnaker.NewSystem()
	if err != nil {
		return fmt.Errorf("failed to create system: %w", err)
	}
	defer func() {
		if cerr := sys.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	// Get list of cameras
	cameras, err := sys.Cameras()
	if err != nil {
		return fmt.Errorf("failed to get cameras: %w", err)
	}

	if len(cameras) == 0 {
		return fmt.Errorf("no cameras found")
	}

	fmt.Printf("Found %d camera(s)\n", len(cameras))
	for i, cam := range cameras {
		fmt.Printf("  [%d] Serial: %s\n", i, cam.Serial())
	}

	// Use the first camera
	cam := cameras[0]
	defer func() {
		if cerr := cam.Close(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	// Initialize the camera
	if initErr := cam.Init(); initErr != nil {
		return fmt.Errorf("failed to init camera: %w", initErr)
	}
	defer func() {
		if cerr := cam.DeInit(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	// Configure via nodemap
	nm, err := cam.NodeMap()
	if err != nil {
		return fmt.Errorf("failed to get nodemap: %w", err)
	}

	// Set acquisition mode to continuous
	acqMode, err := nm.Node("AcquisitionMode")
	if err == nil {
		_ = acqMode.SetEnumValue("Continuous")
	}

	// Set exposure time (optional)
	expTime, err := nm.Node("ExposureTime")
	if err == nil {
		_ = expTime.SetFloat(10000.0) // 10ms
		fmt.Println("Set exposure time to 10ms")
	}

	// Begin acquisition
	if acqErr := cam.BeginAcquisition(); acqErr != nil {
		return fmt.Errorf("failed to begin acquisition: %w", acqErr)
	}
	defer func() {
		if cerr := cam.EndAcquisition(); cerr != nil && retErr == nil {
			retErr = cerr
		}
	}()

	// Create output directory
	outDir := "captured_frames"
	if mkErr := os.MkdirAll(outDir, 0755); mkErr != nil {
		return fmt.Errorf("failed to create output directory: %w", mkErr)
	}

	// Capture 10 frames
	const numFrames = 10
	fmt.Printf("Capturing %d frames...\n", numFrames)

	for i := 0; i < numFrames; i++ {
		if imgErr := captureFrame(cam, outDir, i); imgErr != nil {
			if spinnaker.IsTimeout(imgErr) {
				fmt.Printf("Frame %d: timeout\n", i)
				continue
			}
			return imgErr
		}
	}

	fmt.Printf("Done! Saved %d frames to %s/\n", numFrames, outDir)
	return nil
}

func captureFrame(cam *spinnaker.Camera, outDir string, frameNum int) error {
	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		return err
	}
	defer func() { _ = img.Release() }()

	if img.IsIncomplete() {
		fmt.Printf("Frame %d: incomplete (status: %d)\n", frameNum, img.Status())
		return nil
	}

	// Convert to grayscale and save
	gray, err := img.ToGray()
	if err != nil {
		return fmt.Errorf("failed to convert to gray: %w", err)
	}

	filename := filepath.Join(outDir, fmt.Sprintf("frame_%04d.png", frameNum))
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer func() { _ = f.Close() }()

	if err := png.Encode(f, gray); err != nil {
		return fmt.Errorf("failed to encode PNG: %w", err)
	}

	fmt.Printf("Frame %d: %dx%d (%s) -> %s\n",
		frameNum, img.Width(), img.Height(), img.PixelFormat(), filename)

	return nil
}
