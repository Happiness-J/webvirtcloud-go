package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskHostTransport is a network data disk whose source host transport
// is present but empty or not tcp, rdma, or unix. An omitted transport
// attribute is not marked, and neither is an optical disk or a disk that is
// not a network source. The disk host port notice is separate and does not
// fill this one. The notice only names the disk, never shows the transport,
// and never changes the disk.
type missingDiskHostTransport struct {
	Target string
	Source string
}

// disksWithoutHostTransport lists network data disks that have a source host
// transport whose value is empty or not tcp, rdma, or unix. A disk without
// the transport attribute, an optical disk, and a disk that is not a network
// source are not marked. The disk host port does not count as the transport.
// A transport on another device, on a nested child, or on a disk outside
// devices, is not this value. A definition that cannot be parsed, and a guest
// with no such disk, are not marked. The result never shows the transport and
// never changes a disk.
func disksWithoutHostTransport(domainXML string) []missingDiskHostTransport {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskHostTransport
	var stack []string
	var diskType, device, target, source string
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
				target, source = "", ""
				invalid = false
			}
			if hostTransportSource(stack) {
				if source == "" {
					if value, ok := attrValue(node.Attr, "name"); ok && strings.TrimSpace(value) != "" {
						source = value
					}
				}
			}
			if hostTransportHost(stack) {
				if value, ok := attrValue(node.Attr, "transport"); ok && dataDiskKind(device) && networkDiskKind(diskType) && !knownDiskHostTransport(value) {
					invalid = true
				}
			}
			if hostTransportTarget(stack) {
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
					out = append(out, missingDiskHostTransport{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source = "", "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func hostTransportSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func hostTransportHost(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "host" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func hostTransportTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func knownDiskHostTransport(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "tcp", "rdma", "unix":
		return true
	default:
		return false
	}
}
