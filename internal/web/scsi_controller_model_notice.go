package web

import (
	"encoding/xml"
	"strings"
)

// scsiControllersWithoutModel reports that a readable definition has at
// least one SCSI controller whose model is not one of the known models.
// The controller then uses the default model. The disk bus is a separate
// notice and is not consulted here. A guest with no SCSI controller is not
// marked. A definition that cannot be parsed is not marked, so a lookup
// failure is not shown as a missing model. The result never changes the
// controller.
func scsiControllersWithoutModel(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	var parsed struct {
		Devices struct {
			Controllers []struct {
				Type  string `xml:"type,attr"`
				Model string `xml:"model,attr"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return false
	}
	known := map[string]bool{
		"auto": true, "buslogic": true, "lsilogic": true, "lsisas1068": true,
		"vmpvscsi": true, "ibmvscsi": true, "virtio-scsi": true, "lsisas1078": true,
		"virtio-transitional": true, "virtio-non-transitional": true,
		"ncr53c90": true, "dc390": true, "am53c974": true,
	}
	for _, controller := range parsed.Devices.Controllers {
		if !strings.EqualFold(strings.TrimSpace(controller.Type), "scsi") {
			continue
		}
		if !known[strings.ToLower(strings.TrimSpace(controller.Model))] {
			return true
		}
	}
	return false
}
