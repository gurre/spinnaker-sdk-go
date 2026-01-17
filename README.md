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
go get github.com/xer/spinnaker-sdk-go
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
