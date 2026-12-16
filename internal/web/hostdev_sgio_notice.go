package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevSGIO is a SCSI host device whose sgio attribute is present
// but empty or not filtered or unfiltered. The device then has no usable
// generic IO. An omitted sgio attribute is not marked, and a non-SCSI host
// device is not marked. The notice only names the device type and never
// changes the device.
type missingHostdevSGIO struct {
	Type string
}

// hostdevsWithInvalidSGIO lists SCSI host devices that fill sgio without
// filtered or unfiltered. A device that omits sgio is not marked. A known
// team, share marker, or device type does not count as the generic IO. An
// sgio attribute on a non-SCSI host device, on another device, or on a
// nested child, is not this value. A definition that cannot be parsed, and
// a guest with no SCSI host device, are not marked. The result never
// changes the device.
func hostdevsWithInvalidSGIO(domainXML string) []missingHostdevSGIO {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSGIO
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
					value, ok := attrValue(node.Attr, "sgio")
					if ok && !hostdevSGIOText(value) {
						out = append(out, missingHostdevSGIO{Type: strings.TrimSpace(kind)})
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

// scsiHostdevType reports whether value is the SCSI host-device type after
// trimming surrounding spaces. Case does not matter. scsi_host is a host
// adapter, not this SCSI device.
func scsiHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "scsi")
}

// hostdevSGIOText reports whether value is filtered or unfiltered after
// trimming surrounding spaces. Case does not matter. An empty value is not
// a generic IO policy.
func hostdevSGIOText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "filtered", "unfiltered":
		return true
	default:
		return false
	}
}
