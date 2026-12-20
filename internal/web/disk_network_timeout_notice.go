package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskNetworkTimeout is a network data disk whose source timeout
// seconds are present but empty or not a positive integer. An omitted timeout
// element is not marked, and neither is an optical disk or a disk that is
// not a network source. The network readahead is separate and does not fill
// this one. The notice only names the disk, never shows the seconds, and
// never changes the disk.
type missingDiskNetworkTimeout struct {
	Target string
	Source string
}

// disksWithoutNetworkTimeout lists network data disks that have a source
// timeout whose seconds are empty or not a positive integer. A disk without
// the timeout element, an optical disk, and a disk that is not a network
// source are not marked. The network readahead does not count as the
// timeout. A timeout on another device, on a nested child, or on a disk
// outside devices, is not this value. A definition that cannot be parsed,
// and a guest with no such disk, are not marked. The result never shows the
// seconds and never changes a disk.
func disksWithoutNetworkTimeout(domainXML string) []missingDiskNetworkTimeout {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskNetworkTimeout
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
			if networkTimeoutSource(stack) && source == "" {
				if value, ok := attrValue(node.Attr, "name"); ok && strings.TrimSpace(value) != "" {
					source = value
				}
			}
			if networkTimeoutTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if networkTimeout(stack) && dataDiskKind(device) && networkDiskKind(diskType) {
				value, ok := attrValue(node.Attr, "seconds")
				if !ok || !positiveInteger(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskNetworkTimeout{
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

func networkTimeoutSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkTimeoutTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkTimeout(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "timeout" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}
