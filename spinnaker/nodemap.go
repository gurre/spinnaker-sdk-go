package spinnaker

import "github.com/gurre/spinnaker-sdk-go/internal/capi"

// NodeMap provides access to camera configuration nodes.
// Follows the GenICam standard for camera feature access.
//
// Example:
//
//	nm, err := cam.NodeMap()
//	if err != nil {
//	    log.Fatal(err)
//	}
//
//	exposure, err := nm.Node("ExposureTime")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	if err := exposure.SetFloat(10000.0); err != nil {
//	    log.Fatal(err)
//	}
type NodeMap struct {
	handle capi.SpinNodeMapHandle
}

// Node returns a node by name.
// Returns ErrNodeNotFound if the node does not exist.
//
// Common node names:
//   - "ExposureTime" - exposure time in microseconds (float)
//   - "Gain" - gain in dB (float)
//   - "PixelFormat" - pixel format (enumeration)
//   - "AcquisitionMode" - acquisition mode (enumeration)
//   - "Width" - image width in pixels (integer)
//   - "Height" - image height in pixels (integer)
func (nm *NodeMap) Node(name string) (*Node, error) {
	var handle capi.SpinNodeHandle
	if err := capi.NodeMapGetNode(nm.handle, name, &handle); err != capi.ErrSuccess {
		if err == capi.ErrInvalidParam || err == capi.ErrNotAvailable {
			return nil, ErrNodeNotFound
		}
		return nil, checkErr(err, "NodeMapGetNode")
	}

	// Check if node is available
	var available capi.Bool8
	if err := capi.NodeIsAvailable(handle, &available); err != capi.ErrSuccess {
		return nil, checkErr(err, "NodeIsAvailable")
	}
	if available != capi.True {
		return nil, ErrNodeNotAvailable
	}

	return &Node{handle: handle, name: name}, nil
}

// NodeCount returns the number of nodes in the map.
func (nm *NodeMap) NodeCount() (int, error) {
	var count capi.SizeT
	if err := capi.NodeMapGetNumNodes(nm.handle, &count); err != capi.ErrSuccess {
		return 0, checkErr(err, "NodeMapGetNumNodes")
	}
	return int(count), nil
}

// NodeByIndex returns a node by index.
func (nm *NodeMap) NodeByIndex(index int) (*Node, error) {
	var handle capi.SpinNodeHandle
	if err := capi.NodeMapGetNodeByIndex(nm.handle, capi.SizeT(index), &handle); err != capi.ErrSuccess {
		return nil, checkErr(err, "NodeMapGetNodeByIndex")
	}

	// Get node name
	buf := make([]byte, 256)
	n, err := capi.NodeGetName(handle, buf)
	if err != capi.ErrSuccess {
		return nil, checkErr(err, "NodeGetName")
	}

	name := ""
	if n > 0 {
		name = string(buf[:n-1])
	}

	return &Node{handle: handle, name: name}, nil
}

// NodeType represents the type of a GenICam node.
type NodeType int

// Node type constants.
const (
	NodeTypeInteger     NodeType = iota // Integer value
	NodeTypeFloat                       // Float value
	NodeTypeBoolean                     // Boolean value
	NodeTypeString                      // String value
	NodeTypeEnumeration                 // Enumeration value
	NodeTypeCommand                     // Executable command
	NodeTypeCategory                    // Category (container)
	NodeTypeUnknown                     // Unknown type
)

// String returns the node type name.
func (t NodeType) String() string {
	switch t {
	case NodeTypeInteger:
		return "Integer"
	case NodeTypeFloat:
		return "Float"
	case NodeTypeBoolean:
		return "Boolean"
	case NodeTypeString:
		return "String"
	case NodeTypeEnumeration:
		return "Enumeration"
	case NodeTypeCommand:
		return "Command"
	case NodeTypeCategory:
		return "Category"
	default:
		return "Unknown"
	}
}

