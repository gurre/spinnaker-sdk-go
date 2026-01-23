//go:build integration

package spinnaker

import (
	"image"
	"testing"
	"time"
)

// Integration tests require a connected Spinnaker-compatible camera.
// Run with: go test -tags=integration -count=1 ./spinnaker/...

func TestIntegration_SystemVersion(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	defer func() { _ = sys.Close() }()

	ver, err := sys.Version()
	if err != nil {
		t.Fatalf("Version() failed: %v", err)
	}

	// Version components should be reasonable
	if ver.Major == 0 && ver.Minor == 0 && ver.Build == 0 {
		t.Error("Version appears to be all zeros")
	}

	verStr := ver.String()
	if verStr == "" {
		t.Error("Version.String() returned empty string")
	}
	t.Logf("Spinnaker SDK version: %s", verStr)
}

func TestIntegration_CameraDiscovery(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	defer func() { _ = sys.Close() }()

	cameras, err := sys.Cameras()
	if err != nil {
		t.Fatalf("Cameras() failed: %v", err)
	}

	if len(cameras) == 0 {
		t.Skip("No cameras found - skipping camera tests")
	}

	t.Logf("Found %d camera(s)", len(cameras))
	for i, cam := range cameras {
		t.Logf("  Camera %d: Serial=%s", i, cam.Serial())
		_ = cam.Close()
	}
}

func TestIntegration_CameraBySerial(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	defer func() { _ = sys.Close() }()

	cameras, err := sys.Cameras()
	if err != nil {
		t.Fatalf("Cameras() failed: %v", err)
	}

	if len(cameras) == 0 {
		t.Skip("No cameras found")
	}

	// Get the serial of the first camera
	serial := cameras[0].Serial()
	for _, cam := range cameras {
		_ = cam.Close()
	}

	// Now get the camera by serial
	cam, err := sys.CameraBySerial(serial)
	if err != nil {
		t.Fatalf("CameraBySerial(%s) failed: %v", serial, err)
	}
	defer func() { _ = cam.Close() }()

	if cam.Serial() != serial {
		t.Errorf("Serial mismatch: got %s, want %s", cam.Serial(), serial)
	}
}

func TestIntegration_CameraBySerial_NotFound(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	defer func() { _ = sys.Close() }()

	_, err = sys.CameraBySerial("NONEXISTENT_SERIAL_12345")
	if err != ErrCameraNotFound {
		t.Errorf("Expected ErrCameraNotFound, got: %v", err)
	}
}

func TestIntegration_CameraInitDeInit(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	// Initially not initialized
	if cam.IsInitialized() {
		t.Error("Camera should not be initialized initially")
	}

	// Initialize
	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	if !cam.IsInitialized() {
		t.Error("Camera should be initialized after Init()")
	}

	// Double init should be idempotent
	if err := cam.Init(); err != nil {
		t.Errorf("Second Init() failed: %v", err)
	}

	// DeInit
	if err := cam.DeInit(); err != nil {
		t.Fatalf("DeInit() failed: %v", err)
	}

	if cam.IsInitialized() {
		t.Error("Camera should not be initialized after DeInit()")
	}
}

func TestIntegration_CameraDeviceID(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	deviceID, err := cam.DeviceID()
	if err != nil {
		t.Fatalf("DeviceID() failed: %v", err)
	}

	if deviceID == "" {
		t.Error("DeviceID() returned empty string")
	}
	t.Logf("Device ID: %s", deviceID)
}

func TestIntegration_NodeMap(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}

	// Test node count
	count, err := nm.NodeCount()
	if err != nil {
		t.Fatalf("NodeCount() failed: %v", err)
	}
	if count == 0 {
		t.Error("NodeCount() returned 0")
	}
	t.Logf("NodeMap has %d nodes", count)
}

