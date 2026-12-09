package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutThreadPool reports that a readable definition has at
// least one filesystem with a binary thread_pool element whose size is
// blank or not a non-negative integer. The shared directory then has no
// usable thread pool. A filesystem without a thread_pool element is not
// marked. The extended attribute setting is not consulted here. A guest
// with no filesystem is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid thread pool.
// The result never changes the filesystem.
func filesystemsWithoutThreadPool(xmlText string) bool {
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
		if filesystemThreadPoolInvalid(decoder, start) {
			return true
		}
	}
}

// filesystemThreadPoolInvalid reads one filesystem element and reports
// whether its binary thread_pool size is present but blank or not a
// non-negative integer. Nested filesystem elements are not expected. A
// missing thread_pool element is valid for this check. A thread_pool
// element that omits size is marked.
func filesystemThreadPoolInvalid(decoder *xml.Decoder, start xml.StartElement) bool {
	var pool *xml.StartElement
	depth := 1
	for depth > 0 {
		token, err := decoder.Token()
		if err != nil {
			return false
		}
		switch element := token.(type) {
		case xml.StartElement:
			depth++
			if element.Name.Local == "thread_pool" && pool == nil {
				copied := element
				pool = &copied
			}
		case xml.EndElement:
			depth--
		}
	}
	if pool == nil {
		return false
	}
	size, present := filesystemAttribute(*pool, "size")
	if !present {
		return true
	}
	return !validNonNegativeInteger(size)
}
