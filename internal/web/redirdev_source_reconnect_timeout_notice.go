package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceReconnectTimeout is a USB redirection device that has
// a source reconnect timeout attribute but leaves it empty or sets it to
// something other than a non-negative integer. An omitted timeout attribute
// is not marked. The source reconnect switch is separate and does not fill
// this one. The notice only names the device and never changes it.
type missingRedirdevSourceReconnectTimeout struct {
	Label string
}

// redirdevsWithInvalidSourceReconnectTimeout lists USB redirection devices
// whose source reconnect timeout attribute is present but empty or not a
// non-negative integer. A device that omits the timeout attribute is not
// marked. A known reconnect switch, source slave, master, TLS switch, log
// append, source channel, source service, host, path, protocol, source mode,
// boot order, alias, type, or bus does not count as the reconnect timeout.
// A definition that cannot be parsed, and a guest with no such device, are
// not marked. The result never changes the device.
func redirdevsWithInvalidSourceReconnectTimeout(domainXML string) []missingRedirdevSourceReconnectTimeout {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceReconnectTimeout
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
			case node.Name.Local == "reconnect" && parentName(stack) == "source" && grandparentName(stack) == "redirdev":
				value, present := attrValue(node.Attr, "timeout")
				if present && !nonNegativeIntegerText(value) {
					out = append(out, missingRedirdevSourceReconnectTimeout{Label: redirdevLabel(kind, bus)})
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
