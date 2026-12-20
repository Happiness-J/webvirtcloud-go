package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockModel is a vsock device whose model attribute is present but
// empty or not virtio, virtio-transitional, or virtio-non-transitional. The
// socket then has no usable model. A device that omits model is not marked.
// The guest socket identifier notice is separate and is not consulted here.
// The notice only names the device and never changes it.
type missingVsockModel struct {
	Label string
}

// vsocksWithoutModel lists vsock devices that fill model without one of the
// known models. A device that omits model, and a guest with no vsock, are
// not marked. A known identifier or address does not count as the model. A
// model on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable model. The result never changes the device.
func vsocksWithoutModel(domainXML string) []missingVsockModel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				Model *string `xml:"model,attr"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockModel
	for _, device := range domain.Devices.VSocks {
		if device.Model == nil || knownVsockModel(*device.Model) {
			continue
		}
		out = append(out, missingVsockModel{})
	}
	return out
}

func knownVsockModel(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "virtio", "virtio-transitional", "virtio-non-transitional":
		return true
	default:
		return false
	}
}
