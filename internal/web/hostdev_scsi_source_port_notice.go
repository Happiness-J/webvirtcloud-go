package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// missingHostdevSCSISourcePort is a SCSI host device whose iSCSI source
// fills a host port with an empty value or a value outside 0 to 65535. The
// device then has no usable source port. An omitted port attribute is not
// marked. A source that is not iSCSI is not marked. The notice only names
// the device type and never changes the port.
type missingHostdevSCSISourcePort struct {
	Type string
}

// hostdevsWithInvalidSCSISourcePort lists SCSI host devices that fill an
// iSCSI source host port without a value from 0 to 65535. A device that
// omits port is not marked. A known source host, source name, source
// protocol, or device type does not count as the source port. A port on a
// non-SCSI host device, on a source that is not iSCSI, or outside the SCSI
// source, is not this value. A definition that cannot be parsed, and a
// guest with no SCSI host device, are not marked. The result never changes
// the device.
func hostdevsWithInvalidSCSISourcePort(domainXML string) []missingHostdevSCSISourcePort {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSISourcePort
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
			if node.Name.Local == "host" && iscsi && !marked && len(stack) >= 4 && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices" {
				value, present := attrValue(node.Attr, "port")
				if present && !hostdevSCSISourcePortText(value) {
					out = append(out, missingHostdevSCSISourcePort{Type: strings.TrimSpace(kind)})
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

// hostdevSCSISourcePortText reports whether value is a whole number from 0
// to 65535 after trimming surrounding space. An empty value, a sign, a
// leading zero, and a value above the port range are not a source port.
func hostdevSCSISourcePortText(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	if value != "0" && (value[0] < '1' || value[0] > '9') {
		return false
	}
	for _, digit := range value[1:] {
		if digit < '0' || digit > '9' {
			return false
		}
	}
	port, err := strconv.ParseUint(value, 10, 16)
	return err == nil && port <= 65535
}
