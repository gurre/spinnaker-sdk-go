package capi

/*
#include <stdlib.h>
#include "spinc/SpinnakerC.h"
*/
import "C"
import "unsafe"

// CameraInit initializes a camera for use.
// Must be called before acquisition or nodemap access.
func CameraInit(camera SpinCamera) SpinError {
	return SpinError(C.spinCameraInit(C.spinCamera(camera)))
}

// CameraDeInit deinitializes a camera.
func CameraDeInit(camera SpinCamera) SpinError {
	return SpinError(C.spinCameraDeInit(C.spinCamera(camera)))
}

// CameraRelease releases a camera handle.
func CameraRelease(camera SpinCamera) SpinError {
	return SpinError(C.spinCameraRelease(C.spinCamera(camera)))
}

// CameraBeginAcquisition starts image acquisition.
func CameraBeginAcquisition(camera SpinCamera) SpinError {
	return SpinError(C.spinCameraBeginAcquisition(C.spinCamera(camera)))
}

// CameraEndAcquisition stops image acquisition.
func CameraEndAcquisition(camera SpinCamera) SpinError {
	return SpinError(C.spinCameraEndAcquisition(C.spinCamera(camera)))
}

// CameraGetNextImage retrieves the next image from the camera.
// The image must be released with ImageRelease.
func CameraGetNextImage(camera SpinCamera, image *SpinImage) SpinError {
	return SpinError(C.spinCameraGetNextImage(C.spinCamera(camera), (*C.spinImage)(unsafe.Pointer(image))))
}

// CameraGetNextImageEx retrieves the next image with a timeout in milliseconds.
// The image must be released with ImageRelease.
func CameraGetNextImageEx(camera SpinCamera, timeoutMs uint64, image *SpinImage) SpinError {
	return SpinError(C.spinCameraGetNextImageEx(C.spinCamera(camera), C.uint64_t(timeoutMs), (*C.spinImage)(unsafe.Pointer(image))))
}

// CameraIsStreaming checks if the camera is currently acquiring images.
func CameraIsStreaming(camera SpinCamera, streaming *Bool8) SpinError {
	return SpinError(C.spinCameraIsStreaming(C.spinCamera(camera), (*C.bool8_t)(streaming)))
}

// CameraIsValid checks if a camera handle is still valid.
func CameraIsValid(camera SpinCamera, valid *Bool8) SpinError {
	return SpinError(C.spinCameraIsValid(C.spinCamera(camera), (*C.bool8_t)(valid)))
}

// CameraIsInitialized checks if a camera is currently initialized.
func CameraIsInitialized(camera SpinCamera, initialized *Bool8) SpinError {
	return SpinError(C.spinCameraIsInitialized(C.spinCamera(camera), (*C.bool8_t)(initialized)))
}

// CameraGetNodeMap retrieves the GenICam nodemap from a camera.
func CameraGetNodeMap(camera SpinCamera, nodeMap *SpinNodeMapHandle) SpinError {
	return SpinError(C.spinCameraGetNodeMap(C.spinCamera(camera), (*C.spinNodeMapHandle)(unsafe.Pointer(nodeMap))))
}

// CameraGetTLDeviceNodeMap retrieves the transport layer device nodemap.
func CameraGetTLDeviceNodeMap(camera SpinCamera, nodeMap *SpinNodeMapHandle) SpinError {
	return SpinError(C.spinCameraGetTLDeviceNodeMap(C.spinCamera(camera), (*C.spinNodeMapHandle)(unsafe.Pointer(nodeMap))))
}

// CameraGetTLStreamNodeMap retrieves the transport layer stream nodemap.
func CameraGetTLStreamNodeMap(camera SpinCamera, nodeMap *SpinNodeMapHandle) SpinError {
	return SpinError(C.spinCameraGetTLStreamNodeMap(C.spinCamera(camera), (*C.spinNodeMapHandle)(unsafe.Pointer(nodeMap))))
}

// CameraGetDeviceID retrieves a unique identifier for the camera.
func CameraGetDeviceID(camera SpinCamera, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinCameraGetDeviceID(C.spinCamera(camera), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// CameraGetDeviceSerialNumber retrieves the camera's serial number.
func CameraGetDeviceSerialNumber(camera SpinCamera, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinCameraGetDeviceSerialNumber(C.spinCamera(camera), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}
