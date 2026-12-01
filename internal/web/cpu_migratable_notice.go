package web

import (
	"encoding/xml"
	"strings"
)

// cpuMigratableNotice is the configured CPU migration filter when it is not
// off. An empty migratable attribute still lets the hypervisor trim features
// to a migratable set. CPU mode and the feature-check policy are separate
// notices and are not consulted here. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an open migration check.
// The result never changes the CPU.
type cpuMigratableNotice struct {
	Migratable string
}

// openCPUMigratable reports that a readable definition does not set cpu
// migratable to off. A missing cpu element, a missing migratable attribute,
// and any value other than off are marked.
func openCPUMigratable(xmlText string) *cpuMigratableNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		CPU *struct {
			Migratable string `xml:"migratable,attr"`
		} `xml:"cpu"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.CPU == nil {
		return &cpuMigratableNotice{Migratable: "未填写"}
	}
	value := strings.ToLower(strings.TrimSpace(parsed.CPU.Migratable))
	if value == "off" {
		return nil
	}
	if value == "" {
		value = "未填写"
	}
	return &cpuMigratableNotice{Migratable: value}
}
