package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskForceAccess is a data disk whose dpofua attribute is present but
// empty or not on or off. An omitted dpofua attribute is not marked, and
// neither is an optical disk. The removable setting is separate and does not
// fill this one. The notice only names the disk, never shows the switch, and
// never changes the disk.
type missingDiskForceAccess struct {
	Target string
	Source string
}

// disksWithoutForceAccess lists data disks whose target dpofua attribute is
// present but empty or not on or off. A disk that omits dpofua, and an optical
// disk, are not marked. A removable attribute does not count as the force-access
// switch. A dpofua attribute on another device, on a nested child, or on a disk
// outside devices, is not this value. A definition that cannot be parsed, and a
// guest with no such disk, are not marked. The result never shows the switch and
// never changes a disk.
func disksWithoutForceAccess(domainXML string) []missingDiskForceAccess {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskForceAccess
	var stack []string
	var device, target, source string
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
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				invalid = false
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" && source == "" {
				for _, name := range []string{"file", "dev", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
				force, ok := attrValue(node.Attr, "dpofua")
				if dataDiskKind(device) && ok && !onOffText(force) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskForceAccess{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				device, target, source = "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// dataDiskKind reports whether a disk device kind is a data disk. Optical
// disks are excluded. An omitted kind is still a data disk.
func dataDiskKind(device string) bool {
	return !strings.EqualFold(strings.TrimSpace(device), "cdrom")
}
