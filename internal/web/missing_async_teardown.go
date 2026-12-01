package web

import (
	"encoding/xml"
	"strings"
)

// missingAsyncTeardown reports that a readable definition does not enable the
// async-teardown feature. Left unset, shutdown teardown stays on the
// synchronous path. A missing features element, or an async-teardown feature
// that is absent or not written as on, is marked. A definition that cannot be
// parsed is not marked, so a lookup failure is not shown as a disabled
// feature. The result never changes features.
func missingAsyncTeardown(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Features *struct {
			AsyncTeardown *struct {
				State string `xml:"state,attr"`
			} `xml:"async-teardown"`
		} `xml:"features"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if parsed.Features == nil || parsed.Features.AsyncTeardown == nil {
		return true
	}
	return strings.ToLower(strings.TrimSpace(parsed.Features.AsyncTeardown.State)) != "on"
}
