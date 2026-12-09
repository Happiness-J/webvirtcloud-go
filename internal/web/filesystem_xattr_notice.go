package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutXattr reports that a readable definition has at least
// one filesystem with a binary xattr attribute that is blank or not on or
// off. The shared directory then has not stated whether extended
// attributes are enabled. A binary element without an xattr attribute is
// not marked. The directory permission is not consulted here. A guest
// with no filesystem is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid extended
// attribute setting. The result never changes the filesystem.
func filesystemsWithoutXattr(xmlText string) bool {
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
		if filesystemXattrInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemXattrInvalid reads one filesystem element and reports whether
// its binary xattr attribute is present but blank or not on or off.
// Nested filesystem elements are not expected. A missing xattr attribute
// is valid for this check.
func filesystemXattrInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var binary *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "binary" && binary == nil {
				copied := element
				binary = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if binary == nil {
		return false
	}
	value, present := filesystemAttribute(*binary, "xattr")
	if !present {
		return false
	}
	switch strings.TrimSpace(value) {
	case "on", "off":
		return false
	default:
		return true
	}
}
