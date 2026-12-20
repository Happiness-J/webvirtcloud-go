package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidBootloaderArgs reports that a readable domain bootloader_args element
// is present, but its text is empty. An omitted bootloader_args element is not
// marked. The bootloader is separate and does not fill this one. The notice
// never shows the arguments and never changes the bootloader.
func invalidBootloaderArgs(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var argsText strings.Builder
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
			if bootloaderArgsElement(stack) {
				argsText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && bootloaderArgsElement(stack) {
				argsText.Write(node)
			}
		case xml.EndElement:
			if reading && bootloaderArgsElement(stack) {
				if strings.TrimSpace(argsText.String()) == "" {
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

func bootloaderArgsElement(stack []string) bool {
	return len(stack) == 2 && stack[0] == "domain" && stack[1] == "bootloader_args"
}
