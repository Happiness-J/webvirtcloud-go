package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// missingHostdevMdevUUID is an mdev host device whose source address uuid is
// present but empty or is not a 32-digit hexadecimal UUID or a hyphenated
// UUID. The device then has no usable mediated identifier. An omitted uuid
// attribute is not marked, and a host device that is not mdev is not marked.
// The notice only names the device type and never shows or changes the
// identifier.
type missingHostdevMdevUUID struct {
	Type string
}

var hostdevMdevUUID = regexp.MustCompile(`(?i)^(?:[0-9a-f]{32}|[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// hostdevsWithInvalidMdevUUID lists mdev host devices that fill source
// address uuid without a 32-digit hexadecimal UUID or a hyphenated UUID. A
// device that omits uuid is not marked. A known device type, mediated model,
// or memory-device UUID does not count as this mediated identifier. A uuid
// attribute on a host device that is not mdev, or outside its source
// address, is not this value. A definition that cannot be parsed, and a
// guest with no mdev host device, are not marked. The result never changes
// the device and never returns the identifier.
func hostdevsWithInvalidMdevUUID(domainXML string) []missingHostdevMdevUUID {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingHostdevMdevUUID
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
			if node.Name.Local == "address" && mdevSourceAddressParent(stack) && mdevHostdevType(kind) {
				value, ok := attrValue(node.Attr, "uuid")
				if ok && !hostdevMdevUUID.MatchString(strings.TrimSpace(value)) {
					out = append(out, missingHostdevMdevUUID{Type: strings.TrimSpace(kind)})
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

// mdevSourceAddressParent reports whether the current element is the source
// address of a host device. An address on the host device itself, or a uuid
// on a memory device, is not this mediated identifier.
func mdevSourceAddressParent(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "hostdev"
}
