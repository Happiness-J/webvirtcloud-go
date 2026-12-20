package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskACPIIndex is a data disk whose ACPI index attribute is present
// but empty or not a non-negative integer. An omitted index attribute is not
// marked. Optical disks are skipped. The disk alias is separate and does not
// fill this one. The notice only names the disk, never shows the index, and
// never changes the disk.
type missingDiskACPIIndex struct {
	Target string
	Source string
}

// disksWithoutACPIIndex lists data disks whose ACPI index is present but
// empty or not a non-negative integer. A disk that omits index is not
// marked. Optical disks are skipped. A known alias, target, or source does
// not count as the ACPI index. An index attribute on another device, or on a
// nested child, is not this value. A definition that cannot be parsed, and a
// guest with no such disk, are not marked. The result never shows the index
// and never changes the disk.
func disksWithoutACPIIndex(domainXML string) []missingDiskACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskACPIIndex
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
			switch {
			case node.Name.Local == "disk" && parentName(stack) == "devices":
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				invalid = false
			case node.Name.Local == "source" && parentName(stack) == "disk":
				source = diskSourceLabel(node.Attr)
			case node.Name.Local == "target" && parentName(stack) == "disk":
				target, _ = attrValue(node.Attr, "dev")
			case node.Name.Local == "acpi" && parentName(stack) == "disk" && grandparentName(stack) == "devices":
				value, ok := attrValue(node.Attr, "index")
				if ok && !nonNegativeIntegerText(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if device == "disk" && invalid {
					out = append(out, missingDiskACPIIndex{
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
