package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevAddressType is a host device that fills an address without a
// known address type. The device then has no usable address type. An omitted
// address element is not marked. The device type is separate and does not
// fill this one. The notice only names the device type and never shows the
// address type or changes the device.
type missingHostdevAddressType struct {
	Type string
}

// hostdevsWithInvalidAddressType lists host devices whose address element is
// present but whose type is empty or not a known device address type. A
// device that omits the address element is not marked. A known device type,
// mode, or display does not count as the address type. An address on the
// device source, on another device, or on a nested child, is not this value.
// A definition that cannot be parsed, and a guest with no host device, are
// not marked. The result never changes the device and never returns the type.
func hostdevsWithInvalidAddressType(domainXML string) []missingHostdevAddressType {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevAddressType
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
			case node.Name.Local == "address" && parentName(stack) == "hostdev":
				value, ok := attrValue(node.Attr, "type")
				if !ok || !knownHostdevAddressType(value) {
					out = append(out, missingHostdevAddressType{Type: strings.TrimSpace(kind)})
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

// knownHostdevAddressType reports whether value is a device address type
// accepted by the domain schema: pci, drive, virtio-serial, ccid, usb,
// spapr-vio, ccw, isa, virtio-mmio, dimm, or unassigned. Surrounding spaces
// do not count. An empty value is not an address type.
func knownHostdevAddressType(value string) bool {
	switch value {
	case "pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned":
		return true
	default:
		return false
	}
}
