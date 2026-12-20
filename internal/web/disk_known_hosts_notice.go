package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskKnownHosts is an ssh network data disk whose source knownHosts
// path is present but empty or not an absolute path. An omitted knownHosts
// element is not marked, and neither is another protocol, an optical disk, or
// a disk that is not a network source. The disk host is separate and does not
// fill this one. The notice only names the disk, never shows the path, and
// never changes the disk.
type missingDiskKnownHosts struct {
	Target string
	Source string
}

// disksWithoutKnownHosts lists ssh network data disks that have a source
// knownHosts whose path is empty or not an absolute path. A disk without the
// knownHosts element, another protocol, an optical disk, and a disk that is
// not a network source are not marked. The disk host does not count as the
// known hosts path. A knownHosts on another device, on a nested child, or on
// a disk outside devices, is not this path. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the path and never changes a disk.
func disksWithoutKnownHosts(domainXML string) []missingDiskKnownHosts {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskKnownHosts
	var stack []string
	var diskType, device, target, source, protocol string
	var invalid bool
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
				invalid = false
			}
			if knownHostsSource(stack) {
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
			if knownHosts(stack) && dataDiskKind(device) && networkDiskKind(diskType) && sshDiskProtocol(protocol) {
				value, ok := attrValue(node.Attr, "path")
				if !ok || !absolutePathText(value) {
					invalid = true
				}
			}
			if knownHostsTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskKnownHosts{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source, protocol = "", "", "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func knownHostsSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func knownHosts(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "knownHosts" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func knownHostsTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func sshDiskProtocol(protocol string) bool {
	return strings.EqualFold(strings.TrimSpace(protocol), "ssh")
}
