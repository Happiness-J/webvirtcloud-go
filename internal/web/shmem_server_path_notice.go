package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// missingShmemServerPath is a shared-memory device whose server path
// attribute is present but empty or not an absolute path. Doorbell shared
// memory then has no usable server path. A device that omits path is not
// marked. The shared-memory name notice is separate and is not consulted
// here. The notice only names the region, never shows the path, and never
// changes shared memory.
type missingShmemServerPath struct {
	Name string
}

// shmemsWithoutServerPath lists shared-memory devices that fill server path
// without an absolute path. A device that omits path, and a guest with no
// shared memory, are not marked. A known name does not count as the server
// path. A path attribute on a nested child, or on another device, is not
// this value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable path. The result never changes shared
// memory and never returns the path.
func shmemsWithoutServerPath(domainXML string) []missingShmemServerPath {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name   string `xml:"name,attr"`
				Server *struct {
					Path *string `xml:"path,attr"`
				} `xml:"server"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemServerPath
	for _, shmem := range domain.Devices.Shmems {
		if shmem.Server == nil || shmem.Server.Path == nil || absoluteShmemServerPath(shmem.Server.Path) {
			continue
		}
		out = append(out, missingShmemServerPath{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}

func absoluteShmemServerPath(value *string) bool {
	if value == nil {
		return false
	}
	text := *value
	return text != "" && text == strings.TrimSpace(text) && path.IsAbs(text) && !strings.ContainsAny(text, "\r\n")
}
