package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskSSLVerify is an https or ftps network data disk whose source ssl
// verify is present but empty or not yes or no. An omitted ssl element is not
// marked, and neither is another protocol, an optical disk, or a disk that is
// not a network source. The disk host transport notice is separate and does
// not fill this one. The notice only names the disk, never shows the verify
// value, and never changes the disk.
type missingDiskSSLVerify struct {
	Target string
	Source string
}

// disksWithoutSSLVerify lists https or ftps network data disks that have a
// source ssl verify whose value is empty or not yes or no. A disk without the
// ssl element, another protocol, an optical disk, and a disk that is not a
// network source are not marked. The disk host transport does not count as
// the verify value. A verify on another device, on a nested child, or on a
// disk outside devices, is not this value. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the verify value and never changes a disk.
func disksWithoutSSLVerify(domainXML string) []missingDiskSSLVerify {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskSSLVerify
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
			if sslVerifySource(stack) {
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
			if sslVerify(stack) && dataDiskKind(device) && networkDiskKind(diskType) && tlsDiskProtocol(protocol) {
				value, ok := attrValue(node.Attr, "verify")
				if !ok || !yesNoText(value) {
					invalid = true
				}
			}
			if sslVerifyTarget(stack) {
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
					out = append(out, missingDiskSSLVerify{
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

func sslVerifySource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func sslVerify(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "ssl" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func sslVerifyTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func tlsDiskProtocol(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "https", "ftps":
		return true
	default:
		return false
	}
}
