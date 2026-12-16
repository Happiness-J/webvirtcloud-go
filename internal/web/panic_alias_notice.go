package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var panicAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingPanicAlias is a panic device whose alias element is present but whose
// name is empty or not made of letters, digits, underscores, hyphens, or
// dots. The panic device then has no usable alias. A panic device that omits
// alias is not marked. The model notice is separate and is not consulted
// here. The notice only names the model, never shows the alias, and never
// changes the device. A panic device has no ACPI index.
type missingPanicAlias struct {
	Model string
}

// panicsWithoutAlias lists panic devices that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A panic device that
// omits alias, and a guest with no panic device, are not marked. A known
// model does not count as the alias. An alias on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable alias. The
// result never changes the device and never returns the alias.
func panicsWithoutAlias(domainXML string) []missingPanicAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Panics []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"panic"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingPanicAlias
	for _, panic := range domain.Devices.Panics {
		if panic.Alias == nil || panicAliasName(panic.Alias.Name) {
			continue
		}
		out = append(out, missingPanicAlias{Model: strings.TrimSpace(panic.Model)})
	}
	return out
}

func panicAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return panicAliasPattern.MatchString(*value)
}
