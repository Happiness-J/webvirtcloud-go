package web

import (
	"encoding/xml"
	"strings"
)

// missingWatchdogACPINodeSet is a watchdog whose ACPI nodeset attribute is
// present but empty or not a CPU set. The watchdog then has no usable ACPI
// node set. A watchdog that omits nodeset is not marked. The ACPI index
// notice is separate and is not consulted here. The notice only names the
// model, never shows the node set, and never changes the watchdog.
type missingWatchdogACPINodeSet struct {
	Model string
}

// watchdogsWithoutACPINodeSet lists watchdogs that fill an ACPI nodeset
// without a CPU set. A watchdog that omits nodeset, and a guest with no
// watchdog, are not marked. A known ACPI index does not count as the node
// set. A nodeset on a nested child, or on another device, is not this value.
// A definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an unusable ACPI node set. The result never changes the
// watchdog and never returns the node set.
func watchdogsWithoutACPINodeSet(domainXML string) []missingWatchdogACPINodeSet {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Watchdogs []struct {
				Model string `xml:"model,attr"`
				ACPI  *struct {
					NodeSet *string `xml:"nodeset,attr"`
				} `xml:"acpi"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingWatchdogACPINodeSet
	for _, watchdog := range domain.Devices.Watchdogs {
		if watchdog.ACPI == nil || watchdog.ACPI.NodeSet == nil || knownCPUSet(*watchdog.ACPI.NodeSet) {
			continue
		}
		out = append(out, missingWatchdogACPINodeSet{Model: strings.TrimSpace(watchdog.Model)})
	}
	return out
}
