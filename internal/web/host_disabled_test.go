package web

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestDisabledHostIsNotAnUpstreamFailure(t *testing.T) {
	status, code, message, ok := disabledHostResponse(fmt.Errorf("list domains: %w: lab", libvirt.ErrHostDisabled))
	if !ok || status != http.StatusConflict || code != "host_disabled" || message == "" {
		t.Fatalf("disabled response = %d %s %q %v", status, code, message, ok)
	}
	if status, _, _, ok := disabledHostResponse(fmt.Errorf("virsh exited")); ok || status != 0 {
		t.Fatalf("ordinary libvirt failure was treated as disabled: %d %v", status, ok)
	}
}

func TestDisabledHostStoragePageSaysWhy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	server := &Server{log: slog.New(slog.NewTextHandler(io.Discard, nil)), tmpl: templates}
	request := httptest.NewRequest(http.MethodGet, "/hosts/host/storage", nil)
	recorder := httptest.NewRecorder()
	server.renderHostDisabled(recorder, request)
	if recorder.Code != http.StatusConflict {
		t.Fatalf("status = %d", recorder.Code)
	}
	body := recorder.Body.String()
	for _, want := range []string{"主机已禁用", "启用后才能读取"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "无法读取存储池") {
		t.Fatal("disabled host was presented as a storage connection failure")
	}
}
