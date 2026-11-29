package web

import (
	"encoding/xml"
	"strings"
)

// firmwareMismatch is set when a VM still uses BIOS while the OS recorded at
// creation recommends UEFI. Linux and Windows recommend UEFI. Generic and BSD
// recommend BIOS, so they are not a mismatch. The marker never changes firmware.
type firmwareMismatch struct {
	OS        string
	Current   string
	Recommend string
}

func firmwareOSMismatch(domainXML string) *firmwareMismatch {
	var domain struct {
		Metadata struct {
			Inner string `xml:",innerxml"`
		} `xml:"metadata"`
		OS struct {
			Type struct {
				Machine string `xml:"machine,attr"`
				Value   string `xml:",chardata"`
			} `xml:"type"`
		} `xml:"os"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	profile := recommendUEFIProfile(domain.Metadata.Inner, domain.OS.Type.Value, domain.OS.Type.Machine)
	if profile == "" {
		return nil
	}
	if domainUsesUEFI(domainXML) {
		return nil
	}
	return &firmwareMismatch{OS: profile, Current: "BIOS", Recommend: "UEFI"}
}

func recommendUEFIProfile(parts ...string) string {
	var tokens []string
	for _, part := range parts {
		tokens = append(tokens, strings.FieldsFunc(strings.ToLower(part), func(r rune) bool {
			return (r < 'a' || r > 'z') && (r < '0' || r > '9')
		})...)
	}
	for _, token := range tokens {
		switch token {
		case "linux2022", "linux":
			return "Linux"
		case "win2k22", "win11", "win10", "windows":
			return "Windows"
		}
	}
	return ""
}

func domainUsesUEFI(domainXML string) bool {
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var inOS, inLoader, inNVRAM bool
	var firmware, loaderType, loaderPath, nvram string
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		switch node := token.(type) {
		case xml.StartElement:
			switch node.Name.Local {
			case "os":
				inOS = true
				for _, attr := range node.Attr {
					if attr.Name.Local == "firmware" {
						firmware = attr.Value
					}
				}
			case "loader":
				if inOS {
					inLoader = true
					for _, attr := range node.Attr {
						if attr.Name.Local == "type" {
							loaderType = attr.Value
						}
					}
				}
			case "nvram":
				if inOS {
					inNVRAM = true
				}
			}
		case xml.CharData:
			if inLoader {
				loaderPath += string(node)
			}
			if inNVRAM {
				nvram += string(node)
			}
		case xml.EndElement:
			switch node.Name.Local {
			case "os":
				inOS = false
			case "loader":
				inLoader = false
			case "nvram":
				inNVRAM = false
			}
		}
	}
	if strings.EqualFold(strings.TrimSpace(firmware), "efi") || strings.EqualFold(strings.TrimSpace(loaderType), "pflash") {
		return true
	}
	if strings.Contains(strings.ToLower(loaderPath), "efi") || strings.TrimSpace(nvram) != "" {
		return true
	}
	return false
}
