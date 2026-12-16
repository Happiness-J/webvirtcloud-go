package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingVsockAddressDetail is a vsock device whose address type is known
// but whose required address detail is empty. The socket then has no usable
// address detail. An omitted address element is not marked. An unknown
// address type, and a known address type without a required detail, are not
// marked. The address notice is separate and does not fill this one. The
// notice only names the model and never shows the address detail or changes
// the device.
type missingVsockAddressDetail struct {
	Model string
}

// vsocksWithMissingAddressDetail lists vsock devices that fill a known
// address type but leave a detail required by that type empty. USB requires
// bus. virtio-serial and ccid require controller. A whitespace-only value
// counts as empty. pci, drive, spapr-vio, ccw, isa, virtio-mmio, dimm, and
// unassigned require no address detail, so an empty detail is not marked. A
// vsock that omits the address element, or whose type is empty or unknown,
// is not marked. An address on another device, or on a nested child, is not
// this value. A definition that cannot be parsed, and a guest with no vsock,
// are not marked. The result never changes the device and never returns the
// address detail.
func vsocksWithMissingAddressDetail(domainXML string) []missingVsockAddressDetail {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingVsockAddressDetail
	var stack []string
	var model string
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
			case node.Name.Local == "vsock" && len(stack) >= 2 && stack[len(stack)-2] == "devices":
				model, _ = attrValue(node.Attr, "model")
			case node.Name.Local == "address" && len(stack) >= 2 && stack[len(stack)-2] == "vsock" && len(stack) >= 3 && stack[len(stack)-3] == "devices":
				value, ok := attrValue(node.Attr, "type")
				if ok && knownVsockAddressType(value) && vsockAddressDetailEmpty(value, node.Attr) {
					out = append(out, missingVsockAddressDetail{Model: strings.TrimSpace(model)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "vsock" && len(stack) >= 2 && stack[len(stack)-2] == "devices" {
				model = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// knownVsockAddressType reports whether value is a device address type
// accepted by the domain schema. Surrounding spaces do not count. An empty
// value is not an address type.
func knownVsockAddressType(value string) bool {
	switch value {
	case "pci", "drive", "virtio-serial", "ccid", "usb", "spapr-vio", "ccw", "isa", "virtio-mmio", "dimm", "unassigned":
		return true
	default:
		return false
	}
}

// vsockAddressDetailEmpty reports whether a known address type is missing the
// detail the domain schema requires. Surrounding spaces do not count as a
// filled detail. Address types without a required detail are never empty.
func vsockAddressDetailEmpty(addressType string, attrs []xml.Attr) bool {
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
