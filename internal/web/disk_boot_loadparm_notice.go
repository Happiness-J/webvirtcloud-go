package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// diskLoadparmPattern matches a libvirt boot loadparm: one to eight letters,
// digits, dots, or spaces.
var diskLoadparmPattern = regexp.MustCompile(`^[a-zA-Z0-9. ]{1,8}$`)

// missingDiskBootLoadparm is a data disk that has a boot loadparm but leaves
// it empty or outside the allowed pattern. An omitted loadparm attribute is
// not marked. Optical disks are skipped. The boot order is separate and does
// not fill this one. The notice only names the disk, never shows the
// parameter, and never changes the disk.
type missingDiskBootLoadparm struct {
	Target string
	Source string
}

// disksWithInvalidBootLoadparm lists data disks whose boot loadparm is
// present but empty or not one to eight letters, digits, dots, or spaces. A
// disk that omits loadparm is not marked. Optical disks are skipped. A known
// boot order, target, or source does not count as the loadparm. A boot
// element on another device is not this value. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the parameter and never changes the disk.
func disksWithInvalidBootLoadparm(domainXML string) []missingDiskBootLoadparm {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskBootLoadparm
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
			switch {
			case node.Name.Local == "disk" && parentName(stack) == "devices":
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				invalid = false
			case node.Name.Local == "source" && parentName(stack) == "disk":
				source = diskSourceLabel(node.Attr)
			case node.Name.Local == "target" && parentName(stack) == "disk":
				target, _ = attrValue(node.Attr, "dev")
			case node.Name.Local == "boot" && parentName(stack) == "disk" && grandparentName(stack) == "devices":
				value, ok := attrValue(node.Attr, "loadparm")
				if ok && !validDiskLoadparm(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if device == "disk" && invalid {
					out = append(out, missingDiskBootLoadparm{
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

func diskSourceLabel(attrs []xml.Attr) string {
	for _, name := range []string{"file", "dev", "name"} {
		value, ok := attrValue(attrs, name)
		if ok && strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func validDiskLoadparm(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && diskLoadparmPattern.MatchString(value)
}
