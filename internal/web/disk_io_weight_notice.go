package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskIOWeight reports that a readable definition has no weight
// under blkiotune. Disks then compete at the default cgroup weight. Disk
// IO mode and queue depth are separate notices and are not consulted
// here. A per-device weight does not stand in for the domain weight. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as a missing weight. The result never changes disks.
func missingDiskIOWeight(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		BlkioTune *struct {
			Weight *struct{} `xml:"weight"`
		} `xml:"blkiotune"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.BlkioTune != nil && parsed.BlkioTune.Weight != nil {
		return false
	}
	return true
}
