package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerQueues is a SCSI or virtio-serial controller that names a
// driver but does not give it a positive queue count. An omitted queues
// attribute uses the default and is not marked. A controller without a driver
// element is not marked. The SCSI model notice is separate and does not fill
// this one. The notice only names the controller and never changes it.
type missingControllerQueues struct {
	Type  string
	Index string
}

// controllersWithoutQueues lists scsi and virtio-serial controllers that have
// a driver element whose queues attribute is present but empty or not a
// positive whole number. A driver that omits queues is not marked. Other
// controller types and controllers without a driver are skipped. A known
// model does not count as the queue count. A definition that cannot be
// parsed, and a guest with no such controller, are not marked. The result
// never changes the controller.
func controllersWithoutQueues(domainXML string) []missingControllerQueues {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					Queues *string `xml:"queues,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerQueues
	for _, controller := range domain.Devices.Controllers {
		kind := strings.ToLower(strings.TrimSpace(controller.Type))
		if (kind != "scsi" && kind != "virtio-serial") || controller.Driver == nil || controller.Driver.Queues == nil {
			continue
		}
		value := strings.TrimSpace(*controller.Driver.Queues)
		if value != "" {
			if parsed, err := strconv.ParseUint(value, 10, 32); err == nil && parsed > 0 {
				continue
			}
		}
		out = append(out, missingControllerQueues{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
