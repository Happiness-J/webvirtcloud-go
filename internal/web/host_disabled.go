package web

import (
	"errors"
	"net/http"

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
	s.renderError(w, r, http.StatusConflict, "主机已禁用", "这台主机已禁用，启用后才能读取或操作它上面的虚拟机。")
}

func (s *Server) writeHostDisabledAPI(w http.ResponseWriter, r *http.Request) {
	status, code, message, _ := disabledHostResponse(libvirt.ErrHostDisabled)
	writeAPIError(w, r, status, code, message)
}
