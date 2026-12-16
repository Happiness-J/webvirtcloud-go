package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevUSBVendor is a USB host device whose source vendor id is
// present but empty or is not an optional 0x prefix plus one to four
// hexadecimal digits. The device then has no usable USB vendor. An omitted
// vendor element is not marked, and a host device that is not USB is not
// marked. The notice only names the device type and never shows or changes
// the identifier.
type missingHostdevUSBVendor struct {
	Type string
}

// hostdevsWithInvalidUSBVendor lists USB host devices that fill source
// vendor id without an optional 0x prefix plus one to four hexadecimal
// digits. A device that omits the vendor element is not marked. A known
// guest reset, product id, or device type does not count as this vendor.
// A vendor id on a host device that is not USB, or outside its source
// vendor element, is not this value. A definition that cannot be parsed,
// and a guest with no USB host device, are not marked. The result never
// changes the device and never returns the identifier.
func hostdevsWithInvalidUSBVendor(domainXML string) []missingHostdevUSBVendor {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevUSBVendor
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
			if node.Name.Local == "vendor" && usbSourceVendorParent(stack) && usbHostdevType(kind) {
				value, ok := attrValue(node.Attr, "id")
				if ok && !usbVendorPattern.MatchString(strings.TrimSpace(value)) {
					out = append(out, missingHostdevUSBVendor{Type: strings.TrimSpace(kind)})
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

// usbSourceVendorParent reports whether the current element is the source
// vendor of a host device. A vendor id on the host device itself, or on a
// USB redirection filter, is not this identifier.
func usbSourceVendorParent(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev"
}
