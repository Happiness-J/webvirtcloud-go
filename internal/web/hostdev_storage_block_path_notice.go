package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevStorageBlockPath is a storage host device whose source
// block element is present but empty or is not an absolute path. The device
// then has no usable block path. An omitted block element is not marked, and
// a host device that is not storage is not marked. The notice only names the
// device type and never shows or changes the path.
type missingHostdevStorageBlockPath struct {
	Type string
}

// hostdevsWithInvalidStorageBlockPath lists storage devices that fill source
// block without an absolute path. A device that omits block is not marked. A
// known device type or source protocol does not count as this block path. A
// block element on a host device that is not storage, or outside its source,
// is not this value. A definition that cannot be parsed, and a guest with no
// storage device, are not marked. The result never shows the path or changes
// the device.
func hostdevsWithInvalidStorageBlockPath(domainXML string) []missingHostdevStorageBlockPath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevStorageBlockPath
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
			case node.Name.Local == "block" && storageBlockParent(stack) && storageHostdevType(kind):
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
			if open && node.Name.Local == "block" && storageBlockParent(stack) {
				if !absolutePathText(text) {
					out = append(out, missingHostdevStorageBlockPath{Type: strings.TrimSpace(kind)})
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

func storageBlockParent(stack []string) bool {
	if len(stack) < 4 || stack[len(stack)-1] != "block" {
		return false
	}
	return stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices"
}

// storageHostdevType reports whether value is the storage device type after
// trimming surrounding spaces. Case does not matter. A disk or a block
// filesystem is not this host device.
func storageHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "storage")
}