// Node represents a GenICam node for camera configuration.
// Nodes have a specific type (Integer, Float, Boolean, Enum, etc.)
// and should be accessed using the appropriate getter/setter methods.
type Node struct {
	handle capi.SpinNodeHandle
	name   string
}

// Name returns the node's name.
func (n *Node) Name() string {
	return n.name
}

// Type returns the node type (Integer, Float, Enum, Boolean, etc.).
func (n *Node) Type() NodeType {
	var nodeType capi.SpinNodeType
	if err := capi.NodeGetType(n.handle, &nodeType); err != capi.ErrSuccess {
		return NodeTypeUnknown
	}

	switch nodeType {
	case capi.NodeTypeInteger:
		return NodeTypeInteger
	case capi.NodeTypeFloat:
		return NodeTypeFloat
	case capi.NodeTypeBoolean:
		return NodeTypeBoolean
	case capi.NodeTypeString:
		return NodeTypeString
	case capi.NodeTypeEnumeration:
		return NodeTypeEnumeration
	case capi.NodeTypeCommand:
		return NodeTypeCommand
	case capi.NodeTypeCategory:
		return NodeTypeCategory
	default:
		return NodeTypeUnknown
	}
}

// IsReadable returns true if the node can be read.
func (n *Node) IsReadable() bool {
	var readable capi.Bool8
	if err := capi.NodeIsReadable(n.handle, &readable); err != capi.ErrSuccess {
		return false
	}
	return readable == capi.True
}

// IsWritable returns true if the node can be written.
func (n *Node) IsWritable() bool {
	var writable capi.Bool8
	if err := capi.NodeIsWritable(n.handle, &writable); err != capi.ErrSuccess {
		return false
	}
	return writable == capi.True
}

// IsAvailable returns true if the node is available.
func (n *Node) IsAvailable() bool {
	var available capi.Bool8
	if err := capi.NodeIsAvailable(n.handle, &available); err != capi.ErrSuccess {
		return false
	}
	return available == capi.True
}

// GetInt returns the integer value of an integer node.
//
// Example:
//
//	width, err := nm.Node("Width")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	val, err := width.GetInt()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Width: %d pixels\n", val)
func (n *Node) GetInt() (int64, error) {
	if !n.IsReadable() {
		return 0, ErrNodeNotReadable
	}

	var value int64
	if err := capi.IntegerGetValue(n.handle, &value); err != capi.ErrSuccess {
		return 0, checkErr(err, "IntegerGetValue")
	}
	return value, nil
}

// SetInt sets the integer value of an integer node.
func (n *Node) SetInt(value int64) error {
	if !n.IsWritable() {
		return ErrNodeNotWritable
	}

	if err := capi.IntegerSetValue(n.handle, value); err != capi.ErrSuccess {
		return checkErr(err, "IntegerSetValue")
	}
	return nil
}

// IntRange returns min, max, and increment for integer nodes.
//
// Example:
//
//	width, _ := nm.Node("Width")
//	min, max, inc, err := width.IntRange()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Width range: %d-%d (step %d)\n", min, max, inc)
func (n *Node) IntRange() (min, max, inc int64, err error) {
	if !n.IsReadable() {
		return 0, 0, 0, ErrNodeNotReadable
	}

	if capiErr := capi.IntegerGetMin(n.handle, &min); capiErr != capi.ErrSuccess {
		return 0, 0, 0, checkErr(capiErr, "IntegerGetMin")
	}
	if capiErr := capi.IntegerGetMax(n.handle, &max); capiErr != capi.ErrSuccess {
		return 0, 0, 0, checkErr(capiErr, "IntegerGetMax")
	}
	if capiErr := capi.IntegerGetInc(n.handle, &inc); capiErr != capi.ErrSuccess {
		return 0, 0, 0, checkErr(capiErr, "IntegerGetInc")
	}
	return min, max, inc, nil
}

