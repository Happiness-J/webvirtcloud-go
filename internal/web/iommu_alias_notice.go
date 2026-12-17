package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var iommuAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingIOMMUAlias is an IOMMU whose alias element is present but whose name
// is empty or not made of letters, digits, underscores, hyphens, or dots.
// Address isolation then has no usable alias. An IOMMU that omits alias is
// not marked. The IOMMU model notice is separate and is not consulted here.
// The notice only names the model, never shows the alias, and never changes
// the device.
type missingIOMMUAlias struct {
	Model string
}

// iommusWithoutAlias lists IOMMUs that fill alias without a name made of
// letters, digits, underscores, hyphens, or dots. An IOMMU that omits alias,
// and a guest with no IOMMU, are not marked. A known model does not count as
// the alias. An alias on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable alias. The result never changes the
// device and never returns the alias.
func iommusWithoutAlias(domainXML string) []missingIOMMUAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			IOMMUs []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"iommu"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingIOMMUAlias
	for _, device := range domain.Devices.IOMMUs {
		if device.Alias == nil || iommuAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingIOMMUAlias{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func iommuAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return iommuAliasPattern.MatchString(*value)
}
