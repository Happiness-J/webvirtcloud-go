package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskNetworkReadahead is a network data disk whose source readahead
// size is present but empty or not a positive integer. An omitted readahead
// element is not marked, and neither is an optical disk or a disk that is
// not a network source. The statistic interval is separate and does not fill
// this one. The notice only names the disk, never shows the size, and never
// changes the disk.
type missingDiskNetworkReadahead struct {
	Target string
	Source string
}

// disksWithoutNetworkReadahead lists network data disks that have a source
// readahead size whose value is empty or not a positive integer. A disk
// without the readahead element, an optical disk, and a disk that is not a
// network source are not marked. The statistic interval does not count as
// the readahead. A readahead on another device, on a nested child, or on a
// disk outside devices, is not this value. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the size and never changes a disk.
func disksWithoutNetworkReadahead(domainXML string) []missingDiskNetworkReadahead {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskNetworkReadahead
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
			if networkReadaheadSource(stack) && source == "" {
				if value, ok := attrValue(node.Attr, "name"); ok && strings.TrimSpace(value) != "" {
					source = value
				}
			}
			if networkReadaheadTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if networkReadahead(stack) && dataDiskKind(device) && networkDiskKind(diskType) {
				value, ok := attrValue(node.Attr, "size")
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
					out = append(out, missingDiskNetworkReadahead{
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

func networkDiskKind(diskType string) bool {
	return strings.EqualFold(strings.TrimSpace(diskType), "network")
}

func networkReadaheadSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkReadaheadTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkReadahead(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "readahead" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}
