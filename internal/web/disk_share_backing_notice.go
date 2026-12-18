package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskShareBacking is a data disk whose transient shareBacking is
// present but empty or not yes or no. An omitted attribute is not marked,
// and neither is an optical disk or a disk without a transient element. The
// older notice that marks a transient disk is separate and does not fill this
// one. The notice only names the disk, never shows the switch, and never
// changes the disk.
type missingDiskShareBacking struct {
	Target string
	Source string
}

// disksWithoutShareBacking lists data disks that have a transient
// shareBacking which is empty or not yes or no. A disk without the attribute,
// without a transient element, and an optical disk are not marked. A
// transient disk by itself does not count as the share backing. A transient
// on another device, on a nested child, or on a disk outside devices, is not
// this value. A definition that cannot be parsed, and a guest with no such
// disk, are not marked. The result never shows the switch and never changes
// a disk.
func disksWithoutShareBacking(domainXML string) []missingDiskShareBacking {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskShareBacking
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
			if shareBackingSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "dir", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if shareBackingTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if shareBackingElement(stack) && dataDiskKind(device) {
				if value, ok := attrValue(node.Attr, "shareBacking"); ok && !yesNoText(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskShareBacking{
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

func shareBackingSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func shareBackingTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func shareBackingElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "transient" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}
