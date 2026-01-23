package spinnaker

import (
	"fmt"
	"runtime"
	"sync"
	"time"

	"github.com/gurre/spinnaker-sdk-go/internal/capi"
)

// Camera represents a connection to a physical camera.
// Operations are serialized via an internal mutex for thread safety.
// The camera must be closed when done to release resources.
//
// Example:
//
//	cam, err := sys.CameraBySerial("12345678")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer cam.Close()
//
//	if err := cam.Init(); err != nil {
//	    log.Fatal(err)
//	}
type Camera struct {
	mu          sync.Mutex
	handle      capi.SpinCamera
	system      *System
	serial      string
	initialized bool
	streaming   bool
	closed      bool
}

// newCamera creates a new Camera from a C handle.
func newCamera(handle capi.SpinCamera, system *System) *Camera {
	cam := &Camera{
		handle: handle,
		system: system,
	}

	// Get serial number (best effort, before Init)
	buf := make([]byte, 256)
	if n, err := capi.CameraGetDeviceSerialNumber(handle, buf); err == capi.ErrSuccess && n > 0 {
		cam.serial = string(buf[:n-1]) // Remove null terminator
	}

	runtime.SetFinalizer(cam, (*Camera).cleanup)
	return cam
}

// cleanup is called by the finalizer as a safety net.
func (c *Camera) cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.closed {
		if c.streaming {
			_ = capi.CameraEndAcquisition(c.handle)
		}
		if c.initialized {
			_ = capi.CameraDeInit(c.handle)
		}
		_ = capi.CameraRelease(c.handle)
		c.closed = true
	}
}

// Serial returns the camera's serial number.
func (c *Camera) Serial() string {
	return c.serial
}

// Init initializes the camera for use.
// Must be called before acquisition or nodemap access.
//
// Example:
//
//	if err := cam.Init(); err != nil {
//	    log.Fatal(err)
//	}
//	// Camera is now ready for configuration and acquisition
func (c *Camera) Init() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}
	if c.initialized {
		return nil // Already initialized
	}

	if err := checkErr(capi.CameraInit(c.handle), "CameraInit"); err != nil {
		return err
	}

	c.initialized = true
	return nil
}

// DeInit deinitializes the camera.
// Stops acquisition if running.
func (c *Camera) DeInit() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}
	if !c.initialized {
		return nil // Not initialized
	}

	// Stop acquisition if running
	if c.streaming {
		if err := checkErr(capi.CameraEndAcquisition(c.handle), "CameraEndAcquisition"); err != nil {
			return err
		}
		c.streaming = false
	}

	if err := checkErr(capi.CameraDeInit(c.handle), "CameraDeInit"); err != nil {
		return err
	}

	c.initialized = false
	return nil
}

// Close releases the camera handle.
// Automatically calls DeInit and EndAcquisition if needed.
// Includes small delays between cleanup steps to allow USB subsystem to settle.
func (c *Camera) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}

	// Mark as closed first to prevent concurrent operations
	c.closed = true
	runtime.SetFinalizer(c, nil)

	// Stop acquisition if running
	if c.streaming {
		_ = capi.CameraEndAcquisition(c.handle)
		c.streaming = false
		// Allow USB buffer drain
		time.Sleep(50 * time.Millisecond)
	}

	// Deinitialize if initialized
	if c.initialized {
		_ = capi.CameraDeInit(c.handle)
		c.initialized = false
		// Allow cleanup to settle
		time.Sleep(50 * time.Millisecond)
	}

	if err := checkErr(capi.CameraRelease(c.handle), "CameraRelease"); err != nil {
		return err
	}

	return nil
}

