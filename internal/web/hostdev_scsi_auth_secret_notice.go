package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

var hostdevSCSIAuthSecretUUID = regexp.MustCompile(`(?i)^(?:[0-9a-f]{32}|[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// missingHostdevSCSIAuthSecret is a SCSI host device whose iSCSI source
// fills an auth secret without type ceph or iscsi, or without a usable uuid
// or usage. The device then has no usable auth secret. An omitted secret
// element is not marked. A source that is not iSCSI is not marked. The
// notice only names the device type, never displays the secret, and never
// changes the device.
type missingHostdevSCSIAuthSecret struct {
	Type string
}

// hostdevsWithInvalidSCSIAuthSecret lists SCSI host devices that fill an
// iSCSI source auth secret without type ceph or iscsi, or without a usable
// uuid or usage. A device that omits secret is not marked. A known auth
// username, source port, source host, source name, source protocol, or
// device type does not count as the auth secret. A secret on a non-SCSI
// host device, on a source that is not iSCSI, or outside the SCSI source
// auth, is not this value. A definition that cannot be parsed, and a guest
// with no SCSI host device, are not marked. The result never displays the
// secret or changes the device.
func hostdevsWithInvalidSCSIAuthSecret(domainXML string) []missingHostdevSCSIAuthSecret {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIAuthSecret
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
			if node.Name.Local == "secret" && iscsi && !marked && len(stack) >= 5 && stack[len(stack)-2] == "auth" && stack[len(stack)-3] == "source" && stack[len(stack)-4] == "hostdev" && stack[len(stack)-5] == "devices" {
				if !hostdevSCSIAuthSecretUsable(node.Attr) {
					out = append(out, missingHostdevSCSIAuthSecret{Type: strings.TrimSpace(kind)})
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

// hostdevSCSIAuthSecretUsable reports whether a secret names type ceph or
// iscsi and also names a usable uuid or usage. An empty type, another type,
// and a secret with neither a usable uuid nor a usable usage are not an
// auth secret.
func hostdevSCSIAuthSecretUsable(attrs []xml.Attr) bool {
	kind, _ := attrValue(attrs, "type")
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind != "ceph" && kind != "iscsi" {
		return false
	}
	uuid, hasUUID := attrValue(attrs, "uuid")
	usage, hasUsage := attrValue(attrs, "usage")
	return (hasUUID && hostdevSCSIAuthSecretUUID.MatchString(strings.TrimSpace(uuid))) || (hasUsage && strings.TrimSpace(usage) != "")
}
