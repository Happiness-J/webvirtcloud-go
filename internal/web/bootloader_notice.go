package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidBootloader reports that a readable domain bootloader element is
// present, but its text is empty. An omitted bootloader element is not marked.
// The shim is separate and does not fill this one. The notice never shows the
// path and never changes the bootloader.
func invalidBootloader(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var bootloaderText strings.Builder
	reading := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if bootloaderElement(stack) {
				bootloaderText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && bootloaderElement(stack) {
				bootloaderText.Write(node)
			}
		case xml.EndElement:
			if reading && bootloaderElement(stack) {
				if strings.TrimSpace(bootloaderText.String()) == "" {
					return true
				}
				reading = false
			}
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
	return false
}

func bootloaderElement(stack []string) bool {
	return len(stack) == 2 && stack[0] == "domain" && stack[1] == "bootloader"
}
