Implementing a Golang Client for FLIR’s Spinnaker SDK (BFS-U3-63S4M-C)

Introduction: The FLIR Blackfly S BFS-U3-63S4M-C is a USB3 Vision camera (6.3 MP Monochrome, C-mount) in FLIR’s Blackfly S series. It is fully supported by FLIR’s Spinnaker SDK, which provides a GenICam API for both USB3 and GigE Vision cameras ￼ ￼. The goal is to create a Go client that uses Spinnaker’s C++ library via cgo, working on both macOS (Darwin) and Linux systems. We will focus on Apple Silicon (ARM64) macOS and Linux/ARM64 (e.g. Raspberry Pi, NVIDIA Jetson) support, using Go build tags to handle OS/architecture differences. The approach in Go will mirror the Spinnaker C++ SDK usage (and by extension the PySpin Python API), following the same sequence of steps for camera discovery, configuration, and image acquisition.

Setting Up Spinnaker on macOS and ARM64 Linux
	•	Install the Spinnaker SDK: Download and install the appropriate Spinnaker SDK package for your platform. Spinnaker supports Windows, Linux (Ubuntu), Linux ARM, and macOS ￼ ￼. Make sure to use a version that supports your architecture. For example, Apple M1/M2 (Apple Silicon) support was introduced in Spinnaker 4.1 (released in 2024) ￼ – you’ll need Spinnaker ≥4.1 on an M1/M2 Mac. Likewise, for ARM64 Linux (e.g. Ubuntu on Raspberry Pi or Jetson), use the Linux ARM64 build (Spinnaker has supported ARM since version 1.5) ￼. Install the SDK following FLIR’s instructions (it typically places libraries and headers in a known location, e.g. /opt/spinnaker on Linux or /Applications/Spinnaker on macOS).
	•	Linking the Spinnaker library: Ensure the Spinnaker libraries (e.g. libSpinnaker.so on Linux or libSpinnaker.dylib on macOS) are accessible. On macOS, the SDK might install under /Applications/Spinnaker; on Linux, under /opt/spinnaker. You may need to add these to your library path (e.g. LD_LIBRARY_PATH on Linux, or use install_name_tool/DYLD_LIBRARY_PATH on macOS) so that the Go program can find them at runtime. On Apple macOS, if using an x86_64 Spinnaker build on an M1 via Rosetta, you’d get arch mismatch errors – instead use the native ARM64 Spinnaker 4.1 build ￼.
	•	Go build flags for OS/ARCH: We will use Go’s build constraints and #cgo directives to link against Spinnaker appropriately on each platform. For example, in the Go source, you can specify separate flags for Darwin vs Linux and for architecture as needed. For instance:

// #cgo darwin,arm64 LDFLAGS: -L/Applications/Spinnaker/lib -lSpinnaker -lstdc++
// #cgo darwin,amd64 LDFLAGS: -L/Applications/Spinnaker/lib -lSpinnaker -lstdc++
// #cgo linux,arm64 LDFLAGS: -L/opt/spinnaker/lib -lSpinnaker -lstdc++
// #cgo linux,amd64 LDFLAGS: -L/opt/spinnaker/lib -lSpinnaker -lstdc++
// #cgo CXXFLAGS: -std=c++11
// #include "Spinnaker.h"
import "C"

