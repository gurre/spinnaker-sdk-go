// Package spinnaker provides a Go client for the FLIR/Teledyne Spinnaker SDK.
//
// This package wraps the Spinnaker C API to provide idiomatic Go access to
// USB3 Vision and GigE Vision cameras. It supports camera discovery, image
// acquisition, and camera configuration via the GenICam nodemap.
//
// # Getting Started
//
// Create a System instance to discover cameras:
//
//	sys, err := spinnaker.NewSystem()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer sys.Close()
//
//	cameras, err := sys.Cameras()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
// # Basic Image Acquisition
//
// Initialize a camera and capture images:
//
//	cam := cameras[0]
//	defer cam.Close()
//
//	if err := cam.Init(); err != nil {
//	    log.Fatal(err)
//	}
//
//	if err := cam.BeginAcquisition(); err != nil {
//	    log.Fatal(err)
//	}
//	defer cam.EndAcquisition()
//
//	img, err := cam.NextImage(time.Second)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer img.Release()
//
//	// Convert to Go standard image.Gray
//	gray, err := img.ToGray()
//
// # Camera Configuration
//
// Configure camera settings via the nodemap:
//
//	nm, err := cam.NodeMap()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	// Set exposure time (microseconds)
//	exposure, err := nm.Node("ExposureTime")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if err := exposure.SetFloat(10000.0); err != nil {
//	    log.Fatal(err)
//	}
//
//	// Set pixel format
//	pixelFormat, err := nm.Node("PixelFormat")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if err := pixelFormat.SetEnumValue("Mono8"); err != nil {
//	    log.Fatal(err)
//	}
//
// # Thread Safety
//
// All Camera operations are serialized via an internal mutex, making it safe
// to use a single Camera from multiple goroutines. Multiple cameras can be
// operated concurrently with no additional synchronization required.
//
// # Image Conversion
//
// Images can be converted to Go standard library image types:
//
//   - ToGray() returns *image.Gray (8-bit grayscale)
//   - ToGray16() returns *image.Gray16 (16-bit grayscale)
//   - ToRGBA() returns *image.RGBA (32-bit color)
//   - ToNRGBA() returns *image.NRGBA (non-premultiplied alpha)
//
// # Resource Management
//
// All resources must be explicitly released:
//
//   - System.Close() releases the system singleton
//   - Camera.Close() releases the camera handle
//   - Image.Release() returns the image buffer to the SDK
//
// IMPORTANT: All images MUST be released BEFORE calling EndAcquisition().
// When acquiring multiple images in a loop, release each image immediately
// after processing, not via defer:
//
//	cam.BeginAcquisition()
//	for i := 0; i < 10; i++ {
//	    img, err := cam.NextImage(time.Second)
//	    if err != nil {
//	        continue
//	    }
//	    // Process image...
//	    img.Release() // Release immediately, not defer!
//	}
//	cam.EndAcquisition()
//
// For single image capture, defer is safe as shown in the examples above.
//
// # Long Exposure Handling
//
// When capturing images with long exposures (>1 second), additional care is
// needed when cycling acquisition. After EndAcquisition(), the USB subsystem
// needs time to reset before BeginAcquisition() can succeed.
//
// For workflows that start/stop acquisition per frame, use BeginAcquisitionWithRetry:
//
//	cfg := spinnaker.DefaultAcquisitionRetryConfig()
//	for i := 0; i < numFrames; i++ {
//	    if err := cam.BeginAcquisitionWithRetry(cfg); err != nil {
//	        log.Fatal(err)
//	    }
//	    img, _ := cam.NextImage(timeout)
//	    // Process...
//	    img.Release()
//	    cam.EndAcquisition()
//	}
//
// The preferred pattern is to keep acquisition running and capture multiple frames:
//
//	cam.BeginAcquisition()
//	defer cam.EndAcquisition()
//
//	for i := 0; i < numFrames; i++ {
//	    // Change exposure between frames if needed
//	    exposure.SetFloat(newValue)
//	    img, _ := cam.NextImage(timeout)
//	    // Process...
//	    img.Release()
//	}
//
// # Signal Handling
//
// When handling SIGINT or other signals during camera operation, use
// CloseGracefully() instead of Close() to allow the USB subsystem to
// cleanup properly. This prevents pthread mutex assertion failures in libusb.
//
//	sigCh := make(chan os.Signal, 1)
//	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
//	go func() {
//	    <-sigCh
//	    cam.CloseGracefully()
//	    sys.Close()
//	    os.Exit(0)
//	}()
//
// # Platform Support
//
// This package supports:
//   - macOS (Darwin) arm64 and amd64
//   - Linux arm64 and amd64
//
// The Spinnaker SDK must be installed on the system:
//   - macOS: /Applications/Spinnaker
//   - Linux: /opt/spinnaker
package spinnaker
