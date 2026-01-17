package spinnaker

import "testing"

func TestPixelFormat_String(t *testing.T) {
	tests := []struct {
		format PixelFormat
		want   string
	}{
		{PixelFormatMono8, "Mono8"},
		{PixelFormatMono16, "Mono16"},
		{PixelFormatRGB8, "RGB8"},
		{PixelFormatBGR8, "BGR8"},
		{PixelFormatRGBA8, "RGBa8"},
		{PixelFormatBGRA8, "BGRa8"},
		{PixelFormatBayerGR8, "BayerGR8"},
		{PixelFormatBayerRG8, "BayerRG8"},
		{PixelFormatBayerGB8, "BayerGB8"},
		{PixelFormatBayerBG8, "BayerBG8"},
		{PixelFormatBayerGR16, "BayerGR16"},
		{PixelFormatBayerRG16, "BayerRG16"},
		{PixelFormatBayerGB16, "BayerGB16"},
		{PixelFormatBayerBG16, "BayerBG16"},
		{PixelFormatMono12p, "Mono12p"},
		{PixelFormatYCbCr8, "YCbCr8"},
		{PixelFormatYCbCr422_8, "YCbCr422_8"},
		{PixelFormatYCbCr411_8, "YCbCr411_8"},
		{PixelFormatUnknown, "Unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			if got := tt.format.String(); got != tt.want {
				t.Errorf("PixelFormat(%d).String() = %q, want %q", tt.format, got, tt.want)
			}
		})
	}
}

func TestPixelFormat_BitsPerPixel(t *testing.T) {
	tests := []struct {
		format PixelFormat
		want   int
	}{
		{PixelFormatMono8, 8},
		{PixelFormatMono16, 16},
		{PixelFormatMono12p, 12},
		{PixelFormatRGB8, 24},
		{PixelFormatBGR8, 24},
		{PixelFormatRGBA8, 32},
		{PixelFormatBGRA8, 32},
		{PixelFormatBayerGR8, 8},
		{PixelFormatBayerRG8, 8},
		{PixelFormatBayerGB8, 8},
		{PixelFormatBayerBG8, 8},
		{PixelFormatBayerGR16, 16},
		{PixelFormatBayerRG16, 16},
		{PixelFormatBayerGB16, 16},
		{PixelFormatBayerBG16, 16},
		{PixelFormatYCbCr8, 24},
		{PixelFormatYCbCr422_8, 16},
		{PixelFormatYCbCr411_8, 12},
		{PixelFormatUnknown, 0},
	}

	for _, tt := range tests {
		t.Run(tt.format.String(), func(t *testing.T) {
			if got := tt.format.BitsPerPixel(); got != tt.want {
				t.Errorf("PixelFormat(%s).BitsPerPixel() = %d, want %d", tt.format, got, tt.want)
			}
		})
	}
}

func TestPixelFormat_BytesPerPixel(t *testing.T) {
	tests := []struct {
		format PixelFormat
		want   int
	}{
		{PixelFormatMono8, 1},
		{PixelFormatMono16, 2},
		{PixelFormatMono12p, 2}, // 12 bits rounds up to 2 bytes
		{PixelFormatRGB8, 3},
		{PixelFormatRGBA8, 4},
	}

	for _, tt := range tests {
		t.Run(tt.format.String(), func(t *testing.T) {
			if got := tt.format.BytesPerPixel(); got != tt.want {
				t.Errorf("PixelFormat(%s).BytesPerPixel() = %d, want %d", tt.format, got, tt.want)
			}
		})
	}
}

func TestPixelFormat_IsMono(t *testing.T) {
	monoFormats := []PixelFormat{PixelFormatMono8, PixelFormatMono16, PixelFormatMono12p}
	nonMonoFormats := []PixelFormat{PixelFormatRGB8, PixelFormatBayerGR8, PixelFormatYCbCr8, PixelFormatUnknown}

	for _, f := range monoFormats {
		if !f.IsMono() {
			t.Errorf("%s should be mono", f)
		}
	}

	for _, f := range nonMonoFormats {
		if f.IsMono() {
			t.Errorf("%s should not be mono", f)
		}
	}
}

func TestPixelFormat_IsBayer(t *testing.T) {
	bayerFormats := []PixelFormat{
		PixelFormatBayerGR8, PixelFormatBayerRG8, PixelFormatBayerGB8, PixelFormatBayerBG8,
		PixelFormatBayerGR16, PixelFormatBayerRG16, PixelFormatBayerGB16, PixelFormatBayerBG16,
		PixelFormatBayerGR12p, PixelFormatBayerRG12p, PixelFormatBayerGB12p, PixelFormatBayerBG12p,
	}
	nonBayerFormats := []PixelFormat{PixelFormatMono8, PixelFormatRGB8, PixelFormatYCbCr8}

	for _, f := range bayerFormats {
		if !f.IsBayer() {
			t.Errorf("%s should be Bayer", f)
		}
	}

	for _, f := range nonBayerFormats {
		if f.IsBayer() {
			t.Errorf("%s should not be Bayer", f)
		}
	}
}

func TestPixelFormat_IsColor(t *testing.T) {
	colorFormats := []PixelFormat{
		PixelFormatRGB8, PixelFormatBGR8, PixelFormatRGBA8, PixelFormatBGRA8,
		PixelFormatYCbCr8, PixelFormatYCbCr422_8, PixelFormatYCbCr411_8,
		PixelFormatBayerGR8, // Bayer is considered color
	}
	nonColorFormats := []PixelFormat{PixelFormatMono8, PixelFormatMono16}

	for _, f := range colorFormats {
		if !f.IsColor() {
			t.Errorf("%s should be color", f)
		}
	}

	for _, f := range nonColorFormats {
		if f.IsColor() {
			t.Errorf("%s should not be color", f)
		}
	}
}
