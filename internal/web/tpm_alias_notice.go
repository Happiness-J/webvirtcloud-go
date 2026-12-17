package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMAlias is a TPM device whose alias element is present but whose
// name is empty or not made of letters, digits, underscores, hyphens, or
// dots. The module then has no usable alias. A device that omits alias is
// not marked. The TPM model notice is separate and is not consulted here.
// The notice only names the model, never shows the alias, and never changes
// the device.
type missingTPMAlias struct {
	Model string
}

// tpmsWithoutAlias lists TPM devices that fill alias without a name made of
// letters, digits, underscores, hyphens, or dots. A device that omits alias,
// and a guest with no TPM device, are not marked. A known model does not
// count as the alias. An alias on a nested child, or on another device, is
// not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable alias. The result never changes
// the device and never returns the alias.
func tpmsWithoutAlias(domainXML string) []missingTPMAlias {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model string `xml:"model,attr"`
				Alias *struct {
					Name *string `xml:"name,attr"`
				} `xml:"alias"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMAlias
	for _, device := range domain.Devices.TPMs {
		if device.Alias == nil || rngAliasName(device.Alias.Name) {
			continue
		}
		out = append(out, missingTPMAlias{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
