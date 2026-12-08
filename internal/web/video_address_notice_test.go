package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVideosWithoutAddress(t *testing.T) {
	if videosWithoutAddress(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a video device was marked")
	}
	missing := videosWithoutAddress(`<domain><devices><video><model type="virtio" heads="1"></model></video></devices></domain>`)
	if len(missing) != 1 || missing[0].Model != "virtio" {
		t.Fatal("video without an address type was not marked")
	}
	blank := videosWithoutAddress(`<domain><devices><video><model type="qxl"></model><address type="  "></address></video></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "qxl" {
		t.Fatal("blank address type was not marked")
	}
	unnamed := videosWithoutAddress(`<domain><devices><video></video></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatal("video without a model or address type was not marked")
	}
	if videosWithoutAddress(`<domain><devices><video><model type="virtio" bus="pci"></model><address type="pci"></address></video></devices></domain>`) != nil {
		t.Fatal("video with an address type was marked")
	}
	mixed := videosWithoutAddress(`<domain><devices><video><model type="virtio"></model><address type="pci"></address></video><video><model type="qxl"></model></video></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "qxl" {
		t.Fatal("one unset address among addressed displays was not marked")
	}
	if videosWithoutAddress(`<domain><devices><sound model="ich9"><address type="  "></address></sound></devices></domain>`) != nil {
		t.Fatal("sound address was marked as a video")
	}
	if videosWithoutAddress("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if videosWithoutAddress("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersMissingVideoAddress(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingVideoAddresses": []missingVideoAddress{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoaddress", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明显卡地址", "address type", "不改显卡", "data-tip", "没有写明显卡型号", "virtio", "未写型号"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingvideoaddress", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些显卡没有填写 address type") {
		t.Fatal("empty data rendered the missing notice")
	}
}
