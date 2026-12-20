package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingVirtioSerialControllerPorts is a virtio-serial controller whose
// ports attribute is present but empty or not a non-negative integer. An
// omitted ports attribute is not marked, and neither is any other controller
// type. The PCI controller port notice is separate and does not fill this
// one. The notice only names the controller, never shows the port count, and
// never changes the controller.
type missingVirtioSerialControllerPorts struct {
	Type  string
	Index string
}

// virtioSerialControllersWithoutPorts lists virtio-serial controllers whose
// ports attribute is present but empty or not a non-negative integer. A
// controller that omits ports, and a controller of another type, are not
// marked. A PCI target port does not count as the virtio-serial port count.
// A ports attribute on another device, on a nested child, or on a controller
// outside devices, is not this value. A definition that cannot be parsed,
// and a guest with no such controller, are not marked. The result never
// shows the port count and never changes the controller.
func virtioSerialControllersWithoutPorts(domainXML string) []missingVirtioSerialControllerPorts {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingVirtioSerialControllerPorts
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
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				controllerType, _ = attrValue(node.Attr, "type")
				controllerIndex, _ = attrValue(node.Attr, "index")
				ports, ok := attrValue(node.Attr, "ports")
				invalid = strings.EqualFold(strings.TrimSpace(controllerType), "virtio-serial") && ok && !nonNegativeIntegerText(ports)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingVirtioSerialControllerPorts{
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
