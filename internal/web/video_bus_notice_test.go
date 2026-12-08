package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutBus(t *testing.T) {
	if videosWithoutBus(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without a video device was marked")
	}
	if !videosWithoutBus(`<domain><devices><video><model type="virtio" vram="16384" heads="1"></model></video></devices></domain>`) {
		t.Fatal("video without a model bus was not marked")
	}
	if !videosWithoutBus(`<domain><devices><video><model type="qxl" bus="  "></model></video></devices></domain>`) {
		t.Fatal("blank model bus was not marked")
	}
	if !videosWithoutBus(`<domain><devices><video><model type="vga" bus="other"></model></video></devices></domain>`) {
		t.Fatal("unknown model bus was not marked")
	}
	for _, bus := range []string{"virtio", "pci", "usb"} {
		if videosWithoutBus(`<domain><devices><video><model type="virtio" bus="` + bus + `"></model></video></devices></domain>`) {
			t.Fatalf("%s was marked", bus)
		}
	}
	if !videosWithoutBus(`<domain><devices><video><model type="virtio" bus="pci"></model></video><video><model type="qxl"></model></video></devices></domain>`) {
		t.Fatal("one unset bus among known buses was not marked")
	}
	if videosWithoutBus(`<domain><devices><video><model bus="pci"></model></video></devices></domain>`) {
		t.Fatal("known bus without a model type was marked")
	}
	if videosWithoutBus("<not") {
		t.Fatal("unreadable XML was marked")
	}
	if videosWithoutBus("  ") {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVideoBus(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoBus": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideobus", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡总线", "bus", "virtio", "pci", "usb", "不改显卡", "data-tip", "没有写明显卡型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideobus", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这台虚拟机已有显卡，但没有把 model bus") {
		t.Fatal("empty data rendered the missing notice")
	}
}
