package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBalloonsWithoutAlias(t *testing.T) {
	if balloonsWithoutAlias(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("guest without a memory balloon was marked")
	}
	if balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><address type="pci"></address></memballoon></devices></domain>`) != nil {
		t.Fatal("omitted alias was marked")
	}
	for _, value := range []string{"balloon0", "ua-balloon", "balloon.0", "balloon_1"} {
		if balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name="`+value+`"></alias></memballoon></devices></domain>`) != nil {
			t.Fatalf("usable alias %q was marked", value)
		}
	}
	blank := balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name=""></alias></memballoon></devices></domain>`)
	if len(blank) != 1 || blank[0].Model != "virtio" {
		t.Fatalf("blank alias = %+v", blank)
	}
	missingName := balloonsWithoutAlias(`<domain><devices><memballoon model="xen"><alias></alias></memballoon></devices></domain>`)
	if len(missingName) != 1 || missingName[0].Model != "xen" {
		t.Fatalf("missing alias name = %+v", missingName)
	}
	padded := balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name=" balloon0 "></alias></memballoon></devices></domain>`)
	if len(padded) != 1 || padded[0].Model != "virtio" {
		t.Fatalf("padded alias = %+v", padded)
	}
	spaced := balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name="balloon 0"></alias></memballoon></devices></domain>`)
	if len(spaced) != 1 || spaced[0].Model != "virtio" {
		t.Fatalf("spaced alias = %+v", spaced)
	}
	slash := balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name="balloon/0"></alias></memballoon></devices></domain>`)
	if len(slash) != 1 || slash[0].Model != "virtio" {
		t.Fatalf("slash alias = %+v", slash)
	}
	unnamed := balloonsWithoutAlias(`<domain><devices><memballoon><alias name=""></alias></memballoon></devices></domain>`)
	if len(unnamed) != 1 || unnamed[0].Model != "" {
		t.Fatalf("unnamed balloon = %+v", unnamed)
	}
	mixed := balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><alias name="balloon0"></alias></memballoon><memballoon model="xen"><alias name=""></alias></memballoon><memballoon model="none"></memballoon></devices></domain>`)
	if len(mixed) != 1 || mixed[0].Model != "xen" {
		t.Fatalf("mixed = %+v", mixed)
	}
	if balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><driver iommu="on"></driver></memballoon></devices></domain>`) != nil {
		t.Fatal("model or driver was treated as an alias")
	}
	if balloonsWithoutAlias(`<domain><devices><memballoon model="virtio"><stats period="10"><alias name=""></alias></stats></memballoon></devices></domain>`) != nil {
		t.Fatal("nested alias was treated as the balloon alias")
	}
	if balloonsWithoutAlias(`<domain><devices><sound model="ich9"><alias name=""></alias></sound></devices></domain>`) != nil {
		t.Fatal("sound was marked as a balloon")
	}
	if balloonsWithoutAlias(`<domain><memballoon model="virtio"><alias name=""></alias></memballoon></domain>`) != nil {
		t.Fatal("balloon outside devices was marked")
	}
	if balloonsWithoutAlias("<not") != nil {
		t.Fatal("unreadable definition was marked")
	}
	if balloonsWithoutAlias("  ") != nil {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingBalloonAlias(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloonAliases": []missingBalloonAlias{{Model: "virtio"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonalias", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明内存气球别名", "alias", "不改气球", "data-tip", "没有写明内存气球型号", "virtio", "未写型号", "不显示别名"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	for _, secret := range []string{"ua-secret", "balloon/0", "name=\""} {
		if strings.Contains(body, secret) {
			t.Fatalf("rendered an alias via %s: %s", secret, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoonalias", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "这些内存气球已填写 alias") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "内存气球别名已由字母、数字、下划线、连字符或点组成，没有填写 alias，没有内存气球元素，或这台虚拟机的定义读不到。") {
		t.Fatal("clear state was not rendered")
	}
}
