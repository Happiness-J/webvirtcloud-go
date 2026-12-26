package web

import (
	"net/http"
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
	return clipGuestText(text, guestTextLimit)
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
