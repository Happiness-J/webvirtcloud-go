package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidClockCatchupSlew reports that a readable timer with tickpolicy
// catchup names a catchup slew, but the value is empty or not a non-negative
// integer. An omitted catchup element, an omitted slew, or any other tick
// policy is not marked. Hash page table max page size is separate and does
// not fill this one. The notice never shows the rate and never changes the
// clock.
func invalidClockCatchupSlew(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
	catchup := false
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return false
		}
		if err != nil {
			return false
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if clockTimerElement(stack) {
				policy, ok := attrValue(node.Attr, "tickpolicy")
				catchup = ok && strings.EqualFold(strings.TrimSpace(policy), "catchup")
				continue
			}
			if !catchup || !clockCatchupElement(stack) {
				continue
			}
			value, ok := attrValue(node.Attr, "slew")
			if !ok {
				continue
			}
			if !nonNegativeIntegerText(value) {
				return true
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			if node.Name.Local == "timer" {
				catchup = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func clockTimerElement(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "timer" && stack[len(stack)-2] == "clock" && stack[len(stack)-3] == "domain"
}

func clockCatchupElement(stack []string) bool {
	return len(stack) >= 4 && stack[len(stack)-1] == "catchup" && stack[len(stack)-2] == "timer" && stack[len(stack)-3] == "clock" && stack[len(stack)-4] == "domain"
}
