package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingVirtioSerialControllerVectors is a virtio-serial controller whose
// vectors attribute is present but empty or not a non-negative integer. An
// omitted vectors attribute is not marked, and neither is any other controller
// type. The virtio-serial port-count notice is separate and does not fill this
// one. The notice only names the controller, never shows the vector count, and
// never changes the controller.
type missingVirtioSerialControllerVectors struct {
	Type  string
	Index string
}

// virtioSerialControllersWithoutVectors lists virtio-serial controllers whose
// vectors attribute is present but empty or not a non-negative integer. A
// controller that omits vectors, and a controller of another type, are not
// marked. A virtio-serial port count does not count as the vector count.
// A vectors attribute on another device, on a nested child, or on a controller
// outside devices, is not this value. A ports attribute does not count as
// the vector count. A definition that cannot be parsed,
// and a guest with no such controller, are not marked. The result never
// shows the vector count and never changes the controller.
func virtioSerialControllersWithoutVectors(domainXML string) []missingVirtioSerialControllerVectors {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingVirtioSerialControllerVectors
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
				vectors, ok := attrValue(node.Attr, "vectors")
				invalid = strings.EqualFold(strings.TrimSpace(controllerType), "virtio-serial") && ok && !nonNegativeIntegerText(vectors)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingVirtioSerialControllerVectors{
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
