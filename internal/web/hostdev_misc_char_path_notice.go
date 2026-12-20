package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevMiscCharPath is a misc host device whose source char
// element is present but empty or is not an absolute path. The device then
// has no usable character path. An omitted char element is not marked, and a
// host device that is not misc is not marked. The notice only names the
// device type and never shows or changes the path.
type missingHostdevMiscCharPath struct {
	Type string
}

// hostdevsWithInvalidMiscCharPath lists misc devices that fill source char
// without an absolute path. A device that omits char is not marked. A known
// device type or source protocol does not count as this character path. A
// char element on a host device that is not misc, or outside its source, is
// not this value. A definition that cannot be parsed, and a guest with no
// misc device, are not marked. The result never shows the path or changes
// the device.
func hostdevsWithInvalidMiscCharPath(domainXML string) []missingHostdevMiscCharPath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevMiscCharPath
	var stack []string
	var kind string
	var open bool
	var text string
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
			case node.Name.Local == "char" && miscCharParent(stack) && miscHostdevType(kind):
				open = true
				text = ""
			case open:
				text = " "
			}
		case xml.CharData:
			if open {
				text += string(node)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if open && node.Name.Local == "char" && miscCharParent(stack) {
				if !absolutePathText(text) {
					out = append(out, missingHostdevMiscCharPath{Type: strings.TrimSpace(kind)})
				}
				open = false
				text = ""
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
				open = false
				text = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func miscCharParent(stack []string) bool {
	if len(stack) < 4 || stack[len(stack)-1] != "char" {
		return false
	}
	return stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices"
}

// miscHostdevType reports whether value is the misc device type after
// trimming surrounding spaces. Case does not matter. A character device or a
// serial source is not this host device.
func miscHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "misc")
}
