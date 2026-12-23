package web

import (
	"errors"
	"net/http"
	"strings"

	"webvirtcloud-go/internal/libvirt"
)

func hostDisabled(err error) bool {
	return errors.Is(err, libvirt.ErrHostDisabled)
}

func disabledHostResponse(err error) (int, string, string, bool) {
	if !hostDisabled(err) {
		return 0, "", "", false
	}
	return http.StatusConflict, "host_disabled", "The host is disabled", true
}

func (s *Server) renderHostDisabled(w http.ResponseWriter, r *http.Request) {
	s.renderError(w, r, http.StatusConflict, "主机已禁用", disabledHostMessage(r))
}

func disabledHostMessage(r *http.Request) string {
	if strings.Contains(r.URL.Path, "/storage") {
		return "这台主机已禁用，启用后才能读取或操作它的存储池和卷。这不是存储连接失败。"
	}
	if strings.Contains(r.URL.Path, "/networks") {
		return "这台主机已禁用，启用后才能读取或操作它的虚拟网络。这不是网络连接失败。"
	}
	return "这台主机已禁用，启用后才能读取或操作它上面的虚拟机。"
}

func (s *Server) writeHostDisabledAPI(w http.ResponseWriter, r *http.Request) {
	status, code, message, _ := disabledHostResponse(libvirt.ErrHostDisabled)
	writeAPIError(w, r, status, code, message)
}
