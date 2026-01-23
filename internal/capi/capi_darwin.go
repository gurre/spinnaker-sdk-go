//go:build darwin

// Package capi provides low-level C bindings for the Spinnaker SDK.
// This file contains macOS-specific cgo directives.
package capi

/*
#cgo CFLAGS: -I/Applications/Spinnaker/include
#cgo LDFLAGS: -L/Applications/Spinnaker/lib -L/usr/local/lib -lSpinnaker_C -Wl,-rpath,/Applications/Spinnaker/lib

#include <stdlib.h>
#include "spinc/SpinnakerC.h"
*/
import "C"

// Re-export C types for use in other files
type (
	SpinSystem         = C.spinSystem
	SpinCameraList     = C.spinCameraList
	SpinCamera         = C.spinCamera
	SpinImage          = C.spinImage
	SpinImageList      = C.spinImageList
	SpinImageProcessor = C.spinImageProcessor
	SpinNodeMapHandle  = C.spinNodeMapHandle
	SpinNodeHandle     = C.spinNodeHandle
	SpinInterface      = C.spinInterface
	SpinInterfaceList  = C.spinInterfaceList
	SpinError          = C.spinError
	SpinPixelFormat    = C.spinPixelFormatEnums
	SpinNodeType       = C.spinNodeType
	SpinImageStatus    = C.spinImageStatus
	Bool8              = C.bool8_t
	SizeT              = C.size_t
)

// Error code constants
const (
	ErrSuccess        SpinError = C.SPINNAKER_ERR_SUCCESS
	ErrError          SpinError = C.SPINNAKER_ERR_ERROR
	ErrNotInitialized SpinError = C.SPINNAKER_ERR_NOT_INITIALIZED
	ErrNotImplemented SpinError = C.SPINNAKER_ERR_NOT_IMPLEMENTED
	ErrResourceInUse  SpinError = C.SPINNAKER_ERR_RESOURCE_IN_USE
	ErrAccessDenied   SpinError = C.SPINNAKER_ERR_ACCESS_DENIED
	ErrInvalidHandle  SpinError = C.SPINNAKER_ERR_INVALID_HANDLE
	ErrInvalidID      SpinError = C.SPINNAKER_ERR_INVALID_ID
	ErrNoData         SpinError = C.SPINNAKER_ERR_NO_DATA
	ErrInvalidParam   SpinError = C.SPINNAKER_ERR_INVALID_PARAMETER
	ErrIO             SpinError = C.SPINNAKER_ERR_IO
	ErrTimeout        SpinError = C.SPINNAKER_ERR_TIMEOUT
	ErrAbort          SpinError = C.SPINNAKER_ERR_ABORT
	ErrInvalidBuffer  SpinError = C.SPINNAKER_ERR_INVALID_BUFFER
	ErrNotAvailable   SpinError = C.SPINNAKER_ERR_NOT_AVAILABLE
	ErrInvalidIndex   SpinError = C.SPINNAKER_ERR_INVALID_INDEX
)

// Bool constants
const (
	False Bool8 = C.False
	True  Bool8 = C.True
)

// Node type constants
const (
	NodeTypeValue       SpinNodeType = C.ValueNode
	NodeTypeBase        SpinNodeType = C.BaseNode
	NodeTypeInteger     SpinNodeType = C.IntegerNode
	NodeTypeBoolean     SpinNodeType = C.BooleanNode
	NodeTypeCommand     SpinNodeType = C.CommandNode
	NodeTypeFloat       SpinNodeType = C.FloatNode
	NodeTypeString      SpinNodeType = C.StringNode
	NodeTypeRegister    SpinNodeType = C.RegisterNode
	NodeTypeCategory    SpinNodeType = C.CategoryNode
	NodeTypeEnumeration SpinNodeType = C.EnumerationNode
	NodeTypeEnumEntry   SpinNodeType = C.EnumEntryNode
	NodeTypePort        SpinNodeType = C.PortNode
	NodeTypeUnknown     SpinNodeType = C.UnknownNode
)

