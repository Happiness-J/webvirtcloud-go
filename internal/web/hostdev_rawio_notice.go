package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevRawIO is a SCSI host device whose rawio attribute is present
// but empty or not yes or no. The device then has no usable raw IO. An
// omitted rawio attribute is not marked, and a non-SCSI host device is not
// marked. The notice only names the device type and never changes the device.
type missingHostdevRawIO struct {
	Type string
}

// hostdevsWithInvalidRawIO lists SCSI host devices that fill rawio without
// yes or no. A device that omits rawio is not marked. A known generic IO
// policy, team, share marker, or device type does not count as the raw IO.
// A rawio attribute on a non-SCSI host device, on another device, or on a
// nested child, is not this value. A definition that cannot be parsed, and
// a guest with no SCSI host device, are not marked. The result never
// changes the device.
func hostdevsWithInvalidRawIO(domainXML string) []missingHostdevRawIO {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevRawIO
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
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind, _ = attrValue(node.Attr, "type")
				if scsiHostdevType(kind) {
					value, ok := attrValue(node.Attr, "rawio")
					if ok && !hostdevRawIOText(value) {
						out = append(out, missingHostdevRawIO{Type: strings.TrimSpace(kind)})
					}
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

// hostdevRawIOText reports whether value is yes or no after trimming
// surrounding spaces. Case does not matter. An empty value is not a raw IO
// choice.
func hostdevRawIOText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "yes", "no":
		return true
	default:
		return false
	}
}
