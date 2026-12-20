package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevROMEnabled is a host device whose ROM enabled attribute is
// present but empty or not yes or no. The device then has no usable ROM
// switch. An omitted enabled attribute is not marked. The startup policy is
// separate and does not fill this one. The notice only names the device and
// never shows the ROM path or changes the device.
type missingHostdevROMEnabled struct {
	Type string
}

// hostdevsWithInvalidROMEnabled lists host devices that fill rom enabled
// without yes or no. A device that omits enabled is not marked. A known
// startup policy, type, or mode does not count as the ROM switch. An enabled
// attribute on another device, or on a nested child, is not this value. A
// definition that cannot be parsed, and a guest with no host device, are not
// marked. The result never changes the device and never returns the ROM path.
func hostdevsWithInvalidROMEnabled(domainXML string) []missingHostdevROMEnabled {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevROMEnabled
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
				value, ok := attrValue(node.Attr, "enabled")
				if ok && !yesNoText(value) {
					out = append(out, missingHostdevROMEnabled{Type: strings.TrimSpace(kind)})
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

// yesNoText reports whether value is yes or no after trimming surrounding
// spaces. Case does not matter. An empty value is not a switch.
func yesNoText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