// GetFloat returns the float value of a float node.
//
// Example:
//
//	exposure, err := nm.Node("ExposureTime")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	val, err := exposure.GetFloat()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Exposure: %.2f us\n", val)
func (n *Node) GetFloat() (float64, error) {
	if !n.IsReadable() {
		return 0, ErrNodeNotReadable
	}

	var value float64
	if err := capi.FloatGetValue(n.handle, &value); err != capi.ErrSuccess {
		return 0, checkErr(err, "FloatGetValue")
	}
	return value, nil
}

// SetFloat sets the float value of a float node.
//
// Example:
//
//	exposure, _ := nm.Node("ExposureTime")
//	if err := exposure.SetFloat(10000.0); err != nil {
//	    log.Fatal(err)
//	}
func (n *Node) SetFloat(value float64) error {
	if !n.IsWritable() {
		return ErrNodeNotWritable
	}

	if err := capi.FloatSetValue(n.handle, value); err != capi.ErrSuccess {
		return checkErr(err, "FloatSetValue")
	}
	return nil
}

// FloatRange returns min and max for float nodes.
func (n *Node) FloatRange() (min, max float64, err error) {
	if !n.IsReadable() {
		return 0, 0, ErrNodeNotReadable
	}

	if capiErr := capi.FloatGetMin(n.handle, &min); capiErr != capi.ErrSuccess {
		return 0, 0, checkErr(capiErr, "FloatGetMin")
	}
	if capiErr := capi.FloatGetMax(n.handle, &max); capiErr != capi.ErrSuccess {
		return 0, 0, checkErr(capiErr, "FloatGetMax")
	}
	return min, max, nil
}

// GetBool returns the boolean value of a boolean node.
func (n *Node) GetBool() (bool, error) {
	if !n.IsReadable() {
		return false, ErrNodeNotReadable
	}

	var value capi.Bool8
	if err := capi.BooleanGetValue(n.handle, &value); err != capi.ErrSuccess {
		return false, checkErr(err, "BooleanGetValue")
	}
	return value == capi.True, nil
}

// SetBool sets the boolean value of a boolean node.
func (n *Node) SetBool(value bool) error {
	if !n.IsWritable() {
		return ErrNodeNotWritable
	}

	v := capi.False
	if value {
		v = capi.True
	}
	if err := capi.BooleanSetValue(n.handle, v); err != capi.ErrSuccess {
		return checkErr(err, "BooleanSetValue")
	}
	return nil
}

// GetString returns the string value of a string node.
func (n *Node) GetString() (string, error) {
	if !n.IsReadable() {
		return "", ErrNodeNotReadable
	}

	buf := make([]byte, 1024)
	length, err := capi.StringGetValue(n.handle, buf)
	if err != capi.ErrSuccess {
		return "", checkErr(err, "StringGetValue")
	}

	if length > 0 {
		return string(buf[:length-1]), nil
	}
	return "", nil
}

// SetString sets the string value of a string node.
func (n *Node) SetString(value string) error {
	if !n.IsWritable() {
		return ErrNodeNotWritable
	}

	if err := capi.StringSetValue(n.handle, value); err != capi.ErrSuccess {
		return checkErr(err, "StringSetValue")
	}
	return nil
}

// GetEnumValue returns the current enum entry name.
//
// Example:
//
//	pixelFormat, _ := nm.Node("PixelFormat")
//	val, err := pixelFormat.GetEnumValue()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Pixel format: %s\n", val)
func (n *Node) GetEnumValue() (string, error) {
	if !n.IsReadable() {
		return "", ErrNodeNotReadable
	}

	var entry capi.SpinNodeHandle
	if err := capi.EnumerationGetCurrentEntry(n.handle, &entry); err != capi.ErrSuccess {
		return "", checkErr(err, "EnumerationGetCurrentEntry")
	}

	buf := make([]byte, 256)
	length, err := capi.EnumerationEntryGetSymbolic(entry, buf)
	if err != capi.ErrSuccess {
		return "", checkErr(err, "EnumerationEntryGetSymbolic")
	}

	if length > 0 {
		return string(buf[:length-1]), nil
	}
	return "", nil
}

