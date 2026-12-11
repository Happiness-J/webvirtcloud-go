package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// missingTPMStateSource is one emulator TPM whose source element is present
// but is not type file with an absolute file path, or type dir with an
// absolute directory. The module then has no usable state source. A module
// that omits source is not marked. source on another backend is not this
// notice. The TPM version notice is separate and is not consulted here. The
// notice only names the module, never shows the path, and never changes it.
type missingTPMStateSource struct {
	Model string
}

// tpmsWithoutStateSource lists emulator TPMs that fill source without a
// usable type and matching absolute path. A guest with no TPM, and a module
// that omits source, are not marked. source on another backend is not this
// element. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an unusable state source. The result never changes
// a device and never includes the path.
func tpmsWithoutStateSource(domainXML string) []missingTPMStateSource {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type   string `xml:"type,attr"`
					Source *struct {
						Type string `xml:"type,attr"`
						Path string `xml:"path,attr"`
					} `xml:"source"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMStateSource
	for _, tpm := range domain.Devices.TPMs {
		if !strings.EqualFold(strings.TrimSpace(tpm.Backend.Type), "emulator") || tpm.Backend.Source == nil {
			continue
		}
		if tpmStateSourceUsable(tpm.Backend.Source.Type, tpm.Backend.Source.Path) {
			continue
		}
		out = append(out, missingTPMStateSource{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}

func tpmStateSourceUsable(kind, sourcePath string) bool {
	switch strings.ToLower(strings.TrimSpace(kind)) {
	case "file", "dir":
	default:
		return false
	}
	value := strings.TrimSpace(sourcePath)
	return value != "" && value == sourcePath && path.IsAbs(value) && !strings.ContainsAny(value, "\r\n")
}
