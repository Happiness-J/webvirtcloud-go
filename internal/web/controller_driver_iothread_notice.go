package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingControllerDriverIOThread is a controller that names driver iothread
// but does not set it to a positive integer. A controller without a driver
// element, or a driver that omits iothread, is not marked. The event file
// descriptor notice is separate and does not fill this one. The notice only
// names the controller and never shows or changes the thread number.
type missingControllerDriverIOThread struct {
	Type  string
	Index string
}

// controllersWithoutDriverIOThread lists controllers whose driver element has
// an iothread attribute that is empty or not a positive whole number. Omitting
// the attribute, omitting the driver, or writing a positive integer is not
// marked. An event file descriptor switch does not count as the driver IO
// thread. A definition that cannot be parsed, and a guest with no such
// controller, are not marked. The result never changes the controller and
// never returns the thread number.
func controllersWithoutDriverIOThread(domainXML string) []missingControllerDriverIOThread {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Controllers []struct {
				Type   string `xml:"type,attr"`
				Index  string `xml:"index,attr"`
				Driver *struct {
					IOThread *string `xml:"iothread,attr"`
				} `xml:"driver"`
			} `xml:"controller"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingControllerDriverIOThread
	for _, controller := range domain.Devices.Controllers {
		if controller.Driver == nil || controller.Driver.IOThread == nil {
			continue
		}
		value, err := strconv.ParseUint(strings.TrimSpace(*controller.Driver.IOThread), 10, 64)
		if err == nil && value > 0 {
			continue
		}
		out = append(out, missingControllerDriverIOThread{
			Type:  strings.TrimSpace(controller.Type),
			Index: strings.TrimSpace(controller.Index),
		})
	}
	return out
}
