package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidKernelCmdline reports that a readable os cmdline element is present,
// but its text is empty. An omitted cmdline element is not marked. The direct
// kernel path is separate and does not fill this one. The notice never shows
// the parameters and never changes the kernel.
func invalidKernelCmdline(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	var cmdlineText strings.Builder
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
			if kernelCmdlineElement(stack) {
				cmdlineText.Reset()
				reading = true
			}
		case xml.CharData:
			if reading && kernelCmdlineElement(stack) {
				cmdlineText.Write(node)
			}
		case xml.EndElement:
			if reading && kernelCmdlineElement(stack) {
				if strings.TrimSpace(cmdlineText.String()) == "" {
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

func kernelCmdlineElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "os" && stack[2] == "cmdline"
}
