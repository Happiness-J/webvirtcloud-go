package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevROMFile is a host device whose ROM file attribute is present
// but empty or not an absolute path. The device then has no usable ROM
// file. An omitted file attribute is not marked. The ROM enabled switch and
// ROM bar are separate and do not fill this one. The notice only names the
// device and never shows the path or changes the device.
type missingHostdevROMFile struct {
	Type string
}

// hostdevsWithInvalidROMFile lists host devices that fill rom file without
// an absolute path. A device that omits file is not marked. A known enabled
// switch, bar, type, or mode does not count as the ROM file. A file
// attribute on another device, or on a nested child, is not this value. A
// definition that cannot be parsed, and a guest with no host device, are
// not marked. The result never shows the path or changes the device.
func hostdevsWithInvalidROMFile(domainXML string) []missingHostdevROMFile {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevROMFile
	var stack []string
	var kind string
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
			case node.Name.Local == "hostdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
			case node.Name.Local == "rom" && parentName(stack) == "hostdev":
				value, ok := attrValue(node.Attr, "file")
				if ok && !absolutePathText(value) {
					out = append(out, missingHostdevROMFile{Type: strings.TrimSpace(kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// absolutePathText reports whether value is an absolute path. Surrounding
// spaces do not count, and an empty value is not a path. The path itself is
// not returned.
func absolutePathText(value string) bool {
	text := strings.TrimSpace(value)
	return text != "" && text == value && strings.HasPrefix(text, "/") && !strings.ContainsAny(text, "\r\n")
}