func TestIntegration_NodeMap_Width(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}

	width, err := nm.Node("Width")
	if err != nil {
		t.Fatalf("Node(Width) failed: %v", err)
	}

	// Check type
	if width.Type() != NodeTypeInteger {
		t.Errorf("Width type = %s, want Integer", width.Type())
	}

	// Get value
	val, err := width.GetInt()
	if err != nil {
		t.Fatalf("Width.GetInt() failed: %v", err)
	}

	// Width should be positive and reasonable (1-65535)
	if val <= 0 || val > 65535 {
		t.Errorf("Width value %d seems unreasonable", val)
	}
	t.Logf("Width: %d pixels", val)

	// Get range
	min, max, inc, err := width.IntRange()
	if err != nil {
		t.Fatalf("Width.IntRange() failed: %v", err)
	}

	// Property: current value should be within range
	if val < min || val > max {
		t.Errorf("Width %d outside range [%d, %d]", val, min, max)
	}

	// Property: increment should be positive
	if inc <= 0 {
		t.Errorf("Width increment %d should be positive", inc)
	}

	t.Logf("Width range: [%d, %d], increment: %d", min, max, inc)
}

func TestIntegration_NodeMap_ExposureTime(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}

	exposure, err := nm.Node("ExposureTime")
	if err != nil {
		t.Skipf("ExposureTime node not available: %v", err)
	}

	// Check type
	if exposure.Type() != NodeTypeFloat {
		t.Errorf("ExposureTime type = %s, want Float", exposure.Type())
	}

	// Get initial value
	initialVal, err := exposure.GetFloat()
	if err != nil {
		t.Fatalf("ExposureTime.GetFloat() failed: %v", err)
	}
	t.Logf("Initial ExposureTime: %.2f us", initialVal)

	// Get range
	min, max, err := exposure.FloatRange()
	if err != nil {
		t.Fatalf("ExposureTime.FloatRange() failed: %v", err)
	}

	// Property: current value should be within range
	if initialVal < min || initialVal > max {
		t.Errorf("ExposureTime %f outside range [%f, %f]", initialVal, min, max)
	}
	t.Logf("ExposureTime range: [%.2f, %.2f]", min, max)

	// Set a new value (within range)
	newVal := min + (max-min)*0.1 // 10% of range
	if exposure.IsWritable() {
		if err := exposure.SetFloat(newVal); err != nil {
			t.Errorf("SetFloat(%f) failed: %v", newVal, err)
		}

		// Verify the change
		readBack, err := exposure.GetFloat()
		if err != nil {
			t.Errorf("GetFloat() after set failed: %v", err)
		}

		// Property: value should be close to what we set (may be quantized)
		tolerance := (max - min) * 0.01 // 1% tolerance
		if readBack < newVal-tolerance || readBack > newVal+tolerance {
			t.Errorf("ReadBack %f differs too much from set value %f", readBack, newVal)
		}
		t.Logf("Set ExposureTime to %.2f, read back %.2f", newVal, readBack)

		// Restore original value
		_ = exposure.SetFloat(initialVal)
	}
}

func TestIntegration_NodeMap_PixelFormat(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}

	pixelFormat, err := nm.Node("PixelFormat")
	if err != nil {
		t.Fatalf("Node(PixelFormat) failed: %v", err)
	}

	// Check type
	if pixelFormat.Type() != NodeTypeEnumeration {
		t.Errorf("PixelFormat type = %s, want Enumeration", pixelFormat.Type())
	}

	// Get current value
	val, err := pixelFormat.GetEnumValue()
	if err != nil {
		t.Fatalf("PixelFormat.GetEnumValue() failed: %v", err)
	}

	if val == "" {
		t.Error("PixelFormat returned empty string")
	}
	t.Logf("PixelFormat: %s", val)
}

