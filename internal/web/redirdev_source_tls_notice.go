package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceTLS is a USB redirection device that has a source TLS
// attribute but leaves it empty or sets it to something other than yes or
// no. An omitted TLS attribute is not marked. The log append notice is
// separate and does not fill this one. The notice only names the device and
// never changes it.
type missingRedirdevSourceTLS struct {
	Label string
}

// redirdevsWithInvalidSourceTLS lists USB redirection devices whose source
// TLS attribute is present but empty or not yes or no. A device that omits
// the TLS attribute is not marked. A known log append, source channel,
// source service, host, path, protocol, source mode, boot order, alias,
// type, or bus does not count as the TLS switch. A definition that cannot
// be parsed, and a guest with no such device, are not marked. The result
// never changes the device.
func redirdevsWithInvalidSourceTLS(domainXML string) []missingRedirdevSourceTLS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceTLS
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
				value, present := attrValue(node.Attr, "tls")
				if present && value != "yes" && value != "no" {
					out = append(out, missingRedirdevSourceTLS{Label: redirdevLabel(kind, bus)})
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
