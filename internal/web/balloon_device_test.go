package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestMissingMemoryBalloon(t *testing.T) {
	none := `<domain><devices><memballoon model="none"/></devices></domain>`
	got := missingMemoryBalloon(none)
	if got == nil || got.Model != "none" {
		t.Fatalf("disabled balloon = %#v", got)
	}
	if missingMemoryBalloon(`<domain><devices></devices></domain>`) == nil {
		t.Fatal("definition without a balloon was not marked")
	}
	if missingMemoryBalloon(`<domain><devices><memballoon model="virtio"/></devices></domain>`) != nil {
		t.Fatal("virtio balloon was marked")
	}
	if missingMemoryBalloon(`<domain><devices><memballoon/></devices></domain>`) != nil {
		t.Fatal("default balloon model was marked")
	}
	xen := missingMemoryBalloon(`<domain><devices><memballoon model="xen"/></devices></domain>`)
	if xen == nil || xen.Model != "xen" {
		t.Fatalf("non-virtio balloon = %#v", xen)
	}
	if missingMemoryBalloon("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if missingMemoryBalloon("") != nil {
		t.Fatal("empty definition was listed")
	}
}

func TestVMDetailRendersMissingMemoryBalloon(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"MissingBalloon": &memoryBalloon{Model: "none"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoon", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气球没有开启", "none", "空闲内存", "不添加"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "missingballoon", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已开启 virtio 内存气球") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBalloonWithoutAutodeflate(t *testing.T) {
	off := balloonWithoutAutodeflate(`<domain><devices><memballoon model="virtio" autodeflate="off"/></devices></domain>`)
	if off == nil || off.Value != "off" {
		t.Fatalf("autodeflate off = %#v", off)
	}
	blank := balloonWithoutAutodeflate(`<domain><devices><memballoon model="virtio"/></devices></domain>`)
	if blank == nil || blank.Value != "" {
		t.Fatalf("missing autodeflate = %#v", blank)
	}
	padded := balloonWithoutAutodeflate(`<domain><devices><memballoon model="virtio" autodeflate=" OFF "/></devices></domain>`)
	if padded == nil || padded.Value != "off" {
		t.Fatalf("padded autodeflate = %#v", padded)
	}
	deflate := balloonWithoutAutodeflate(`<domain><devices><memballoon model=" VIRTIO " autodeflate="default"/></devices></domain>`)
	if deflate == nil || deflate.Value != "default" {
		t.Fatalf("non-on autodeflate = %#v", deflate)
	}
	if balloonWithoutAutodeflate(`<domain><devices><memballoon model="virtio" autodeflate="on"/></devices></domain>`) != nil {
		t.Fatal("autodeflate on was marked")
	}
	if balloonWithoutAutodeflate(`<domain><devices><memballoon model="virtio" autodeflate="ON"/></devices></domain>`) != nil {
		t.Fatal("uppercase autodeflate on was marked")
	}
	if balloonWithoutAutodeflate(`<domain><devices><memballoon model="none"/></devices></domain>`) != nil {
		t.Fatal("disabled balloon was marked")
	}
	if balloonWithoutAutodeflate(`<domain><devices><memballoon model="xen"/></devices></domain>`) != nil {
		t.Fatal("non-virtio balloon was marked")
	}
	if balloonWithoutAutodeflate(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing balloon was marked")
	}
	if balloonWithoutAutodeflate("<not") != nil {
		t.Fatal("invalid XML was marked")
	}
	if balloonWithoutAutodeflate("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBalloonWithoutAutodeflate(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BalloonAutodeflate": &balloonAutodeflate{Value: "off"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonautodeflate", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气球没有自动收缩", "autodeflate", "空闲页", "不改气球", "data-tip", "<code>off</code>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonautodeflate", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已打开自动收缩") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBalloonWithoutFreePageReporting(t *testing.T) {
	off := balloonWithoutFreePageReporting(`<domain><devices><memballoon model="virtio" freePageReporting="off"/></devices></domain>`)
	if off == nil || off.Value != "off" {
		t.Fatalf("freePageReporting off = %#v", off)
	}
	blank := balloonWithoutFreePageReporting(`<domain><devices><memballoon model="virtio"/></devices></domain>`)
	if blank == nil || blank.Value != "" {
		t.Fatalf("missing freePageReporting = %#v", blank)
	}
	padded := balloonWithoutFreePageReporting(`<domain><devices><memballoon model="virtio" freePageReporting=" OFF "/></devices></domain>`)
	if padded == nil || padded.Value != "off" {
		t.Fatalf("padded freePageReporting = %#v", padded)
	}
	other := balloonWithoutFreePageReporting(`<domain><devices><memballoon model=" VIRTIO " freePageReporting="default"/></devices></domain>`)
	if other == nil || other.Value != "default" {
		t.Fatalf("non-on freePageReporting = %#v", other)
	}
	if balloonWithoutFreePageReporting(`<domain><devices><memballoon model="virtio" freePageReporting="on"/></devices></domain>`) != nil {
		t.Fatal("freePageReporting on was marked")
	}
	if balloonWithoutFreePageReporting(`<domain><devices><memballoon model="virtio" freePageReporting="ON"/></devices></domain>`) != nil {
		t.Fatal("uppercase freePageReporting on was marked")
	}
	if balloonWithoutFreePageReporting(`<domain><devices><memballoon model="none" freePageReporting="off"/></devices></domain>`) != nil {
		t.Fatal("model none was marked")
	}
	if balloonWithoutFreePageReporting(`<domain><devices><memballoon model="xen" freePageReporting="off"/></devices></domain>`) != nil {
		t.Fatal("non-virtio balloon was marked")
	}
	if balloonWithoutFreePageReporting(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing balloon was marked")
	}
	if balloonWithoutFreePageReporting("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if balloonWithoutFreePageReporting("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBalloonWithoutFreePageReporting(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BalloonFreePage": &balloonFreePageReporting{Value: "off"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonfreepage", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气泡没有空闲页上报", "freePageReporting", "空闲页", "不改气球", "data-tip", "<code>off</code>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonfreepage", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已打开空闲页上报") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBalloonWithoutStatsPeriod(t *testing.T) {
	blank := balloonWithoutStatsPeriod(`<domain><devices><memballoon model="virtio"/></devices></domain>`)
	if blank == nil || blank.Value != "" {
		t.Fatalf("missing period = %#v", blank)
	}
	emptyStats := balloonWithoutStatsPeriod(`<domain><devices><memballoon model="virtio"><stats/></memballoon></devices></domain>`)
	if emptyStats == nil || emptyStats.Value != "" {
		t.Fatalf("stats without period = %#v", emptyStats)
	}
	whitespace := balloonWithoutStatsPeriod(`<domain><devices><memballoon model="virtio"><stats period="  "/></memballoon></devices></domain>`)
	if whitespace == nil || whitespace.Value != "" {
		t.Fatalf("blank period = %#v", whitespace)
	}
	defaultModel := balloonWithoutStatsPeriod(`<domain><devices><memballoon/></devices></domain>`)
	if defaultModel == nil || defaultModel.Value != "" {
		t.Fatalf("default virtio model = %#v", defaultModel)
	}
	if balloonWithoutStatsPeriod(`<domain><devices><memballoon model="virtio"><stats period="10"/></memballoon></devices></domain>`) != nil {
		t.Fatal("filled period was marked")
	}
	if balloonWithoutStatsPeriod(`<domain><devices><memballoon model=" VIRTIO "><stats period=" 5 "/></memballoon></devices></domain>`) != nil {
		t.Fatal("padded period was marked")
	}
	if balloonWithoutStatsPeriod(`<domain><devices><memballoon model="virtio"><stats period="0"/></memballoon></devices></domain>`) != nil {
		t.Fatal("explicit zero period was marked")
	}
	if balloonWithoutStatsPeriod(`<domain><devices><memballoon model="none"/></devices></domain>`) != nil {
		t.Fatal("model none was marked")
	}
	if balloonWithoutStatsPeriod(`<domain><devices><memballoon model="xen"/></devices></domain>`) != nil {
		t.Fatal("non-virtio balloon was marked")
	}
	if balloonWithoutStatsPeriod(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing balloon was marked")
	}
	if balloonWithoutStatsPeriod("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if balloonWithoutStatsPeriod("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBalloonWithoutStatsPeriod(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BalloonStatsPeriod": &balloonStatsPeriod{},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonstatsperiod", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气泡没有统计周期", "period", "统计", "不改气球", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloonstatsperiod", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已填写统计周期") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBalloonWithoutDeflateOnOOM(t *testing.T) {
	off := balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"><driver deflate-on-oom="off"/></memballoon></devices></domain>`)
	if off == nil || off.Value != "off" {
		t.Fatalf("deflate-on-oom off = %#v", off)
	}
	blank := balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"/></devices></domain>`)
	if blank == nil || blank.Value != "" {
		t.Fatalf("missing deflate-on-oom = %#v", blank)
	}
	padded := balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"><driver deflate-on-oom=" OFF "/></memballoon></devices></domain>`)
	if padded == nil || padded.Value != "off" {
		t.Fatalf("padded deflate-on-oom = %#v", padded)
	}
	other := balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model=" VIRTIO "><driver deflate-on-oom="default"/></memballoon></devices></domain>`)
	if other == nil || other.Value != "default" {
		t.Fatalf("non-on deflate-on-oom = %#v", other)
	}
	emptyDriver := balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"><driver/></memballoon></devices></domain>`)
	if emptyDriver == nil || emptyDriver.Value != "" {
		t.Fatalf("empty driver = %#v", emptyDriver)
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio" autodeflate="on"><driver deflate-on-oom="off"/></memballoon></devices></domain>`) == nil {
		t.Fatal("autodeflate on did not still mark a missing deflate-on-oom")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"><driver deflate-on-oom="on"/></memballoon></devices></domain>`) != nil {
		t.Fatal("deflate-on-oom on was marked")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="virtio"><driver deflate-on-oom="ON"/></memballoon></devices></domain>`) != nil {
		t.Fatal("uppercase deflate-on-oom on was marked")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon/></devices></domain>`) == nil {
		t.Fatal("default virtio model was not marked")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="none"><driver deflate-on-oom="off"/></memballoon></devices></domain>`) != nil {
		t.Fatal("model none was marked")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices><memballoon model="xen"><driver deflate-on-oom="off"/></memballoon></devices></domain>`) != nil {
		t.Fatal("non-virtio balloon was marked")
	}
	if balloonWithoutDeflateOnOOM(`<domain><devices></devices></domain>`) != nil {
		t.Fatal("missing balloon was marked")
	}
	if balloonWithoutDeflateOnOOM("<not") != nil {
		t.Fatal("unreadable XML was marked")
	}
	if balloonWithoutDeflateOnOOM("  ") != nil {
		t.Fatal("blank XML was marked")
	}
}

func TestVMDetailRendersBalloonWithoutDeflateOnOOM(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BalloonDeflateOnOOM": &balloonDeflateOnOOM{Value: "off"},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloondeflateonoom", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"内存气泡没有在内存不足时收缩", "deflate-on-oom", "交还", "不改气泡", "data-tip", "<code>off</code>"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "balloondeflateonoom", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "已在内存不足时收缩") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
