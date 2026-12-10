package web

import (
	"encoding/xml"
	"path"
	"strings"
)

// graphicsWithoutGLRenderNode reports that a readable definition has at
// least one graphics console whose gl element carries a rendernode
// attribute that is blank or not an absolute path. The console then has
// no usable render node. A graphics console without a rendernode attribute
// is not marked. A gl element without that attribute is not marked, even
// when its enable switch is blank or unknown. A guest with no graphics
// console is not marked. A definition that cannot be parsed is not marked,
// so a lookup failure is not shown as an invalid render node. The result
// never changes the console.
func graphicsWithoutGLRenderNode(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Graphics []struct {
				GL *struct {
					RenderNode *string `xml:"rendernode,attr"`
				} `xml:"gl"`
			} `xml:"graphics"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	for _, graphics := range parsed.Devices.Graphics {
		if graphics.GL == nil || graphics.GL.RenderNode == nil {
			continue
		}
		value := strings.TrimSpace(*graphics.GL.RenderNode)
		if !path.IsAbs(value) || strings.ContainsAny(value, "\r\n") {
			return true
		}
	}
	return false
}
