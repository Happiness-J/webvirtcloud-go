package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// missingDiskMetadataCache is a data disk whose driver metadata cache
// max_size is present but not a non-negative integer with an optional
// capacity unit. An omitted max_size element is not marked, and neither is
// an optical disk. The disk format is separate and does not fill this one.
// The notice only names the disk, never shows the limit, and never changes
// the disk.
type missingDiskMetadataCache struct {
	Target string
	Source string
}

// disksWithoutMetadataCache lists data disks that have a driver
// metadata_cache max_size whose text is empty or not a non-negative integer
// with an optional capacity unit. A disk without the max_size element, and
// an optical disk, are not marked. The disk format does not count as the
// cache limit. A max_size on another device, on a nested child, on a
// backing format, or on a disk outside devices, is not this value. A
// definition that cannot be parsed, and a guest with no such disk, are not
// marked. The result never shows the limit and never changes a disk.
func disksWithoutMetadataCache(domainXML string) []missingDiskMetadataCache {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskMetadataCache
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
			if metadataCacheSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if metadataCacheTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if metadataCacheMaxSize(stack) && dataDiskKind(device) {
				unit, hasUnit := attrValue(node.Attr, "unit")
				text, closed := metadataCacheText(decoder)
				if !closed || !scaledNonNegativeInteger(text, unit, hasUnit) {
					invalid = true
				}
				if closed {
					stack = stack[:len(stack)-1]
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskMetadataCache{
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

func metadataCacheSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func metadataCacheTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func metadataCacheMaxSize(stack []string) bool {
	return len(stack) >= 5 && stack[len(stack)-1] == "max_size" && stack[len(stack)-2] == "metadata_cache" && stack[len(stack)-3] == "driver" && stack[len(stack)-4] == "disk" && stack[len(stack)-5] == "devices"
}

// metadataCacheText reads the character data of the current max_size element
// without consuming its end tag. Nested markup makes the value unusable.
// The text itself is only used for the integer check and is never returned
// to the caller.
func metadataCacheText(decoder *xml.Decoder) (string, bool) {
	var text strings.Builder
	plain := true
	for {
		token, err := decoder.Token()
		if err != nil {
			return "", false
		}
		switch node := token.(type) {
		case xml.CharData:
			text.Write(node)
		case xml.EndElement:
			if node.Name.Local != "max_size" {
				return "", false
			}
			if !plain {
				return "", true
			}
			return text.String(), true
		case xml.StartElement:
			plain = false
			if !skipMetadataCacheChild(decoder, node.Name.Local) {
				return "", false
			}
		}
	}
}

func skipMetadataCacheChild(decoder *xml.Decoder, name string) bool {
	for {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			if !skipMetadataCacheChild(decoder, node.Name.Local) {
				return false
			}
		case xml.EndElement:
			return node.Name.Local == name
		}
	}
}

// scaledNonNegativeInteger reports whether text is a non-negative integer
// and, when a unit attribute is present, that unit is a known capacity
// unit. An omitted unit is allowed. Surrounding spaces are ignored. The
// number and unit are never returned.
func scaledNonNegativeInteger(text string, unit string, hasUnit bool) bool {
	number, err := strconv.ParseUint(strings.TrimSpace(text), 10, 64)
	if err != nil || strconv.FormatUint(number, 10) != strings.TrimSpace(text) {
		return false
	}
	if !hasUnit {
		return true
	}
	return knownMemoryCapacityUnit(unit)
}
