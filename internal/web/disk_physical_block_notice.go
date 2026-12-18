package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskPhysicalBlock is a data disk whose blockio physical block size
// is present but not a positive integer. An omitted attribute is not marked,
// and neither is an optical disk or a disk without a blockio element. The
// older notice that marks a missing physical block size is separate and does
// not fill this one. A filled logical block size is not this value. The
// notice only names the disk, never shows the size, and never changes the disk.
type missingDiskPhysicalBlock struct {
	Target string
	Source string
}

// disksWithoutPhysicalBlock lists data disks that have a blockio
// physical_block_size which is empty or not a positive integer. A disk
// without the attribute, without a blockio element, and an optical disk are
// not marked. A filled logical block size or discard granularity does not
// count as the physical block size. A blockio on another device, on a nested
// child, or on a disk outside devices, is not this value. A definition that
// cannot be parsed, and a guest with no such disk, are not marked. The
// result never shows the size and never changes a disk.
func disksWithoutPhysicalBlock(domainXML string) []missingDiskPhysicalBlock {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskPhysicalBlock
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
			if physicalBlockSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "dir", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if physicalBlockTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if physicalBlockElement(stack) && dataDiskKind(device) {
				if value, ok := attrValue(node.Attr, "physical_block_size"); ok && !positiveInteger(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskPhysicalBlock{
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

func physicalBlockSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func physicalBlockTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func physicalBlockElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "blockio" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}
