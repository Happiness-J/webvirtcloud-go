package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevSCSIProtocol is a SCSI host device whose source protocol is
// present but empty or not adapter or iscsi. The device then has no usable
// source protocol. An omitted protocol attribute is not marked, and a
// non-SCSI host device is not marked. The notice only names the device type
// and never shows or changes the protocol.
type missingHostdevSCSIProtocol struct {
	Type string
}

// hostdevsWithInvalidSCSIProtocol lists SCSI host devices that fill source
// protocol without adapter or iscsi. A device that omits protocol is not
// marked. A known raw IO policy, generic IO policy, or device type does not
// count as the source protocol. A protocol attribute on a non-SCSI host
// device, on another device, or outside the SCSI source, is not this value.
// A definition that cannot be parsed, and a guest with no SCSI host device,
// are not marked. The result never changes the device.
func hostdevsWithInvalidSCSIProtocol(domainXML string) []missingHostdevSCSIProtocol {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIProtocol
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
			if node.Name.Local == "source" && len(stack) >= 3 && stack[len(stack)-2] == "hostdev" && stack[len(stack)-3] == "devices" && scsiHostdevType(kind) {
				value, ok := attrValue(node.Attr, "protocol")
				if ok && !hostdevSCSIProtocolText(value) {
					out = append(out, missingHostdevSCSIProtocol{Type: strings.TrimSpace(kind)})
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

// hostdevSCSIProtocolText reports whether value is adapter or iscsi after
// trimming surrounding spaces. Case does not matter. An empty value is not a
// source protocol.
func hostdevSCSIProtocolText(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "adapter", "iscsi":
		return true
	default:
		return false
	}
}
