package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var watchdogAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingWatchdogAlias is a watchdog whose alias element is present but whose
// name is empty or not made of letters, digits, underscores, hyphens, or
// dots. The watchdog then has no usable alias. A watchdog that omits alias is
// not marked. The model notice is separate and is not consulted here. The
// notice only names the model, never shows the alias, and never changes the
// watchdog.
type missingWatchdogAlias struct {
	Model string
}

// watchdogsWithoutAlias lists watchdogs that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A watchdog that omits
// alias, and a guest with no watchdog, are not marked. A known model does not
// count as the alias. An alias on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable alias. The result never changes
// the watchdog and never returns the alias.
func watchdogsWithoutAlias(domainXML string) []missingWatchdogAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Watchdogs []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingWatchdogAlias
	for _, watchdog := range domain.Devices.Watchdogs {
		if watchdog.Alias == nil || watchdogAliasName(watchdog.Alias.Name) {
			continue
		}
		out = append(out, missingWatchdogAlias{Model: strings.TrimSpace(watchdog.Model)})
	}
	return out
}

func watchdogAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return watchdogAliasPattern.MatchString(*value)
}
