package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceChannel is a USB redirection device that has a source
// channel but leaves it empty. An omitted channel attribute is not marked.
// The source service notice is separate and does not fill this one. The
// notice only names the device, never shows the channel, and never changes it.
type missingRedirdevSourceChannel struct {
	Label string
}

// redirdevsWithInvalidSourceChannel lists USB redirection devices whose
// source channel attribute is present but empty. A device that omits the
// channel attribute is not marked. A known source service, host, path, log,
// protocol, source mode, boot order, alias, type, or bus does not count as
// the source channel. A definition that cannot be parsed, and a guest with
// no such device, are not marked. The result never shows the channel and
// never changes the device.
func redirdevsWithInvalidSourceChannel(domainXML string) []missingRedirdevSourceChannel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceChannel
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
				value, present := attrValue(node.Attr, "channel")
				if present && strings.TrimSpace(value) == "" {
					out = append(out, missingRedirdevSourceChannel{Label: redirdevLabel(kind, bus)})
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