func TestIntegration_ImageAcquisition(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	// Set continuous acquisition mode
	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}

	acqMode, err := nm.Node("AcquisitionMode")
	if err == nil && acqMode.IsWritable() {
		_ = acqMode.SetEnumValue("Continuous")
	}

	// Begin acquisition
	if acqErr := cam.BeginAcquisition(); acqErr != nil {
		t.Fatalf("BeginAcquisition() failed: %v", acqErr)
	}
	defer func() { _ = cam.EndAcquisition() }()

	if !cam.IsStreaming() {
		t.Error("Camera should be streaming after BeginAcquisition()")
	}

	// Acquire image
	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	defer func() { _ = img.Release() }()

	// Verify image properties
	if img.Width() <= 0 {
		t.Errorf("Image width %d should be positive", img.Width())
	}
	if img.Height() <= 0 {
		t.Errorf("Image height %d should be positive", img.Height())
	}
	if img.Stride() <= 0 {
		t.Errorf("Image stride %d should be positive", img.Stride())
	}

	// Property: stride >= width * bytes_per_pixel (for packed formats)
	bpp := img.PixelFormat().BytesPerPixel()
	minStride := img.Width() * bpp
	if img.Stride() < minStride {
		t.Errorf("Stride %d < width*bpp (%d)", img.Stride(), minStride)
	}

	t.Logf("Image: %dx%d, stride=%d, format=%s, timestamp=%d, frameID=%d",
		img.Width(), img.Height(), img.Stride(), img.PixelFormat(),
		img.Timestamp(), img.FrameID())
}

func TestIntegration_ImageData(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	defer func() { _ = img.Release() }()

	// Skip incomplete images
	if img.IsIncomplete() {
		t.Skipf("Image incomplete, status: %d", img.Status())
	}

	// Get data (copy)
	data, err := img.Data()
	if err != nil {
		t.Fatalf("Data() failed: %v", err)
	}

	// Property: data size should match expected
	expectedSize := img.Height() * img.Stride()
	if len(data) < expectedSize {
		t.Errorf("Data size %d < expected %d (height*stride)", len(data), expectedSize)
	}

	// Get data unsafe (no copy)
	dataUnsafe, err := img.DataUnsafe()
	if err != nil {
		t.Fatalf("DataUnsafe() failed: %v", err)
	}

	// Property: both methods should return same size
	if len(data) != len(dataUnsafe) {
		t.Errorf("Data() size %d != DataUnsafe() size %d", len(data), len(dataUnsafe))
	}

	// Property: data should match
	for i := 0; i < len(data); i++ {
		if data[i] != dataUnsafe[i] {
			t.Errorf("Data mismatch at index %d: %d != %d", i, data[i], dataUnsafe[i])
			break
		}
	}

	t.Logf("Image data: %d bytes", len(data))
}

func TestIntegration_ImageToGray(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	// Try to set Mono8 pixel format
	nm, err := cam.NodeMap()
	if err != nil {
		t.Fatalf("NodeMap() failed: %v", err)
	}
	pf, pfErr := nm.Node("PixelFormat")
	if pfErr == nil && pf.IsWritable() {
		_ = pf.SetEnumValue("Mono8")
	}

	if acqErr := cam.BeginAcquisition(); acqErr != nil {
		t.Fatalf("BeginAcquisition() failed: %v", acqErr)
	}
	defer func() { _ = cam.EndAcquisition() }()

	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	defer func() { _ = img.Release() }()

	if img.IsIncomplete() {
		t.Skipf("Image incomplete, status: %d", img.Status())
	}

	gray, err := img.ToGray()
	if err != nil {
		t.Fatalf("ToGray() failed: %v", err)
	}

	// Verify image.Gray properties
	bounds := gray.Bounds()

	// Property: bounds should match image dimensions
	if bounds.Dx() != img.Width() {
		t.Errorf("Gray width %d != Image width %d", bounds.Dx(), img.Width())
	}
	if bounds.Dy() != img.Height() {
		t.Errorf("Gray height %d != Image height %d", bounds.Dy(), img.Height())
	}

	// Property: pixel data size should be width * height
	expectedPixels := img.Width() * img.Height()
	if len(gray.Pix) != expectedPixels {
		t.Errorf("Gray.Pix size %d != expected %d", len(gray.Pix), expectedPixels)
	}

	// Property: stride should be width for Gray images
	if gray.Stride != img.Width() {
		t.Errorf("Gray.Stride %d != width %d", gray.Stride, img.Width())
	}

	// Verify it implements image.Image
	var _ image.Image = gray

	t.Logf("ToGray: %dx%d, %d pixels", bounds.Dx(), bounds.Dy(), len(gray.Pix))
}

