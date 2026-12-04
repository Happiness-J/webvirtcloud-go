package web

import (
	"encoding/xml"
	"strings"
)

// vsocksWithoutCID reports that a readable definition has at least one vsock
// device that sets neither a CID address nor cid auto. The guest socket then
// has no recognizable identifier. A virtio channel name is a separate notice
// and is not consulted here. A guest with no vsock is not marked. A
// definition that cannot be parsed is not marked, so a lookup failure is not
// shown as a missing identifier. The result never changes the device.
func vsocksWithoutCID(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			VSocks []struct {
				CID struct {
					Auto    string `xml:"auto,attr"`
					Address string `xml:"address,attr"`
				} `xml:"cid"`
			} `xml:"vsock"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	if len(parsed.Devices.VSocks) == 0 {
		return false
	}
	for _, vsock := range parsed.Devices.VSocks {
		auto := strings.ToLower(strings.TrimSpace(vsock.CID.Auto))
		if strings.TrimSpace(vsock.CID.Address) == "" && auto != "yes" && auto != "no" {
			return true
		}
	}
	return false
}
