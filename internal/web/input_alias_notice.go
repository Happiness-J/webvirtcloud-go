package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var inputAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingInputAlias is an input device whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The keyboard or pointer then has no usable alias. A device that
// omits alias is not marked. The input type notice is separate and is not
// consulted here. The notice only names the type, never shows the alias, and
// never changes the device.
type missingInputAlias struct {
	Type string
}

// inputsWithoutAlias lists input devices that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A device that omits
// alias, and a guest with no input device, are not marked. A known input
// type does not count as the alias. An alias on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable alias. The
// result never changes the device and never returns the alias.
func inputsWithoutAlias(domainXML string) []missingInputAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Inputs []struct {
				Type  string `xml:"type,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"input"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingInputAlias
	for _, input := range domain.Devices.Inputs {
		if input.Alias == nil || inputAliasName(input.Alias.Name) {
			continue
		}
		out = append(out, missingInputAlias{Type: strings.TrimSpace(input.Type)})
	}
	return out
}

func inputAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return inputAliasPattern.MatchString(*value)
}
