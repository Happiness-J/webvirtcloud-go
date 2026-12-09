package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutSandbox reports that a readable definition has at
// least one filesystem with a binary sandbox element whose mode is blank
// or not namespace or chroot. The shared directory then has no usable
// sandbox. A filesystem without a sandbox element is not marked. The
// directory permission is not consulted here. A guest with no filesystem
// is not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid sandbox. The result never
// changes the filesystem.
func filesystemsWithoutSandbox(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(xmlText))
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return false
		}
		start, ok := token.(xml.StartElement)
		if !ok || start.Name.Local != "filesystem" {
			continue
		}
		if filesystemSandboxModeInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemSandboxModeInvalid reads one filesystem element and reports
// whether its binary sandbox mode is present but blank or not namespace
// or chroot. Nested filesystem elements are not expected. A missing
// sandbox element is valid for this check.
func filesystemSandboxModeInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var sandbox *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "sandbox" && sandbox == nil {
				copied := element
				sandbox = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if sandbox == nil {
		return false
	}
	mode, present := filesystemAttribute(*sandbox, "mode")
	if !present {
		return true
	}
	switch strings.TrimSpace(mode) {
	case "namespace", "chroot":
		return false
	default:
		return true
	}
}
