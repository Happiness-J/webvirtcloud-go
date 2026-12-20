package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// redirdevAliasPattern matches a libvirt alias name: letters, digits,
// underscore, dot, and hyphen, with at least one character.
var redirdevAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingRedirdevAlias is a USB redirection device whose alias is missing or
// not a usable name. The device then has no stable alias. The filter version
// notice is separate and does not fill this one. The notice only names the
// device and never changes it.
type missingRedirdevAlias struct {
	Label string
}

// redirdevsWithoutAlias lists USB redirection devices that do not fill alias
// name with letters, digits, underscore, dot, or hyphen. A known type, bus,
// or filter version does not count as the alias. A definition that cannot be
// parsed, and a guest with no redirection device, are not marked. The result
// never changes the device.
func redirdevsWithoutAlias(domainXML string) []missingRedirdevAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type  string `xml:"type,attr"`
				Bus   string `xml:"bus,attr"`
				Alias *struct {
					Name string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRedirdevAlias
	for _, redir := range domain.Devices.Redirs {
		if redir.Alias != nil && redirdevAliasPattern.MatchString(strings.TrimSpace(redir.Alias.Name)) && strings.TrimSpace(redir.Alias.Name) == redir.Alias.Name {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevAlias{Label: label})
	}
	return out
}
