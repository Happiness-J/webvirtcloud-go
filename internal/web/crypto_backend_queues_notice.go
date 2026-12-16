package web

import (
	"encoding/xml"
	"strconv"
	"strings"
)

// missingCryptoBackendQueues is a crypto device whose backend model is builtin
// or lkcf and whose queues attribute is present but empty or not a positive
// integer. The device then has no usable backend queue count. A device that
// omits queues is not marked. The backend model notice is separate and is not
// consulted here. The notice only names the device model and never changes
// the device.
type missingCryptoBackendQueues struct {
	Model string
}

// cryptosWithoutBackendQueues lists crypto devices that use builtin or lkcf
// and fill queues without a positive integer. A device that omits queues, a
// backend model other than those two, and a guest with no crypto element, are
// not marked. A known device model does not count as the queue count. Queues
// on a nested child, or on another device, are not this value. A definition
// that cannot be parsed is not marked, so a lookup failure is not shown as an
// unusable backend queue count. The result never changes the device.
func cryptosWithoutBackendQueues(domainXML string) []missingCryptoBackendQueues {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	var domain struct {
		Devices struct {
			Cryptos []struct {
				Model   string `xml:"model,attr"`
				Backend *struct {
					Model  *string `xml:"model,attr"`
					Queues *string `xml:"queues,attr"`
				} `xml:"backend"`
			} `xml:"crypto"`
		} `xml:"devices"`
	}
	if err := xml.Unmarshal([]byte(domainXML), &domain); err != nil {
		return nil
	}
	var out []missingCryptoBackendQueues
	for _, device := range domain.Devices.Cryptos {
		if device.Backend == nil || !cryptoBackendQueueModel(device.Backend.Model) || cryptoBackendQueues(device.Backend.Queues) {
			continue
		}
		out = append(out, missingCryptoBackendQueues{Model: strings.TrimSpace(device.Model)})
	}
	return out
}

func cryptoBackendQueueModel(value *string) bool {
	if value == nil {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(*value)) {
	case "builtin", "lkcf":
		return true
	default:
		return false
	}
}

func cryptoBackendQueues(value *string) bool {
	if value == nil {
		return true
	}
	parsed, err := strconv.ParseUint(strings.TrimSpace(*value), 10, 32)
	return err == nil && parsed > 0
}
