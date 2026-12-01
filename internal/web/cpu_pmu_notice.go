package web

import (
	"encoding/xml"
	"strings"
)

// cpuPMUNotice is the configured CPU performance-counter setting when it is
// not off. An empty pmu attribute still lets the guest read host counters.
// CPU mode, the feature-check policy, and the migration filter are separate
// notices and are not consulted here. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an open performance counter.
// The result never changes the CPU.
type cpuPMUNotice struct {
	PMU string
}

// openCPUPMU reports that a readable definition does not set cpu pmu to off.
// A missing cpu element, a missing pmu attribute, and any value other than
// off are marked.
func openCPUPMU(xmlText string) *cpuPMUNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		CPU *struct {
			PMU string `xml:"pmu,attr"`
		} `xml:"cpu"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.CPU == nil {
		return &cpuPMUNotice{PMU: "未填写"}
	}
	value := strings.ToLower(strings.TrimSpace(parsed.CPU.PMU))
	if value == "off" {
		return nil
	}
	if value == "" {
		value = "未填写"
	}
	return &cpuPMUNotice{PMU: value}
}
