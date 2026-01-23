package spinnaker

import (
	"encoding/binary"
	"fmt"
	"image"
	"sync"
	"unsafe"

	"github.com/gurre/spinnaker-sdk-go/internal/capi"
)

// Image represents a captured image from a camera.
// Must be released after use by calling Release().
// All methods are safe for concurrent access.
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
type Image struct {
	mu          sync.Mutex
	handle      capi.SpinImage
	width       int
	height      int
	stride      int
	pixelFormat PixelFormat
	timestamp   uint64
	frameID     uint64
	released    bool
}

// newImage creates a new Image from a C handle.
func newImage(handle capi.SpinImage) (*Image, error) {
	img := &Image{handle: handle}

	// Get image properties
	var width, height, stride capi.SizeT
	if err := capi.ImageGetWidth(handle, &width); err != capi.ErrSuccess {
		_ = capi.ImageRelease(handle)
		return nil, checkErr(err, "ImageGetWidth")
	}
	if err := capi.ImageGetHeight(handle, &height); err != capi.ErrSuccess {
		_ = capi.ImageRelease(handle)
		return nil, checkErr(err, "ImageGetHeight")
	}
	if err := capi.ImageGetStride(handle, &stride); err != capi.ErrSuccess {
		_ = capi.ImageRelease(handle)
		return nil, checkErr(err, "ImageGetStride")
	}

	var pixelFormat capi.SpinPixelFormat
	if err := capi.ImageGetPixelFormat(handle, &pixelFormat); err != capi.ErrSuccess {
		_ = capi.ImageRelease(handle)
		return nil, checkErr(err, "ImageGetPixelFormat")
	}

	var timestamp, frameID uint64
	_ = capi.ImageGetTimeStamp(handle, &timestamp)
	_ = capi.ImageGetID(handle, &frameID)

	img.width = int(width)
	img.height = int(height)
	img.stride = int(stride)
	img.pixelFormat = pixelFormatFromCAPI(pixelFormat)
	img.timestamp = timestamp
	img.frameID = frameID

	return img, nil
}

// Width returns the image width in pixels.
func (i *Image) Width() int {
	return i.width
}

// Height returns the image height in pixels.
func (i *Image) Height() int {
	return i.height
}

// Stride returns the number of bytes per row.
func (i *Image) Stride() int {
	return i.stride
}

// PixelFormat returns the image's pixel format.
func (i *Image) PixelFormat() PixelFormat {
	return i.pixelFormat
}

// Timestamp returns the image timestamp in nanoseconds.
func (i *Image) Timestamp() uint64 {
	return i.timestamp
}

// FrameID returns the image frame ID.
func (i *Image) FrameID() uint64 {
	return i.frameID
}

// Release releases the image back to the camera buffer.
// Must be called for every image obtained via NextImage().
func (i *Image) Release() error {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return ErrAlreadyClosed
	}

	if err := checkErr(capi.ImageRelease(i.handle), "ImageRelease"); err != nil {
		return err
	}

	i.released = true
	return nil
}

// IsIncomplete returns true if the image has missing data.
func (i *Image) IsIncomplete() bool {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return true
	}

	var incomplete capi.Bool8
	if err := capi.ImageIsIncomplete(i.handle, &incomplete); err != capi.ErrSuccess {
		return true
	}
	return incomplete == capi.True
}

// ImageStatus represents the status of a captured image.
type ImageStatus int

// Image status constants.
const (
	ImageStatusNoError                       ImageStatus = 0
	ImageStatusUnknownError                  ImageStatus = -1
	ImageStatusCRCCheckFailed                ImageStatus = 1
	ImageStatusDataOverflow                  ImageStatus = 2
	ImageStatusMissingPackets                ImageStatus = 3
	ImageStatusLeaderBufferSizeInconsistent  ImageStatus = 4
	ImageStatusTrailerBufferSizeInconsistent ImageStatus = 5
	ImageStatusPacketIDInconsistent          ImageStatus = 6
	ImageStatusMissingLeader                 ImageStatus = 7
	ImageStatusMissingTrailer                ImageStatus = 8
	ImageStatusDataIncomplete                ImageStatus = 9
	ImageStatusInfoInconsistent              ImageStatus = 10
	ImageStatusChunkDataInvalid              ImageStatus = 11
	ImageStatusNoSystemResources             ImageStatus = 12
)

