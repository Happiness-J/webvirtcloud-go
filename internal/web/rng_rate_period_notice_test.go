package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestRNGsWithoutRatePeriod(t *testing.T) {
	if rngsWithoutRatePeriod(`<domain><devices></devices></domain>`) {
		t.Fatal("guest without an RNG was marked")
	}
	if rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><backend model="random"/></rng></devices></domain>`) {
		t.Fatal("RNG without a rate was marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024"/></rng></devices></domain>`) {
		t.Fatal("rate without a period was not marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period=""/></rng></devices></domain>`) {
		t.Fatal("blank period was not marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="  "/></rng></devices></domain>`) {
		t.Fatal("padded blank period was not marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="0"/></rng></devices></domain>`) {
		t.Fatal("zero period was not marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="-1"/></rng></devices></domain>`) {
		t.Fatal("negative period was not marked")
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="1.5"/></rng></devices></domain>`) {
		t.Fatal("fractional period was not marked")
	}
	if rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="" period="1000"/></rng></devices></domain>`) {
		t.Fatal("positive period with blank bytes was marked")
	}
	for _, value := range []string{"1", "1000", " 2000 "} {
		if rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="` + value + `"/></rng></devices></domain>`) {
			t.Fatalf("positive period %q was marked", value)
		}
	}
	if !rngsWithoutRatePeriod(`<domain><devices><rng model="virtio"><rate bytes="1024" period="1000"/></rng><rng model="virtio"><rate bytes="1024" period="fast"/></rng></devices></domain>`) {
		t.Fatal("a second RNG with an invalid period was not marked")
	}
	if rngsWithoutRatePeriod("<not") {
		t.Fatal("unreadable definition was marked")
	}
	if rngsWithoutRatePeriod("  ") {
		t.Fatal("blank definition was marked")
	}
}

func TestVMDetailRendersMissingRNGRatePeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingRNGRatePeriod": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngrateperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明随机数速率周期", "period", "正整数", "不改设备", "data-tip", "没有写明随机数速率", "没有写明随机数速率字节"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	quiet := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingrngrateperiod", quiet); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "速率周期已写明") {
		t.Fatalf("quiet state missing: %s", rendered.String())
	}
}
