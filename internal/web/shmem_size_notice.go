package web

import (
	"encoding/xml"
	"strings"
)

// missingShmemSize is a shared-memory device whose size is blank. The
// region then has no size. The name, model, and role notices are separate
// and do not fill this one. The notice only names the region and never
// changes it.
type missingShmemSize struct {
	Name string
}

// shmemsWithoutSize lists shared-memory devices that do not fill size. A
// known name, model, or role does not count as a size. A definition that
// cannot be parsed, and a guest with no shared memory, are not marked. The
// result never changes the device.
func shmemsWithoutSize(domainXML string) []missingShmemSize {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name string `xml:"name,attr"`
				Size string `xml:"size"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemSize
	for _, shmem := range domain.Devices.Shmems {
		if strings.TrimSpace(shmem.Size) != "" {
			continue
		}
		out = append(out, missingShmemSize{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}
