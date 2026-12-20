package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskDiscardGranularity is a data disk whose blockio discard granularity
// is present but not a positive integer. An omitted attribute is not marked,
// and neither is an optical disk or a disk without a blockio element. The
// older notice that marks a missing discard granularity is separate and does
// not fill this one. A filled physical block size or a discard policy is not
// this value. The notice only names the disk, never shows the granularity,
// and never changes the disk.
type missingDiskDiscardGranularity struct {
	Target string
	Source string
}

// disksWithoutDiscardGranularity lists data disks that have a blockio
// discard_granularity which is empty or not a positive integer. A disk
// without the attribute, without a blockio element, and an optical disk are
// not marked. A filled physical block size or a discard policy does not
// count as the discard granularity. A blockio on another device, on a nested
// child, or on a disk outside devices, is not this value. A definition that
// cannot be parsed, and a guest with no such disk, are not marked. The
// result never shows the granularity and never changes a disk.
func disksWithoutDiscardGranularity(domainXML string) []missingDiskDiscardGranularity {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskDiscardGranularity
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
			if discardGranularitySource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "dir", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if discardGranularityTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if discardGranularityElement(stack) && dataDiskKind(device) {
				if value, ok := attrValue(node.Attr, "discard_granularity"); ok && !positiveInteger(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskDiscardGranularity{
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

func discardGranularitySource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func discardGranularityTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func discardGranularityElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "blockio" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}
