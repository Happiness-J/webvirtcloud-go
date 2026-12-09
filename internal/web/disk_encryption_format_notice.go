package web

import (
	"encoding/xml"
	"strings"
)

// missingDiskEncryptionFormat is an encrypted data disk whose encryption
// format is not luks or qcow. The disk then has no usable encryption format.
// The disk format notice is separate and does not fill this one. A disk
// without an encryption element is not marked. The notice only names the
// disk and never changes it.
type missingDiskEncryptionFormat struct {
	Target string
	Source string
}

// disksWithoutEncryptionFormat lists data disks that have an encryption
// element whose format is not luks or qcow. A disk without encryption is not
// marked. Optical disks are not included. A known disk format does not count
// as the encryption format. A definition that cannot be parsed, and a guest
// with no data disk, are not marked. The result never changes a disk.
func disksWithoutEncryptionFormat(domainXML string) []missingDiskEncryptionFormat {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Disks []struct {
				Device     string `xml:"device,attr"`
				Encryption *struct {
					Format string `xml:"format,attr"`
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
	var out []missingDiskEncryptionFormat
	for _, disk := range domain.Devices.Disks {
		if strings.EqualFold(strings.TrimSpace(disk.Device), "cdrom") || disk.Encryption == nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(disk.Encryption.Format)) {
		case "luks", "qcow":
			continue
		}
		source := strings.TrimSpace(disk.Source.File)
		if source == "" {
			source = strings.TrimSpace(disk.Source.Dev)
		}
		if source == "" {
			source = strings.TrimSpace(disk.Source.Name)
		}
		out = append(out, missingDiskEncryptionFormat{Target: strings.TrimSpace(disk.Target.Dev), Source: source})
	}
	return out
}
