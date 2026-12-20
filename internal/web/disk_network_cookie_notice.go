package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode/utf8"
)

// missingDiskNetworkCookie is an http or https network data disk whose source
// cookie name is present but empty or not a cookie name. An omitted cookie
// element is not marked, and neither is another protocol, an optical disk, or
// a disk that is not a network source. The network query is separate and does
// not fill this one. The notice only names the disk, never shows the cookie
// name or content, and never changes the disk.
type missingDiskNetworkCookie struct {
	Target string
	Source string
}

// disksWithoutNetworkCookie lists http or https network data disks that have
// a source cookie whose name is empty or not a cookie name. A disk without
// the cookie element, another protocol, an optical disk, and a disk that is
// not a network source are not marked. The network query does not count as
// the cookie name. A cookie on another device, on a nested child, or on a
// disk outside devices, is not this name. A definition that cannot be parsed,
// and a guest with no such disk, are not marked. The result never shows the
// cookie name or content and never changes a disk.
func disksWithoutNetworkCookie(domainXML string) []missingDiskNetworkCookie {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskNetworkCookie
	var stack []string
	var diskType, device, target, source, protocol string
	var invalid bool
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
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				diskType, _ = attrValue(node.Attr, "type")
				device, _ = attrValue(node.Attr, "device")
				target, source, protocol = "", "", ""
				invalid = false
			}
			if networkCookieSource(stack) {
				if protocol == "" {
					if value, ok := attrValue(node.Attr, "protocol"); ok {
						protocol = value
					}
				}
				if source == "" {
					if value, ok := attrValue(node.Attr, "name"); ok && strings.TrimSpace(value) != "" {
						source = value
					}
				}
			}
			if networkCookie(stack) && dataDiskKind(device) && networkDiskKind(diskType) && httpDiskProtocol(protocol) {
				value, ok := attrValue(node.Attr, "name")
				if !ok || !cookieNameText(value) {
					invalid = true
				}
			}
			if networkCookieTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskNetworkCookie{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source, protocol = "", "", "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func networkCookieSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func networkCookie(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "cookie" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func networkCookieTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func cookieNameText(value string) bool {
	if strings.TrimSpace(value) == "" {
		return false
	}
	for _, r := range value {
		if !cookieNameRune(r) {
			return false
		}
	}
	return utf8.ValidString(value)
}

func cookieNameRune(r rune) bool {
	switch {
	case r >= '0' && r <= '9':
		return true
	case r >= 'A' && r <= 'Z':
		return true
	case r >= 'a' && r <= 'z':
		return true
	default:
		switch r {
		case '!', '#', '$', '%', '&', '\'', '*', '+', '-', '.', '^', '_', '`', '|', '~':
			return true
		default:
			return false
		}
	}
}
