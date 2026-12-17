package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// usbStartPortPattern is the libvirt usbPort pattern: up to four dotted
// segments, each an optional 0x prefix and one to three hexadecimal digits.
var usbStartPortPattern = regexp.MustCompile(`^((0x)?[0-9a-fA-F]{1,3}\.){0,3}(0x)?[0-9a-fA-F]{1,3}$`)

// missingUSBControllerStartPort is a USB controller whose master startport
// is present but empty or not a dotted USB port. An omitted master element
// is not marked, and neither is any other controller type. The virtio-serial
// port count is separate and does not fill this one. The notice only names
// the controller, never shows the port, and never changes the controller.
type missingUSBControllerStartPort struct {
	Type  string
	Index string
}

// usbControllersWithoutStartPort lists USB controllers whose master
// startport is present but empty or not a dotted USB port. A controller
// that omits master, and a controller of another type, are not marked. A
// virtio-serial ports attribute does not count as the USB start port. A
// startport on another device, on a nested child, or on a controller outside
// devices, is not this value. A definition that cannot be parsed, and a
// guest with no such controller, are not marked. The result never shows the
// port and never changes the controller.
func usbControllersWithoutStartPort(domainXML string) []missingUSBControllerStartPort {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingUSBControllerStartPort
	var stack []string
	var controllerType, controllerIndex string
	var invalid bool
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
			case node.Name.Local == "controller" && parentName(stack) == "devices":
				controllerType, _ = attrValue(node.Attr, "type")
				controllerIndex, _ = attrValue(node.Attr, "index")
			case node.Name.Local == "master" && usbStartPortParent(stack) && usbControllerType(controllerType):
				startport, ok := attrValue(node.Attr, "startport")
				if ok && !usbStartPortText(startport) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingUSBControllerStartPort{
						Type:  strings.TrimSpace(controllerType),
						Index: strings.TrimSpace(controllerIndex),
					})
				}
				controllerType, controllerIndex = "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func usbStartPortParent(stack []string) bool {
	if len(stack) < 3 || stack[len(stack)-1] != "master" {
		return false
	}
	return stack[len(stack)-2] == "controller" && stack[len(stack)-3] == "devices"
}

func usbControllerType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "usb")
}

// usbStartPortText reports whether value, after trimming surrounding space,
// is a dotted USB port. Each segment is an optional 0x prefix and one to
// three hexadecimal digits, with at most four segments. An empty value is
// not a start port.
func usbStartPortText(value string) bool {
	return usbStartPortPattern.MatchString(strings.TrimSpace(value))
}
