package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevMdevModel is an mdev host device whose model is present but
// empty or is not vfio-pci, vfio-ccw, or vfio-ap. The device then has no
// usable mediated model. An omitted model attribute is not marked, and a
// host device that is not mdev is not marked. The notice only names the
// device type and never changes the device.
type missingHostdevMdevModel struct {
	Type string
}

// hostdevsWithInvalidMdevModel lists mdev host devices that fill model
// without vfio-pci, vfio-ccw, or vfio-ap. A device that omits model is not
// marked. A known device type, source address, or display attribute does not
// count as this mediated model. A model attribute on a host device that is
// not mdev is not this value. A definition that cannot be parsed, and a
// guest with no mdev host device, are not marked. The result never changes
// the device.
func hostdevsWithInvalidMdevModel(domainXML string) []missingHostdevMdevModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevMdevModel
	var stack []string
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
				kind, _ := attrValue(node.Attr, "type")
				if mdevHostdevType(kind) {
					value, ok := attrValue(node.Attr, "model")
					if ok && !mdevHostdevModel(value) {
						out = append(out, missingHostdevMdevModel{Type: strings.TrimSpace(kind)})
					}
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// mdevHostdevType reports whether value is mdev after trimming surrounding
// spaces. Case does not matter. A PCI, USB, SCSI, or net host device is not
// this mediated device.
func mdevHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "mdev")
}

// mdevHostdevModel reports whether value is vfio-pci, vfio-ccw, or vfio-ap
// after trimming surrounding spaces. Case does not matter. A device type or
// source address is not this mediated model.
func mdevHostdevModel(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "vfio-pci", "vfio-ccw", "vfio-ap":
		return true
	default:
		return false
	}
}
