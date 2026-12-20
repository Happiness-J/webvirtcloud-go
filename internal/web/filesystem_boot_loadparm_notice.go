package web

import (
	"encoding/xml"
	"io"
	"regexp"
	"strings"
)

// filesystemLoadparmPattern matches a libvirt boot loadparm: one to eight
// letters, digits, dots, or spaces.
var filesystemLoadparmPattern = regexp.MustCompile(`^[a-zA-Z0-9. ]{1,8}$`)

// missingFilesystemBootLoadparm is a filesystem that has a boot loadparm but
// leaves it empty or outside the allowed pattern. An omitted loadparm
// attribute is not marked. The boot order is separate and does not fill this
// one. The notice only names the filesystem, never shows the parameter, and
// never changes it.
type missingFilesystemBootLoadparm struct {
	Label string
}

// filesystemsWithInvalidBootLoadparm lists filesystems whose boot loadparm is
// present but empty or not one to eight letters, digits, dots, or spaces. A
// filesystem that omits loadparm is not marked. A known boot order or target
// does not count as the loadparm. A boot element on another device is not
// this value. A definition that cannot be parsed, and a guest with no
// filesystem, are not marked. The result never shows the parameter and never
// changes the filesystem.
func filesystemsWithInvalidBootLoadparm(domainXML string) []missingFilesystemBootLoadparm {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingFilesystemBootLoadparm
	var stack []string
	var target string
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
			case node.Name.Local == "filesystem" && parentName(stack) == "devices":
				target = ""
			case node.Name.Local == "target" && parentName(stack) == "filesystem":
				target, _ = attrValue(node.Attr, "dir")
			case node.Name.Local == "boot" && parentName(stack) == "filesystem" && grandparentName(stack) == "devices":
				value, ok := attrValue(node.Attr, "loadparm")
				if ok && !validFilesystemLoadparm(value) {
					out = append(out, missingFilesystemBootLoadparm{Label: strings.TrimSpace(target)})
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "filesystem" && parentName(stack) == "devices" {
				target = ""
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func validFilesystemLoadparm(value string) bool {
	return value != "" && value == strings.TrimSpace(value) && filesystemLoadparmPattern.MatchString(value)
}
