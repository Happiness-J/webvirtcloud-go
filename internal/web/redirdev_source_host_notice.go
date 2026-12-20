package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceHost is a USB redirection device that has a source
// host but leaves it empty. An omitted host attribute is not marked. The
// source path notice is separate and does not fill this one. The notice only
// names the device, never shows the host, and never changes it.
type missingRedirdevSourceHost struct {
	Label string
}

// redirdevsWithInvalidSourceHost lists USB redirection devices whose source
// host attribute is present but empty. A device that omits the host attribute
// is not marked. A known source path, log, protocol, source mode, boot order,
// alias, type, or bus does not count as the source host. A definition that
// cannot be parsed, and a guest with no such device, are not marked. The
// result never shows the host and never changes the device.
func redirdevsWithInvalidSourceHost(domainXML string) []missingRedirdevSourceHost {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceHost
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
				value, present := attrValue(node.Attr, "host")
				if present && strings.TrimSpace(value) == "" {
					out = append(out, missingRedirdevSourceHost{Label: redirdevLabel(kind, bus)})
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
