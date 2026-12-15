package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingRedirdevACPINodeSet is a USB redirection device that fills an ACPI
// nodeset without a CPU set. The redirected device then has no usable ACPI
// node set. An omitted nodeset attribute is not marked. The ACPI index is
// separate and does not fill this one. The notice only names the device and
// never shows the node set or changes the device.
type missingRedirdevACPINodeSet struct {
	Label string
}

// redirdevsWithInvalidACPINodeSet lists USB redirection devices whose ACPI
// nodeset is present but empty or not a number, range, exclusion, or a
// comma-separated combination of those. A device that omits nodeset is not
// marked. A known ACPI index, alias, type, or bus does not count as the node
// set. A nodeset on another device, or on a nested child, is not this value.
// A definition that cannot be parsed, and a guest with no such device, are
// not marked. The result never changes the device and never returns the node
// set.
func redirdevsWithInvalidACPINodeSet(domainXML string) []missingRedirdevACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevACPINodeSet
	var stack []string
	var kind, bus string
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
			case node.Name.Local == "redirdev" && parentName(stack) == "devices":
				kind, _ = attrValue(node.Attr, "type")
				bus, _ = attrValue(node.Attr, "bus")
			case node.Name.Local == "acpi" && parentName(stack) == "redirdev":
				value, ok := attrValue(node.Attr, "nodeset")
				if ok && !knownCPUSet(value) {
					out = append(out, missingRedirdevACPINodeSet{Label: redirdevLabel(kind, bus)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "redirdev" && parentName(stack) == "devices" {
				kind, bus = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// knownCPUSet reports whether value is a libvirt CPU set: a number, a range,
// an exclusion, or a comma-separated combination of those. Spaces around the
// whole value and around each comma are ignored. An empty value is not a CPU
// set.
func knownCPUSet(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	for _, part := range strings.Split(value, ",") {
		if !knownCPUSetPart(strings.TrimSpace(part)) {
			return false
		}
	}
	return true
}

func knownCPUSetPart(part string) bool {
	if part == "" {
		return false
	}
	body := part
	if strings.HasPrefix(body, "^") {
		body = body[1:]
		if body == "" {
			return false
		}
	}
	if strings.Contains(body, "-") {
		bounds := strings.Split(body, "-")
		if len(bounds) != 2 {
			return false
		}
		return decimalCPUNumber(bounds[0]) && decimalCPUNumber(bounds[1])
	}
	return decimalCPUNumber(body)
}

func decimalCPUNumber(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
