package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskEncryptionSecret is an encrypted data disk that does not name
// the secret used to open the image. The encryption format is a separate
// notice and does not fill this one. A disk without an encryption element
// is not marked. Optical disks are not included. The notice only names the
// disk and never changes it.
type missingDiskEncryptionSecret struct {
	Target string
	Source string
}

// disksWithoutEncryptionSecret lists data disks that have an encryption
// element but do not fill secret type or uuid. A disk without encryption is
// not marked. Optical disks are not included. A known encryption format
// does not count as the secret. A definition that cannot be parsed, and a
// guest with no encrypted data disk, are not marked. The result never
// changes a disk.
func disksWithoutEncryptionSecret(domainXML string) []missingDiskEncryptionSecret {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device     string `xml:"device,attr"`
				Encryption *struct {
					Format string `xml:"format,attr"`
					Secret struct {
						Type string `xml:"type,attr"`
						UUID string `xml:"uuid,attr"`
					} `xml:"secret"`
				} `xml:"encryption"`
				Source struct {
					File string `xml:"file,attr"`
					Dev  string `xml:"dev,attr"`
					Name string `xml:"name,attr"`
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
	var out []missingDiskEncryptionSecret
	for _, disk := range domain.Devices.Disks {
		kind := strings.ToLower(strings.TrimSpace(disk.Device))
		if kind == "cdrom" || disk.Encryption == nil {
			continue
		}
		if kind != "" && kind != "disk" && kind != "lun" {
			continue
		}
		if strings.TrimSpace(disk.Encryption.Secret.Type) != "" || strings.TrimSpace(disk.Encryption.Secret.UUID) != "" {
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskEncryptionSecret{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
