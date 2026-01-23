# spinnaker-sdk-go

Go client for Teledyne FLIR Spinnaker SDK - provides idiomatic Go bindings for USB3 Vision and GigE Vision cameras.

Tested on BFS-U3-63S4M-C (Blackfly S 6.3 MP Mono USB3).

## Features

- Camera discovery and enumeration
- Image acquisition with timeout support
- GenICam nodemap configuration (exposure, gain, pixel format, etc.)
- Image conversion to Go standard library formats (image.Gray, image.RGBA)
- Thread-safe camera operations
- Platform support: macOS (arm64/amd64) and Linux (arm64/amd64)

## Requirements

- Go 1.21+
- Spinnaker SDK 4.3.0 or later
  - macOS: Install to `/Applications/Spinnaker`
  - Linux: Install to `/opt/spinnaker`

## Installation

```bash
go get github.com/gurre/spinnaker-sdk-go
```

## Quick Start

See `examples/basic/main.go` for a complete working example.

The typical workflow is:
1. Create system with `spinnaker.NewSystem()`
2. Get cameras with `sys.Cameras()` or `sys.CameraBySerial()`
3. Initialize camera with `cam.Init()`
4. Configure via nodemap with `cam.NodeMap()`
5. Start acquisition with `cam.BeginAcquisition()`
6. Get images with `cam.NextImage(timeout)`
7. Convert images with `img.ToGray()` or `img.ToRGBA()`
8. Release resources: `img.Release()`, `cam.EndAcquisition()`, `cam.Close()`, `sys.Close()`

## Documentation

See `spinnaker/doc.go` for detailed package documentation and usage examples.

## Defective Pixel Correction

FLIR cameras support table-based defective pixel correction where bright spots (dead/hot pixels) are replaced with averaged neighbor values. The `deadpixels` tool analyzes dark frame images and can configure the camera's correction table.

### Step-by-Step Guide

**1. Capture a dark frame**

Cover the camera lens completely and take a long-exposure image to reveal defective pixels:

```bash
bin/takepicture -exposure 30s dark_frame.png
```

**2. Analyze the dark frame**

Identify defective pixels by brightness threshold or range:

```bash
bin/deadpixels -threshold 100 -coords dark_frame.png       # brightness >= 100
bin/deadpixels -threshold 200-255 -coords dark_frame.png   # brightness 200-255 only
```

**3. Restore factory defaults (recommended before reprogramming)**

```bash
bin/deadpixels -restore
```

**4. Apply the correction table**

Program detected pixels into the camera's defect table. Use `-mode` to control how pixels are replaced:

```bash
bin/deadpixels -threshold 200-255 -apply -mode Average dark_frame.png
```

**5. Incremental correction (recommended)**

Apply corrections incrementally, starting with the brightest defects:

```bash
bin/deadpixels -threshold 240-255 -apply dark_frame.png   # Brightest first
bin/deadpixels -threshold 200-239 -apply dark_frame.png   # Then next tier
bin/deadpixels -threshold 150-199 -apply dark_frame.png   # Continue as needed
```

**6. Verify the correction**

Capture another dark frame and compare:

```bash
bin/takepicture -exposure 30s corrected_frame.png
bin/deadpixels -threshold 100 corrected_frame.png
```

### deadpixels Options

| Flag | Description |
|------|-------------|
| `-threshold` | Brightness threshold: `N` or `MIN-MAX` (e.g., `100` or `200-255`) |
| `-apply` | Apply detected pixels to camera defect table (clears existing table) |
| `-restore` | Restore factory default table and enable correction |
| `-clear` | Clear the defect table completely |
| `-calibrate` | Automatic calibration: capture dark frames at increasing exposures |
| `-dpc` | Enable/disable defect pixel correction: `on` or `off` |
| `-mode` | Correction mode: `Average` (default), `Highlight` |
| `-save` | Save to non-volatile memory (default: true) |
| `-serial` | Target specific camera by serial number |
| `-coords` | Show coordinates of detected pixels |
| `-output` | Export pixels to file (CSV or JSON based on extension) |
| `-list-modes` | List available correction modes from camera |

### Automatic Calibration

The `-calibrate` flag performs fully automated defect pixel detection and correction.

**How it works:**

1. **Increasing exposure capture**: Captures 6 frames at exposures 1s, 2s, 4s, 8s, 16s, 30s. Pixels visible at shorter exposures are more severe defects.

2. **First-detection tracking**: Records which exposure level first revealed each pixel. Pixels appearing at 1s are the worst defects; those only visible at 30s are minor.

3. **Permanent defect filtering**: A pixel is permanent if it appears in ALL frames from its first detection onward. This filters out random noise while catching true defects.

4. **Severity-based prioritization**: Since the camera can only store 255 defect pixels, the algorithm prioritizes by: (1) first exposure (lower = more severe), (2) center distance, (3) brightness.

5. **Programming**: Writes the filtered pixel coordinates to the camera's defect correction table and saves to non-volatile memory.

```bash
# Cover the lens completely, then run:
bin/deadpixels -calibrate
```

### Export Examples

Export detected pixels for external processing:

```bash
bin/deadpixels -threshold 100 -output defects.csv dark_frame.png
bin/deadpixels -threshold 100 -output defects.json dark_frame.png
```

CSV format: `x,y,brightness`
JSON format: `[{"x": N, "y": N, "brightness": N}, ...]`

See `examples/deadpixels/main.go` for implementation details.

## Testing

### Unit Tests

Run unit tests (no camera required):

```bash
go test -race ./...
```

### Integration Tests

Integration tests require a connected Spinnaker-compatible camera over USB or GigE.

```bash
go test -v -tags=integration -race -count=1 ./spinnaker/...
```

The integration tests verify:
- System initialization and SDK version detection
- Camera discovery and enumeration
- Camera init/deinit lifecycle
- NodeMap access (Width, ExposureTime, PixelFormat)
- Image acquisition and frame properties
- Image conversion to `image.Gray` and `image.RGBA`
- Multiple frame capture with monotonic frameID/timestamp
- Resource cleanup and error handling

Tests skip gracefully if no camera is connected.

## Platform Notes

### macOS
See `SPINNAKER_SDK_MACOS.md` for macOS-specific setup including:
- Removing SDK quarantine attributes
- Enabling Jumbo Frames for USB3
- Installing dependencies (pkg-config, libomp, libusb, ffmpeg)

### Linux
Ensure Spinnaker SDK is installed to `/opt/spinnaker` with libraries accessible.

## References

- [Spinnaker SDK Documentation](https://softwareservices.flir.com/Spinnaker/latest/index.html)
- [FLIR Machine Vision Cameras](https://www.flir.com/browse/industrial/machine-vision-cameras/)
- https://www.teledynevisionsolutions.com/support/support-center/application-note/iis/using-spinnaker-on-arm-and-embedded-systems/
- https://github.com/Teledyne-MV/Spinnaker-Examples

