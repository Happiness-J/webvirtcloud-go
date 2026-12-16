package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
)

// missingHostdevSCSIAuthUsername is a SCSI host device whose iSCSI source
// fills an auth username with an empty value or a value outside letters,
// digits, underscore, plus, and hyphen. The device then has no usable auth
// username. An omitted username attribute is not marked. A source that is
// not iSCSI is not marked. The notice only names the device type, never
// displays the username, and never changes the device.
type missingHostdevSCSIAuthUsername struct {
	Type string
}

// hostdevsWithInvalidSCSIAuthUsername lists SCSI host devices that fill an
// iSCSI source auth username without letters, digits, underscore, plus, or
// hyphen. A device that omits username is not marked. A known source port,
// source host, source name, source protocol, or device type does not count
// as the auth username. A username on a non-SCSI host device, on a source
// that is not iSCSI, or outside the SCSI source auth, is not this value. A
// definition that cannot be parsed, and a guest with no SCSI host device,
// are not marked. The result never displays the username or changes the
// device.
func hostdevsWithInvalidSCSIAuthUsername(domainXML string) []missingHostdevSCSIAuthUsername {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIAuthUsername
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
			if node.Name.Local == "auth" && iscsi && !marked && len(stack) >= 4 && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices" {
				value, present := attrValue(node.Attr, "username")
				if present && !hostdevSCSIAuthUsernameText(value) {
					out = append(out, missingHostdevSCSIAuthUsername{Type: strings.TrimSpace(kind)})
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

// hostdevSCSIAuthUsernameText reports whether value, after trimming
// surrounding space, contains only letters, digits, underscore, plus, and
// hyphen. An empty value is not an auth username.
func hostdevSCSIAuthUsernameText(value string) bool {
	value = strings.TrimSpace(value)
	if value == "" {
		return false
	}
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '+' || r == '-' {
			continue
		}
		return false
	}
	return true
}
