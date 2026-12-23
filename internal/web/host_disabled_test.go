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
	for _, want := range []string{"主机已禁用", "启用后才能读取", "存储池和卷", "不是存储连接失败"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "虚拟机") {
		t.Fatal("storage page described the disabled host as a VM conflict")
	}
	if strings.Contains(body, "无法读取存储池") {
		t.Fatal("disabled host was presented as a storage connection failure")
	}
	vm := httptest.NewRecorder()
	server.renderHostDisabled(vm, httptest.NewRequest(http.MethodGet, "/hosts/host/vms/web", nil))
	if !strings.Contains(vm.Body.String(), "虚拟机") || strings.Contains(vm.Body.String(), "存储池和卷") {
		t.Fatal("VM page lost its disabled-host message")
	}
	network := httptest.NewRecorder()
	server.renderHostDisabled(network, httptest.NewRequest(http.MethodGet, "/hosts/host/networks", nil))
	body = network.Body.String()
	for _, want := range []string{"主机已禁用", "启用后才能读取", "虚拟网络", "不是网络连接失败"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
	if strings.Contains(body, "存储池和卷") || strings.Contains(body, "无法读取虚拟网络") {
		t.Fatal("disabled network page used storage or connection-failure wording")
	}
}
