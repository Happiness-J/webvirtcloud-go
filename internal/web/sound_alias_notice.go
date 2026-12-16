package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var soundAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingSoundAlias is a sound device whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The sound device then has no usable alias. A sound device that
// omits alias is not marked. The sound model notice is separate and is not
// consulted here. The notice only names the model, never shows the alias, and
// never changes the sound device.
type missingSoundAlias struct {
	Model string
}

// soundsWithoutAlias lists sound devices that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A sound device that omits
// alias, and a guest with no sound element, are not marked. A known model does
// not count as the alias. An alias on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable alias. The result never changes
// the sound device and never returns the alias.
func soundsWithoutAlias(domainXML string) []missingSoundAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Sounds []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"sound"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSoundAlias
	for _, sound := range domain.Devices.Sounds {
		if sound.Alias == nil || soundAliasName(sound.Alias.Name) {
			continue
		}
		out = append(out, missingSoundAlias{Model: strings.TrimSpace(sound.Model)})
	}
	return out
}

func soundAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return soundAliasPattern.MatchString(*value)
}