// String returns a human-readable description of the image status.
// Uses the Spinnaker SDK's built-in status descriptions.
func (s ImageStatus) String() string {
	buf := make([]byte, 256)
	n, err := capi.ImageGetStatusDescription(capi.SpinImageStatus(s), buf)
	if err != capi.ErrSuccess || n == 0 {
		return fmt.Sprintf("Unknown status (%d)", s)
	}
	return string(buf[:n-1]) // Remove null terminator
}

// Status returns the image capture status.
func (i *Image) Status() ImageStatus {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return ImageStatusUnknownError
	}

	var status capi.SpinImageStatus
	if err := capi.ImageGetStatus(i.handle, &status); err != capi.ErrSuccess {
		return ImageStatusUnknownError
	}
	return ImageStatus(status)
}

// Data returns a copy of the raw image data.
// For zero-copy access, use DataUnsafe().
func (i *Image) Data() ([]byte, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	return i.dataLocked()
}

// dataLocked returns a copy of the raw image data.
// Caller must hold i.mu.
func (i *Image) dataLocked() ([]byte, error) {
	var ptr unsafe.Pointer
	if err := capi.ImageGetData(i.handle, &ptr); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetData")
	}

	var size capi.SizeT
	if err := capi.ImageGetBufferSize(i.handle, &size); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetBufferSize")
	}

	// Create a copy of the data
	src := unsafe.Slice((*byte)(ptr), int(size))
	data := make([]byte, len(src))
	copy(data, src)

	return data, nil
}

// DataUnsafe returns a slice pointing directly to the image buffer.
// The slice is only valid until Release() is called.
// Use with caution - do not retain after Release().
func (i *Image) DataUnsafe() ([]byte, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	var ptr unsafe.Pointer
	if err := capi.ImageGetData(i.handle, &ptr); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetData")
	}

	var size capi.SizeT
	if err := capi.ImageGetBufferSize(i.handle, &size); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetBufferSize")
	}

	return unsafe.Slice((*byte)(ptr), int(size)), nil
}

// ToGray converts the image to Go's image.Gray format.
// Supports Mono8 pixel format directly; other formats are converted.
//
// Example:
//
//	gray, err := img.ToGray()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	// Use gray as standard image.Gray
func (i *Image) ToGray() (*image.Gray, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	// For Mono8, direct copy
	if i.pixelFormat == PixelFormatMono8 {
		data, err := i.dataLocked()
		if err != nil {
			return nil, err
		}

		// Handle stride if different from width
		rect := image.Rect(0, 0, i.width, i.height)
		if i.stride == i.width {
			return &image.Gray{
				Pix:    data,
				Stride: i.stride,
				Rect:   rect,
			}, nil
		}

		// Remove padding if stride != width
		pix := make([]byte, i.width*i.height)
		for y := 0; y < i.height; y++ {
			copy(pix[y*i.width:], data[y*i.stride:y*i.stride+i.width])
		}
		return &image.Gray{
			Pix:    pix,
			Stride: i.width,
			Rect:   rect,
		}, nil
	}

	// For other formats, convert using image processor
	return i.convertToGrayLocked()
}

