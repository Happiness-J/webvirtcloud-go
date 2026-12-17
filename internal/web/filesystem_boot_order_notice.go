package web

import (
	"encoding/xml"
	"strings"
)

// missingFilesystemBootOrder is a filesystem that has a boot element but does
// not give it a positive integer order. The filesystem then has no usable
// boot order. An omitted boot element is not marked. The filesystem target
// is separate and does not fill this one. The notice only names the
// filesystem and never changes it.
type missingFilesystemBootOrder struct {
	Label string
}

// filesystemsWithInvalidBootOrder lists filesystems whose boot element is
// present but whose order is empty or not a positive integer. A filesystem
// that omits boot is not marked. A known target does not count as the order.
// A boot element on another device is not this value. A definition that
// cannot be parsed, and a guest with no filesystem, are not marked. The
// result never changes the filesystem.
func filesystemsWithInvalidBootOrder(domainXML string) []missingFilesystemBootOrder {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Filesystems []struct {
				Target struct {
					Dir string `xml:"dir,attr"`
				} `xml:"target"`
				Boot *struct {
					Order string `xml:"order,attr"`
				} `xml:"boot"`
			} `xml:"filesystem"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingFilesystemBootOrder
	for _, filesystem := range domain.Devices.Filesystems {
		if filesystem.Boot == nil || positiveBootOrder(filesystem.Boot.Order) {
			continue
		}
		out = append(out, missingFilesystemBootOrder{Label: strings.TrimSpace(filesystem.Target.Dir)})
	}
	return out
}
