package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskNBDReconnect is an nbd network data disk whose source reconnect
// is present but not a usable reconnect. enabled must be yes or no when it is
// filled, and delay must be a non-negative integer when it is filled. Filling
// both, leaving either filled value empty, or filling neither is not usable.
// An omitted reconnect element is not marked, and neither is another
// protocol, an optical disk, or a disk that is not a network source. The TLS
// hostname notice is separate and does not fill this one. The notice only
// names the disk, never shows the switch or the seconds, and never changes
// the disk.
type missingDiskNBDReconnect struct {
	Target string
	Source string
}

// disksWithoutNBDReconnect lists nbd network data disks that have a source
// reconnect whose enabled is empty or not yes or no, or whose delay is empty
// or not a non-negative integer, or that fills both. A disk without the
// reconnect element, another protocol, an optical disk, and a disk that is
// not a network source are not marked. The TLS hostname does not count as
// the reconnect. A reconnect on another device, on a nested child, or on a
// disk outside devices, is not this reconnect. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the switch or the seconds and never changes a disk.
func disksWithoutNBDReconnect(domainXML string) []missingDiskNBDReconnect {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskNBDReconnect
	var stack []string
	var diskType, device, target, source, protocol string
	var sawReconnect, invalid bool
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return out
		}
		if err != nil {
			return nil
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				diskType, _ = attrValue(node.Attr, "type")
				device, _ = attrValue(node.Attr, "device")
				target, source, protocol = "", "", ""
				sawReconnect, invalid = false, false
			}
			if nbdReconnectSource(stack) {
				if protocol == "" {
					if value, ok := attrValue(node.Attr, "protocol"); ok {
						protocol = value
					}
				}
				if source == "" {
					if value, ok := attrValue(node.Attr, "name"); ok && strings.TrimSpace(value) != "" {
						source = value
					}
				}
			}
			if nbdReconnect(stack) && dataDiskKind(device) && networkDiskKind(diskType) && nbdDiskProtocol(protocol) {
				sawReconnect = true
				if !nbdReconnectUsable(node.Attr) {
					invalid = true
				}
			}
			if nbdReconnectTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if sawReconnect && invalid {
					out = append(out, missingDiskNBDReconnect{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source, protocol = "", "", "", "", ""
				sawReconnect, invalid = false, false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func nbdReconnectSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func nbdReconnect(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "reconnect" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func nbdReconnectTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

// nbdReconnectUsable reports whether the reconnect element is exactly one of
// a yes or no enabled switch, or a non-negative integer delay. Filling both,
// filling neither, or leaving a filled value empty is not usable. The raw
// attribute is not trimmed before the yes or no check. The delay may use
// surrounding spaces.
func nbdReconnectUsable(attrs []xml.Attr) bool {
	enabled, enabledOK := attrValue(attrs, "enabled")
	delay, delayOK := attrValue(attrs, "delay")
	if enabledOK && delayOK {
		return false
	}
	if enabledOK {
		return enabled == "yes" || enabled == "no"
	}
	if delayOK {
		return nonNegativeInteger(delay)
	}
	return false
}
