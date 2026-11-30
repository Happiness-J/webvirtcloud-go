package web

import "strings"

// insecureUEFIBoot reports a readable UEFI definition whose loader does not
// set secure="yes". BIOS, unrecognized firmware, and XML that cannot be read
// are not marked. The notice never changes firmware.
func insecureUEFIBoot(xmlText string) bool {
	if strings.TrimSpace(xmlText) == "" {
		return false
	}
	item := parseBootInventory(xmlText)
	if item.Firmware != "UEFI" {
		return false
	}
	// An unreadable definition also lands on the BIOS default. Only a domain
	// that actually parses as UEFI is marked, and only when secure boot is off.
	if !bootXMLParsed(xmlText) {
		return false
	}
	return item.SecureBoot != "已启用"
}
