package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskBackendDomain is a data disk whose backenddomain element is
// present but whose name is empty. An omitted backenddomain element is not
// marked, and neither is an optical disk. The force-access switch is separate
// and does not fill this one. The notice only names the disk, never shows the
// domain name, and never changes the disk.
type missingDiskBackendDomain struct {
	Target string
	Source string
}

// disksWithoutBackendDomain lists data disks whose backenddomain element is
// present but whose name is empty. A disk that omits backenddomain, and an
// optical disk, are not marked. A dpofua attribute does not count as the
// backend domain. A backenddomain element on another device, on a nested
// child, or on a disk outside devices, is not this value. A definition that
// cannot be parsed, and a guest with no such disk, are not marked. The result
// never shows the domain name and never changes a disk.
func disksWithoutBackendDomain(domainXML string) []missingDiskBackendDomain {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskBackendDomain
	var stack []string
	var device, target, source string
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
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				invalid = false
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" && source == "" {
				for _, name := range []string{"file", "dev", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if len(stack) >= 3 && stack[len(stack)-1] == "backenddomain" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices" && dataDiskKind(device) {
				name, _ := attrValue(node.Attr, "name")
				if strings.TrimSpace(name) == "" {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskBackendDomain{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				device, target, source = "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}
