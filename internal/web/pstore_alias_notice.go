package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var pstoreAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingPstoreAlias is a persistent store whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The store then has no usable alias. A store that omits alias is
// not marked. The backend notice is separate and is not consulted here. The
// notice never shows the alias and never changes the store.
type missingPstoreAlias struct{}

// pstoresWithoutAlias reports that a readable definition has at least one
// pstore that fills alias without a name made of letters, digits,
// underscores, hyphens, or dots. A store that omits alias, and a guest with
// no pstore, are not marked. A known backend does not count as the alias. An
// alias on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable alias. The result never changes the store and never
// returns the alias.
func pstoresWithoutAlias(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	var domain struct {
		Devices struct {
			Pstores []struct {
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"pstore"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return false
	}
	for _, store := range domain.Devices.Pstores {
		if store.Alias == nil || pstoreAliasName(store.Alias.Name) {
			continue
		}
		return true
	}
	return false
}

func pstoreAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return pstoreAliasPattern.MatchString(*value)
}
