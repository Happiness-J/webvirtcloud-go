package web

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
)

// invalidClockAdjustment reports that a readable clock wrote adjustment, but
// the value is empty or not a signed whole number and not reset. An omitted
// adjustment is not marked. The offset notice is separate and does not fill
// this one. The notice never shows the adjustment and never changes the clock.
func invalidClockAdjustment(domainXML string) bool {
	if strings.TrimSpace(domainXML) == "" {
		return false
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var stack []string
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
			if clockAdjustmentElement(stack) {
				value, ok := attrValue(node.Attr, "adjustment")
				if !ok {
					continue
				}
				offset, _ := attrValue(node.Attr, "offset")
				if !clockAdjustmentValue(offset, value) {
					return true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func clockAdjustmentElement(stack []string) bool {
	return len(stack) >= 2 && stack[len(stack)-1] == "clock" && stack[len(stack)-2] == "domain"
}

func clockAdjustmentValue(offset, value string) bool {
	text := strings.TrimSpace(value)
	if text == "reset" {
		switch strings.ToLower(strings.TrimSpace(offset)) {
		case "utc", "localtime":
			return true
		default:
			return false
		}
	}
	if text == "" || text == "+" || text == "-" {
		return false
	}
	number, err := strconv.ParseInt(text, 10, 64)
	return err == nil && signedIntegerText(text, number)
}

func signedIntegerText(text string, number int64) bool {
	canonical := strconv.FormatInt(number, 10)
	if strings.HasPrefix(text, "+") {
		canonical = "+" + canonical
	}
	return text == canonical
}
