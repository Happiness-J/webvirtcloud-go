package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var rngAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingRNGAlias is an RNG device whose alias element is present but whose
// name is empty or not made of letters, digits, underscores, hyphens, or
// dots. The entropy source then has no usable alias. A device that omits
// alias is not marked. The RNG model notice is separate and is not consulted
// here. The notice only names the model, never shows the alias, and never
// changes the device.
type missingRNGAlias struct {
	Model string
}

// rngsWithoutAlias lists RNG devices that fill alias without a name made of
// letters, digits, underscores, hyphens, or dots. A device that omits alias,
// and a guest with no RNG device, are not marked. A known model does not
// count as the alias. An alias on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable alias. The result never changes
// the device and never returns the alias.
func rngsWithoutAlias(domainXML string) []missingRNGAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			RNGs []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRNGAlias
	for _, device := range domain.Devices.RNGs {
		if device.Alias == nil || rngAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingRNGAlias{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func rngAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return rngAliasPattern.MatchString(*value)
}
