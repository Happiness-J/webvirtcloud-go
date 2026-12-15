package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceSecLabelLabel is a USB redirection device that has a
// source seclabel label element but leaves it empty. An omitted label element
// is not marked. The source security-label model is separate and does not
// fill this one. The notice only names the device, never shows the label
// text, and never changes it.
type missingRedirdevSourceSecLabelLabel struct {
	Label string
}

// redirdevsWithInvalidSourceSecLabelLabel lists USB redirection devices whose
// source seclabel label element is present but empty. A device that omits
// the label element is not marked. A known source security-label model, skip,
// relabel, source append, reconnect timeout, reconnect switch, source slave,
// master, TLS switch, log append, source channel, source service, host, path,
// protocol, source mode, boot order, alias, type, or bus does not count as
// the source security label. A definition that cannot be parsed, and a guest
// with no such device, are not marked. The result never shows the label text
// and never changes the device.
func redirdevsWithInvalidSourceSecLabelLabel(domainXML string) []missingRedirdevSourceSecLabelLabel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceSecLabelLabel
	var stack []string
	var kind, bus string
	var labelOpen bool
	var labelText strings.Builder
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
			case node.Name.Local == "label" && sourceSecLabelChild(stack):
				labelOpen = true
				labelText.Reset()
			}
		case xml.CharData:
			if labelOpen {
				labelText.Write(node)
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if labelOpen && node.Name.Local == "label" && sourceSecLabelChild(stack) {
				if strings.TrimSpace(labelText.String()) == "" {
					out = append(out, missingRedirdevSourceSecLabelLabel{Label: redirdevLabel(kind, bus)})
				}
				labelOpen = false
				labelText.Reset()
			}
			if node.Name.Local == "redirdev" && parentName(stack) == "devices" {
				kind, bus = "", ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func sourceSecLabelChild(stack []string) bool {
	// stack ends with the current element: label, seclabel, source, redirdev.
	return len(stack) >= 4 && stack[len(stack)-2] == "seclabel" && stack[len(stack)-3] == "source" && stack[len(stack)-4] == "redirdev"
}
