package web

import (
	"encoding/xml"
	"strings"
)

// missingVsockACPIIndex is a vsock device whose ACPI index attribute is
// present but empty or not a non-negative integer. The socket then has no
// usable ACPI index. A device that omits index is not marked. The guest
// socket model notice is separate and is not consulted here. The notice only
// names the device and never changes the device.
type missingVsockACPIIndex struct {
	Label string
}

// vsocksWithoutACPIIndex lists vsock devices that fill an ACPI index without
// a non-negative integer. A device that omits index, and a guest with no
// vsock, are not marked. A known model does not count as the ACPI index. An
// index on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI index. The result never changes the device and
// never returns the index.
func vsocksWithoutACPIIndex(domainXML string) []missingVsockACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			VSocks []struct {
				ACPI *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingVsockACPIIndex
	for _, device := range domain.Devices.VSocks {
		if device.ACPI == nil || device.ACPI.Index == nil || nonNegativeIntegerAttr(device.ACPI.Index) {
			continue
		}
		out = append(out, missingVsockACPIIndex{})
	}
	return out
}
