package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// filesystemsWithoutModel reports that a readable definition has at least
// one filesystem with a model attribute that is blank or not virtio,
// virtio-transitional, or virtio-non-transitional. The shared directory
// then has no usable device model. A filesystem without a model attribute
// is not marked. The directory permission is not consulted here. A guest
// with no filesystem is not marked. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an invalid model. The
// result never changes the filesystem.
func filesystemsWithoutModel(xmlText string) bool {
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
		model, present := filesystemAttribute(start, "model")
		if !present {
			continue
		}
		switch strings.TrimSpace(model) {
		case "virtio", "virtio-transitional", "virtio-non-transitional":
		default:
			return true
		}
	}
}

func filesystemAttribute(start xml.StartElement, name string) (string, bool) {
	for _, attr := range start.Attr {
		if attr.Name.Local == name {
			return attr.Value, true
		}
	}
	return "", false
}
