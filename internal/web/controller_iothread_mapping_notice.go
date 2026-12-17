package web

import (
	"encoding/xml"
	"strings"
)

// missingControllerIOThreadMapping is a controller that names a driver
// iothreads mapping but does not give every thread id and queue id a
// non-negative integer. A controller without a driver element, or a driver
// that omits iothreads, is not marked. The driver IO thread notice is
// separate and does not fill this one. The notice only names the controller
// and never shows or changes the numbers.
type missingControllerIOThreadMapping struct {
	Type  string
	Index string
}

// controllersWithoutIOThreadMapping lists controllers whose driver element
// has an iothreads mapping where a thread id or queue id is empty or not a
// non-negative whole number. Omitting the mapping, omitting the driver, or
// writing only non-negative ids is not marked. A driver iothread attribute
// does not count as the mapping. A definition that cannot be parsed, and a
// guest with no such controller, are not marked. The result never changes
// the controller and never returns the numbers.
func controllersWithoutIOThreadMapping(domainXML string) []missingControllerIOThreadMapping {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					IOThreads *struct {
						Threads []struct {
							ID     *string `xml:"id,attr"`
							Queues []struct {
								ID *string `xml:"id,attr"`
							} `xml:"queue"`
						} `xml:"iothread"`
					} `xml:"iothreads"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerIOThreadMapping
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.IOThreads == nil {
			continue
		}
		if controllerIOThreadMappingValid(controller.Driver.IOThreads.Threads) {
			continue
		}
		out = append(out, missingControllerIOThreadMapping{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}

func controllerIOThreadMappingValid(threads []struct {
	ID     *string `xml:"id,attr"`
	Queues []struct {
		ID *string `xml:"id,attr"`
	} `xml:"queue"`
}) bool {
	if len(threads) == 0 {
		return false
	}
	for _, thread := range threads {
		if !nonNegativeWhole(thread.ID) {
			return false
		}
		for _, queue := range thread.Queues {
			if !nonNegativeWhole(queue.ID) {
				return false
			}
		}
	}
	return true
}

func nonNegativeWhole(value *string) bool {
	return nonNegativeIntegerAttr(value)
}
