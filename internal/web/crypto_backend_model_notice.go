package web

import (
	"encoding/xml"
	"strings"
)

// missingCryptoBackendModel is a crypto device whose backend model is present
// but empty or not builtin or lkcf. The device then has no usable backend
// model. A device that omits the model attribute is not marked. The crypto
// device model notice is separate and is not consulted here. The notice only
// names the device model and never changes the device.
type missingCryptoBackendModel struct {
	Model string
}

// cryptosWithoutBackendModel lists crypto devices that fill backend model
// without builtin or lkcf. A device that omits the model attribute, and a
// guest with no crypto element, are not marked. A known device model does not
// count as the backend model. A model on a nested child, or on another
// device, is not this value. A definition that cannot be parsed is not
// marked, so a lookup failure is not shown as an unusable backend model. The
// result never changes the device.
func cryptosWithoutBackendModel(domainXML string) []missingCryptoBackendModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model   string `xml:"model,attr"`
				Backend *struct {
					Model *string `xml:"model,attr"`
				} `xml:"backend"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoBackendModel
	for _, device := range domain.Devices.Cryptos {
		if device.Backend == nil || cryptoBackendModel(device.Backend.Model) {
			continue
		}
		out = append(out, missingCryptoBackendModel{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func cryptoBackendModel(value *string) bool {
	if value == nil {
		return true
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "builtin", "lkcf":
		return true
	default:
		return false
	}
}