func TestIntegration_ImageToRGBA(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	defer func() { _ = img.Release() }()

	if img.IsIncomplete() {
		t.Skipf("Image incomplete, status: %d", img.Status())
	}

	rgba, err := img.ToRGBA()
	if err != nil {
		t.Fatalf("ToRGBA() failed: %v", err)
	}

	bounds := rgba.Bounds()

	// Property: bounds should match image dimensions
	if bounds.Dx() != img.Width() {
		t.Errorf("RGBA width %d != Image width %d", bounds.Dx(), img.Width())
	}
	if bounds.Dy() != img.Height() {
		t.Errorf("RGBA height %d != Image height %d", bounds.Dy(), img.Height())
	}

	// Property: pixel data size should be width * height * 4
	expectedPixels := img.Width() * img.Height() * 4
	if len(rgba.Pix) != expectedPixels {
		t.Errorf("RGBA.Pix size %d != expected %d", len(rgba.Pix), expectedPixels)
	}

	// Property: stride should be width * 4 for RGBA images
	if rgba.Stride != img.Width()*4 {
		t.Errorf("RGBA.Stride %d != width*4 %d", rgba.Stride, img.Width()*4)
	}

	// Verify it implements image.Image
	var _ image.Image = rgba

	t.Logf("ToRGBA: %dx%d, %d bytes", bounds.Dx(), bounds.Dy(), len(rgba.Pix))
}

func TestIntegration_MultipleFrames(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	const numFrames = 10
	var lastFrameID uint64
	var lastTimestamp uint64

	for i := 0; i < numFrames; i++ {
		img, err := cam.NextImage(5 * time.Second)
		if err != nil {
			t.Fatalf("NextImage() %d failed: %v", i, err)
		}

		if !img.IsIncomplete() {
			// Property: frame IDs should be monotonically increasing
			if i > 0 && img.FrameID() <= lastFrameID {
				t.Errorf("Frame %d: ID %d not > previous %d", i, img.FrameID(), lastFrameID)
			}

			// Property: timestamps should be monotonically increasing
			if i > 0 && img.Timestamp() <= lastTimestamp {
				t.Errorf("Frame %d: timestamp %d not > previous %d", i, img.Timestamp(), lastTimestamp)
			}

			lastFrameID = img.FrameID()
			lastTimestamp = img.Timestamp()
		}

		if err := img.Release(); err != nil {
			t.Errorf("Release() %d failed: %v", i, err)
		}
	}

	t.Logf("Acquired %d frames, last frameID=%d", numFrames, lastFrameID)
}

func TestIntegration_TLDeviceNodeMap(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	// TLDeviceNodeMap doesn't require Init
	nm, err := cam.TLDeviceNodeMap()
	if err != nil {
		t.Fatalf("TLDeviceNodeMap() failed: %v", err)
	}

	// Get device serial number
	serial, err := nm.Node("DeviceSerialNumber")
	if err != nil {
		t.Skipf("DeviceSerialNumber node not available: %v", err)
	}

	val, err := serial.GetString()
	if err != nil {
		t.Fatalf("DeviceSerialNumber.GetString() failed: %v", err)
	}

	// Property: serial from node should match camera serial
	if val != cam.Serial() {
		t.Errorf("TL serial %s != camera serial %s", val, cam.Serial())
	}

	t.Logf("TL Device Serial: %s", val)
}

