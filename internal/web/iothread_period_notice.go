package web

import (
	"encoding/xml"
	"strings"
)

// missingIOThreadPeriod reports that a readable definition does not set
// both iothread_period and iothread_quota under cputune. QEMU IO threads
// then compete on the default scheduler period. IO-thread pinning and the
// domain global period are separate notices and are not consulted here. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing IO-thread period. The result never changes CPU.
func missingIOThreadPeriod(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		CPUTune *struct {
			IOThreadPeriod *struct{} `xml:"iothread_period"`
			IOThreadQuota  *struct{} `xml:"iothread_quota"`
		} `xml:"cputune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.CPUTune != nil && parsed.CPUTune.IOThreadPeriod != nil && parsed.CPUTune.IOThreadQuota != nil {
		return false
	}
	return true
}