// ToGray16 converts the image to Go's image.Gray16 format.
// Supports Mono16 pixel format directly; other formats are converted.
func (i *Image) ToGray16() (*image.Gray16, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	// For Mono16, direct conversion
	if i.pixelFormat == PixelFormatMono16 {
		data, err := i.dataLocked()
		if err != nil {
			return nil, err
		}

		rect := image.Rect(0, 0, i.width, i.height)
		pix := make([]byte, i.width*i.height*2)

		// Convert from little-endian camera data to big-endian Go format
		bytesPerRow := i.width * 2
		for y := 0; y < i.height; y++ {
			srcRow := data[y*i.stride : y*i.stride+bytesPerRow]
			dstRow := pix[y*bytesPerRow : (y+1)*bytesPerRow]
			for x := 0; x < i.width; x++ {
				// Read little-endian, write big-endian
				val := binary.LittleEndian.Uint16(srcRow[x*2:])
				binary.BigEndian.PutUint16(dstRow[x*2:], val)
			}
		}

		return &image.Gray16{
			Pix:    pix,
			Stride: i.width * 2,
			Rect:   rect,
		}, nil
	}

	// For other formats, convert using image processor
	return i.convertToGray16Locked()
}

// ToRGBA converts the image to Go's image.RGBA format.
// Supports various input formats via internal conversion.
//
// Example:
//
//	rgba, err := img.ToRGBA()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	// Use rgba as standard image.RGBA
func (i *Image) ToRGBA() (*image.RGBA, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	return i.toRGBALocked()
}

// ToNRGBA converts the image to Go's image.NRGBA format.
// Useful for non-premultiplied alpha workflows.
func (i *Image) ToNRGBA() (*image.NRGBA, error) {
	i.mu.Lock()
	defer i.mu.Unlock()

	if i.released {
		return nil, ErrAlreadyClosed
	}

	// Convert to RGBA first, then copy to NRGBA
	// (For camera images, alpha is typically 255, so they're equivalent)
	rgba, err := i.toRGBALocked()
	if err != nil {
		return nil, err
	}

	return &image.NRGBA{
		Pix:    rgba.Pix,
		Stride: rgba.Stride,
		Rect:   rgba.Rect,
	}, nil
}

// toRGBALocked is the internal implementation of ToRGBA.
// Caller must hold i.mu.
func (i *Image) toRGBALocked() (*image.RGBA, error) {
	// For RGBA8, direct copy
	if i.pixelFormat == PixelFormatRGBA8 {
		data, err := i.dataLocked()
		if err != nil {
			return nil, err
		}

		rect := image.Rect(0, 0, i.width, i.height)
		if i.stride == i.width*4 {
			return &image.RGBA{
				Pix:    data,
				Stride: i.stride,
				Rect:   rect,
			}, nil
		}

		// Remove padding
		pix := make([]byte, i.width*i.height*4)
		rowBytes := i.width * 4
		for y := 0; y < i.height; y++ {
			copy(pix[y*rowBytes:], data[y*i.stride:y*i.stride+rowBytes])
		}
		return &image.RGBA{
			Pix:    pix,
			Stride: rowBytes,
			Rect:   rect,
		}, nil
	}

	// For other formats, convert using image processor
	return i.convertToRGBALocked()
}

// Bounds returns the image bounds as an image.Rectangle.
func (i *Image) Bounds() image.Rectangle {
	return image.Rect(0, 0, i.width, i.height)
}

// ImageProcessor pool for format conversion
var processorPool = sync.Pool{
	New: func() any {
		var proc capi.SpinImageProcessor
		if err := capi.ImageProcessorCreate(&proc); err != capi.ErrSuccess {
			return nil
		}
		// Set high quality color processing for Bayer conversion
		_ = capi.ImageProcessorSetColorProcessing(proc, capi.ColorProcessingHQLinear)
		return proc
	},
}

func getProcessor() capi.SpinImageProcessor {
	if p := processorPool.Get(); p != nil {
		return p.(capi.SpinImageProcessor)
	}
	return nil
}

func putProcessor(proc capi.SpinImageProcessor) {
	if proc != nil {
		processorPool.Put(proc)
	}
}