func TestIntegration_ImageBounds(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	defer func() { _ = img.Release() }()

	bounds := img.Bounds()

	// Property: bounds min should be (0,0)
	if bounds.Min.X != 0 || bounds.Min.Y != 0 {
		t.Errorf("Bounds.Min should be (0,0), got %v", bounds.Min)
	}

	// Property: bounds should match width/height
	if bounds.Max.X != img.Width() || bounds.Max.Y != img.Height() {
		t.Errorf("Bounds.Max (%d,%d) != dimensions (%d,%d)",
			bounds.Max.X, bounds.Max.Y, img.Width(), img.Height())
	}
}

func TestIntegration_DoubleRelease(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}

	// First release should succeed
	if err := img.Release(); err != nil {
		t.Fatalf("First Release() failed: %v", err)
	}

	// Second release should return ErrAlreadyClosed
	if err := img.Release(); err != ErrAlreadyClosed {
		t.Errorf("Second Release() should return ErrAlreadyClosed, got: %v", err)
	}
}

func TestIntegration_DoubleClose(t *testing.T) {
	cam := acquireCamera(t)

	// First close should succeed
	if err := cam.Close(); err != nil {
		t.Fatalf("First Close() failed: %v", err)
	}

	// Second close should return ErrAlreadyClosed
	if err := cam.Close(); err != ErrAlreadyClosed {
		t.Errorf("Second Close() should return ErrAlreadyClosed, got: %v", err)
	}
}

func TestIntegration_SystemDoubleClose(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}

	// First close should succeed
	if err := sys.Close(); err != nil {
		t.Fatalf("First Close() failed: %v", err)
	}

	// Second close should return ErrAlreadyClosed
	if err := sys.Close(); err != ErrAlreadyClosed {
		t.Errorf("Second Close() should return ErrAlreadyClosed, got: %v", err)
	}
}

func TestIntegration_OperationsOnClosedSystem(t *testing.T) {
	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	_ = sys.Close()

	// Cameras() should fail
	_, err = sys.Cameras()
	if err != ErrAlreadyClosed {
		t.Errorf("Cameras() on closed system should return ErrAlreadyClosed, got: %v", err)
	}

	// CameraBySerial() should fail
	_, err = sys.CameraBySerial("12345")
	if err != ErrAlreadyClosed {
		t.Errorf("CameraBySerial() on closed system should return ErrAlreadyClosed, got: %v", err)
	}

	// Version() should fail
	_, err = sys.Version()
	if err != ErrAlreadyClosed {
		t.Errorf("Version() on closed system should return ErrAlreadyClosed, got: %v", err)
	}
}

func TestIntegration_OperationsOnClosedCamera(t *testing.T) {
	cam := acquireCamera(t)

	// Initialize and close
	_ = cam.Init()
	_ = cam.Close()

	// All operations should return ErrAlreadyClosed
	if err := cam.Init(); err != ErrAlreadyClosed {
		t.Errorf("Init() on closed camera should return ErrAlreadyClosed, got: %v", err)
	}

	if err := cam.BeginAcquisition(); err != ErrAlreadyClosed {
		t.Errorf("BeginAcquisition() on closed camera should return ErrAlreadyClosed, got: %v", err)
	}

	_, err := cam.NextImage(time.Second)
	if err != ErrAlreadyClosed {
		t.Errorf("NextImage() on closed camera should return ErrAlreadyClosed, got: %v", err)
	}
}

func TestIntegration_OperationsOnUninitializedCamera(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	// BeginAcquisition without Init should fail
	if err := cam.BeginAcquisition(); err != ErrNotInitialized {
		t.Errorf("BeginAcquisition() without Init should return ErrNotInitialized, got: %v", err)
	}

	// NodeMap without Init should fail
	_, err := cam.NodeMap()
	if err != ErrNotInitialized {
		t.Errorf("NodeMap() without Init should return ErrNotInitialized, got: %v", err)
	}
}

func TestIntegration_NextImageWithoutAcquisition(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	// NextImage without BeginAcquisition should fail
	_, err := cam.NextImage(time.Second)
	if err != ErrNotStreaming {
		t.Errorf("NextImage() without streaming should return ErrNotStreaming, got: %v", err)
	}
}

