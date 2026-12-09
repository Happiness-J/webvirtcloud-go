package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskReservation is a data disk that does not name a persistent
// reservation. The shared disk then has no reservation. The source and
// lease notices are separate and do not fill this one. Optical disks are
// not included. The notice only names the disk and never changes it.
type missingDiskReservation struct {
	Target string
	Source string
}

// disksWithoutReservation lists data disks whose source reservations do not
// fill managed or a reservation source. An empty reservations element is
// not a reservation. Optical disks are not included. A known disk source or
// lease does not count as the reservation. A definition that cannot be
// parsed, and a guest with no data disk, are not marked. The result never
// changes a disk.
func disksWithoutReservation(domainXML string) []missingDiskReservation {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device string `xml:"device,attr"`
				Source struct {
					File         string `xml:"file,attr"`
					Dev          string `xml:"dev,attr"`
					Name         string `xml:"name,attr"`
					Reservations struct {
						Managed string `xml:"managed,attr"`
						Source  struct {
							Type string `xml:"type,attr"`
							Path string `xml:"path,attr"`
						} `xml:"source"`
					} `xml:"reservations"`
				} `xml:"source"`
				Target struct {
					Dev string `xml:"dev,attr"`
				} `xml:"target"`
			} `xml:"disk"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingDiskReservation
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind == "cdrom" || (kind != "" && kind != "disk" && kind != "lun") {
			continue
		}
		reservation := disk.Source.Reservations
		if strings.TrimSpace(reservation.Managed) != "" || strings.TrimSpace(reservation.Source.Type) != "" || strings.TrimSpace(reservation.Source.Path) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskReservation{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
