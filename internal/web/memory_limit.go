package web

import (
	"encoding/xml"
	"strings"
)

// flatMemoryLimit reports that the maximum memory is not above the current
// memory. Hot-add then has no room. The notice only compares the two values
// and never changes either one. A definition that cannot be parsed, or that
// omits either value, is not marked.
type flatMemoryLimit struct {
	Current string
	Maximum string
}

func memoryWithoutHeadroom(domainXML string) *flatMemoryLimit {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var parsed struct {
		Current *struct {
			Value string `xml:",chardata"`
		} `xml:"currentMemory"`
		Maximum *struct {
			Value string `xml:",chardata"`
		} `xml:"memory"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &parsed); err != nil {
		return nil
	}
	if parsed.Current == nil || parsed.Maximum == nil {
		return nil
	}
	current := strings.TrimSpace(parsed.Current.Value)
	maximum := strings.TrimSpace(parsed.Maximum.Value)
	if current == "" || maximum == "" || current != maximum {
		return nil
	}
	return &flatMemoryLimit{Current: current, Maximum: maximum}
}
