package web

import (
	"encoding/xml"
	"io"
	"strings"
)

// missingDiskStatisticInterval is a data disk whose driver statistic
// interval is present but empty or not a non-negative integer. An omitted
// interval attribute is not marked, and neither is an optical disk. The
// metadata cache limit is separate and does not fill this one. The notice
// only names the disk, never shows the interval, and never changes the disk.
type missingDiskStatisticInterval struct {
	Target string
	Source string
}

// disksWithoutStatisticInterval lists data disks that have a driver
// statistics statistic interval whose value is empty or not a non-negative
// integer. A disk without the interval attribute, and an optical disk, are
// not marked. The metadata cache limit does not count as the interval. An
// interval on another device, on a nested child, on a backing driver, or on
// a disk outside devices, is not this value. A definition that cannot be
// parsed, and a guest with no such disk, are not marked. The result never
// shows the interval and never changes a disk.
func disksWithoutStatisticInterval(domainXML string) []missingDiskStatisticInterval {
	if strings.TrimSpace(domainXML) == "" {
		return nil
	}
	decoder := xml.NewDecoder(strings.NewReader(domainXML))
	var out []missingDiskStatisticInterval
	var stack []string
	var device, target, source string
	var invalid bool
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			return out
		}
		if err != nil {
			return nil
		}
		switch node := token.(type) {
		case xml.StartElement:
			stack = append(stack, node.Name.Local)
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				device, _ = attrValue(node.Attr, "device")
				target, source = "", ""
				invalid = false
			}
			if statisticIntervalSource(stack) && source == "" {
				for _, name := range []string{"file", "dev", "name"} {
					if value, ok := attrValue(node.Attr, name); ok && strings.TrimSpace(value) != "" {
						source = value
						break
					}
				}
			}
			if statisticIntervalTarget(stack) {
				if value, ok := attrValue(node.Attr, "dev"); ok && target == "" {
					target = value
				}
			}
			if statisticInterval(stack) && dataDiskKind(device) {
				value, ok := attrValue(node.Attr, "interval")
				if ok && !nonNegativeInteger(value) {
					invalid = true
				}
			}
		case xml.EndElement:
			if len(stack) == 0 || stack[len(stack)-1] != node.Name.Local {
				return nil
			}
			if node.Name.Local == "disk" && parentName(stack) == "devices" {
				if invalid {
					out = append(out, missingDiskStatisticInterval{
						Target: strings.TrimSpace(target),
						Source: strings.TrimSpace(source),
					})
				}
				device, target, source = "", "", ""
				invalid = false
			}
			stack = stack[:len(stack)-1]
		}
	}
}

func statisticIntervalSource(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "source" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func statisticIntervalTarget(stack []string) bool {
	return len(stack) >= 3 && stack[len(stack)-1] == "target" && stack[len(stack)-2] == "disk" && stack[len(stack)-3] == "devices"
}

func statisticInterval(stack []string) bool {
	return len(stack) >= 5 && stack[len(stack)-1] == "statistic" && stack[len(stack)-2] == "statistics" && stack[len(stack)-3] == "driver" && stack[len(stack)-4] == "disk" && stack[len(stack)-5] == "devices"
}
