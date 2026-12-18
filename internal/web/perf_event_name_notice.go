package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// invalidPerfEventName reports that a readable perf element wrote an event
// name, but the value is empty or not a schema event name. An omitted event
// element, or an omitted name attribute, is not marked. The keywrap cipher
// state notice is separate and does not fill this one. The notice never shows
// the event name and never changes performance statistics.
func invalidPerfEventName(domainXML string) bool {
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
			if perfEventElement(stack) {
				value, ok := attrValue(node.Attr, "name")
				if !ok {
					continue
				}
				if !perfEventName(value) {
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

func perfEventElement(stack []string) bool {
	return len(stack) == 3 && stack[0] == "domain" && stack[1] == "perf" && stack[2] == "event"
}

func perfEventName(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "cmt", "mbmt", "mbml", "cpu_cycles", "instructions", "cache_references", "cache_misses", "branch_instructions", "branch_misses", "bus_cycles", "stalled_cycles_frontend", "stalled_cycles_backend", "ref_cpu_cycles", "cpu_clock", "task_clock", "page_faults", "context_switches", "cpu_migrations", "page_faults_min", "page_faults_maj", "alignment_faults", "emulation_faults":
		return true
	default:
		return false
	}
}
