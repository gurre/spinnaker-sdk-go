package capi

/*
#include <stdlib.h>
#include "spinc/SpinnakerC.h"
*/
import "C"
import "unsafe"

// SystemGetInstance retrieves the Spinnaker system singleton.
// The returned handle must be released with SystemReleaseInstance.
func SystemGetInstance(system *SpinSystem) SpinError {
	return SpinError(C.spinSystemGetInstance((*C.spinSystem)(unsafe.Pointer(system))))
}

// SystemReleaseInstance releases the Spinnaker system singleton.
func SystemReleaseInstance(system SpinSystem) SpinError {
	return SpinError(C.spinSystemReleaseInstance(C.spinSystem(system)))
}

// SystemGetCameras retrieves a list of cameras from the system.
// The camera list must be created first with CameraListCreateEmpty.
func SystemGetCameras(system SpinSystem, cameraList SpinCameraList) SpinError {
	return SpinError(C.spinSystemGetCameras(C.spinSystem(system), C.spinCameraList(cameraList)))
}

// SystemGetInterfaces retrieves a list of interfaces from the system.
func SystemGetInterfaces(system SpinSystem, interfaceList SpinInterfaceList) SpinError {
	return SpinError(C.spinSystemGetInterfaces(C.spinSystem(system), C.spinInterfaceList(interfaceList)))
}

// LibraryVersion holds SDK version information.
type LibraryVersion struct {
	Major uint32
	Minor uint32
	Type  uint32
	Build uint32
}

// SystemGetLibraryVersion retrieves the Spinnaker library version.
func SystemGetLibraryVersion(system SpinSystem) (LibraryVersion, SpinError) {
	var ver C.spinLibraryVersion
	err := SpinError(C.spinSystemGetLibraryVersion(C.spinSystem(system), &ver))
	return LibraryVersion{
		Major: uint32(ver.major),
		Minor: uint32(ver.minor),
		Type:  uint32(ver._type),
		Build: uint32(ver.build),
	}, err
}

// CameraListCreateEmpty creates an empty camera list.
// The list must be destroyed with CameraListDestroy.
func CameraListCreateEmpty(cameraList *SpinCameraList) SpinError {
	return SpinError(C.spinCameraListCreateEmpty((*C.spinCameraList)(unsafe.Pointer(cameraList))))
}

// CameraListDestroy destroys a camera list.
func CameraListDestroy(cameraList SpinCameraList) SpinError {
	return SpinError(C.spinCameraListDestroy(C.spinCameraList(cameraList)))
}

// CameraListGetSize returns the number of cameras in a list.
func CameraListGetSize(cameraList SpinCameraList, size *SizeT) SpinError {
	return SpinError(C.spinCameraListGetSize(C.spinCameraList(cameraList), (*C.size_t)(size)))
}

// CameraListGet retrieves a camera from a list by index.
// The camera must be released with CameraRelease.
func CameraListGet(cameraList SpinCameraList, index SizeT, camera *SpinCamera) SpinError {
	return SpinError(C.spinCameraListGet(C.spinCameraList(cameraList), C.size_t(index), (*C.spinCamera)(unsafe.Pointer(camera))))
}

// CameraListGetBySerial retrieves a camera from a list by serial number.
// The camera must be released with CameraRelease.
func CameraListGetBySerial(cameraList SpinCameraList, serial string, camera *SpinCamera) SpinError {
	cSerial := C.CString(serial)
	defer C.free(unsafe.Pointer(cSerial))
	return SpinError(C.spinCameraListGetBySerial(C.spinCameraList(cameraList), cSerial, (*C.spinCamera)(unsafe.Pointer(camera))))
}

// CameraListClear clears a camera list.
func CameraListClear(cameraList SpinCameraList) SpinError {
	return SpinError(C.spinCameraListClear(C.spinCameraList(cameraList)))
}

// InterfaceListCreateEmpty creates an empty interface list.
func InterfaceListCreateEmpty(interfaceList *SpinInterfaceList) SpinError {
	return SpinError(C.spinInterfaceListCreateEmpty((*C.spinInterfaceList)(unsafe.Pointer(interfaceList))))
}

// InterfaceListDestroy destroys an interface list.
func InterfaceListDestroy(interfaceList SpinInterfaceList) SpinError {
	return SpinError(C.spinInterfaceListDestroy(C.spinInterfaceList(interfaceList)))
}

// InterfaceListGetSize returns the number of interfaces in a list.
func InterfaceListGetSize(interfaceList SpinInterfaceList, size *SizeT) SpinError {
	return SpinError(C.spinInterfaceListGetSize(C.spinInterfaceList(interfaceList), (*C.size_t)(size)))
}

// InterfaceListClear clears an interface list.
func InterfaceListClear(interfaceList SpinInterfaceList) SpinError {
	return SpinError(C.spinInterfaceListClear(C.spinInterfaceList(interfaceList)))
}
