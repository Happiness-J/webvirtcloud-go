package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// diskAliasPattern matches a libvirt device alias name: letters, digits,
// underscores, hyphens, or dots.
var diskAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingDiskAlias is a data disk that has an alias element but leaves its
// name empty or outside the allowed pattern. An omitted alias element is not
// marked. Optical disks are skipped. The disk target is separate and does
// not fill this one. The notice only names the disk, never shows the alias,
// and never changes the disk.
type missingDiskAlias struct {
	Target string
	Source string
}

// disksWithoutAlias lists data disks whose alias is present but whose name
// is empty or not made of letters, digits, underscores, hyphens, or dots. A
// disk that omits alias is not marked. Optical disks are skipped. A known
// target or source does not count as the alias. An alias on another device
// is not this value. A definition that cannot be parsed, and a guest with no
// such disk, are not marked. The result never shows the alias and never
// changes the disk.
func disksWithoutAlias(domainXML string) []missingDiskAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskAlias
	var stack []string
	var device, target, source string
	var saw, invalid bool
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
			switch {
			case node.Name.Local == "disk" && parentName(stack) == "devices":
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				saw, invalid = false, false
			case node.Name.Local == "source" && parentName(stack) == "disk":
				source = diskSourceLabel(node.Attr)
			case node.Name.Local == "target" && parentName(stack) == "disk":
				target, _ = attrValue(node.Attr, "dev")
			case node.Name.Local == "alias" && parentName(stack) == "disk" && grandparentName(stack) == "devices":
				saw = true
				value, ok := attrValue(node.Attr, "name")
				if !ok || !validDiskAlias(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if device == "disk" && saw && invalid {
					out = append(out, missingDiskAlias{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				device, target, source = "", "", ""
				saw, invalid = false, false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func validDiskAlias(value string) bool {
	return diskAliasPattern.MatchString(value)
}