// Pixel format constants
const (
	PixelFormatMono8      SpinPixelFormat = C.PixelFormat_Mono8
	PixelFormatMono16     SpinPixelFormat = C.PixelFormat_Mono16
	PixelFormatRGB8Packed SpinPixelFormat = C.PixelFormat_RGB8Packed
	PixelFormatBGR8       SpinPixelFormat = C.PixelFormat_BGR8
	PixelFormatRGBa8      SpinPixelFormat = C.PixelFormat_RGBa8
	PixelFormatBGRa8      SpinPixelFormat = C.PixelFormat_BGRa8
	PixelFormatBayerGR8   SpinPixelFormat = C.PixelFormat_BayerGR8
	PixelFormatBayerRG8   SpinPixelFormat = C.PixelFormat_BayerRG8
	PixelFormatBayerGB8   SpinPixelFormat = C.PixelFormat_BayerGB8
	PixelFormatBayerBG8   SpinPixelFormat = C.PixelFormat_BayerBG8
	PixelFormatBayerGR16  SpinPixelFormat = C.PixelFormat_BayerGR16
	PixelFormatBayerRG16  SpinPixelFormat = C.PixelFormat_BayerRG16
	PixelFormatBayerGB16  SpinPixelFormat = C.PixelFormat_BayerGB16
	PixelFormatBayerBG16  SpinPixelFormat = C.PixelFormat_BayerBG16
	PixelFormatMono12p    SpinPixelFormat = C.PixelFormat_Mono12p
	PixelFormatBayerGR12p SpinPixelFormat = C.PixelFormat_BayerGR12p
	PixelFormatBayerRG12p SpinPixelFormat = C.PixelFormat_BayerRG12p
	PixelFormatBayerGB12p SpinPixelFormat = C.PixelFormat_BayerGB12p
	PixelFormatBayerBG12p SpinPixelFormat = C.PixelFormat_BayerBG12p
	PixelFormatYCbCr8     SpinPixelFormat = C.PixelFormat_YCbCr8
	PixelFormatYCbCr422_8 SpinPixelFormat = C.PixelFormat_YCbCr422_8
	PixelFormatYCbCr411_8 SpinPixelFormat = C.PixelFormat_YCbCr411_8
	PixelFormatRGB8       SpinPixelFormat = C.PixelFormat_RGB8
)

// Image status constants
const (
	ImageStatusNoError                       SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_NO_ERROR
	ImageStatusUnknownError                  SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_UNKNOWN_ERROR
	ImageStatusCRCCheckFailed                SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_CRC_CHECK_FAILED
	ImageStatusDataOverflow                  SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_DATA_OVERFLOW
	ImageStatusMissingPackets                SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_MISSING_PACKETS
	ImageStatusLeaderBufferSizeInconsistent  SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_LEADER_BUFFER_SIZE_INCONSISTENT
	ImageStatusTrailerBufferSizeInconsistent SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_TRAILER_BUFFER_SIZE_INCONSISTENT
	ImageStatusPacketIDInconsistent          SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_PACKETID_INCONSISTENT
	ImageStatusMissingLeader                 SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_MISSING_LEADER
	ImageStatusMissingTrailer                SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_MISSING_TRAILER
	ImageStatusDataIncomplete                SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_DATA_INCOMPLETE
	ImageStatusInfoInconsistent              SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_INFO_INCONSISTENT
	ImageStatusChunkDataInvalid              SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_CHUNK_DATA_INVALID
	ImageStatusNoSystemResources             SpinImageStatus = C.SPINNAKER_IMAGE_STATUS_NO_SYSTEM_RESOURCES
)

// Color processing algorithm constants
const (
	ColorProcessingNone            = C.SPINNAKER_COLOR_PROCESSING_ALGORITHM_NONE
	ColorProcessingNearestNeighbor = C.SPINNAKER_COLOR_PROCESSING_ALGORITHM_NEAREST_NEIGHBOR
	ColorProcessingBilinear        = C.SPINNAKER_COLOR_PROCESSING_ALGORITHM_BILINEAR
	ColorProcessingHQLinear        = C.SPINNAKER_COLOR_PROCESSING_ALGORITHM_HQ_LINEAR
	ColorProcessingDirectional     = C.SPINNAKER_COLOR_PROCESSING_ALGORITHM_DIRECTIONAL_FILTER
)
