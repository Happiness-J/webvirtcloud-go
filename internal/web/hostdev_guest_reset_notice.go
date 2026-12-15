package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevGuestReset is a USB host device whose source guestReset
// attribute is present but empty or not off, uninitialized, or on. The
// device then has no usable guest reset. An omitted guestReset attribute is
// not marked. The startup policy is separate and does not fill this one.
// The notice only names the device type and never changes the device.
type missingHostdevGuestReset struct {
	Type string
}

// hostdevsWithInvalidGuestReset lists USB host devices that fill source
// guestReset without off, uninitialized, or on. A device that omits
// guestReset is not marked. A known startup policy, type, or mode does not
// count as the guest reset. A guestReset attribute on a non-USB host
// device, on another device, or on a nested child, is not this value. A
// definition that cannot be parsed, and a guest with no USB host device,
// are not marked. The result never changes the device.
func hostdevsWithInvalidGuestReset(domainXML string) []missingHostdevGuestReset {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevGuestReset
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
			case node.Name.Local == "source" && parentName(stack) == "hostdev" && usbHostdevType(kind):
				value, ok := attrValue(node.Attr, "guestReset")
				if ok && !guestResetText(value) {
					out = append(out, missingHostdevGuestReset{Type: strings.TrimSpace(kind)})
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

// usbHostdevType reports whether value is the USB host-device type after
// trimming surrounding spaces. Case does not matter.
func usbHostdevType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "usb")
}

// guestResetText reports whether value is off, uninitialized, or on after
// trimming surrounding spaces. Case does not matter. An empty value is not
// a guest reset.
func guestResetText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "off", "uninitialized", "on":
		return true
	default:
		return false
	}
}