// convertToGrayLocked converts any format to Gray using the image processor.
// Caller must hold i.mu.
func (i *Image) convertToGrayLocked() (*image.Gray, error) {
	proc := getProcessor()
	if proc == nil {
		return nil, &Error{Code: ErrCodeError, Context: "failed to create image processor"}
	}
	defer putProcessor(proc)

	// Create destination image
	var destImage capi.SpinImage
	if err := capi.ImageCreateEmpty(&destImage); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageCreateEmpty")
	}
	defer capi.ImageDestroy(destImage)

	// Convert to Mono8
	if err := capi.ImageProcessorConvert(proc, i.handle, destImage, capi.PixelFormatMono8); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageProcessorConvert")
	}

	// Get converted image data
	var ptr unsafe.Pointer
	if err := capi.ImageGetData(destImage, &ptr); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetData")
	}

	var size capi.SizeT
	if err := capi.ImageGetBufferSize(destImage, &size); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetBufferSize")
	}

	// Copy data
	src := unsafe.Slice((*byte)(ptr), int(size))
	pix := make([]byte, i.width*i.height)
	copy(pix, src[:i.width*i.height])

	return &image.Gray{
		Pix:    pix,
		Stride: i.width,
		Rect:   image.Rect(0, 0, i.width, i.height),
	}, nil
}

// convertToGray16Locked converts any format to Gray16 using the image processor.
// Caller must hold i.mu.
func (i *Image) convertToGray16Locked() (*image.Gray16, error) {
	proc := getProcessor()
	if proc == nil {
		return nil, &Error{Code: ErrCodeError, Context: "failed to create image processor"}
	}
	defer putProcessor(proc)

	// Create destination image
	var destImage capi.SpinImage
	if err := capi.ImageCreateEmpty(&destImage); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageCreateEmpty")
	}
	defer capi.ImageDestroy(destImage)

	// Convert to Mono16
	if err := capi.ImageProcessorConvert(proc, i.handle, destImage, capi.PixelFormatMono16); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageProcessorConvert")
	}

	// Get converted image data
	var ptr unsafe.Pointer
	if err := capi.ImageGetData(destImage, &ptr); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetData")
	}

	// Copy and convert endianness
	src := unsafe.Slice((*byte)(ptr), i.width*i.height*2)
	pix := make([]byte, i.width*i.height*2)
	for j := 0; j < i.width*i.height; j++ {
		val := binary.LittleEndian.Uint16(src[j*2:])
		binary.BigEndian.PutUint16(pix[j*2:], val)
	}

	return &image.Gray16{
		Pix:    pix,
		Stride: i.width * 2,
		Rect:   image.Rect(0, 0, i.width, i.height),
	}, nil
}

// convertToRGBALocked converts any format to RGBA using the image processor.
// Caller must hold i.mu.
func (i *Image) convertToRGBALocked() (*image.RGBA, error) {
	proc := getProcessor()
	if proc == nil {
		return nil, &Error{Code: ErrCodeError, Context: "failed to create image processor"}
	}
	defer putProcessor(proc)

	// Create destination image
	var destImage capi.SpinImage
	if err := capi.ImageCreateEmpty(&destImage); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageCreateEmpty")
	}
	defer capi.ImageDestroy(destImage)

	// Convert to RGBa8 (RGBA)
	if err := capi.ImageProcessorConvert(proc, i.handle, destImage, capi.PixelFormatRGBa8); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageProcessorConvert")
	}

	// Get converted image data
	var ptr unsafe.Pointer
	if err := capi.ImageGetData(destImage, &ptr); err != capi.ErrSuccess {
		return nil, checkErr(err, "ImageGetData")
	}

	// Copy data
	expectedSize := i.width * i.height * 4
	src := unsafe.Slice((*byte)(ptr), expectedSize)
	pix := make([]byte, expectedSize)
	copy(pix, src)

	return &image.RGBA{
		Pix:    pix,
		Stride: i.width * 4,
		Rect:   image.Rect(0, 0, i.width, i.height),
	}, nil
}
