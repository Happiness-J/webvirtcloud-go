package web

import (
	"encoding/xml"
	"strings"
)

// missingWatchdogACPIIndex is a watchdog whose ACPI index attribute is
// present but empty or not a non-negative integer. The watchdog then has no
// usable ACPI index. A watchdog that omits index is not marked. The alias
// notice is separate and is not consulted here. The notice only names the
// model, never shows the index, and never changes the watchdog.
type missingWatchdogACPIIndex struct {
	Model string
}

// watchdogsWithoutACPIIndex lists watchdogs that fill an ACPI index without a
// non-negative integer. A watchdog that omits index, and a guest with no
// watchdog, are not marked. A known alias does not count as the ACPI index.
// An index on a nested child, or on another device, is not this value. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as an unusable ACPI index. The result never changes the watchdog and
// never returns the index.
func watchdogsWithoutACPIIndex(domainXML string) []missingWatchdogACPIIndex {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Watchdogs []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					Index *string `xml:"index,attr"`
				} `xml:"acpi"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingWatchdogACPIIndex
	for _, watchdog := range domain.Devices.Watchdogs {
		if watchdog.ACPI == nil || watchdog.ACPI.Index == nil || nonNegativeIntegerAttr(watchdog.ACPI.Index) {
			continue
		}
		out = append(out, missingWatchdogACPIIndex{Model: strings.TrimSpace(watchdog.Model)})
	}
	return out
}
