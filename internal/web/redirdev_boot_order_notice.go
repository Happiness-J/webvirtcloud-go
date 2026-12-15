package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingRedirdevBootOrder is a USB redirection device that has a boot
// element but does not give it a positive integer order. An omitted boot
// element is not marked. The alias notice is separate and does not fill this
// one. The notice only names the device and never changes it.
type missingRedirdevBootOrder struct {
	Label string
}

// redirdevsWithInvalidBootOrder lists USB redirection devices whose boot
// element is present but whose order is empty or not a positive integer. A
// device that omits boot is not marked. A known alias, type, or bus does not
// count as the order. A definition that cannot be parsed, and a guest with no
// such device, are not marked. The result never changes the device.
func redirdevsWithInvalidBootOrder(domainXML string) []missingRedirdevBootOrder {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Redirs []struct {
				Type string `xml:"type,attr"`
				Bus  string `xml:"bus,attr"`
				Boot *struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"redirdev"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingRedirdevBootOrder
	for _, redir := range domain.Devices.Redirs {
		if redir.Boot == nil {
			continue
		}
		if positiveBootOrder(redir.Boot.Order) {
			continue
		}
		label := strings.TrimSpace(redir.Type)
		if bus := strings.TrimSpace(redir.Bus); bus != "" {
			if label != "" {
				label += " · "
			}
			label += bus
		}
		out = append(out, missingRedirdevBootOrder{Label: label})
	}
	return out
}

// positiveBootOrder reports whether order is an unpadded positive integer.
// Zero, a leading sign, and surrounding spaces do not count.
func positiveBootOrder(order string) bool {
	if order == "" || order != strings.TrimSpace(order) || strings.HasPrefix(order, "0") {
		return false
	}
	value, err := strconv.ParseUint(order, 10, 32)
	return err == nil && value > 0
}
