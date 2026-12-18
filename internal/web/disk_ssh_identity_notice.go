package web

import (
	"encoding/xml"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// missingDiskSSHIdentity is an ssh network data disk whose source identity is
// present but not a usable SSH identity. The username must be a name, and
// exactly one of keyfile or agentsock must be an absolute path. An omitted
// identity element is not marked, and neither is another protocol, an optical
// disk, or a disk that is not a network source. Disk authentication is
// separate and does not fill this one. The notice only names the disk, never
// shows the username or either path, and never changes the disk.
type missingDiskSSHIdentity struct {
	Target string
	Source string
}

// disksWithoutSSHIdentity lists ssh network data disks that have a source
// identity whose username is empty or not a name, or whose keyfile and
// agentsock are both missing, both filled, or not absolute paths. A disk
// without the identity element, another protocol, an optical disk, and a
// disk that is not a network source are not marked. Disk authentication does
// not count as the SSH identity. An identity on another device, on a nested
// child, or on a disk outside devices, is not this identity. A definition
// that cannot be parsed, and a guest with no such disk, are not marked. The
// result never shows the username or either path and never changes a disk.
func disksWithoutSSHIdentity(domainXML string) []missingDiskSSHIdentity {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskSSHIdentity
	var stack []string
	var diskType, device, target, source, protocol string
	var sawIdentity, invalid bool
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
				sawIdentity, invalid = false, false
			}
			if sshIdentitySource(stack) {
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
			if sshIdentity(stack) && dataDiskKind(device) && networkDiskKind(diskType) && sshDiskProtocol(protocol) {
				sawIdentity = true
				if !sshIdentityUsable(node.Attr) {
					invalid = true
				}
			}
			if sshIdentityTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if sawIdentity && invalid {
					out = append(out, missingDiskSSHIdentity{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				diskType, device, target, source, protocol = "", "", "", "", ""
				sawIdentity, invalid = false, false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func sshIdentitySource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func sshIdentity(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "identity" && stack[len(stack)-2] == "source" && stack[len(stack)-3] == "disk" && stack[len(stack)-4] == "devices"
}

func sshIdentityTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

// sshIdentityUsable reports whether username is a name and exactly one of
// keyfile or agentsock is an absolute path. A missing attribute, an empty
// value, both paths, or a relative path is not usable. The raw attribute is
// not trimmed before the path check.
func sshIdentityUsable(attrs []xml.Attr) bool {
	username, usernameOK := attrValue(attrs, "username")
	keyfile, keyOK := attrValue(attrs, "keyfile")
	agentsock, agentOK := attrValue(attrs, "agentsock")
	if !usernameOK || !sshIdentityName(username) {
		return false
	}
	keyPath := keyOK && absolutePathText(keyfile)
	agentPath := agentOK && absolutePathText(agentsock)
	if keyOK && !keyPath {
		return false
	}
	if agentOK && !agentPath {
		return false
	}
	return keyPath != agentPath
}

// sshIdentityName reports whether value, without trimming, is a non-empty
// name of letters, digits, underscore, plus, and hyphen.
func sshIdentityName(value string) bool {
	if value == "" || !utf8.ValidString(value) {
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
