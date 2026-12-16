package web

import (
	"encoding/xml"
	"strings"
)

// missingCryptoDriverPacked is a crypto device whose driver packed attribute
// is present but empty or not on or off. The device then has no usable
// driver packed switch. A driver that omits packed is not marked. The
// crypto driver IOMMU notice is separate and is not consulted here. The
// notice only names the model and never changes the device.
type missingCryptoDriverPacked struct {
	Model string
}

// cryptosWithoutDriverPacked lists crypto devices that fill driver packed
// without on or off. A device that omits packed, and a guest with no crypto
// device, are not marked. A known driver IOMMU switch does not count as the
// packed switch. A packed attribute on a nested child, or on another device,
// is not this value. A definition that cannot be parsed is not marked, so a
// lookup failure is not shown as an unusable packed switch. The result never
// changes the device and never returns the packed value.
func cryptosWithoutDriverPacked(domainXML string) []missingCryptoDriverPacked {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					Packed *string `xml:"packed,attr"`
				} `xml:"driver"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoDriverPacked
	for _, device := range domain.Devices.Cryptos {
		if device.Driver == nil || device.Driver.Packed == nil || onOffAttribute(device.Driver.Packed) {
			continue
		}
		out = append(out, missingCryptoDriverPacked{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
