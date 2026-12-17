package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var hubAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingHubAlias is a hub whose alias element is present but whose name is
// empty or not made of letters, digits, underscores, hyphens, or dots. The
// hub then has no usable alias. A hub that omits alias is not marked. The hub
// type notice is separate and is not consulted here. The notice only names
// the type, never shows the alias, and never changes the hub.
type missingHubAlias struct {
	Type string
}

// hubsWithoutAlias lists hubs that fill alias without a name made of letters,
// digits, underscores, hyphens, or dots. A hub that omits alias, and a guest
// with no hub, are not marked. A known hub type does not count as the alias.
// An alias on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable alias. The result never changes the hub and never
// returns the alias.
func hubsWithoutAlias(domainXML string) []missingHubAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Hubs []struct {
				Type  string `xml:"type,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"hub"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingHubAlias
	for _, hub := range domain.Devices.Hubs {
		if hub.Alias == nil || hubAliasName(hub.Alias.Name) {
			continue
		}
		out = append(out, missingHubAlias{Type: strings.TrimSpace(hub.Type)})
	}
	return out
}

func hubAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return hubAliasPattern.MatchString(*value)
}
