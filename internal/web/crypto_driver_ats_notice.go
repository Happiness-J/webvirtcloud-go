package web

import (
	"encoding/xml"
	"strings"
)

// missingCryptoDriverATS is a crypto device whose driver ats attribute is
// present but empty or not on or off. The device then has no usable driver
// address translation switch. A driver that omits ats is not marked. The
// crypto driver IOMMU notice is separate and is not consulted here. The notice only names the
// model and never changes the device.
type missingCryptoDriverATS struct {
	Model string
}

// cryptosWithoutDriverATS lists crypto devices that fill driver ats
// without on or off. A device that omits ats, and a guest with no crypto
// device, are not marked. A known driver IOMMU switch does not count as
// address translation. An ats attribute on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable address
// translation switch. The result never changes the device and never returns
// the ats value.
func cryptosWithoutDriverATS(domainXML string) []missingCryptoDriverATS {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					ATS *string `xml:"ats,attr"`
				} `xml:"driver"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoDriverATS
	for _, device := range domain.Devices.Cryptos {
		if device.Driver == nil || device.Driver.ATS == nil || onOffAttribute(device.Driver.ATS) {
			continue
		}
		out = append(out, missingCryptoDriverATS{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
