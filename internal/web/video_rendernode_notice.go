package web

import (
	"encoding/xml"
	"strings"
)

// videosWithoutRenderNode reports that a readable definition has at least
// one video device whose model rendernode attribute is present but blank or
// not a device path. The adapter then has no usable render node. Omitting
// rendernode is not marked; that is the separate blank-rendernode notice.
// The video model is not consulted here. A guest with no video device is
// not marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as an invalid render node. The result never changes
// the adapter.
func videosWithoutRenderNode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Videos []struct {
				Model struct {
					RenderNode *string `xml:"rendernode,attr"`
				} `xml:"model"`
			} `xml:"video"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, video := range parsed.Devices.Videos {
		if video.Model.RenderNode != nil && !renderNodePath(*video.Model.RenderNode) {
			return true
		}
	}
	return false
}

func renderNodePath(value string) bool {
	return strings.HasPrefix(strings.TrimSpace(value), "/dev/")
}
