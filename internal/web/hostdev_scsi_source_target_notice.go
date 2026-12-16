package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingHostdevSCSISourceTarget is a SCSI host device whose source address
// target is present but empty or not one to ten decimal digits. The device
// then has no usable source target. An omitted target attribute is not
// marked, and a non-SCSI host device is not marked. The notice only names
// the device type and never changes the device.
type missingHostdevSCSISourceTarget struct {
	Type string
}

// hostdevsWithInvalidSCSISourceTarget lists SCSI host devices that fill
// source address target without one to ten decimal digits. A device that
// omits target is not marked. A known source bus, source protocol, source
// name, adapter, or device type does not count as the source target. A
// target attribute on a non-SCSI host device, on another address, or outside
// the SCSI source address, is not this value. A definition that cannot be
// parsed, and a guest with no SCSI host device, are not marked. The result
// never changes the device.
func hostdevsWithInvalidSCSISourceTarget(domainXML string) []missingHostdevSCSISourceTarget {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSISourceTarget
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
			}
			if node.Name.Local == "address" && scsiSourceAddressParent(stack) && scsiHostdevType(kind) {
				value, ok := attrValue(node.Attr, "target")
				if ok && !hostdevSCSISourceTargetText(value) {
					out = append(out, missingHostdevSCSISourceTarget{Type: strings.TrimSpace(kind)})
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

// hostdevSCSISourceTargetText reports whether value is one to ten decimal
// digits after trimming surrounding spaces. A leading sign, a hexadecimal
// prefix, and any other length are not a source target.
func hostdevSCSISourceTargetText(value string) bool {
	text := strings.TrimSpace(value)
	if len(text) < 1 || len(text) > 10 {
		return false
	}
	for _, r := range text {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
