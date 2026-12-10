package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingTPMDebugLevel is one emulator TPM whose debug attribute is present
// but empty or not an integer from 0 to 255. The module then has no usable
// debug level. A module that omits debug is not marked. debug on another
// backend is not this notice. The TPM version notice is separate and is not
// consulted here. The notice only names the module and never changes it.
type missingTPMDebugLevel struct {
	Model string
}

// tpmsWithoutDebugLevel lists emulator TPMs that fill debug with a blank
// value or a value that is not an integer from 0 to 255. A guest with no
// TPM, and a module that omits debug, are not marked. debug on another
// backend, or on a nested child, is not this level. A definition that cannot
// be parsed is not marked, so a lookup failure is not shown as an invalid
// debug level. The result never changes a device.
func tpmsWithoutDebugLevel(domainXML string) []missingTPMDebugLevel {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			TPMs []struct {
				Model   string `xml:"model,attr"`
				Backend struct {
					Type  string  `xml:"type,attr"`
					Debug *string `xml:"debug,attr"`
				} `xml:"backend"`
			} `xml:"tpm"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingTPMDebugLevel
	for _, tpm := range domain.Devices.TPMs {
		if strings.ToLower(strings.TrimSpace(tpm.Backend.Type)) != "emulator" {
			continue
		}
		if tpm.Backend.Debug == nil || validTPMDebugLevel(*tpm.Backend.Debug) {
			continue
		}
		out = append(out, missingTPMDebugLevel{Model: strings.TrimSpace(tpm.Model)})
	}
	return out
}

// validTPMDebugLevel reports whether value is a decimal or 0x-prefixed
// hexadecimal integer from 0 through 255, matching the libvirt uint8 type.
func validTPMDebugLevel(value string) bool {
	text := strings.TrimSpace(value)
	base := 10
	if strings.HasPrefix(strings.ToLower(text), "0x") {
		text = text[2:]
		base = 16
		if text == "" {
			return false
		}
	}
	parsed, err := strconv.ParseUint(text, base, 8)
	return err == nil && parsed <= 255
}
