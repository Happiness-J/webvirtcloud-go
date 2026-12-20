package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevSCSIInitiator is a SCSI host device whose iSCSI source
// fills an initiator iqn name with an empty value. The device then has no
// usable initiator. An omitted initiator element, and an omitted iqn name
// attribute, are not marked. A source that is not iSCSI is not marked. The
// notice only names the device type and never shows or changes the name.
type missingHostdevSCSIInitiator struct {
	Type string
}

// hostdevsWithBlankSCSIInitiator lists SCSI host devices that fill an iSCSI
// initiator iqn name without a value. A device that omits the initiator
// element, or omits name on iqn, is not marked. A known source name, source
// protocol, authentication secret, or device type does not count as the
// initiator. A name on a non-SCSI host device, on a source that is not
// iSCSI, or outside the initiator iqn, is not this value. A definition that
// cannot be parsed, and a guest with no SCSI host device, are not marked.
// The result never changes the device.
func hostdevsWithBlankSCSIInitiator(domainXML string) []missingHostdevSCSIInitiator {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIInitiator
	var stack []string
	var kind string
	iscsi := false
	marked := false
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
				iscsi = false
				marked = false
			}
			if node.Name.Local == "source" && len(stack) >= 3 && stack[len(stack)-2] == "hostdev" && stack[len(stack)-3] == "devices" && scsiHostdevType(kind) {
				protocol, ok := attrValue(node.Attr, "protocol")
				iscsi = ok && hostdevSCSISourceIsISCSI(protocol)
			}
			if node.Name.Local == "iqn" && iscsi && !marked && scsiInitiatorIQNParent(stack) {
				value, named := attrValue(node.Attr, "name")
				if named && strings.TrimSpace(value) == "" {
					out = append(out, missingHostdevSCSIInitiator{Type: strings.TrimSpace(kind)})
					marked = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
				iscsi = false
				marked = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

// scsiInitiatorIQNParent reports whether the current element is the iqn of
// an initiator under a SCSI host device source.
func scsiInitiatorIQNParent(stack []string) bool {
	return len(stack) >= 5 && stack[len(stack)-2] == "initiator" && stack[len(stack)-3] == "source" && stack[len(stack)-4] == "hostdev" && stack[len(stack)-5] == "devices"
}
