package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// filesystemsWithoutOpenFiles reports that a readable definition has at
// least one filesystem with a binary openfiles element whose max is blank
// or not a positive integer. The shared directory then has no usable open
// file limit. A filesystem without an openfiles element is not marked. The
// extended attribute setting is not consulted here. A guest with no
// filesystem is not marked. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an invalid open file limit.
// The result never changes the filesystem.
func filesystemsWithoutOpenFiles(xmlText string) bool {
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
		if filesystemOpenFilesInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemOpenFilesInvalid reads one filesystem element and reports
// whether its binary openfiles max is present but blank or not a positive
// integer. Nested filesystem elements are not expected. A missing openfiles
// element is valid for this check. An openfiles element that omits max is
// marked.
func filesystemOpenFilesInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var openfiles *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "openfiles" && openfiles == nil {
				copied := element
				openfiles = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if openfiles == nil {
		return false
	}
	max, present := filesystemAttribute(*openfiles, "max")
	if !present {
		return true
	}
	return !validPositiveInteger(max)
}

// validPositiveInteger reports whether value is a decimal whole number
// greater than zero, without a sign, fraction, or leading zero.
func validPositiveInteger(value string) bool {
	text := strings.TrimSpace(value)
	if text == "" || strings.HasPrefix(text, "+") {
		return false
	}
	parsed, err := strconv.ParseUint(text, 10, 64)
	return err == nil && parsed > 0 && strconv.FormatUint(parsed, 10) == text
}
