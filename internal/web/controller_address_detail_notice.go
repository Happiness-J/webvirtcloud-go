package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingControllerAddressDetail is a controller whose address type is known
// but whose required address detail is empty. The controller then has no
// usable address detail. An omitted address element is not marked. An
// unknown address type, and a known address type without a required detail,
// are not marked. The address notice is separate and does not fill this one.
// The notice only names the controller and never shows the address detail or
// changes the controller.
type missingControllerAddressDetail struct {
	Type  string
	Index string
}

// controllersWithMissingAddressDetail lists controllers that fill a known
// address type but leave a detail required by that type empty. USB requires
// bus. virtio-serial and ccid require controller. A whitespace-only value
// counts as empty. pci, drive, spapr-vio, ccw, isa, virtio-mmio, dimm, and
// unassigned require no address detail, so an empty detail is not marked. A
// controller that omits the address element, or whose type is empty or
// unknown, is not marked. An address on another device, a nested child, or a
// controller outside devices, is not this value. A definition that cannot be
// parsed, and a guest with no controller, are not marked. The result never
// changes the controller and never returns the address detail.
func controllersWithMissingAddressDetail(domainXML string) []missingControllerAddressDetail {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingControllerAddressDetail
	var stack []string
	var controllerType, controllerIndex string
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
			case node.Name.Local == "address" && parentName(stack) == "controller" && len(stack) >= 3 && stack[len(stack)-3] == "devices":
				value, ok := attrValue(node.Attr, "type")
				if ok && knownHubAddressType(value) && hubAddressDetailEmpty(value, node.Attr) {
					out = append(out, missingControllerAddressDetail{
						Type:  strings.TrimSpace(controllerType),
						Index: strings.TrimSpace(controllerIndex),
					})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				controllerType, controllerIndex = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}
