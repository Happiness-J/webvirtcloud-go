package web

import (
	"fmt"
	"net/http"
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
