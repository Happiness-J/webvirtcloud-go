package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingRedirdevSourceMaster is a USB redirection device that has a source
// master attribute but leaves it empty or sets it to something other than a
// non-negative integer. An omitted master attribute is not marked. The source
// TLS notice is separate and does not fill this one. The notice only names
// the device and never changes it.
type missingRedirdevSourceMaster struct {
	Label string
}

// redirdevsWithInvalidSourceMaster lists USB redirection devices whose source
// master attribute is present but empty or not a non-negative integer. A
// device that omits the master attribute is not marked. A known TLS switch,
// log append, source channel, source service, host, path, protocol, source
// mode, boot order, alias, type, or bus does not count as the master index.
// A definition that cannot be parsed, and a guest with no such device, are
// not marked. The result never changes the device.
func redirdevsWithInvalidSourceMaster(domainXML string) []missingRedirdevSourceMaster {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceMaster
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
			case node.Name.Local == "source" && parentName(stack) == "redirdev":
				value, present := attrValue(node.Attr, "master")
				if present && !nonNegativeIntegerText(value) {
					out = append(out, missingRedirdevSourceMaster{Label: redirdevLabel(kind, bus)})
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

func nonNegativeIntegerText(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" {
		return false
	}
	for _, r := range text {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}
