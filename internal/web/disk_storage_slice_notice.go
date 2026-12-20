package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// missingDiskStorageSlice is a data disk whose storage slice is present but
// has no usable offset or size. An omitted slice is not marked, and neither
// is an optical disk. The source and source index are separate and do not
// fill this one. The notice only names the disk, never shows the offset or
// size, and never changes the disk.
type missingDiskStorageSlice struct {
	Target string
	Source string
}

// disksWithoutStorageSlice lists data disks that have a type=storage slice
// whose offset is empty or not a non-negative integer, or whose size is
// empty or not a positive integer. A disk without a slice element, and an
// optical disk, are not marked. The source and source index do not count as
// the slice. A slice on another device, on a nested child, or on a disk
// outside devices, is not this value. A definition that cannot be parsed,
// and a guest with no such disk, are not marked. The result never shows the
// offset or size and never changes a disk.
func disksWithoutStorageSlice(domainXML string) []missingDiskStorageSlice {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskStorageSlice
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
			if storageSliceSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if storageSliceTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if storageSliceElement(stack) {
				kind, ok := attrValue(node.Attr, "type")
				if dataDiskKind(device) && ok && strings.EqualFold(strings.TrimSpace(kind), "storage") && !storageSliceBounds(node.Attr) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskStorageSlice{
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

func storageSliceSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func storageSliceTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func storageSliceElement(stack []string) bool {
	return len(stack) >= 5 && stack[len(stack)-1] == "slice" && stack[len(stack)-2] == "slices" && stack[len(stack)-3] == "source" && stack[len(stack)-4] == "disk" && stack[len(stack)-5] == "devices"
}

// storageSliceBounds reports whether a storage slice has a non-negative
// offset and a positive size. Surrounding spaces are ignored. The values
// themselves are never returned.
func storageSliceBounds(attrs []xml.Attr) bool {
	offset, ok := attrValue(attrs, "offset")
	if !ok || !nonNegativeInteger(offset) {
		return false
	}
	size, ok := attrValue(attrs, "size")
	return ok && positiveInteger(size)
}

func nonNegativeInteger(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	return err == nil && strconv.FormatUint(number, 10) == strings.TrimSpace(value)
}

func positiveInteger(value string) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(value), 10, 64)
	return err == nil && number > 0 && strconv.FormatUint(number, 10) == strings.TrimSpace(value)
}
