package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevAddressType is a USB redirection device that fills an
// address without a known address type. The redirected device then has no
// usable address type. An omitted address element is not marked. The address
// notice is separate and does not fill this one. The notice only names the
// device and never shows the address type or changes the device.
type missingRedirdevAddressType struct {
	Label string
}

// redirdevsWithInvalidAddressType lists USB redirection devices whose address
// element is present but whose type is empty or not a known device address
// type. A device that omits the address element is not marked. A known
// connection type, bus, or ACPI node set does not count as the address type.
// An address on another device, or on a nested child, is not this value. A
// definition that cannot be parsed, and a guest with no such device, are not
// marked. The result never changes the device and never returns the type.
func redirdevsWithInvalidAddressType(domainXML string) []missingRedirdevAddressType {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevAddressType
	var stack []string
	var kind, bus string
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
			case node.Name.Local == "redirdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
				bus, _ = attrValue(node.Attr, "bus")
			case node.Name.Local == "address" && parentName(stack) == "redirdev":
				value, ok := attrValue(node.Attr, "type")
				if !ok || !knownRedirdevAddressType(value) {
					out = append(out, missingRedirdevAddressType{Label: redirdevLabel(kind, bus)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "redirdev" && parentName(stack) == "devices" {
				kind, bus = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// knownRedirdevAddressType reports whether value is a device address type
// accepted by the domain schema: pci, drive, virtio-serial, ccid, usb,
// spapr-vio, ccw, isa, virtio-mmio, dimm, or unassigned. Surrounding spaces
// do not count. An empty value is not an address type.
func knownRedirdevAddressType(value string) bool {
	switch value {
	case "pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned":
		return true
	default:
		return false
	}
}
