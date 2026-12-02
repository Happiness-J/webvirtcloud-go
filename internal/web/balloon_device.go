package web

import (
	"encoding/xml"
	"strings"
)

// memoryBalloon is the configured balloon device. The notice only compares
// the model and never adds a device or changes the memory size.
type memoryBalloon struct {
	Model string
}

// missingMemoryBalloon reports that a readable definition has no virtio
// balloon. The default model is virtio, so a device without a model counts
// as enabled. Model "none" and any non-virtio model are missing. A definition
// that cannot be parsed is not marked.
func missingMemoryBalloon(xmlText string) *memoryBalloon {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model string `xml:"model,attr"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return &memoryBalloon{Model: "none"}
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model == "" || model == "virtio" {
		return nil
	}
	return &memoryBalloon{Model: model}
}

// balloonWithoutAutodeflate reports a virtio balloon whose autodeflate is not
// on. Only a readable virtio balloon is marked; model none, a non-virtio
// model, a missing balloon, and a definition that cannot be parsed are not.
// A missing autodeflate attribute, or any value other than on, is marked.
// The result never changes the balloon.
type balloonAutodeflate struct {
	Value string
}

func balloonWithoutAutodeflate(xmlText string) *balloonAutodeflate {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model       string `xml:"model,attr"`
				Autodeflate string `xml:"autodeflate,attr"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return nil
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model != "" && model != "virtio" {
		return nil
	}
	value := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Autodeflate))
	if value == "on" {
		return nil
	}
	return &balloonAutodeflate{Value: value}
}

// balloonWithoutFreePageReporting reports a virtio balloon whose
// freePageReporting is not on. Only a readable virtio balloon is marked;
// model none, a non-virtio model, a missing balloon, and a definition that
// cannot be parsed are not. A missing freePageReporting attribute, or any
// value other than on, is marked. The result never changes the balloon.
type balloonFreePageReporting struct {
	Value string
}

func balloonWithoutFreePageReporting(xmlText string) *balloonFreePageReporting {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model             string `xml:"model,attr"`
				FreePageReporting string `xml:"freePageReporting,attr"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return nil
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model != "" && model != "virtio" {
		return nil
	}
	value := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.FreePageReporting))
	if value == "on" {
		return nil
	}
	return &balloonFreePageReporting{Value: value}
}

// balloonWithoutStatsPeriod reports a virtio balloon that does not set a
// stats period. Only a readable virtio balloon is marked; model none, a
// non-virtio model, a missing balloon, and a definition that cannot be
// parsed are not. A missing stats period attribute, or a blank value, is
// marked. Any non-blank period, including zero, is treated as filled in and
// is not marked. The result never changes the balloon.
type balloonStatsPeriod struct {
	Value string
}

func balloonWithoutStatsPeriod(xmlText string) *balloonStatsPeriod {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model string `xml:"model,attr"`
				Stats *struct {
					Period string `xml:"period,attr"`
				} `xml:"stats"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return nil
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model != "" && model != "virtio" {
		return nil
	}
	value := ""
	if parsed.Devices.Balloon.Stats != nil {
		value = strings.TrimSpace(parsed.Devices.Balloon.Stats.Period)
	}
	if value != "" {
		return nil
	}
	return &balloonStatsPeriod{Value: value}
}

// balloonWithoutDeflateOnOOM reports a virtio balloon whose deflate-on-oom
// driver setting is not on. Only a readable virtio balloon is marked; model
// none, a non-virtio model, a missing balloon, and a definition that cannot
// be parsed are not. A missing deflate-on-oom attribute, or any value other
// than on, is marked. The result never changes the balloon and is independent
// of whether autodeflate or free-page reporting is on.
type balloonDeflateOnOOM struct {
	Value string
}

func balloonWithoutDeflateOnOOM(xmlText string) *balloonDeflateOnOOM {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Balloon *struct {
				Model  string `xml:"model,attr"`
				Driver *struct {
					DeflateOnOOM string `xml:"deflate-on-oom,attr"`
				} `xml:"driver"`
			} `xml:"memballoon"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	if parsed.Devices.Balloon == nil {
		return nil
	}
	model := strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Model))
	if model != "" && model != "virtio" {
		return nil
	}
	value := ""
	if parsed.Devices.Balloon.Driver != nil {
		value = strings.ToLower(strings.TrimSpace(parsed.Devices.Balloon.Driver.DeflateOnOOM))
	}
	if value == "on" {
		return nil
	}
	return &balloonDeflateOnOOM{Value: value}
}
