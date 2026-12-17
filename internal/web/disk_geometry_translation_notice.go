package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskGeometryTranslation is a data disk whose geometry translation
// attribute is present but empty or not auto, none, or lba. An omitted trans
// attribute is not marked, and neither is an optical disk. Cylinder, head, and
// sector counts are separate and do not fill this one. The notice only names
// the disk, never shows the translation, and never changes the disk.
type missingDiskGeometryTranslation struct {
	Target string
	Source string
}

// disksWithoutGeometryTranslation lists data disks whose geometry trans
// attribute is present but empty or not auto, none, or lba. A disk that omits
// trans, and an optical disk, are not marked. Cylinder, head, and sector
// counts do not count as the translation. A trans attribute on another device,
// on a nested child, or on a disk outside devices, is not this value. A
// definition that cannot be parsed, and a guest with no such disk, are not
// marked. The result never shows the translation and never changes a disk.
func disksWithoutGeometryTranslation(domainXML string) []missingDiskGeometryTranslation {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskGeometryTranslation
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
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "geometry" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" {
				translation, ok := attrValue(node.Attr, "trans")
				if dataDiskKind(device) && ok && !geometryTranslationText(translation) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskGeometryTranslation{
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

// geometryTranslationText reports whether a geometry translation is one of the
// schema values auto, none, or lba. Surrounding spaces are ignored.
func geometryTranslationText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "auto", "none", "lba":
		return true
	default:
		return false
	}
}
