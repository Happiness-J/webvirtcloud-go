package web

import (
	"encoding/xml"
	"fmt"
	"strings"

	"webvirtcloud-go/internal/command"
)

type guestDeviceState struct {
	RNG      bool
	Panic    bool
	Watchdog string
}

func parseGuestDevices(xmlText string) guestDeviceState {
	state, _ := parseGuestDeviceState(xmlText)
	return state
}

func parseGuestDeviceState(xmlText string) (guestDeviceState, bool) {
	var parsed struct {
		Devices struct {
			RNGs []struct {
				Model string `xml:"model,attr"`
			} `xml:"rng"`
			Watchdogs []struct {
				Action string `xml:"action,attr"`
			} `xml:"watchdog"`
			Panics []struct{} `xml:"panic"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return guestDeviceState{}, false
	}
	state := guestDeviceState{RNG: len(parsed.Devices.RNGs) > 0, Panic: len(parsed.Devices.Panics) > 0}
	if len(parsed.Devices.Watchdogs) > 0 {
		state.Watchdog = parsed.Devices.Watchdogs[0].Action
		if state.Watchdog == "" {
			state.Watchdog = "reset"
		}
	}
	return state, true
}

// blankRNGBackend is an RNG device whose backend model was left empty.
// A guest with no RNG is a different notice and is not listed here. A
// definition that cannot be parsed is not marked. The result never changes
// the RNG device.
type blankRNGBackend struct {
	Model string
}

// rngsWithoutBackendModel lists RNG devices that already exist but do not
// fill the backend model. A missing backend, a backend without a model, and
// a blank model are marked. Any non-blank model is treated as filled in and
// is not marked. A guest with no RNG, and a definition that cannot be parsed,
// are not marked. The result never changes an RNG device.
func rngsWithoutBackendModel(xmlText string) []blankRNGBackend {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			RNGs []struct {
				Model   string `xml:"model,attr"`
				Backend *struct {
					Model string `xml:"model,attr"`
				} `xml:"backend"`
			} `xml:"rng"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []blankRNGBackend
	for _, item := range parsed.Devices.RNGs {
		model := ""
		if item.Backend != nil {
			model = strings.TrimSpace(item.Backend.Model)
		}
		if model != "" {
			continue
		}
		out = append(out, blankRNGBackend{Model: strings.ToLower(strings.TrimSpace(item.Model))})
	}
	return out
}

func rngArgs(vm string, add bool) ([]string, error) {
	if err := command.ValidateActionOperandPublic(vm); err != nil {
		return nil, fmt.Errorf("虚拟机名称无效")
	}
	if add {
		return []string{vm, "--add-device", "--rng", "/dev/urandom"}, nil
	}
	return []string{vm, "--remove-device", "--rng", "1"}, nil
}

func watchdogArgs(vm, action string, add bool) ([]string, error) {
	if err := command.ValidateActionOperandPublic(vm); err != nil || !validWatchdogAction(action) {
		return nil, fmt.Errorf("看门狗参数无效")
	}
	if add {
		return []string{vm, "--add-device", "--watchdog", "i6300esb,action=" + action}, nil
	}
	return []string{vm, "--remove-device", "--watchdog", "1"}, nil
}

func validWatchdogAction(value string) bool {
	return value == "reset" || value == "shutdown" || value == "none"
}

func watchdogLabel(action string) string {
	switch action {
	case "reset":
		return "超时后重启"
	case "shutdown":
		return "超时后关机"
	case "none":
		return "超时后仅告警"
	default:
		return "未配置"
	}
}

// watchdogActionNames are the timeout actions libvirt documents for a
// watchdog. Anything else, including a blank action, is treated as unset.
var watchdogActionNames = map[string]struct{}{
	"reset": {}, "shutdown": {}, "poweroff": {}, "pause": {}, "dump": {}, "none": {},
}

// blankWatchdogAction is a watchdog whose timeout action was left empty.
// A missing watchdog is a different notice and is not listed here. A
// definition that cannot be parsed is not marked. The result never changes
// the watchdog.
type blankWatchdogAction struct {
	Model string
}

// watchdogsWithoutAction lists watchdogs that already exist but do not name
// a timeout action. A missing action, a blank action, and an action outside
// the documented set are marked. A guest with no watchdog, and a definition
// that cannot be parsed, are not marked. The result never changes a watchdog.
func watchdogsWithoutAction(xmlText string) []blankWatchdogAction {
	if strings.TrimSpace(xmlText) == "" {
		return nil
	}
	var parsed struct {
		Devices struct {
			Watchdogs []struct {
				Model  string `xml:"model,attr"`
				Action string `xml:"action,attr"`
			} `xml:"watchdog"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(xmlText), &parsed); err != nil {
		return nil
	}
	var out []blankWatchdogAction
	for _, item := range parsed.Devices.Watchdogs {
		action := strings.ToLower(strings.TrimSpace(item.Action))
		if _, ok := watchdogActionNames[action]; ok {
			continue
		}
		out = append(out, blankWatchdogAction{Model: strings.ToLower(strings.TrimSpace(item.Model))})
	}
	return out
}
