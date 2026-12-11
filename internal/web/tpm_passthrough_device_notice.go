package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMPassthroughDevice is one passthrough TPM whose device path is
// present but empty. The module then has no usable passthrough device. A
// module that omits path is not marked. A device path on another backend is
// not this notice. The TPM backend notice is separate and is not consulted
// here. The notice only names the module, never shows the path, and never
// changes the device.
type missingTPMPassthroughDevice struct {
	Model string
}

// tpmsWithoutPassthroughDevice lists passthrough TPMs that fill device path
// with a blank value. A guest with no TPM, and a module that omits path, are
// not marked. A device path on another backend, or on a nested child, is not
// this value. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an empty passthrough device. The result never
// changes a device and never returns the path.
func tpmsWithoutPassthroughDevice(domainXML string) []missingTPMPassthroughDevice {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type   string `xml:"type,attr"`
					Device *struct {
						Path *string `xml:"path,attr"`
					} `xml:"device"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMPassthroughDevice
	for _, tpm := range domain.Devices.TPMs {
		if !strings.EqualFold(strings.TrimSpace(tpm.Backend.Type), "passthrough") || tpm.Backend.Device == nil || tpm.Backend.Device.Path == nil {
			continue
		}
		if strings.TrimSpace(*tpm.Backend.Device.Path) != "" {
			continue
		}
		out = append(out, missingTPMPassthroughDevice{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}
