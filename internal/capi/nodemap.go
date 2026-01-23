package capi

/*
#include <stdlib.h>
#include "spinc/SpinnakerC.h"
*/
import "C"
import "unsafe"

// NodeMapGetNode retrieves a node from the nodemap by name.
func NodeMapGetNode(nodeMap SpinNodeMapHandle, name string, node *SpinNodeHandle) SpinError {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	return SpinError(C.spinNodeMapGetNode(C.spinNodeMapHandle(nodeMap), cName, (*C.spinNodeHandle)(unsafe.Pointer(node))))
}

// NodeMapGetNumNodes returns the number of nodes in a nodemap.
func NodeMapGetNumNodes(nodeMap SpinNodeMapHandle, numNodes *SizeT) SpinError {
	return SpinError(C.spinNodeMapGetNumNodes(C.spinNodeMapHandle(nodeMap), (*C.size_t)(numNodes)))
}

// NodeMapGetNodeByIndex retrieves a node from the nodemap by index.
func NodeMapGetNodeByIndex(nodeMap SpinNodeMapHandle, index SizeT, node *SpinNodeHandle) SpinError {
	return SpinError(C.spinNodeMapGetNodeByIndex(C.spinNodeMapHandle(nodeMap), C.size_t(index), (*C.spinNodeHandle)(unsafe.Pointer(node))))
}

// NodeIsReadable checks if a node is readable.
func NodeIsReadable(node SpinNodeHandle, readable *Bool8) SpinError {
	return SpinError(C.spinNodeIsReadable(C.spinNodeHandle(node), (*C.bool8_t)(readable)))
}

// NodeIsWritable checks if a node is writable.
func NodeIsWritable(node SpinNodeHandle, writable *Bool8) SpinError {
	return SpinError(C.spinNodeIsWritable(C.spinNodeHandle(node), (*C.bool8_t)(writable)))
}

// NodeIsAvailable checks if a node is available.
func NodeIsAvailable(node SpinNodeHandle, available *Bool8) SpinError {
	return SpinError(C.spinNodeIsAvailable(C.spinNodeHandle(node), (*C.bool8_t)(available)))
}

// NodeGetType retrieves the type of a node.
func NodeGetType(node SpinNodeHandle, nodeType *SpinNodeType) SpinError {
	return SpinError(C.spinNodeGetType(C.spinNodeHandle(node), (*C.spinNodeType)(nodeType)))
}

