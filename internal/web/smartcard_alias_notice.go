package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var smartcardAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingSmartcardAlias is a smartcard whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The card then has no usable alias. A card that omits alias is not
// marked. The smartcard mode notice is separate and is not consulted here.
// The notice only names the mode, never shows the alias, and never changes
// the device.
type missingSmartcardAlias struct {
	Mode string
}

// smartcardsWithoutAlias lists smartcards that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A card that omits alias,
// and a guest with no smartcard, are not marked. A known mode does not count
// as the alias. An alias on a nested child, or on another device, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable alias. The result never changes the
// device and never returns the alias.
func smartcardsWithoutAlias(domainXML string) []missingSmartcardAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Smartcards []struct {
				Mode  string `xml:"mode,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"smartcard"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingSmartcardAlias
	for _, card := range domain.Devices.Smartcards {
		if card.Alias == nil || smartcardAliasName(card.Alias.Name) {
			continue
		}
		out = append(out, missingSmartcardAlias{Mode: strings.TrimSpace(card.Mode)})
	}
	return out
}

func smartcardAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return smartcardAliasPattern.MatchString(*value)
}
