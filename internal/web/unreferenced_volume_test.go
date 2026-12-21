package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestUnreferencedVolumesSkipsAttachedDisks(t *testing.T) {
	volumes := []libvirt.Volume{
		{Name: "idle.qcow2", Capacity: "20 GiB"},
		{Name: "web.qcow2", Capacity: "40 GiB"},
		{Name: ""},
	}
	usage := map[string][]volumeUsage{"web.qcow2": {{VM: "web", Target: "vda"}}}
	got := unreferencedVolumes(volumes, usage, false)
	if len(got) != 1 || got[0].Name != "idle.qcow2" || got[0].Capacity != "20 GiB" {
		t.Fatalf("unused = %#v", got)
	}
	if unreferencedVolumes(volumes, usage, true) != nil {
		t.Fatal("unknown usage still listed a volume as unreferenced")
	}
}

func TestStoragePageRendersUnreferencedVolumes(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "storage", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "SelectedPool": "images",
		"Volumes": []libvirt.Volume{}, "VolumeUsage": map[string][]volumeUsage{},
		"SharedVolumes": []sharedVolume{}, "CapacityHints": map[string]poolCapacityHint{},
		"Unreferenced": []unreferencedVolume{{Name: "idle.qcow2", Capacity: "20 GiB"}},
	}}
	var rendered strings.Builder
	if err := templates["storage"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有虚拟机引用", "idle.qcow2", "20 GiB", "不删除"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s", want)
		}
	}
}

func TestStoragePageHidesUnreferencedWhenUsageUnknown(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "storage", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Host": store.Host{ID: "host", Name: "compute"}, "SelectedPool": "images",
		"Volumes":       []libvirt.Volume{{Name: "idle.qcow2", Path: "/var/lib/libvirt/images/idle.qcow2"}},
		"VolumeUsage":   map[string][]volumeUsage{},
		"SharedVolumes": []sharedVolume{}, "CapacityHints": map[string]poolCapacityHint{},
		"Unreferenced": []unreferencedVolume{}, "UsageUnknown": true,
	}}
	var rendered strings.Builder
	if err := templates["storage"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "无法确认") {
		t.Fatal("unknown usage was not shown")
	}
	if strings.Contains(body, "都有虚拟机引用") {
		t.Fatal("unknown usage claimed every volume is referenced")
	}
}