// NodeGetName retrieves the name of a node.
func NodeGetName(node SpinNodeHandle, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinNodeGetName(C.spinNodeHandle(node), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// NodeGetDisplayName retrieves the display name of a node.
func NodeGetDisplayName(node SpinNodeHandle, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinNodeGetDisplayName(C.spinNodeHandle(node), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// NodeToString converts a node's value to a string.
func NodeToString(node SpinNodeHandle, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinNodeToString(C.spinNodeHandle(node), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// IntegerGetValue retrieves the integer value of a node.
func IntegerGetValue(node SpinNodeHandle, value *int64) SpinError {
	return SpinError(C.spinIntegerGetValue(C.spinNodeHandle(node), (*C.int64_t)(value)))
}

// IntegerSetValue sets the integer value of a node.
func IntegerSetValue(node SpinNodeHandle, value int64) SpinError {
	return SpinError(C.spinIntegerSetValue(C.spinNodeHandle(node), C.int64_t(value)))
}

// IntegerGetMin retrieves the minimum value of an integer node.
func IntegerGetMin(node SpinNodeHandle, min *int64) SpinError {
	return SpinError(C.spinIntegerGetMin(C.spinNodeHandle(node), (*C.int64_t)(min)))
}

// IntegerGetMax retrieves the maximum value of an integer node.
func IntegerGetMax(node SpinNodeHandle, max *int64) SpinError {
	return SpinError(C.spinIntegerGetMax(C.spinNodeHandle(node), (*C.int64_t)(max)))
}

// IntegerGetInc retrieves the increment value of an integer node.
func IntegerGetInc(node SpinNodeHandle, inc *int64) SpinError {
	return SpinError(C.spinIntegerGetInc(C.spinNodeHandle(node), (*C.int64_t)(inc)))
}

// FloatGetValue retrieves the float value of a node.
func FloatGetValue(node SpinNodeHandle, value *float64) SpinError {
	return SpinError(C.spinFloatGetValue(C.spinNodeHandle(node), (*C.double)(value)))
}

// FloatSetValue sets the float value of a node.
func FloatSetValue(node SpinNodeHandle, value float64) SpinError {
	return SpinError(C.spinFloatSetValue(C.spinNodeHandle(node), C.double(value)))
}

// FloatGetMin retrieves the minimum value of a float node.
func FloatGetMin(node SpinNodeHandle, min *float64) SpinError {
	return SpinError(C.spinFloatGetMin(C.spinNodeHandle(node), (*C.double)(min)))
}

// FloatGetMax retrieves the maximum value of a float node.
func FloatGetMax(node SpinNodeHandle, max *float64) SpinError {
	return SpinError(C.spinFloatGetMax(C.spinNodeHandle(node), (*C.double)(max)))
}

// BooleanGetValue retrieves the boolean value of a node.
func BooleanGetValue(node SpinNodeHandle, value *Bool8) SpinError {
	return SpinError(C.spinBooleanGetValue(C.spinNodeHandle(node), (*C.bool8_t)(value)))
}

// BooleanSetValue sets the boolean value of a node.
func BooleanSetValue(node SpinNodeHandle, value Bool8) SpinError {
	return SpinError(C.spinBooleanSetValue(C.spinNodeHandle(node), C.bool8_t(value)))
}

// StringGetValue retrieves the string value of a node.
func StringGetValue(node SpinNodeHandle, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinStringGetValue(C.spinNodeHandle(node), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// StringSetValue sets the string value of a node.
func StringSetValue(node SpinNodeHandle, value string) SpinError {
	cValue := C.CString(value)
	defer C.free(unsafe.Pointer(cValue))
	return SpinError(C.spinStringSetValue(C.spinNodeHandle(node), cValue))
}

// EnumerationGetCurrentEntry retrieves the current entry of an enumeration node.
func EnumerationGetCurrentEntry(node SpinNodeHandle, entry *SpinNodeHandle) SpinError {
	return SpinError(C.spinEnumerationGetCurrentEntry(C.spinNodeHandle(node), (*C.spinNodeHandle)(unsafe.Pointer(entry))))
}

// EnumerationGetNumEntries retrieves the number of entries in an enumeration node.
func EnumerationGetNumEntries(node SpinNodeHandle, count *SizeT) SpinError {
	return SpinError(C.spinEnumerationGetNumEntries(C.spinNodeHandle(node), (*C.size_t)(count)))
}

// EnumerationGetEntryByIndex retrieves an entry from an enumeration node by index.
func EnumerationGetEntryByIndex(node SpinNodeHandle, index SizeT, entry *SpinNodeHandle) SpinError {
	return SpinError(C.spinEnumerationGetEntryByIndex(C.spinNodeHandle(node), C.size_t(index), (*C.spinNodeHandle)(unsafe.Pointer(entry))))
}

// EnumerationGetEntryByName retrieves an entry from an enumeration node by name.
func EnumerationGetEntryByName(node SpinNodeHandle, name string, entry *SpinNodeHandle) SpinError {
	cName := C.CString(name)
	defer C.free(unsafe.Pointer(cName))
	return SpinError(C.spinEnumerationGetEntryByName(C.spinNodeHandle(node), cName, (*C.spinNodeHandle)(unsafe.Pointer(entry))))
}

// EnumerationEntryGetIntValue retrieves the integer value of an enumeration entry.
func EnumerationEntryGetIntValue(entry SpinNodeHandle, value *int64) SpinError {
	return SpinError(C.spinEnumerationEntryGetIntValue(C.spinNodeHandle(entry), (*C.int64_t)(value)))
}

// EnumerationEntryGetSymbolic retrieves the symbolic name of an enumeration entry.
func EnumerationEntryGetSymbolic(entry SpinNodeHandle, buf []byte) (int, SpinError) {
	bufLen := C.size_t(len(buf))
	err := SpinError(C.spinEnumerationEntryGetSymbolic(C.spinNodeHandle(entry), (*C.char)(unsafe.Pointer(&buf[0])), &bufLen))
	return int(bufLen), err
}

// EnumerationSetIntValue sets the enumeration value by integer value.
func EnumerationSetIntValue(node SpinNodeHandle, value int64) SpinError {
	return SpinError(C.spinEnumerationSetIntValue(C.spinNodeHandle(node), C.int64_t(value)))
}

// CommandExecute executes a command node.
func CommandExecute(node SpinNodeHandle) SpinError {
	return SpinError(C.spinCommandExecute(C.spinNodeHandle(node)))
}
