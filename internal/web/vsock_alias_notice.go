package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var vsockAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingVsockAlias is a vsock device whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The socket then has no usable alias. A device that omits alias is
// not marked. The guest socket model notice is separate and is not consulted
// here. The notice only names the device, never shows the alias, and never
// changes the device.
type missingVsockAlias struct {
	Label string
}

// vsocksWithoutAlias lists vsock devices that fill alias without a name made
// of letters, digits, underscores, hyphens, or dots. A device that omits
// alias, and a guest with no vsock, are not marked. A known model does not
// count as the alias. An alias on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable alias. The result never changes
// the device and never returns the alias.
func vsocksWithoutAlias(domainXML string) []missingVsockAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockAlias
	for _, device := range domain.Devices.VSocks {
		if device.Alias == nil || vsockAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingVsockAlias{})
	}
	return out
}

func vsockAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return vsockAliasPattern.MatchString(*value)
}
