package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// missingHostdevSCSIAdapter is a SCSI host device whose adapter is not a
// usable scsi_host or fc_host adapter. The device then has no usable
// adapter. An omitted adapter element is not marked. The notice only names
// the device type and never shows or changes the adapter name or WWPN.
type missingHostdevSCSIAdapter struct {
	Type string
}

var hostdevSCSIAdapterWWPN = regexp.MustCompile(`(?i)^naa\.[0-9a-f]{16}$`)

// hostdevsWithInvalidSCSIAdapter lists SCSI host devices whose adapter type
// is not scsi_host or fc_host, whose scsi_host adapter has neither a name
// nor a parent address, or whose fc_host WWPN is empty or is not naa plus
// 16 hexadecimal digits. A device that omits adapter is not marked. A known
// source protocol, source name, or device type does not count as the
// adapter. An adapter on a non-SCSI host device, or outside the host
// device, is not this value. A definition that cannot be parsed, and a
// guest with no SCSI host device, are not marked. The result never changes
// the device.
func hostdevsWithInvalidSCSIAdapter(domainXML string) []missingHostdevSCSIAdapter {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevSCSIAdapter
	var stack []string
	var kind string
	inSource := false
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
			if node.Name.Local == "source" && scsiSourceParent(stack) && scsiHostdevType(kind) {
				inSource = true
			}
			if node.Name.Local == "adapter" && inSource && scsiAdapterParent(stack) {
				if !hostdevSCSIAdapterUsable(node.Attr) {
					out = append(out, missingHostdevSCSIAdapter{Type: strings.TrimSpace(kind)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "source" && scsiSourceParent(stack) {
				inSource = false
			}
			if node.Name.Local == "hostdev" && parentName(stack) == "devices" {
				kind = ""
				inSource = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func scsiSourceParent(stack []string) bool {
	if len(stack) < 3 || stack[len(stack)-1] != "source" {
		return false
	}
	return stack[len(stack)-2] == "hostdev" && stack[len(stack)-3] == "devices"
}

func scsiAdapterParent(stack []string) bool {
	if len(stack) < 4 || stack[len(stack)-1] != "adapter" {
		return false
	}
	return stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev" && stack[len(stack)-4] == "devices"
}

// hostdevSCSIAdapterUsable reports whether the adapter is a scsi_host with
// a name or parent address, or an fc_host whose WWPN is naa plus 16
// hexadecimal digits. Case does not matter. An empty type, any other type,
// a scsi_host with neither identifier, and any other WWPN are not usable.
func hostdevSCSIAdapterUsable(attrs []xml.Attr) bool {
	kind, _ := attrValue(attrs, "type")
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "scsi_host":
		name, _ := attrValue(attrs, "name")
		parent, _ := attrValue(attrs, "parentaddr")
		return strings.TrimSpace(name) != "" || strings.TrimSpace(parent) != ""
	case "fc_host":
		wwpn, ok := attrValue(attrs, "wwpn")
		return ok && hostdevSCSIAdapterWWPN.MatchString(strings.TrimSpace(wwpn))
	default:
		return false
	}
}