In the above snippet, we link against libSpinnaker and also link the C++ standard library (-lstdc++) since Spinnaker is a C++ library. We include Spinnaker.h (the main C++ SDK header). These directives ensure that when building on macOS or Linux (ARM64 or x86_64), the correct library and path are used. You can adjust the include path (-I) if headers are in a custom location. Using build tags (like //go:build darwin && arm64) can fine-tune platform-specific code if needed.

Camera Enumeration and Initialization (Same as C++ SDK)

Using the Spinnaker API in Go will follow the same sequence as in C++. First, you discover and open the camera:
	1.	Initialize the Spinnaker system: Call the singleton to get the system instance. In C++ this is SystemPtr system = System::GetInstance(); ￼. Through cgo, you will invoke the equivalent Spinnaker function. (If using the C++ API directly, you might call this via a wrapper; if using the C API, you’d call spinSystemGetInstance() – more on the C API in a later section.)
	2.	Enumerate connected cameras: Using the system handle, retrieve the camera list. In C++: CameraList camList = system->GetCameras(); ￼. This provides all cameras found (USB3 and GigE cameras are all listed through the same API). The BFS-U3-63S4M-C (being a USB3 camera) will appear in this list if connected, just like any GigE camera would.
	3.	Select a camera: Acquire a camera from the list. For example, to get the first camera: CameraPtr pCam = camList.GetByIndex(0); ￼ (in C++). In Go via cgo, you might call a function to get camera by index. At this point, you have a camera object/handle referring to the BFS-U3-63S4M-C. If multiple cameras are connected, you could select by serial number or iterate the list.
	4.	Initialize the camera: Before using the camera, initialize it. In C++ you must call pCam->Init() before starting acquisitions ￼ ￼. This step configures the camera and prepares it for streaming. So in Go, ensure you invoke the camera’s Init function (or the C API equivalent) after opening it. Once initialized, you can access the camera’s feature nodes and start imaging.

Starting Image Acquisition (Same as C++ SDK)

After initialization, the process to capture images in Go will mirror the C++ approach:
	1.	Begin streaming: Start the camera’s acquisition engine by calling BeginAcquisition() on the camera ￼. This triggers the camera to start sending images. Internally, the camera will now capture frames continuously into its buffer in asynchronous mode. Note: The camera acquisition runs on its own thread/hardware once started – even if your code is idle, the camera keeps capturing frames into a ring buffer ￼.
	2.	Retrieve images in a loop: Once acquisition is started, you need to regularly fetch images from the camera’s buffer. Use the function GetNextImage(timeout) to grab the next available frame ￼. In C++ this returns an ImagePtr to the next image (waiting up to the specified timeout). In Go, you’ll call the analogous function via cgo (e.g., spinCameraGetNextImage in the C API). This should be done in a loop – for example, continuously grab images and process them. Important: Call GetNextImage as often as the frame rate requires; if you don’t retrieve images fast enough, the camera’s buffer can fill and you’ll start dropping frames ￼. In practice, this means your Go loop should fetch images roughly in sync with the camera’s acquisition rate to avoid overflow.
	3.	Process the image: Once you have an image frame, you can convert or use it as needed. Spinnaker images provide methods to access pixel data or to convert format. For example, if using the C++ API, you might call ImagePtr->GetData() to get a pointer to the pixel data, or use Convert() to convert to a desired pixel format. In Go, you can expose similar functionality via cgo (the image data can be accessed as a C pointer which you could convert to a Go []byte or process with OpenCV, etc.). This step will depend on your specific use-case (e.g., saving to disk, running computer vision algorithms, etc.), so we omit detailed image processing here.
	4.	Release image buffers: After processing each image, release it to free the buffer. In C++ this is done by calling ImagePtr->Release() for each image when done. It’s crucial to release or else the buffer memory won’t be recycled. The Spinnaker documentation emphasizes that all images obtained via GetNextImage must be released before stopping the acquisition ￼. In Go, you’ll need to call the corresponding release function (e.g., spinImageRelease in the C API) for each image.
	5.	Stop acquisition: When you are done streaming or before exiting, stop the camera. Call EndAcquisition() to halt image capture ￼. After EndAcquisition, you may also call pCam->DeInit() to de-initialize the camera if you plan to close it or reconfigure, and finally release the camera reference (e.g., camList.Clear() and maybe System::GetInstance().ReleaseInstance() in C++). Properly stopping and releasing ensures the camera and system are cleanly closed.

Configuring Camera Settings (Using the Nodemap)

Just like in C++ or Python, you can configure camera parameters via the GenICam nodemap interface. Each camera provides an INodeMap of features (exposure, gain, trigger mode, pixel format, etc.). In C++ you’d do:

INodeMap& nodeMap = pCam->GetNodeMap();

This gives access to the camera’s feature tree ￼. In Go, you can obtain the camera’s node map through the appropriate cgo call (the C API has functions like spinCameraGetNodeMap() that return a handle to the nodemap). Once you have the nodemap, you can get specific feature nodes by name. For example, to set exposure time or pixel format, find the corresponding node ("ExposureTime", "PixelFormat", etc.) and set its value. The Spinnaker SDK’s C++ QuickSpin API provides convenience methods (e.g., pCam->ExposureTime.SetValue(5000)). Using cgo, you might either call those QuickSpin methods if available or use the lower-level GenICam interface via node objects. Essentially, any setting configurable in SpinView or PySpin can be set in Go by accessing the same nodes. For instance, to change exposure in Go you would locate the ExposureTime node and write a new value to it. The procedure is identical to C++, only the function calls are through cgo. (Refer to FLIR’s Spinnaker reference for exact node names and ranges. You can also use SpinView GUI to discover and test feature values ￼, then replicate those in code.)

Integrating the Spinnaker SDK with Go using cgo

To call the C++ Spinnaker library from Go, we leverage cgo, which allows Go to interface with C libraries. There are two strategies:
	•	1. Use Spinnaker’s C API (recommended): FLIR provides a C-compatible API alongside the C++ API. In fact, the Spinnaker SDK includes a C interface library (libSpinnaker_C.so on Linux, or .dylib on macOS) that wraps the C++ functions ￼. This API uses handles (opaque pointers) for objects like system, camera list, camera, images, etc., and provides C functions to perform operations (e.g., spinSystemGetInstance, spinCameraListGetSize, spinCameraGetNodeMap, spinImageGetData, etc.). Using the C API is convenient in Go because cgo can directly call C functions. You would include the C header (SpinnakerC.h) in your import comment and link against -lSpinnaker_C. Then you can call the functions from Go via the C package. For example:

// #cgo linux,arm64 LDFLAGS: -lSpinnaker_C
// #cgo darwin,arm64 LDFLAGS: -lSpinnaker_C
// #include "SpinnakerC.h"
import "C"

// ...
var system C.spinSystem
if err := C.spinSystemGetInstance(&system); err != C.SPINNAKER_ERR_SUCCESS {
    // handle error
}
// similarly use spinCameraList, spinCamera, etc.

The C API returns error codes (e.g., SPINNAKER_ERR_SUCCESS) which you should check in Go. It also manages exceptions internally (so you won’t have to catch C++ exceptions in your code). This method is akin to how the PySpin Python wrapper works under the hood (calls into the same C/C++ library). It gives you full control to call any Spinnaker functionality.

	•	2. Write C++ wrapper functions and call them via cgo: If you prefer or need to use the C++ API directly, you can create your own C-callable wrappers. For example, you could write a small C++ function (marked extern "C") that gets the first camera and starts acquisition. You’d compile this C++ code along with your Go program using cgo (note: you’ll need to instruct cgo to use a C++ compiler via CXXFLAGS and link libstdc++). This approach requires more work: you must translate C++ class methods into C functions. You also must handle C++ exceptions – any unhandled exception thrown in a C++ call could crash the Go program. A common pattern is to wrap calls in try-catch and return error codes to Go. While this method works, it’s easier to use the provided C API which already exposes most functionality in a C-friendly way.

Platform-specific considerations: When using cgo, remember that the Go build must target the same architecture as the Spinnaker library. For example, on Apple M1, ensure you compile with GOARCH=arm64 and use the arm64 Spinnaker library ￼. Use separate build tags if you maintain code for multiple architectures (e.g., you might have different #cgo LDFLAGS paths for Linux x86_64 vs arm64). By organizing your cgo directives under the appropriate //go:build conditions (or // +build lines), you instruct Go to pick the right flags for each target.

Ethernet vs USB support: The good news is that Spinnaker’s API abstracts the interface type. The same code works for both USB3 cameras (like the BFS-U3 series) and GigE cameras. The camera list obtained from System.GetCameras() will include any GigE, 5GigE, 10GigE, or USB3 cameras present ￼ ￼. No special code is needed in Go to handle different interfaces – you would only need to ensure network cameras are on the same network and accessible, as per normal Spinnaker usage. (For GigE cameras, you might use the Spinnaker transport layer to set packet size or adjust packet delay via nodemap if needed, but those are done through the same API calls on the camera’s nodes.) In short, by using the Spinnaker SDK in Go, both Ethernet and USB cameras are supported transparently.

Summary

Implementing a Go client for the Spinnaker SDK involves replicating the standard Spinnaker workflow (system -> camera list -> initialize camera -> start acquisition -> get images -> stop) using cgo to interface with the Spinnaker libraries. The macOS (Intel/Apple Silicon) and Linux (ARM64/x64) targets are supported by Spinnaker ￼, and you can use Go build tags to include the correct libraries for each. By leveraging Spinnaker’s C API or carefully wrapping the C++ API, you gain the full capabilities of the SDK in Go. This includes discovering the BFS-U3-63S4M-C camera, configuring its features via the GenICam nodemap, and streaming images from it – identical to doing so in C++ or Python, but in the comfort of Go. With this approach, you can integrate FLIR’s machine vision cameras into Go applications on modern Mac and Linux ARM platforms, while relying on the proven Spinnaker backend for robust USB3/Ethernet camera support.

Sources:
	•	FLIR/Teledyne Spinnaker SDK – supports USB3 and GigE cameras on Windows, Linux (x86 & ARM), and macOS ￼ ￼.
	•	Spinnaker C++ API usage (camera enumeration, acquisition, etc.) ￼ ￼ ￼ – identical steps to follow in Go.
	•	Spinnaker documentation notes – camera must be initialized before use ￼ and images must be released before stopping acquisition ￼.
	•	Teledyne FLIR forum – Apple M1/M2 support added in Spinnaker 4.1 (2024) ￼; ARM Linux support available since Spinnaker 1.5 ￼.
	•	EPICS community discussion – confirms Spinnaker provides a C interface library (libSpinnaker_C) for easier integration ￼.