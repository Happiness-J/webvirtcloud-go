package web

import (
	"encoding/xml"
	"strings"
)

// cpuCheckNotice is the configured CPU feature-check policy when it is not
// none. An empty check attribute still uses the hypervisor default, which
// can refuse to start after a host change. host-passthrough is a separate
// notice and is not consulted here. A definition that cannot be parsed is
// not marked, so a lookup failure is not shown as an open check. The result
// never changes the CPU.
type cpuCheckNotice struct {
	Check string
}

// openCPUCheck reports that a readable definition does not set cpu check to
// none. A missing cpu element, a missing check attribute, and any value
// other than none are marked.
func openCPUCheck(xmlText string) *cpuCheckNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		CPU *struct {
			Check string `xml:"check,attr"`
		} `xml:"cpu"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.CPU == nil {
		return &cpuCheckNotice{Check: "未填写"}
	}
	check := strings.ToLower(strings.TrimSpace(parsed.CPU.Check))
	if check == "none" {
		return nil
	}
	if check == "" {
		check = "未填写"
	}
	return &cpuCheckNotice{Check: check}
}
