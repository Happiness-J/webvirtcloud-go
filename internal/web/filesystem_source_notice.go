package web

import (
	"encoding/xml"
	"strings"
)

// missingFilesystemSource is a filesystem whose source names neither a host
// directory nor a named volume. The shared directory then has no source.
// The type, target, and access notices are separate and do not fill this
// one. The notice only names the filesystem and never changes it.
type missingFilesystemSource struct {
	Target string
	Kind   string
}

// filesystemsWithoutSource lists filesystems that fill neither source dir
// nor source name. A known type, target, or access mode does not count as
// a source. A definition that cannot be parsed, and a guest with no
// filesystem, are not marked. The result never changes the device.
func filesystemsWithoutSource(domainXML string) []missingFilesystemSource {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Filesystems []struct {
				Type   string `xml:"type,attr"`
				Source struct {
					Dir  string `xml:"dir,attr"`
					Name string `xml:"name,attr"`
				} `xml:"source"`
				Target struct {
					Dir string `xml:"dir,attr"`
				} `xml:"target"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingFilesystemSource
	for _, filesystem := range domain.Devices.Filesystems {
		if strings.TrimSpace(filesystem.Source.Dir) != "" || strings.TrimSpace(filesystem.Source.Name) != "" {
			continue
		}
		out = append(out, missingFilesystemSource{
			Target: strings.TrimSpace(filesystem.Target.Dir),
			Kind:   strings.TrimSpace(filesystem.Type),
		})
	}
	return out
}
