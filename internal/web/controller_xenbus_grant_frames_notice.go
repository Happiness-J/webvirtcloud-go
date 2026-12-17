package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingXenbusGrantFrames is a xenbus controller whose maxGrantFrames
// attribute is present but empty or not a non-negative integer. An omitted
// maxGrantFrames attribute is not marked, and neither is any other controller
// type. The USB controller start port is separate and does not fill this one.
// The notice only names the controller, never shows the frame count, and
// never changes the controller.
type missingXenbusGrantFrames struct {
	Type  string
	Index string
}

// xenbusControllersWithoutGrantFrames lists xenbus controllers whose
// maxGrantFrames attribute is present but empty or not a non-negative
// integer. A controller that omits maxGrantFrames, and a controller of
// another type, are not marked. A USB master startport does not count as
// the grant-frame limit. A maxGrantFrames attribute on another device, on a
// nested child, or on a controller outside devices, is not this value. A
// definition that cannot be parsed, and a guest with no such controller, are
// not marked. The result never shows the frame count and never changes the
// controller.
func xenbusControllersWithoutGrantFrames(domainXML string) []missingXenbusGrantFrames {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingXenbusGrantFrames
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
				frames, ok := attrValue(node.Attr, "maxGrantFrames")
				invalid = xenbusControllerType(controllerType) && ok && !nonNegativeIntegerText(frames)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingXenbusGrantFrames{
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

func xenbusControllerType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "xenbus")
}
