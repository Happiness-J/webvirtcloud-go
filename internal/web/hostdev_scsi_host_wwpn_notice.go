package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// missingHostdevSCSIHostWWPN is a scsi_host device whose source WWPN is
// present but empty or is not naa plus 16 hexadecimal digits. The device
// then has no usable host port name. An omitted wwpn attribute is not
// marked, and a host device that is not scsi_host is not marked. The notice
// only names the device type and never shows or changes the WWPN.
type missingHostdevSCSIHostWWPN struct {
	Type string
}

var hostdevSCSIHostWWPN = regexp.MustCompile(`(?i)^naa\.[0-9a-f]{16}$`)

// hostdevsWithInvalidSCSIHostWWPN lists scsi_host devices that fill source
// wwpn without naa plus 16 hexadecimal digits. A device that omits wwpn is
// not marked. A known device type, source protocol, or adapter WWPN does
// not count as this host port name. A wwpn attribute on a host device that
// is not scsi_host, or outside its source, is not this value. A definition
// that cannot be parsed, and a guest with no scsi_host device, are not
// marked. The result never changes the device.
func hostdevsWithInvalidSCSIHostWWPN(domainXML string) []missingHostdevSCSIHostWWPN {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIHostWWPN
	var stack []string
	var kind string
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
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind, _ = attrValue(node.Attr, "type")
			}
			if node.Name.Local == "source" && scsiSourceParent(stack) && scsiHostAdapterType(kind) {
				value, ok := attrValue(node.Attr, "wwpn")
				if ok && !hostdevSCSIHostWWPN.MatchString(strings.TrimSpace(value)) {
					out = append(out, missingHostdevSCSIHostWWPN{Type: strings.TrimSpace(kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// scsiHostAdapterType reports whether value is the scsi_host device type
// after trimming surrounding spaces. Case does not matter. A SCSI device is
// not this host adapter.
func scsiHostAdapterType(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "scsi_host")
}
