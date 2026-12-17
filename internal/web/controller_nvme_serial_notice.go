package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingNVMeControllerSerial is an NVMe controller whose serial element is
// present but empty or not made of letters, digits, underscore, dot, plus,
// hyphen, or space. An omitted serial element is not marked, and neither is
// any other controller type. The disk serial notice is separate and does not
// fill this one. The notice only names the controller, never shows the
// serial, and never changes the controller.
type missingNVMeControllerSerial struct {
	Type  string
	Index string
}

// nvmeControllersWithoutSerial lists NVMe controllers whose serial element
// is present but empty or not made of letters, digits, underscore, dot,
// plus, hyphen, or space. A controller that omits serial, and a controller
// of another type, are not marked. A disk serial does not count as the
// controller serial. A serial element on another device, on a nested child,
// or on a controller outside devices, is not this value. A definition that
// cannot be parsed, and a guest with no such controller, are not marked.
// The result never shows the serial and never changes the controller.
func nvmeControllersWithoutSerial(domainXML string) []missingNVMeControllerSerial {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingNVMeControllerSerial
	var stack []string
	var controllerType, controllerIndex string
	var open bool
	var text string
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
			case node.Name.Local == "serial" && nvmeSerialParent(stack) && nvmeControllerType(controllerType):
				open = true
				text = ""
				invalid = true
			case open:
				text = " "
			}
		case xml.CharData:
			if open {
				text += string(node)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if open && node.Name.Local == "serial" && nvmeSerialParent(stack) {
				invalid = !nvmeControllerSerialText(text)
				open = false
				text = ""
			}
			if node.Name.Local == "controller" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingNVMeControllerSerial{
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

func nvmeSerialParent(stack []string) bool {
	if len(stack) < 3 || stack[len(stack)-1] != "serial" {
		return false
	}
	return stack[len(stack)-2] == "controller" && stack[len(stack)-3] == "devices"
}

func nvmeControllerType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "nvme")
}

// nvmeControllerSerialText reports whether value, after trimming surrounding
// space, contains only letters, digits, underscore, dot, plus, hyphen, or
// space. An empty value is not a serial.
func nvmeControllerSerialText(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '+' || r == '-' || r == ' ' {
			continue
		}
		return false
	}
	return true
}
