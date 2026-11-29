package web

import (
	"encoding/xml"
	"strings"
)

// clockOffsetNotice is the configured clock offset when it is not UTC.
// The notice only compares the offset and never changes the clock.
type clockOffsetNotice struct {
	Offset string
}

// nonUTCClock reports that a readable definition is not using a UTC clock
// offset. libvirt's default offset is UTC, so a clock element without an
// offset counts as UTC. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as a local clock. The result never
// changes the clock.
func nonUTCClock(xmlText string) *clockOffsetNotice {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Clock *struct {
			Offset string `xml:"offset,attr"`
		} `xml:"clock"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Clock == nil {
		return nil
	}
	offset := strings.ToLower(strings.TrimSpace(parsed.Clock.Offset))
	if offset == "" || offset == "utc" {
		return nil
	}
	return &clockOffsetNotice{Offset: offset}
}
