package capi

/*
#include <stdlib.h>
#include "spinc/SpinnakerC.h"
*/
import "C"
import "unsafe"

// ImageCreateEmpty creates an empty image.
// The image must be destroyed with ImageDestroy.
func ImageCreateEmpty(image *SpinImage) SpinError {
	return SpinError(C.spinImageCreateEmpty((*C.spinImage)(unsafe.Pointer(image))))
}

// ImageCreate creates a copy of an image.
// The destination image must be destroyed with ImageDestroy.
func ImageCreate(srcImage SpinImage, destImage *SpinImage) SpinError {
	return SpinError(C.spinImageCreate(C.spinImage(srcImage), (*C.spinImage)(unsafe.Pointer(destImage))))
}

// ImageDestroy destroys an image created with ImageCreate or ImageCreateEmpty.
func ImageDestroy(image SpinImage) SpinError {
	return SpinError(C.spinImageDestroy(C.spinImage(image)))
}

// ImageRelease releases an image back to the camera buffer.
// Must be called for images obtained via CameraGetNextImage.
func ImageRelease(image SpinImage) SpinError {
	return SpinError(C.spinImageRelease(C.spinImage(image)))
}

// ImageGetWidth retrieves the image width in pixels.
func ImageGetWidth(image SpinImage, width *SizeT) SpinError {
	return SpinError(C.spinImageGetWidth(C.spinImage(image), (*C.size_t)(width)))
}

// ImageGetHeight retrieves the image height in pixels.
func ImageGetHeight(image SpinImage, height *SizeT) SpinError {
	return SpinError(C.spinImageGetHeight(C.spinImage(image), (*C.size_t)(height)))
}

// ImageGetStride retrieves the number of bytes per row.
func ImageGetStride(image SpinImage, stride *SizeT) SpinError {
	return SpinError(C.spinImageGetStride(C.spinImage(image), (*C.size_t)(stride)))
}

// ImageGetBitsPerPixel retrieves the number of bits per pixel.
func ImageGetBitsPerPixel(image SpinImage, bitsPerPixel *SizeT) SpinError {
	return SpinError(C.spinImageGetBitsPerPixel(C.spinImage(image), (*C.size_t)(bitsPerPixel)))
}

// ImageGetBufferSize retrieves the size of the image buffer in bytes.
func ImageGetBufferSize(image SpinImage, size *SizeT) SpinError {
	return SpinError(C.spinImageGetBufferSize(C.spinImage(image), (*C.size_t)(size)))
}

// ImageGetData retrieves a pointer to the image data.
// The returned pointer is only valid until the image is released.
func ImageGetData(image SpinImage, data *unsafe.Pointer) SpinError {
	return SpinError(C.spinImageGetData(C.spinImage(image), data))
}

// ImageGetPixelFormat retrieves the pixel format of the image.
func ImageGetPixelFormat(image SpinImage, pixelFormat *SpinPixelFormat) SpinError {
	return SpinError(C.spinImageGetPixelFormat(C.spinImage(image), (*C.spinPixelFormatEnums)(pixelFormat)))
}

// ImageGetID retrieves the frame ID of the image.
func ImageGetID(image SpinImage, id *uint64) SpinError {
	return SpinError(C.spinImageGetID(C.spinImage(image), (*C.uint64_t)(id)))
}

// ImageGetTimeStamp retrieves the timestamp of the image in nanoseconds.
func ImageGetTimeStamp(image SpinImage, timestamp *uint64) SpinError {
	return SpinError(C.spinImageGetTimeStamp(C.spinImage(image), (*C.uint64_t)(timestamp)))
}

// ImageIsIncomplete checks if the image is incomplete.
func ImageIsIncomplete(image SpinImage, incomplete *Bool8) SpinError {
	return SpinError(C.spinImageIsIncomplete(C.spinImage(image), (*C.bool8_t)(incomplete)))
}

// ImageGetStatus retrieves the status of the image.
func ImageGetStatus(image SpinImage, status *SpinImageStatus) SpinError {
	return SpinError(C.spinImageGetStatus(C.spinImage(image), (*C.spinImageStatus)(status)))
}

// ImageGetStatusDescription returns a human-readable description for an image status.
// This is a static function that does not require an image handle.
func ImageGetStatusDescription(status SpinImageStatus, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinImageGetStatusDescription(C.spinImageStatus(status), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// ImageSave saves an image to a file.
func ImageSave(image SpinImage, filename string, format C.spinImageFileFormat) SpinError {
	cFilename := C.CString(filename)
	defer C.free(unsafe.Pointer(cFilename))
	return SpinError(C.spinImageSave(C.spinImage(image), cFilename, format))
}

// ImageProcessorCreate creates an image processor.
// The processor must be destroyed with ImageProcessorDestroy.
func ImageProcessorCreate(processor *SpinImageProcessor) SpinError {
	return SpinError(C.spinImageProcessorCreate((*C.spinImageProcessor)(unsafe.Pointer(processor))))
}

// ImageProcessorDestroy destroys an image processor.
func ImageProcessorDestroy(processor SpinImageProcessor) SpinError {
	return SpinError(C.spinImageProcessorDestroy(C.spinImageProcessor(processor)))
}

// ImageProcessorSetColorProcessing sets the color processing algorithm.
func ImageProcessorSetColorProcessing(processor SpinImageProcessor, algorithm C.spinColorProcessingAlgorithm) SpinError {
	return SpinError(C.spinImageProcessorSetColorProcessing(C.spinImageProcessor(processor), algorithm))
}

// ImageProcessorConvert converts an image to a different pixel format.
func ImageProcessorConvert(processor SpinImageProcessor, srcImage SpinImage, destImage SpinImage, pixelFormat SpinPixelFormat) SpinError {
	return SpinError(C.spinImageProcessorConvert(C.spinImageProcessor(processor), C.spinImage(srcImage), C.spinImage(destImage), C.spinPixelFormatEnums(pixelFormat)))
}
