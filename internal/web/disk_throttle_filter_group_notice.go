package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskThrottleFilterGroup is a data disk whose throttlefilter group is
// present but empty or not a name. An omitted throttlefilter is not marked,
// and neither is an optical disk. The older quota group notice is separate
// and does not fill this one. The notice only names the disk, never shows
// the group name, and never changes the disk.
type missingDiskThrottleFilterGroup struct {
	Target string
	Source string
}

// disksWithoutThrottleFilterGroup lists data disks that have a throttlefilter
// whose group is empty or not a name. A disk without the element and an
// optical disk are not marked. A quota group does not count as this filter
// group. A throttlefilter on another device, on a nested child, or on a disk
// outside devices, is not this value. A definition that cannot be parsed, and
// a guest with no such disk, are not marked. The result never shows the group
// name and never changes a disk.
func disksWithoutThrottleFilterGroup(domainXML string) []missingDiskThrottleFilterGroup {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskThrottleFilterGroup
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
			if throttleFilterGroupSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "dir", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if throttleFilterGroupTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if throttleFilterGroupElement(stack) && dataDiskKind(device) {
				if value, ok := attrValue(node.Attr, "group"); !ok || !nonEmptyName(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskThrottleFilterGroup{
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

func throttleFilterGroupSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func throttleFilterGroupTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func throttleFilterGroupElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "throttlefilter" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}
