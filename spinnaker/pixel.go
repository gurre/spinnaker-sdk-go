package spinnaker

import "github.com/gurre/spinnaker-sdk-go/internal/capi"

// PixelFormat represents image pixel formats from the camera.
type PixelFormat int

// Pixel format constants.
const (
	PixelFormatMono8      PixelFormat = iota // 8-bit monochrome
	PixelFormatMono16                        // 16-bit monochrome
	PixelFormatRGB8                          // 8-bit RGB (packed)
	PixelFormatBGR8                          // 8-bit BGR
	PixelFormatRGBA8                         // 8-bit RGBA
	PixelFormatBGRA8                         // 8-bit BGRA
	PixelFormatBayerGR8                      // 8-bit Bayer GR
	PixelFormatBayerRG8                      // 8-bit Bayer RG
	PixelFormatBayerGB8                      // 8-bit Bayer GB
	PixelFormatBayerBG8                      // 8-bit Bayer BG
	PixelFormatBayerGR16                     // 16-bit Bayer GR
	PixelFormatBayerRG16                     // 16-bit Bayer RG
	PixelFormatBayerGB16                     // 16-bit Bayer GB
	PixelFormatBayerBG16                     // 16-bit Bayer BG
	PixelFormatMono12p                       // 12-bit monochrome packed
	PixelFormatBayerGR12p                    // 12-bit Bayer GR packed
	PixelFormatBayerRG12p                    // 12-bit Bayer RG packed
	PixelFormatBayerGB12p                    // 12-bit Bayer GB packed
	PixelFormatBayerBG12p                    // 12-bit Bayer BG packed
	PixelFormatYCbCr8                        // 8-bit YCbCr 4:4:4
	PixelFormatYCbCr422_8                    // 8-bit YCbCr 4:2:2
	PixelFormatYCbCr411_8                    // 8-bit YCbCr 4:1:1
	PixelFormatUnknown                       // Unknown format
)

// String returns the pixel format name.
func (pf PixelFormat) String() string {
	switch pf {
	case PixelFormatMono8:
		return "Mono8"
	case PixelFormatMono16:
		return "Mono16"
	case PixelFormatRGB8:
		return "RGB8"
	case PixelFormatBGR8:
		return "BGR8"
	case PixelFormatRGBA8:
		return "RGBa8"
	case PixelFormatBGRA8:
		return "BGRa8"
	case PixelFormatBayerGR8:
		return "BayerGR8"
	case PixelFormatBayerRG8:
		return "BayerRG8"
	case PixelFormatBayerGB8:
		return "BayerGB8"
	case PixelFormatBayerBG8:
		return "BayerBG8"
	case PixelFormatBayerGR16:
		return "BayerGR16"
	case PixelFormatBayerRG16:
		return "BayerRG16"
	case PixelFormatBayerGB16:
		return "BayerGB16"
	case PixelFormatBayerBG16:
		return "BayerBG16"
	case PixelFormatMono12p:
		return "Mono12p"
	case PixelFormatBayerGR12p:
		return "BayerGR12p"
	case PixelFormatBayerRG12p:
		return "BayerRG12p"
	case PixelFormatBayerGB12p:
		return "BayerGB12p"
	case PixelFormatBayerBG12p:
		return "BayerBG12p"
	case PixelFormatYCbCr8:
		return "YCbCr8"
	case PixelFormatYCbCr422_8:
		return "YCbCr422_8"
	case PixelFormatYCbCr411_8:
		return "YCbCr411_8"
	default:
		return "Unknown"
	}
}

// BitsPerPixel returns the number of bits per pixel.
func (pf PixelFormat) BitsPerPixel() int {
	switch pf {
	case PixelFormatMono8, PixelFormatBayerGR8, PixelFormatBayerRG8,
		PixelFormatBayerGB8, PixelFormatBayerBG8:
		return 8
	case PixelFormatMono12p, PixelFormatBayerGR12p, PixelFormatBayerRG12p,
		PixelFormatBayerGB12p, PixelFormatBayerBG12p:
		return 12
	case PixelFormatMono16, PixelFormatBayerGR16, PixelFormatBayerRG16,
		PixelFormatBayerGB16, PixelFormatBayerBG16:
		return 16
	case PixelFormatRGB8, PixelFormatBGR8, PixelFormatYCbCr8:
		return 24
	case PixelFormatRGBA8, PixelFormatBGRA8:
		return 32
	case PixelFormatYCbCr422_8:
		return 16
	case PixelFormatYCbCr411_8:
		return 12
	default:
		return 0
	}
}

