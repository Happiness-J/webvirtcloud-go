package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskFileDescriptorGroup is a file-backed data disk whose source
// fdgroup is present but empty. An omitted fdgroup is not marked, and neither
// is an optical disk or a disk whose source is not a file. The storage slice
// is separate and does not fill this one. The notice only names the disk,
// never shows the group name, and never changes the disk.
type missingDiskFileDescriptorGroup struct {
	Target string
	Source string
}

// disksWithoutFileDescriptorGroup lists file-backed data disks that have a
// source fdgroup whose value is empty. A disk without the attribute, an
// optical disk, and a disk whose source is not a file are not marked. The
// storage slice does not count as the group. A group on another device, on a
// nested child, or on a disk outside devices, is not this value. A definition
// that cannot be parsed, and a guest with no such disk, are not marked. The
// result never shows the group name and never changes a disk.
func disksWithoutFileDescriptorGroup(domainXML string) []missingDiskFileDescriptorGroup {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskFileDescriptorGroup
	var stack []string
	var diskType, device, target, source string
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
				target, source = "", ""
				invalid = false
			}
			if fileDescriptorGroupSource(stack) {
				if value, ok := attrValue(node.Attr, "file"); ok && source == "" && strings.TrimSpace(value) != "" {
					source = value
				}
				if fileDiskKind(diskType) && dataDiskKind(device) {
					if value, ok := attrValue(node.Attr, "fdgroup"); ok && !nonEmptyName(value) {
						invalid = true
					}
				}
			}
			if fileDescriptorGroupTarget(stack) {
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
					out = append(out, missingDiskFileDescriptorGroup{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source = "", "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func fileDescriptorGroupSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func fileDescriptorGroupTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func fileDiskKind(diskType string) bool {
	return strings.EqualFold(strings.TrimSpace(diskType), "file")
}

// nonEmptyName reports whether a file descriptor group name has text after
// surrounding spaces are ignored. The name itself is never returned.
func nonEmptyName(value string) bool {
	return strings.TrimSpace(value) != ""
}
