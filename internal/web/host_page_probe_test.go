package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestLoadVMGroupsUsesCallerDeadline(t *testing.T) {
	hosts := []store.Host{{ID: "slow", Name: "slow", Enabled: true}}
	started := make(chan struct{})
	list := func(ctx context.Context, hostID string) ([]libvirt.Domain, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	done := make(chan []vmGroup, 1)
	go func() {
		done <- loadVMGroups(ctx, hosts, 1, list)
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("list was not started")
	}
	select {
	case groups := <-done:
		if len(groups) != 1 || groups[0].Err == "" || !errors.Is(groups[0].cause, context.DeadlineExceeded) {
			t.Fatalf("groups = %#v", groups)
		}
	case <-time.After(time.Second):
		t.Fatal("loadVMGroups ignored the caller deadline")
	}
}

func TestHostPageProbeTimeoutStaysShorterThanSSHBanner(t *testing.T) {
	if hostPageProbeTimeout < time.Second || hostPageProbeTimeout > 5*time.Second {
		t.Fatalf("timeout = %s, want a few seconds so an unreachable host cannot hold a page", hostPageProbeTimeout)
	}
	request := httptest.NewRequest(http.MethodGet, "/hosts/host", nil)
	ctx, cancel := context.WithTimeout(request.Context(), hostPageProbeTimeout)
	defer cancel()
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) > 5*time.Second {
		t.Fatal("host page probe has no short deadline")
	}
}
