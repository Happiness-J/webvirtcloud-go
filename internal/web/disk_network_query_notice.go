package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskNetworkQuery is an http or https network data disk whose source
// query is present but empty. An omitted query attribute is not marked, and
// neither is another protocol, an optical disk, or a disk that is not a
// network source. The network protocol is separate and does not fill this
// one. The notice only names the disk, never shows the query, and never
// changes the disk.
type missingDiskNetworkQuery struct {
	Target string
	Source string
}

// disksWithoutNetworkQuery lists http or https network data disks that have
// a source query whose value is empty. A disk without the query attribute,
// another protocol, an optical disk, and a disk that is not a network source
// are not marked. The network protocol does not count as the query. A query
// on another device, on a nested child, or on a disk outside devices, is not
// this value. A definition that cannot be parsed, and a guest with no such
// disk, are not marked. The result never shows the query and never changes a
// disk.
func disksWithoutNetworkQuery(domainXML string) []missingDiskNetworkQuery {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskNetworkQuery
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
			if networkQuerySource(stack) {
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
				if value, ok := attrValue(node.Attr, "query"); ok && dataDiskKind(device) && networkDiskKind(diskType) && httpDiskProtocol(protocol) && strings.TrimSpace(value) == "" {
					invalid = true
				}
			}
			if networkQueryTarget(stack) {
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
					out = append(out, missingDiskNetworkQuery{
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

func networkQuerySource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkQueryTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func httpDiskProtocol(protocol string) bool {
	switch strings.ToLower(strings.TrimSpace(protocol)) {
	case "http", "https":
		return true
	default:
		return false
	}
}
