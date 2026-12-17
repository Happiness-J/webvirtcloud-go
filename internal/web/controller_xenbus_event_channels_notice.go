package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingXenbusEventChannels is a xenbus controller whose maxEventChannels
// attribute is present but empty or not a non-negative integer. An omitted
// maxEventChannels attribute is not marked, and neither is any other controller
// type. The xenbus grant-frame limit is separate and does not fill this one.
// The notice only names the controller, never shows the channel count, and
// never changes the controller.
type missingXenbusEventChannels struct {
	Type  string
	Index string
}

// xenbusControllersWithoutEventChannels lists xenbus controllers whose
// maxEventChannels attribute is present but empty or not a non-negative
// integer. A controller that omits maxEventChannels, and a controller of
// another type, are not marked. A maxGrantFrames attribute does not count as
// the event-channel limit. A maxEventChannels attribute on another device, on a
// nested child, or on a controller outside devices, is not this value. A
// definition that cannot be parsed, and a guest with no such controller, are
// not marked. The result never shows the channel count and never changes the
// controller.
func xenbusControllersWithoutEventChannels(domainXML string) []missingXenbusEventChannels {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingXenbusEventChannels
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
				channels, ok := attrValue(node.Attr, "maxEventChannels")
				invalid = xenbusControllerType(controllerType) && ok && !nonNegativeIntegerText(channels)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingXenbusEventChannels{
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
