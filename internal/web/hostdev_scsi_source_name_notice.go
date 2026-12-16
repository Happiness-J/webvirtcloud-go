package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingHostdevSCSISourceName is a SCSI host device whose iSCSI source
// fills name with an empty value. The device then has no usable source
// name. An omitted name attribute is not marked, and a source that is not
// iSCSI is not marked. The notice only names the device type and never
// shows or changes the name.
type missingHostdevSCSISourceName struct {
	Type string
}

// hostdevsWithBlankSCSISourceName lists SCSI host devices that fill an
// iSCSI source name without a value. A device that omits name is not
// marked. A known source protocol, raw IO policy, or device type does not
// count as the source name. A name attribute on a non-SCSI host device, on
// a source that is not iSCSI, or outside the SCSI source, is not this
// value. A definition that cannot be parsed, and a guest with no SCSI host
// device, are not marked. The result never changes the device.
func hostdevsWithBlankSCSISourceName(domainXML string) []missingHostdevSCSISourceName {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSISourceName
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
				protocol, ok := attrValue(node.Attr, "protocol")
				if ok && hostdevSCSISourceIsISCSI(protocol) {
					value, named := attrValue(node.Attr, "name")
					if named && strings.TrimSpace(value) == "" {
						out = append(out, missingHostdevSCSISourceName{Type: strings.TrimSpace(kind)})
					}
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

// hostdevSCSISourceIsISCSI reports whether value is iscsi after trimming
// surrounding spaces. Case does not matter. Adapter and any other protocol
// are not an iSCSI source.
func hostdevSCSISourceIsISCSI(value string) bool {
	return strings.EqualFold(strings.TrimSpace(value), "iscsi")
}