// BytesPerPixel returns the number of bytes per pixel (rounded up).
func (pf PixelFormat) BytesPerPixel() int {
	bpp := pf.BitsPerPixel()
	return (bpp + 7) / 8
}

// IsColor returns true if this is a color format.
func (pf PixelFormat) IsColor() bool {
	switch pf {
	case PixelFormatRGB8, PixelFormatBGR8, PixelFormatRGBA8, PixelFormatBGRA8,
		PixelFormatYCbCr8, PixelFormatYCbCr422_8, PixelFormatYCbCr411_8:
		return true
	default:
		return pf.IsBayer()
	}
}

// IsBayer returns true if this is a Bayer format.
func (pf PixelFormat) IsBayer() bool {
	switch pf {
	case PixelFormatBayerGR8, PixelFormatBayerRG8, PixelFormatBayerGB8, PixelFormatBayerBG8,
		PixelFormatBayerGR16, PixelFormatBayerRG16, PixelFormatBayerGB16, PixelFormatBayerBG16,
		PixelFormatBayerGR12p, PixelFormatBayerRG12p, PixelFormatBayerGB12p, PixelFormatBayerBG12p:
		return true
	default:
		return false
	}
}

// IsMono returns true if this is a monochrome format.
func (pf PixelFormat) IsMono() bool {
	switch pf {
	case PixelFormatMono8, PixelFormatMono16, PixelFormatMono12p:
		return true
	default:
		return false
	}
}

// pixelFormatFromCAPI converts a capi pixel format to PixelFormat.
func pixelFormatFromCAPI(format capi.SpinPixelFormat) PixelFormat {
	switch format {
	case capi.PixelFormatMono8:
		return PixelFormatMono8
	case capi.PixelFormatMono16:
		return PixelFormatMono16
	case capi.PixelFormatRGB8Packed, capi.PixelFormatRGB8:
		return PixelFormatRGB8
	case capi.PixelFormatBGR8:
		return PixelFormatBGR8
	case capi.PixelFormatRGBa8:
		return PixelFormatRGBA8
	case capi.PixelFormatBGRa8:
		return PixelFormatBGRA8
	case capi.PixelFormatBayerGR8:
		return PixelFormatBayerGR8
	case capi.PixelFormatBayerRG8:
		return PixelFormatBayerRG8
	case capi.PixelFormatBayerGB8:
		return PixelFormatBayerGB8
	case capi.PixelFormatBayerBG8:
		return PixelFormatBayerBG8
	case capi.PixelFormatBayerGR16:
		return PixelFormatBayerGR16
	case capi.PixelFormatBayerRG16:
		return PixelFormatBayerRG16
	case capi.PixelFormatBayerGB16:
		return PixelFormatBayerGB16
	case capi.PixelFormatBayerBG16:
		return PixelFormatBayerBG16
	case capi.PixelFormatMono12p:
		return PixelFormatMono12p
	case capi.PixelFormatBayerGR12p:
		return PixelFormatBayerGR12p
	case capi.PixelFormatBayerRG12p:
		return PixelFormatBayerRG12p
	case capi.PixelFormatBayerGB12p:
		return PixelFormatBayerGB12p
	case capi.PixelFormatBayerBG12p:
		return PixelFormatBayerBG12p
	case capi.PixelFormatYCbCr8:
		return PixelFormatYCbCr8
	case capi.PixelFormatYCbCr422_8:
		return PixelFormatYCbCr422_8
	case capi.PixelFormatYCbCr411_8:
		return PixelFormatYCbCr411_8
	default:
		return PixelFormatUnknown
	}
}
