package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevSCSIHostProtocol is a scsi_host device whose source
// protocol is present but empty or is not vhost. The device then has no
// usable host protocol. An omitted protocol attribute is not marked, and a
// host device that is not scsi_host is not marked. The notice only names
// the device type and never shows or changes the protocol.
type missingHostdevSCSIHostProtocol struct {
	Type string
}

// hostdevsWithInvalidSCSIHostProtocol lists scsi_host devices that fill
// source protocol without vhost. A device that omits protocol is not
// marked. A known device type, source WWPN, or SCSI source protocol does
// not count as this host protocol. A protocol attribute on a host device
// that is not scsi_host, or outside its source, is not this value. A
// definition that cannot be parsed, and a guest with no scsi_host device,
// are not marked. The result never changes the device.
func hostdevsWithInvalidSCSIHostProtocol(domainXML string) []missingHostdevSCSIHostProtocol {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIHostProtocol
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
				value, ok := attrValue(node.Attr, "protocol")
				if ok && !scsiHostProtocol(value) {
					out = append(out, missingHostdevSCSIHostProtocol{Type: strings.TrimSpace(kind)})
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

// scsiHostProtocol reports whether value is vhost after trimming surrounding
// spaces. Case does not matter. A SCSI adapter or iSCSI protocol is not this
// host protocol.
func scsiHostProtocol(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "vhost")
}
