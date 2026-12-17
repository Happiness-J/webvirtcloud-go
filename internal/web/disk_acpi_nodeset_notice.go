package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskACPINodeSet is a data disk whose ACPI nodeset attribute is present
// but empty or not a CPU set. An omitted nodeset attribute is not marked.
// Optical disks are skipped. The ACPI index is separate and does not fill this
// one. The notice only names the disk, never shows the node set, and never
// changes the disk.
type missingDiskACPINodeSet struct {
	Target string
	Source string
}

// disksWithoutACPINodeSet lists data disks whose ACPI nodeset is present but
// empty or not a CPU set. A disk that omits nodeset is not marked. Optical
// disks are skipped. A known ACPI index, target, or source does not count as
// the node set. A nodeset attribute on another device, or on a nested child,
// is not this value. A definition that cannot be parsed, and a guest with no
// such disk, are not marked. The result never shows the node set and never
// changes the disk.
func disksWithoutACPINodeSet(domainXML string) []missingDiskACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskACPINodeSet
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
				value, ok := attrValue(node.Attr, "nodeset")
				if ok && !knownCPUSet(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if device == "disk" && invalid {
					out = append(out, missingDiskACPINodeSet{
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
