package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerNode is a PCI controller that already has a target node
// element whose value is blank or not a non-negative integer. The controller
// then has no usable NUMA node. A controller without a node element is not
// marked. The controller-index notice is separate and is not consulted here.
// The notice only names the controller and never changes it.
type missingControllerNode struct {
	Type  string
	Index string
}

// controllersWithoutNode lists controllers whose type is pci and that set a
// target node element, but whose value is empty or not a non-negative
// integer. A controller that omits the node element is not marked. Other
// controller types are skipped. A controller index does not count as the
// node. A definition that cannot be parsed, and a guest with no such
// controller, are not marked. The result never changes the controller.
func controllersWithoutNode(domainXML string) []missingControllerNode {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Target *struct {
					Node *struct {
						Value string `xml:",chardata"`
					} `xml:"node"`
				} `xml:"target"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerNode
	for _, controller := range domain.Devices.Controllers {
		if strings.ToLower(strings.TrimSpace(controller.Type)) != "pci" || controller.Target == nil || controller.Target.Node == nil {
			continue
		}
		if validNonNegativeInteger(controller.Target.Node.Value) {
			continue
		}
		out = append(out, missingControllerNode{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}

// validNonNegativeInteger reports whether value is a decimal whole number
// of zero or more, matching a libvirt unsigned integer without a sign or
// hexadecimal prefix.
func validNonNegativeInteger(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" || strings.HasPrefix(text, "+") {
		return false
	}
	parsed, err := strconv.ParseUint(text, 10, 64)
	return err == nil && strconv.FormatUint(parsed, 10) == text
}
