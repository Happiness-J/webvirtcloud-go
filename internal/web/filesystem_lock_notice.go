package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutLock reports that a readable definition has at least
// one filesystem with a binary lock element whose posix or flock attribute
// is blank or not on or off. The shared directory then has no usable file
// lock. A filesystem without a lock element is not marked. The extended
// attribute setting is not consulted here. A guest with no filesystem is
// not marked. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an invalid lock. The result never changes
// the filesystem.
func filesystemsWithoutLock(xmlText string) bool {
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
		if filesystemLockInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemLockInvalid reads one filesystem element and reports whether
// its binary lock posix or flock attribute is present but blank or not on
// or off. Nested filesystem elements are not expected. A missing lock
// element is valid for this check. A lock element that omits either
// attribute is marked.
func filesystemLockInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var lock *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "lock" && lock == nil {
				copied := element
				lock = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if lock == nil {
		return false
	}
	posix, posixPresent := filesystemAttribute(*lock, "posix")
	flock, flockPresent := filesystemAttribute(*lock, "flock")
	if !posixPresent || !flockPresent {
		return true
	}
	return !filesystemLockToggle(posix) || !filesystemLockToggle(flock)
}

func filesystemLockToggle(value string) bool {
	switch strings.TrimSpace(value) {
	case "on", "off":
		return true
	default:
		return false
	}
}
