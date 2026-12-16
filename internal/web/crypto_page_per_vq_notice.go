package web

import (
	"encoding/xml"
	"strings"
)

// missingCryptoPagePerVQ is a crypto device whose driver page_per_vq
// attribute is present but empty or not on or off. The device then has no
// usable page-per-queue switch. A driver that omits page_per_vq is not
// marked. The crypto driver IOMMU notice is separate and is not consulted
// here. The notice only names the model and never changes the device.
type missingCryptoPagePerVQ struct {
	Model string
}

// cryptosWithoutPagePerVQ lists crypto devices that fill driver page_per_vq
// without on or off. A device that omits page_per_vq, and a guest with no
// crypto device, are not marked. A known driver IOMMU switch does not count
// as the page-per-queue switch. A page_per_vq attribute on a nested child, or
// on another device, is not this value. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable page-per-queue
// switch. The result never changes the device and never returns the
// page_per_vq value.
func cryptosWithoutPagePerVQ(domainXML string) []missingCryptoPagePerVQ {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					PagePerVQ *string `xml:"page_per_vq,attr"`
				} `xml:"driver"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoPagePerVQ
	for _, device := range domain.Devices.Cryptos {
		if device.Driver == nil || device.Driver.PagePerVQ == nil || onOffAttribute(device.Driver.PagePerVQ) {
			continue
		}
		out = append(out, missingCryptoPagePerVQ{Model: strings.TrimSpace(device.Model)})
	}
	return out
}