// acquireCamera is a helper that gets a camera for testing.
// It skips the test if no camera is available.
func acquireCamera(t *testing.T) *Camera {
	t.Helper()

	sys, err := NewSystem()
	if err != nil {
		t.Fatalf("NewSystem() failed: %v", err)
	}
	t.Cleanup(func() { _ = sys.Close() })

	cameras, err := sys.Cameras()
	if err != nil {
		t.Fatalf("Cameras() failed: %v", err)
	}

	if len(cameras) == 0 {
		t.Skip("No cameras found - skipping test")
	}

	// Close extra cameras, keep first
	for i := 1; i < len(cameras); i++ {
		_ = cameras[i].Close()
	}

	return cameras[0]
}

// TestIntegration_BeginAcquisitionWithRetry verifies that retry mechanism
// handles transient errors when restarting acquisition.
// This test cycles start/stop to trigger the conditions that cause NO_DATA errors.
func TestIntegration_BeginAcquisitionWithRetry(t *testing.T) {
	cam := acquireCamera(t)
	defer func() { _ = cam.Close() }()

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}
	defer func() { _ = cam.DeInit() }()

	cfg := DefaultAcquisitionRetryConfig()

	// First acquisition should succeed immediately
	if err := cam.BeginAcquisitionWithRetry(cfg); err != nil {
		t.Fatalf("BeginAcquisitionWithRetry() failed: %v", err)
	}

	// Capture one frame
	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	_ = img.Release()

	// End acquisition
	if err := cam.EndAcquisition(); err != nil {
		t.Fatalf("EndAcquisition() failed: %v", err)
	}

	// Immediately restart - this tests the retry behavior
	// On some cameras/USB configurations this will need retries
	if err := cam.BeginAcquisitionWithRetry(cfg); err != nil {
		t.Fatalf("BeginAcquisitionWithRetry() after restart failed: %v", err)
	}
	defer func() { _ = cam.EndAcquisition() }()

	// Verify we can capture again
	img, err = cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() after restart failed: %v", err)
	}
	_ = img.Release()
}

// TestIntegration_CloseGracefully verifies that graceful close
// doesn't cause crashes during cleanup.
func TestIntegration_CloseGracefully(t *testing.T) {
	cam := acquireCamera(t)

	if err := cam.Init(); err != nil {
		t.Fatalf("Init() failed: %v", err)
	}

	if err := cam.BeginAcquisition(); err != nil {
		t.Fatalf("BeginAcquisition() failed: %v", err)
	}

	// Capture one frame to ensure streaming is active
	img, err := cam.NextImage(5 * time.Second)
	if err != nil {
		t.Fatalf("NextImage() failed: %v", err)
	}
	_ = img.Release()

	// CloseGracefully while streaming - should not crash
	if err := cam.CloseGracefully(); err != nil {
		t.Fatalf("CloseGracefully() failed: %v", err)
	}

	// Verify camera is closed
	if err := cam.BeginAcquisition(); err != ErrAlreadyClosed {
		t.Errorf("Expected ErrAlreadyClosed after CloseGracefully, got: %v", err)
	}
}

// TestIntegration_DefaultAcquisitionRetryConfig verifies default config values
// are sensible and applied correctly.
func TestIntegration_DefaultAcquisitionRetryConfig(t *testing.T) {
	cfg := DefaultAcquisitionRetryConfig()

	if cfg.MaxRetries != 5 {
		t.Errorf("MaxRetries = %d, want 5", cfg.MaxRetries)
	}
	if cfg.InitialDelay != 100*time.Millisecond {
		t.Errorf("InitialDelay = %v, want 100ms", cfg.InitialDelay)
	}
	if cfg.MaxDelay != 2*time.Second {
		t.Errorf("MaxDelay = %v, want 2s", cfg.MaxDelay)
	}
	if cfg.BackoffFactor != 2.0 {
		t.Errorf("BackoffFactor = %f, want 2.0", cfg.BackoffFactor)
	}
}
