package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// missingRedirdevSourceService is a USB redirection device that has a source
// service but leaves it empty or outside the port range. An omitted service
// attribute is not marked. The source host notice is separate and does not
// fill this one. The notice only names the device and never changes it.
type missingRedirdevSourceService struct {
	Label string
}

// redirdevsWithInvalidSourceService lists USB redirection devices whose
// source service attribute is present but empty or not a port from 1 to
// 65535. A device that omits the service attribute is not marked. A known
// source host, path, log, protocol, source mode, boot order, alias, type, or
// bus does not count as the source service. A definition that cannot be
// parsed, and a guest with no such device, are not marked. The result never
// changes the device.
func redirdevsWithInvalidSourceService(domainXML string) []missingRedirdevSourceService {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingRedirdevSourceService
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
				value, present := attrValue(node.Attr, "service")
				if present && !validSourceService(value) {
					out = append(out, missingRedirdevSourceService{Label: redirdevLabel(kind, bus)})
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

func validSourceService(value string) bool {
	if value == "" || value[0] < '1' || value[0] > '9' {
		return false
	}
	for _, digit := range value[1:] {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	port, err := strconv.Atoi(value)
	return err == nil && port <= 65535
}
