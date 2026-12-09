package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutCache reports that a readable definition has at least
// one filesystem with a binary cache element whose mode is blank or not
// none or always. The shared directory then has no usable cache. A
// filesystem without a cache element is not marked. The extended attribute
// setting is not consulted here. A guest with no filesystem is not marked.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid cache. The result never changes the filesystem.
func filesystemsWithoutCache(xmlText string) bool {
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
		if filesystemCacheModeInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemCacheModeInvalid reads one filesystem element and reports
// whether its binary cache mode is present but blank or not none or
// always. Nested filesystem elements are not expected. A missing cache
// element is valid for this check.
func filesystemCacheModeInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var cache *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "cache" && cache == nil {
				copied := element
				cache = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if cache == nil {
		return false
	}
	mode, present := filesystemAttribute(*cache, "mode")
	if !present {
		return true
	}
	switch strings.TrimSpace(mode) {
	case "none", "always":
		return false
	default:
		return true
	}
}
