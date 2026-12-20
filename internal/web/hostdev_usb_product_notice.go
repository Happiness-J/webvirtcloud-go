package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevUSBProduct is a USB host device whose source product id is
// present but empty or is not an optional 0x prefix plus one to four
// hexadecimal digits. The device then has no usable USB product. An omitted
// product element is not marked, and a host device that is not USB is not
// marked. The notice only names the device type and never shows or changes
// the identifier.
type missingHostdevUSBProduct struct {
	Type string
}

// hostdevsWithInvalidUSBProduct lists USB host devices that fill source
// product id without an optional 0x prefix plus one to four hexadecimal
// digits. A device that omits the product element is not marked. A known
// guest reset, vendor id, or device type does not count as this product.
// A product id on a host device that is not USB, or outside its source
// product element, is not this value. A definition that cannot be parsed,
// and a guest with no USB host device, are not marked. The result never
// changes the device and never returns the identifier.
func hostdevsWithInvalidUSBProduct(domainXML string) []missingHostdevUSBProduct {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevUSBProduct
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
			if node.Name.Local == "product" && usbSourceProductParent(stack) && usbHostdevType(kind) {
				value, ok := attrValue(node.Attr, "id")
				if ok && !usbProductPattern.MatchString(strings.TrimSpace(value)) {
					out = append(out, missingHostdevUSBProduct{Type: strings.TrimSpace(kind)})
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

// usbSourceProductParent reports whether the current element is the source
// product of a host device. A product id on the host device itself, or on a
// USB redirection filter, is not this identifier.
func usbSourceProductParent(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev"
}
