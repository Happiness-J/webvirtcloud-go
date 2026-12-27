package web

import (
	"net/http"
	"strings"
	"unicode/utf8"
)

const guestTextLimit = 4000

func guestText(s *Server, r *http.Request, hostID, vm, kind string) string {
	var text string
	var err error
	switch kind {
	case "os":
		text, err = s.libvirt.GuestOSInfo(r.Context(), hostID, vm)
	case "hostname":
		text, err = s.libvirt.GuestHostname(r.Context(), hostID, vm)
	default:
		text, err = s.libvirt.GuestFilesystems(r.Context(), hostID, vm)
	}
	if err != nil || text == "" {
		return "guest agent 未返回信息。请安装并启动 QEMU Guest Agent，或挂载工具 ISO。"
	}
	return clipGuestText(sanitizeGuestField(kind, text), guestTextLimit)
}

// clipGuestText keeps a long guest-agent reply on the detail page without
// splitting a multibyte character. A short reply is returned unchanged.
func clipGuestText(text string, limit int) string {
	if limit < 0 || len(text) <= limit {
		return text
	}
	end := limit
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end]
}

// sanitizeGuestField keeps a hostname to one line. A path or extra line is
// not a hostname returned by the guest agent. OS and filesystem listings stay
// unchanged because they are diagnostic text, not names.
func sanitizeGuestField(kind, text string) string {
	if kind != "hostname" {
		return text
	}
	line := strings.TrimSpace(text)
	if i := strings.IndexAny(line, "\n\r"); i >= 0 {
		line = strings.TrimSpace(line[:i])
	}
	if line == "" || strings.Contains(line, "/") || strings.Contains(line, "\\") {
		return "guest agent 未返回信息。请安装并启动 QEMU Guest Agent，或挂载工具 ISO。"
	}
	return line
}
