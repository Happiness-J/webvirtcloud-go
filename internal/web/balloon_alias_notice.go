package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var balloonAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingBalloonAlias is a memory balloon whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The balloon then has no usable alias. A balloon that omits alias
// is not marked. The balloon model notice is separate and is not consulted
// here. The notice only names the model, never shows the alias, and never
// changes the balloon.
type missingBalloonAlias struct {
	Model string
}

// balloonsWithoutAlias lists memory balloons that fill alias without a name
// made of letters, digits, underscores, hyphens, or dots. A balloon that
// omits alias, and a guest with no memory balloon element, are not marked. A
// known model does not count as the alias. An alias on a nested child, or on
// another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable alias. The
// result never changes the balloon and never returns the alias.
func balloonsWithoutAlias(domainXML string) []missingBalloonAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Balloons []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingBalloonAlias
	for _, balloon := range domain.Devices.Balloons {
		if balloon.Alias == nil || balloonAliasName(balloon.Alias.Name) {
			continue
		}
		out = append(out, missingBalloonAlias{Model: strings.TrimSpace(balloon.Model)})
	}
	return out
}

func balloonAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return balloonAliasPattern.MatchString(*value)
}
