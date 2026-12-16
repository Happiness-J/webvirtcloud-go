package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingHostdevSCSISourceBus is a SCSI host device whose source address bus
// is present but empty or not one or two decimal digits. The device then has
// no usable source bus. An omitted bus attribute is not marked, and a
// non-SCSI host device is not marked. The notice only names the device type
// and never changes the device.
type missingHostdevSCSISourceBus struct {
	Type string
}

// hostdevsWithInvalidSCSISourceBus lists SCSI host devices that fill source
// address bus without one or two decimal digits. A device that omits bus is
// not marked. A known adapter, source protocol, source name, or device type
// does not count as the source bus. A bus attribute on a non-SCSI host
// device, on another address, or outside the SCSI source address, is not
// this value. A definition that cannot be parsed, and a guest with no SCSI
// host device, are not marked. The result never changes the device.
func hostdevsWithInvalidSCSISourceBus(domainXML string) []missingHostdevSCSISourceBus {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSISourceBus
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
				value, ok := attrValue(node.Attr, "bus")
				if ok && !hostdevSCSISourceBusText(value) {
					out = append(out, missingHostdevSCSISourceBus{Type: strings.TrimSpace(kind)})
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

func scsiSourceAddressParent(stack []string) bool {
	if len(stack) < 4 || stack[len(stack)-1] != "address" {
		return false
	}
	return stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices"
}

// hostdevSCSISourceBusText reports whether value is one or two decimal digits
// after trimming surrounding spaces. A leading sign, a hexadecimal prefix, and
// any other length are not a source bus.
func hostdevSCSISourceBusText(value string) bool {
	text := strings.TrimSpace(value)
	if len(text) < 1 || len(text) > 2 {
		return false
	}
	for _, r := range text {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
