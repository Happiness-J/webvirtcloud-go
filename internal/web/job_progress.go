package web

import (
	"time"

	"webvirtcloud-go/internal/store"
)

// jobElapsedText reports how long a running job has been executing. A missing
// start time stays blank rather than showing a made-up duration. Finished jobs
// do not use this text; their finished time is already on the page.
func jobElapsedText(job store.Job) string {
	if job.Status != "running" || job.StartedAt.IsZero() || job.StartedAt.Unix() <= 0 {
		return ""
	}
	elapsed := time.Since(job.StartedAt)
	if elapsed < 0 {
		elapsed = 0
	}
	elapsed = elapsed.Round(time.Second)
	if elapsed < time.Second {
		return "不到 1 秒"
	}
	hours := int(elapsed / time.Hour)
	minutes := int((elapsed % time.Hour) / time.Minute)
	seconds := int((elapsed % time.Minute) / time.Second)
	switch {
	case hours > 0:
		return formatElapsedParts(hours, "小时", minutes, "分", seconds, "秒")
	case minutes > 0:
		return formatElapsedParts(minutes, "分", seconds, "秒", 0, "")
	default:
		return formatElapsedParts(seconds, "秒", 0, "", 0, "")
	}
}

func formatElapsedParts(first int, firstUnit string, second int, secondUnit string, third int, thirdUnit string) string {
	text := itoaSmall(first) + firstUnit
	if secondUnit != "" {
		text += itoaSmall(second) + secondUnit
	}
	if thirdUnit != "" {
		text += itoaSmall(third) + thirdUnit
	}
	return text
}

func itoaSmall(value int) string {
	if value < 0 {
		value = 0
	}
	if value == 0 {
		return "0"
	}
	var digits [12]byte
	i := len(digits)
	for value > 0 {
		i--
		digits[i] = byte('0' + value%10)
		value /= 10
	}
	return string(digits[i:])
}
