package web

import (
	"encoding/xml"
	"regexp"
	"strings"
)

var tpmEncryptionSecretPattern = regexp.MustCompile(`(?i)^(?:[0-9a-f]{32}|[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12})$`)

// missingTPMEncryptionSecret is one emulator TPM whose encryption secret is
// present but empty or not a UUID. The module then has no usable encryption
// key. A module that omits secret is not marked. A secret on another backend
// is not this notice. The TPM version notice is separate and is not consulted
// here. The notice only names the module and never shows the secret or
// changes the device.
type missingTPMEncryptionSecret struct {
	Model string
}

// tpmsWithoutEncryptionSecret lists emulator TPMs that fill encryption secret
// with a blank value or a value that is not a 32-digit hexadecimal UUID or a
// hyphenated UUID. A guest with no TPM, and a module that omits secret, are
// not marked. A secret on another backend, or on a nested child, is not this
// value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an empty encryption key. The result never changes
// a device and never returns the secret.
func tpmsWithoutEncryptionSecret(domainXML string) []missingTPMEncryptionSecret {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type       string `xml:"type,attr"`
					Encryption struct {
						Secret *string `xml:"secret,attr"`
					} `xml:"encryption"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMEncryptionSecret
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.Encryption.Secret == nil {
			continue
		}
		if tpmEncryptionSecretPattern.MatchString(strings.TrimSpace(*tpm.Backend.Encryption.Secret)) {
			continue
		}
		out = append(out, missingTPMEncryptionSecret{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