// CloseGracefully releases the camera with extended delays for signal-safe cleanup.
// Use this method when handling SIGINT or other interruption scenarios where the
// USB subsystem may need extra time to complete pending operations.
//
// This method is slower than Close() but more reliable when the process is
// being interrupted, as it reduces the chance of pthread mutex assertion failures.
//
// Example:
//
//	sigCh := make(chan os.Signal, 1)
//	signal.Notify(sigCh, syscall.SIGINT)
//	go func() {
//	    <-sigCh
//	    cam.CloseGracefully()
//	    sys.Close()
//	    os.Exit(0)
//	}()
func (c *Camera) CloseGracefully() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}

	// Mark as closed first to prevent concurrent operations
	c.closed = true
	runtime.SetFinalizer(c, nil)

	// Extended cleanup with longer delays for signal safety
	if c.streaming {
		_ = capi.CameraEndAcquisition(c.handle)
		c.streaming = false
		time.Sleep(200 * time.Millisecond)
	}

	if c.initialized {
		_ = capi.CameraDeInit(c.handle)
		c.initialized = false
		time.Sleep(200 * time.Millisecond)
	}

	_ = capi.CameraRelease(c.handle)
	return nil
}

// BeginAcquisition starts image acquisition.
// The camera must be initialized first.
//
// Example:
//
//	if err := cam.BeginAcquisition(); err != nil {
//	    log.Fatal(err)
//	}
//	defer cam.EndAcquisition()
func (c *Camera) BeginAcquisition() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}
	if !c.initialized {
		return ErrNotInitialized
	}
	if c.streaming {
		return nil // Already streaming
	}

	if err := checkErr(capi.CameraBeginAcquisition(c.handle), "CameraBeginAcquisition"); err != nil {
		return err
	}

	c.streaming = true
	return nil
}

// AcquisitionRetryConfig configures retry behavior for BeginAcquisitionWithRetry.
// All fields have sensible defaults when zero-valued.
type AcquisitionRetryConfig struct {
	// MaxRetries is the maximum number of retry attempts (default: 5)
	MaxRetries int
	// InitialDelay is the delay before first retry (default: 100ms)
	InitialDelay time.Duration
	// MaxDelay is the maximum delay between retries (default: 2s)
	MaxDelay time.Duration
	// BackoffFactor multiplies delay after each retry (default: 2.0)
	BackoffFactor float64
}

// DefaultAcquisitionRetryConfig returns sensible defaults for long exposure recovery.
// These values are tuned for USB3 cameras after exposures up to 30 seconds.
func DefaultAcquisitionRetryConfig() AcquisitionRetryConfig {
	return AcquisitionRetryConfig{
		MaxRetries:    5,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:      2 * time.Second,
		BackoffFactor: 2.0,
	}
}

// BeginAcquisitionWithRetry starts image acquisition with automatic retry on
// transient errors (NO_DATA, RESOURCE_IN_USE, NOT_AVAILABLE). This is useful
// when calling BeginAcquisition shortly after EndAcquisition, especially after
// long exposures where the USB subsystem needs time to reset.
//
// For workflows that cycle acquisition per frame, use this instead of
// BeginAcquisition to handle USB subsystem timing gracefully.
//
// Example:
//
//	cfg := spinnaker.DefaultAcquisitionRetryConfig()
//	if err := cam.BeginAcquisitionWithRetry(cfg); err != nil {
//	    log.Fatal(err)
//	}
//	defer cam.EndAcquisition()
func (c *Camera) BeginAcquisitionWithRetry(cfg AcquisitionRetryConfig) error {
	// Apply defaults for zero values
	if cfg.MaxRetries == 0 {
		cfg.MaxRetries = 5
	}
	if cfg.InitialDelay == 0 {
		cfg.InitialDelay = 100 * time.Millisecond
	}
	if cfg.MaxDelay == 0 {
		cfg.MaxDelay = 2 * time.Second
	}
	if cfg.BackoffFactor == 0 {
		cfg.BackoffFactor = 2.0
	}

	delay := cfg.InitialDelay
	var lastErr error

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(delay)
			delay = time.Duration(float64(delay) * cfg.BackoffFactor)
			if delay > cfg.MaxDelay {
				delay = cfg.MaxDelay
			}
		}

		err := c.BeginAcquisition()
		if err == nil {
			return nil
		}

		lastErr = err

		// Only retry on transient errors
		if !IsTransientAcquisitionError(err) {
			return err
		}
	}

	return fmt.Errorf("begin acquisition failed after %d retries: %w", cfg.MaxRetries, lastErr)
}

