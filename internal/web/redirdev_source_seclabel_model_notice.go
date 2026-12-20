package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingRedirdevSourceSecLabelModel is a USB redirection device that has a
// source seclabel model attribute but leaves it empty. An omitted model
// attribute is not marked. The source security-label skip switch is separate
// and does not fill this one. The notice only names the device, never shows
// the model, and never changes it.
type missingRedirdevSourceSecLabelModel struct {
	Label string
}

// redirdevsWithInvalidSourceSecLabelModel lists USB redirection devices whose
// source seclabel model attribute is present but empty. A device that omits
// the model attribute is not marked. A known source security-label skip,
// relabel, source append, reconnect timeout, reconnect switch, source slave,
// master, TLS switch, log append, source channel, source service, host, path,
// protocol, source mode, boot order, alias, type, or bus does not count as
// the source security-label model. A definition that cannot be parsed, and a
// guest with no such device, are not marked. The result never shows the model
// and never changes the device.
func redirdevsWithInvalidSourceSecLabelModel(domainXML string) []missingRedirdevSourceSecLabelModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceSecLabelModel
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
			case node.Name.Local == "seclabel" && parentName(stack) == "source" && grandparentName(stack) == "redirdev":
				value, present := attrValue(node.Attr, "model")
				if present && strings.TrimSpace(value) == "" {
					out = append(out, missingRedirdevSourceSecLabelModel{Label: redirdevLabel(kind, bus)})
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
