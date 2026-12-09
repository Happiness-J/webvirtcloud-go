package web

import (
	"encoding/xml"
	"strings"
)

// filesystemsWithoutDriverQueue reports that a readable definition has at
// least one filesystem with a driver queue attribute that is blank or not
// a positive integer. The shared directory then has no usable queue
// length. A driver without a queue attribute is not marked. The driver
// type is not consulted here. A guest with no filesystem is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is
// not shown as an invalid queue. The result never changes the filesystem.
func filesystemsWithoutDriverQueue(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Filesystems []struct {
				Driver *struct {
					Queue *string `xml:"queue,attr"`
				} `xml:"driver"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, filesystem := range parsed.Devices.Filesystems {
		if filesystem.Driver == nil || filesystem.Driver.Queue == nil {
			continue
		}
		if !validPositiveInteger(*filesystem.Driver.Queue) {
			return true
		}
	}
	return false
}