// EndAcquisition stops image acquisition.
func (c *Camera) EndAcquisition() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}
	if !c.streaming {
		return nil // Not streaming
	}

	if err := checkErr(capi.CameraEndAcquisition(c.handle), "CameraEndAcquisition"); err != nil {
		return err
	}

	c.streaming = false
	return nil
}

// NextImage retrieves the next image with a timeout.
// The returned Image must be released by calling Image.Release().
// Returns ErrNotStreaming if acquisition has not been started.
//
// Example:
//
//	img, err := cam.NextImage(time.Second)
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer img.Release()
//
//	gray, err := img.ToGray()
//	if err != nil {
//	    log.Fatal(err)
//	}
func (c *Camera) NextImage(timeout time.Duration) (*Image, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, ErrAlreadyClosed
	}
	if !c.streaming {
		return nil, ErrNotStreaming
	}

	var imgHandle capi.SpinImage
	timeoutMs := uint64(timeout.Milliseconds())
	if timeoutMs == 0 {
		timeoutMs = 1 // Minimum 1ms
	}

	if err := checkErr(capi.CameraGetNextImageEx(c.handle, timeoutMs, &imgHandle), "CameraGetNextImageEx"); err != nil {
		return nil, err
	}

	return newImage(imgHandle)
}

// IsStreaming returns true if the camera is currently acquiring images.
func (c *Camera) IsStreaming() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.streaming
}

// IsInitialized returns true if the camera is initialized.
func (c *Camera) IsInitialized() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.initialized
}

// NodeMap returns the camera's GenICam nodemap for configuration.
// Use this to access features like ExposureTime, Gain, PixelFormat.
// The camera must be initialized first.
//
// Example:
//
//	nm, err := cam.NodeMap()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	exposure, err := nm.Node("ExposureTime")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if err := exposure.SetFloat(10000.0); err != nil {
//	    log.Fatal(err)
//	}
func (c *Camera) NodeMap() (*NodeMap, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, ErrAlreadyClosed
	}
	if !c.initialized {
		return nil, ErrNotInitialized
	}

	var handle capi.SpinNodeMapHandle
	if err := checkErr(capi.CameraGetNodeMap(c.handle, &handle), "CameraGetNodeMap"); err != nil {
		return nil, err
	}

	return &NodeMap{handle: handle}, nil
}

// TLDeviceNodeMap returns the transport layer device nodemap.
// Contains device-specific properties like DeviceSerialNumber, DeviceModelName.
func (c *Camera) TLDeviceNodeMap() (*NodeMap, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, ErrAlreadyClosed
	}

	var handle capi.SpinNodeMapHandle
	if err := checkErr(capi.CameraGetTLDeviceNodeMap(c.handle, &handle), "CameraGetTLDeviceNodeMap"); err != nil {
		return nil, err
	}

	return &NodeMap{handle: handle}, nil
}

// TLStreamNodeMap returns the transport layer stream nodemap.
// Contains stream-specific properties like StreamBufferCountMode.
func (c *Camera) TLStreamNodeMap() (*NodeMap, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return nil, ErrAlreadyClosed
	}
	if !c.initialized {
		return nil, ErrNotInitialized
	}

	var handle capi.SpinNodeMapHandle
	if err := checkErr(capi.CameraGetTLStreamNodeMap(c.handle, &handle), "CameraGetTLStreamNodeMap"); err != nil {
		return nil, err
	}

	return &NodeMap{handle: handle}, nil
}

// DeviceID returns a unique identifier for the camera.
func (c *Camera) DeviceID() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return "", ErrAlreadyClosed
	}

	buf := make([]byte, 256)
	n, err := capi.CameraGetDeviceID(c.handle, buf)
	if err != capi.ErrSuccess {
		return "", checkErr(err, "CameraGetDeviceID")
	}

	if n > 0 {
		return string(buf[:n-1]), nil // Remove null terminator
	}
	return "", nil
}
