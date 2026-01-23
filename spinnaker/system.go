package spinnaker

import (
	"fmt"
	"runtime"
	"sync"

	"github.com/gurre/spinnaker-sdk-go/internal/capi"
)

// System represents the Spinnaker system singleton.
// It provides access to connected cameras and SDK information.
// The system must be closed when done to release resources.
//
// Example:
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
//	fmt.Printf("Found %d cameras\n", len(cameras))
type System struct {
	mu     sync.Mutex
	handle capi.SpinSystem
	closed bool
}

// NewSystem creates and returns the Spinnaker system instance.
// Only one instance can exist at a time (SDK singleton).
// The caller must call Close() when done.
//
// Example:
//
//	sys, err := spinnaker.NewSystem()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer sys.Close()
func NewSystem() (*System, error) {
	var handle capi.SpinSystem
	if err := checkErr(capi.SystemGetInstance(&handle), "SystemGetInstance"); err != nil {
		return nil, err
	}

	sys := &System{handle: handle}
	runtime.SetFinalizer(sys, (*System).cleanup)
	return sys, nil
}

// cleanup is called by the finalizer as a safety net.
// Users should call Close() explicitly.
func (s *System) cleanup() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		// Log warning about leaked resource in production
		_ = capi.SystemReleaseInstance(s.handle)
		s.closed = true
	}
}

// Close releases the system instance.
// All cameras obtained from this system should be closed first.
func (s *System) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return ErrAlreadyClosed
	}

	// Force GC to run any pending camera finalizers before releasing system.
	// This helps prevent libusb race conditions during USB cleanup.
	runtime.GC()

	if err := checkErr(capi.SystemReleaseInstance(s.handle), "SystemReleaseInstance"); err != nil {
		return err
	}

	s.closed = true
	runtime.SetFinalizer(s, nil)
	return nil
}

// Cameras returns all connected cameras.
// The returned slice is empty (not nil) if no cameras are found.
// Each camera must be closed when done.
//
// Example:
//
//	cameras, err := sys.Cameras()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, cam := range cameras {
//	    defer cam.Close()
//	    fmt.Println(cam.Serial())
//	}
func (s *System) Cameras() ([]*Camera, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, ErrAlreadyClosed
	}

	// Create empty camera list
	var cameraList capi.SpinCameraList
	if err := checkErr(capi.CameraListCreateEmpty(&cameraList), "CameraListCreateEmpty"); err != nil {
		return nil, err
	}
	defer func() {
		_ = capi.CameraListClear(cameraList)
		_ = capi.CameraListDestroy(cameraList)
	}()

	// Get cameras from system
	if err := checkErr(capi.SystemGetCameras(s.handle, cameraList), "SystemGetCameras"); err != nil {
		return nil, err
	}

	// Get camera count
	var size capi.SizeT
	if err := checkErr(capi.CameraListGetSize(cameraList, &size), "CameraListGetSize"); err != nil {
		return nil, err
	}

	// Return empty slice if no cameras
	if size == 0 {
		return []*Camera{}, nil
	}

	// Get each camera
	cameras := make([]*Camera, 0, size)
	for i := capi.SizeT(0); i < size; i++ {
		var camHandle capi.SpinCamera
		if err := checkErr(capi.CameraListGet(cameraList, i, &camHandle), "CameraListGet"); err != nil {
			// Release already obtained cameras on error
			for _, c := range cameras {
				_ = c.Close()
			}
			return nil, err
		}

		cam := newCamera(camHandle, s)
		cameras = append(cameras, cam)
	}

	return cameras, nil
}

// CameraBySerial returns a camera by its serial number.
// Returns ErrCameraNotFound if no camera matches.
// The camera must be closed when done.
//
// Example:
//
//	cam, err := sys.CameraBySerial("12345678")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	defer cam.Close()
func (s *System) CameraBySerial(serial string) (*Camera, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return nil, ErrAlreadyClosed
	}

	// Create empty camera list
	var cameraList capi.SpinCameraList
	if err := checkErr(capi.CameraListCreateEmpty(&cameraList), "CameraListCreateEmpty"); err != nil {
		return nil, err
	}
	defer func() {
		_ = capi.CameraListClear(cameraList)
		_ = capi.CameraListDestroy(cameraList)
	}()

	// Get cameras from system
	if err := checkErr(capi.SystemGetCameras(s.handle, cameraList), "SystemGetCameras"); err != nil {
		return nil, err
	}

	// Get camera by serial
	var camHandle capi.SpinCamera
	err := capi.CameraListGetBySerial(cameraList, serial, &camHandle)
	if err != capi.ErrSuccess {
		return nil, ErrCameraNotFound
	}

	// Check if handle is nil (camera not found)
	if camHandle == nil {
		return nil, ErrCameraNotFound
	}

	return newCamera(camHandle, s), nil
}

// Version returns the Spinnaker library version.
//
// Example:
//
//	ver, err := sys.Version()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Spinnaker %d.%d.%d.%d\n", ver.Major, ver.Minor, ver.Type, ver.Build)
func (s *System) Version() (Version, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.closed {
		return Version{}, ErrAlreadyClosed
	}

	ver, err := capi.SystemGetLibraryVersion(s.handle)
	if err != capi.ErrSuccess {
		return Version{}, checkErr(err, "SystemGetLibraryVersion")
	}

	return Version{
		Major: ver.Major,
		Minor: ver.Minor,
		Type:  ver.Type,
		Build: ver.Build,
	}, nil
}

// Version holds SDK version information.
type Version struct {
	Major uint32
	Minor uint32
	Type  uint32
	Build uint32
}

// String returns the version as a formatted string.
func (v Version) String() string {
	return fmt.Sprintf("%d.%d.%d.%d", v.Major, v.Minor, v.Type, v.Build)
}
