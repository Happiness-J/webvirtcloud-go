package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevAddressDetail is a USB redirection device whose address type
// is known but whose required address detail is empty. The redirected device
// then has no usable address detail. An omitted address element is not
// marked. A known address type without a required detail is not marked. The
// address and address type notices are separate and do not fill this one.
// The notice only names the device and never shows the address detail or
// changes the device.
type missingRedirdevAddressDetail struct {
	Label string
}

// redirdevsWithMissingAddressDetail lists USB redirection devices that fill a
// known address type but leave a detail required by that type empty. USB
// requires bus. virtio-serial and ccid require controller. A whitespace-only
// value counts as empty. pci, drive, spapr-vio, ccw, isa, virtio-mmio, dimm,
// and unassigned require no address detail, so an empty detail is not marked.
// A device that omits the address element, or whose type is empty or unknown,
// is not marked. An address on another device, or on a nested child, is not
// this value. A definition that cannot be parsed, and a guest with no such
// device, are not marked. The result never changes the device and never
// returns the address detail.
func redirdevsWithMissingAddressDetail(domainXML string) []missingRedirdevAddressDetail {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevAddressDetail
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
				if ok && knownRedirdevAddressType(value) && redirdevAddressDetailEmpty(value, node.Attr) {
					out = append(out, missingRedirdevAddressDetail{Label: redirdevLabel(kind, bus)})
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

// redirdevAddressDetailEmpty reports whether a known address type is missing
// the detail the domain schema requires. Surrounding spaces do not count as a
// filled detail. Address types without a required detail are never empty.
func redirdevAddressDetailEmpty(addressType string, attrs []xml.Attr) bool {
	var name string
	switch addressType {
	case "usb":
		name = "bus"
	case "virtio-serial", "ccid":
		name = "controller"
	default:
		return false
	}
	value, ok := attrValue(attrs, name)
	return !ok || strings.TrimSpace(value) == ""
}
