package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// pstoresWithMissingAddressDetail reports that a readable definition has at
// least one pstore whose address type is known but whose required address
// detail is empty. Persistent storage then has no usable address detail. An
// omitted address element is not marked. An unknown address type, and a known
// address type without a required detail, are not marked. The address notice
// is separate and does not fill this one. The result never shows the address
// detail or changes persistent storage.
func pstoresWithMissingAddressDetail(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if node.Name.Local == "address" && len(stack) >= 2 && stack[len(stack)-2] == "pstore" && len(stack) >= 3 && stack[len(stack)-3] == "devices" {
				value, ok := attrValue(node.Attr, "type")
				if ok && knownPstoreAddressType(value) && pstoreAddressDetailEmpty(value, node.Attr) {
					return true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// knownPstoreAddressType reports whether value is a device address type
// accepted by the domain schema. Surrounding spaces do not count. An empty
// value is not an address type.
func knownPstoreAddressType(value string) bool {
	switch value {
	case "pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned":
		return true
	default:
		return false
	}
}

// pstoreAddressDetailEmpty reports whether a known address type is missing the
// detail the domain schema requires. Surrounding spaces do not count as a
// filled detail. Address types without a required detail are never empty.
func pstoreAddressDetailEmpty(addressType string, attrs []xml.Attr) bool {
	var detail string
	switch addressType {
	case "usb":
		detail = "bus"
	case "virtio-serial", "ccid":
		detail = "controller"
	default:
		return false
	}
	value, ok := attrValue(attrs, detail)
	return !ok || strings.TrimSpace(value) == ""
}