// SetEnumValue sets the enum by entry name.
//
// Example:
//
//	pixelFormat, _ := nm.Node("PixelFormat")
//	if err := pixelFormat.SetEnumValue("Mono8"); err != nil {
//	    log.Fatal(err)
//	}
func (n *Node) SetEnumValue(entry string) error {
	if !n.IsWritable() {
		return ErrNodeNotWritable
	}

	// Get the entry node by name
	var entryNode capi.SpinNodeHandle
	if err := capi.EnumerationGetEntryByName(n.handle, entry, &entryNode); err != capi.ErrSuccess {
		return checkErr(err, "EnumerationGetEntryByName")
	}

	// Get the entry's integer value
	var value int64
	if err := capi.EnumerationEntryGetIntValue(entryNode, &value); err != capi.ErrSuccess {
		return checkErr(err, "EnumerationEntryGetIntValue")
	}

	// Set the enumeration to this value
	if err := capi.EnumerationSetIntValue(n.handle, value); err != capi.ErrSuccess {
		return checkErr(err, "EnumerationSetIntValue")
	}

	return nil
}

// EnumEntries returns all available entries for an enumeration node.
//
// Example:
//
//	pixelFormat, _ := nm.Node("PixelFormat")
//	entries, err := pixelFormat.EnumEntries()
//	if err != nil {
//	    log.Fatal(err)
//	}
//	for _, e := range entries {
//	    fmt.Println(e)
//	}
func (n *Node) EnumEntries() ([]string, error) {
	if n.Type() != NodeTypeEnumeration {
		return nil, ErrInvalidNodeType
	}

	var count capi.SizeT
	if err := capi.EnumerationGetNumEntries(n.handle, &count); err != capi.ErrSuccess {
		return nil, checkErr(err, "EnumerationGetNumEntries")
	}

	entries := make([]string, 0, count)
	for i := capi.SizeT(0); i < count; i++ {
		var entryHandle capi.SpinNodeHandle
		if err := capi.EnumerationGetEntryByIndex(n.handle, i, &entryHandle); err != capi.ErrSuccess {
			continue
		}

		// Check if entry is available
		var available capi.Bool8
		if err := capi.NodeIsAvailable(entryHandle, &available); err != capi.ErrSuccess || available != capi.True {
			continue
		}

		buf := make([]byte, 256)
		length, err := capi.EnumerationEntryGetSymbolic(entryHandle, buf)
		if err != capi.ErrSuccess || length == 0 {
			continue
		}

		entries = append(entries, string(buf[:length-1]))
	}

	return entries, nil
}

// Execute executes a command node.
//
// Example:
//
//	softwareTrigger, _ := nm.Node("TriggerSoftware")
//	if err := softwareTrigger.Execute(); err != nil {
//	    log.Fatal(err)
//	}
func (n *Node) Execute() error {
	if n.Type() != NodeTypeCommand {
		return ErrInvalidNodeType
	}

	if err := capi.CommandExecute(n.handle); err != capi.ErrSuccess {
		return checkErr(err, "CommandExecute")
	}
	return nil
}

// ToString returns the node's value as a string representation.
// Works for all node types.
func (n *Node) ToString() (string, error) {
	if !n.IsReadable() {
		return "", ErrNodeNotReadable
	}

	buf := make([]byte, 1024)
	length, err := capi.NodeToString(n.handle, buf)
	if err != capi.ErrSuccess {
		return "", checkErr(err, "NodeToString")
	}

	if length > 0 {
		return string(buf[:length-1]), nil
	}
	return "", nil
}

// DisplayName returns the human-readable display name of the node.
func (n *Node) DisplayName() string {
	buf := make([]byte, 256)
	length, err := capi.NodeGetDisplayName(n.handle, buf)
	if err != capi.ErrSuccess || length == 0 {
		return n.name
	}
	return string(buf[:length-1])
}
