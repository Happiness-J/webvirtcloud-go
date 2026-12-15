package web

import (
	"encoding/xml"
	"io"
	"path"
	"strings"
)

// missingRedirdevSourcePath is a USB redirection device that has a source
// path but does not set it to an absolute path. An omitted path attribute is
// not marked. The log notice is separate and does not fill this one. The
// notice only names the device, never shows the path, and never changes it.
type missingRedirdevSourcePath struct {
	Label string
}

// redirdevsWithInvalidSourcePath lists USB redirection devices whose source
// path attribute is present but empty or not an absolute path. A device that
// omits the path attribute is not marked. A known log, protocol, source mode,
// boot order, alias, type, or bus does not count as the source path. A
// definition that cannot be parsed, and a guest with no such device, are not
// marked. The result never shows the path and never changes the device.
func redirdevsWithInvalidSourcePath(domainXML string) []missingRedirdevSourcePath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourcePath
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
				value, present := attrValue(node.Attr, "path")
				if present && !absoluteRedirdevSourcePath(value) {
					out = append(out, missingRedirdevSourcePath{Label: redirdevLabel(kind, bus)})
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

func parentName(stack []string) string {
	if len(stack) < 2 {
		return ""
	}
	return stack[len(stack)-2]
}

func attrValue(attrs []xml.Attr, name string) (string, bool) {
	for _, attr := range attrs {
		if attr.Name.Local == name {
			return attr.Value, true
		}
	}
	return "", false
}

func redirdevLabel(kind, bus string) string {
	label := strings.TrimSpace(kind)
	if value := strings.TrimSpace(bus); value != "" {
		if label != "" {
			label += " · "
		}
		label += value
	}
	return label
}

func absoluteRedirdevSourcePath(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && path.IsAbs(value) && !strings.ContainsAny(value, "\r\n")
}
