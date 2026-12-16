package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var cryptoAliasPattern = regexp.MustCompile(`^[a-zA-Z0-9_\-.]+$`)

// missingCryptoAlias is a crypto device whose alias element is present but
// whose name is empty or not made of letters, digits, underscores, hyphens,
// or dots. The device then has no usable alias. A device that omits alias is
// not marked. The crypto model notice is separate and is not consulted here.
// The notice only names the model, never shows the alias, and never changes
// the device.
type missingCryptoAlias struct {
	Model string
}

// cryptosWithoutAlias lists crypto devices that fill alias without a name
// made of letters, digits, underscores, hyphens, or dots. A device that omits
// alias, and a guest with no crypto element, are not marked. A known model
// does not count as the alias. An alias on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable alias. The result
// never changes the device and never returns the alias.
func cryptosWithoutAlias(domainXML string) []missingCryptoAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoAlias
	for _, device := range domain.Devices.Cryptos {
		if device.Alias == nil || cryptoAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingCryptoAlias{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func cryptoAliasName(value *string) bool {
	if value == nil {
		return false
	}
	return cryptoAliasPattern.MatchString(*value)
}
