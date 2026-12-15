package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevLogAppend is a USB redirection device that has a log append
// attribute but leaves it empty or sets it to something other than on or
// off. An omitted append attribute is not marked. The log path notice is
// separate and does not fill this one. The notice only names the device and
// never changes it.
type missingRedirdevLogAppend struct {
	Label string
}

// redirdevsWithInvalidLogAppend lists USB redirection devices whose log
// append attribute is present but empty or not on or off. A device that
// omits the append attribute is not marked. A known log path, source
// channel, source service, host, path, protocol, source mode, boot order,
// alias, type, or bus does not count as the append switch. A definition
// that cannot be parsed, and a guest with no such device, are not marked.
// The result never changes the device.
func redirdevsWithInvalidLogAppend(domainXML string) []missingRedirdevLogAppend {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevLogAppend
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
			case node.Name.Local == "log" && parentName(stack) == "redirdev":
				value, present := attrValue(node.Attr, "append")
				if present && value != "on" && value != "off" {
					out = append(out, missingRedirdevLogAppend{Label: redirdevLabel(kind, bus)})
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
