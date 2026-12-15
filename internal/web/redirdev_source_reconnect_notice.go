package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceReconnect is a USB redirection device that has a
// source reconnect element but leaves enabled empty or sets it to something
// other than yes or no. An omitted reconnect element is not marked. The
// source slave notice is separate and does not fill this one. The notice
// only names the device and never changes it.
type missingRedirdevSourceReconnect struct {
	Label string
}

// redirdevsWithInvalidSourceReconnect lists USB redirection devices whose
// source reconnect element is present but whose enabled attribute is empty
// or not yes or no. A device that omits the reconnect element is not marked.
// A known source slave, master, TLS switch, log append, source channel,
// source service, host, path, protocol, source mode, boot order, alias,
// type, or bus does not count as the reconnect switch. A definition that
// cannot be parsed, and a guest with no such device, are not marked. The
// result never changes the device.
func redirdevsWithInvalidSourceReconnect(domainXML string) []missingRedirdevSourceReconnect {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceReconnect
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
				value, present := attrValue(node.Attr, "enabled")
				if !present || (value != "yes" && value != "no") {
					out = append(out, missingRedirdevSourceReconnect{Label: redirdevLabel(kind, bus)})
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

func grandparentName(stack []string) string {
	if len(stack) < 3 {
		return ""
	}
	return stack[len(stack)-3]
}
