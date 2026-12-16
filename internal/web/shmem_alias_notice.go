package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var shmemAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingShmemAlias is a shared-memory device whose alias element is present
// but whose name is empty or not made of letters, digits, underscores,
// hyphens, or dots. Shared memory then has no usable alias. A device that
// omits alias is not marked. The shared-memory name notice is separate and
// is not consulted here. The notice only names the region, never shows the
// alias, and never changes the device.
type missingShmemAlias struct {
	Name string
}

// shmemsWithoutAlias lists shared-memory devices that fill alias without a
// name made of letters, digits, underscores, hyphens, or dots. A device that
// omits alias, and a guest with no shared memory, are not marked. A known
// shared-memory name does not count as the alias. An alias on a nested
// child, or on another device, is not this value. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an unusable
// alias. The result never changes the device and never returns the alias.
func shmemsWithoutAlias(domainXML string) []missingShmemAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Shmems []struct {
				Name  string `xml:"name,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"shmem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingShmemAlias
	for _, shmem := range domain.Devices.Shmems {
		if shmem.Alias == nil || shmemAliasName(shmem.Alias.Name) {
			continue
		}
		out = append(out, missingShmemAlias{Name: strings.TrimSpace(shmem.Name)})
	}
	return out
}

func shmemAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return shmemAliasPattern.MatchString(*value)
}
