package spinnaker

import (
	"runtime"
	"sync"
	"time"

	"github.com/xer/spinnaker-sdk-go/internal/capi"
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
func (c *Camera) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.closed {
		return ErrAlreadyClosed
	}

	// Stop acquisition if running
	if c.streaming {
		_ = capi.CameraEndAcquisition(c.handle)
		c.streaming = false
	}

	// Deinitialize if initialized
	if c.initialized {
		_ = capi.CameraDeInit(c.handle)
		c.initialized = false
	}

	if err := checkErr(capi.CameraRelease(c.handle), "CameraRelease"); err != nil {
		return err
	}

	c.closed = true
	runtime.SetFinalizer(c, nil)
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
