package web

import (
	"encoding/xml"
	"strings"
)

// missingTPMExternalSocket is one external TPM whose source element is
// present but is not type unix, mode connect, and a non-empty path. The
// module then has no usable external socket. A module that omits source is
// not marked. source on another backend is not this notice. The TPM backend
// notice is separate and is not consulted here. The notice only names the
// module, never shows the path, and never changes the device.
type missingTPMExternalSocket struct {
	Model string
}

// tpmsWithoutExternalSocket lists external TPMs that fill source without a
// unix connect socket and a non-empty path. A guest with no TPM, and a
// module that omits source, are not marked. source on another backend, or on
// a nested child, is not this element. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an unusable external
// socket. The result never changes a device and never returns the path.
func tpmsWithoutExternalSocket(domainXML string) []missingTPMExternalSocket {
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
						Mode string `xml:"mode,attr"`
						Path string `xml:"path,attr"`
					} `xml:"source"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMExternalSocket
	for _, tpm := range domain.Devices.TPMs {
		if !strings.EqualFold(strings.TrimSpace(tpm.Backend.Type), "external") || tpm.Backend.Source == nil {
			continue
		}
		if tpmExternalSocketUsable(tpm.Backend.Source.Type, tpm.Backend.Source.Mode, tpm.Backend.Source.Path) {
			continue
		}
		out = append(out, missingTPMExternalSocket{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}

func tpmExternalSocketUsable(kind, mode, socketPath string) bool {
	if !strings.EqualFold(strings.TrimSpace(kind), "unix") {
		return false
	}
	if !strings.EqualFold(strings.TrimSpace(mode), "connect") {
		return false
	}
	return strings.TrimSpace(socketPath) != ""
}
