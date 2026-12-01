package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestVirtioNICsWithoutEventIdxOff(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" event_idx="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver event_idx="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver event_idx=" OFF "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver event_idx=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver name="vhost"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver event_idx="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver event_idx="on"/></interface>
		<interface type="user"><mac address="52:54:00:00:00:02"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutEventIdxOff(xmlText)
	if len(got) != 5 {
		t.Fatalf("notices = %#v", got)
	}
	want := []openEventIdxNIC{
		{MAC: "52:54:00:11:22:33", EventIdx: ""},
		{MAC: "52:54:00:00:00:04", EventIdx: "on"},
		{MAC: "52:54:00:00:00:06", EventIdx: ""},
		{MAC: "52:54:00:00:00:07", EventIdx: ""},
		{MAC: "52:54:00:00:00:08", EventIdx: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].EventIdx != item.EventIdx {
			t.Fatalf("notice %d = %#v, want %#v", i, got[i], item)
		}
	}
	if virtioNICsWithoutEventIdxOff("  ") != nil {
		t.Fatal("blank xml")
	}
	if virtioNICsWithoutEventIdxOff("<domain>") != nil {
		t.Fatal("broken xml")
	}
}

func TestVMDetailRendersOpenEventIdxNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenEventIdxNICs": []openEventIdxNIC{{MAC: "52:54:00:11:22:33", EventIdx: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openeventidxnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有关闭事件索引", "52:54:00:11:22:33", "on", "未写 MAC", "未写明", "不改驱动", "event_idx", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "openeventidxnics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已把 event_idx 写成 off") {
		t.Fatalf("empty = %s", empty.String())
	}
}

func TestVirtioNICsWithoutPackedOnSkipPackedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" packed="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver packed="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver packed=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver packed=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver packed="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver packed="off"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutPackedOn(xmlText)
	if len(got) != 5 {
		t.Fatalf("nics = %+v", got)
	}
	want := []splitRingNIC{
		{MAC: "52:54:00:11:22:33", Packed: ""},
		{MAC: "52:54:00:00:00:04", Packed: "off"},
		{MAC: "52:54:00:00:00:06", Packed: ""},
		{MAC: "52:54:00:00:00:07", Packed: ""},
		{MAC: "52:54:00:00:00:08", Packed: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].Packed != item.Packed {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutPackedOn("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutPackedOn("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersSplitRingNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SplitRingNICs": []splitRingNIC{{MAC: "52:54:00:11:22:33", Packed: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "splitringnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡队列没有用打包模式", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改队列", "packed", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "splitringnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 packed 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutIOThreadSkipNumberedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><iothreads>2</iothreads><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" iothread="1"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver iothread="0"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver iothread=" 2 "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver iothread=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><model type="virtio"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutIOThread(xmlText)
	want := []string{"52:54:00:11:22:33", "52:54:00:00:00:04", "52:54:00:00:00:06", "52:54:00:00:00:07", ""}
	if len(got) != len(want) {
		t.Fatalf("nics = %+v", got)
	}
	for i, mac := range want {
		if got[i].MAC != mac {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutIOThread("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutIOThread("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersUnnumberedIOThreadNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UnnumberedIOThreadNICs": []unnumberedIOThreadNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unnumberediothreadnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有独立 IO 线程编号", "52:54:00:11:22:33", "未写 MAC", "不添加线程", "iothread", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unnumberediothreadnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 IO 线程编号") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutPagePerVQ(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" queues="4" page_per_vq="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver page_per_vq="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver page_per_vq=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver page_per_vq=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver page_per_vq="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver page_per_vq="off"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutPagePerVQ(xmlText)
	if len(got) != 5 {
		t.Fatalf("nics = %+v", got)
	}
	want := []sharedPageNIC{
		{MAC: "52:54:00:11:22:33", PagePerVQ: ""},
		{MAC: "52:54:00:00:00:04", PagePerVQ: "off"},
		{MAC: "52:54:00:00:00:06", PagePerVQ: ""},
		{MAC: "52:54:00:00:00:07", PagePerVQ: ""},
		{MAC: "52:54:00:00:00:08", PagePerVQ: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].PagePerVQ != item.PagePerVQ {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutPagePerVQ("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersSharedPageNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SharedPageNICs": []sharedPageNIC{{MAC: "52:54:00:11:22:33", PagePerVQ: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedpagenics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有按队列分页", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改队列", "page_per_vq", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedpagenics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 page_per_vq 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutQueueSize(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" queues="4" queue_size="256"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver queue_size=" 1024 "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver queue_size=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver queue_size="default"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver/></interface>
	</devices></domain>`
	got := virtioNICsWithoutQueueSize(xmlText)
	if len(got) != 3 {
		t.Fatalf("nics = %+v", got)
	}
	want := []string{"52:54:00:11:22:33", "52:54:00:00:00:05", "52:54:00:00:00:06"}
	for i, mac := range want {
		if got[i].MAC != mac || got[i].QueueSize != "" {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutQueueSize("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutQueueSize("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersDefaultDepthNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultDepthNICs": []defaultDepthNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdepthnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明队列深度", "52:54:00:11:22:33", "未写 MAC", "未写明", "不改队列", "queue_size", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdepthnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 queue_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutRXQueueSize(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/><driver queue_size="256"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" queues="4" rx_queue_size="256"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver rx_queue_size=" 1024 "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver rx_queue_size=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver rx_queue_size="default" tx_queue_size="512"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver/></interface>
	</devices></domain>`
	got := virtioNICsWithoutRXQueueSize(xmlText)
	if len(got) != 3 {
		t.Fatalf("nics = %+v", got)
	}
	want := []string{"52:54:00:11:22:33", "52:54:00:00:00:05", "52:54:00:00:00:06"}
	for i, mac := range want {
		if got[i].MAC != mac || got[i].RXQueueSize != "" {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutRXQueueSize("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutRXQueueSize("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersDefaultRXDepthNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultRXDepthNICs": []defaultRXDepthNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultrxdepthnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明接收队列深度", "52:54:00:11:22:33", "未写 MAC", "未写明", "不改队列", "rx_queue_size", "data-tip", "不是同一项"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultrxdepthnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 rx_queue_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutTXQueueSize(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/><driver rx_queue_size="256"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" queues="4" tx_queue_size="256"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver tx_queue_size=" 1024 "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver tx_queue_size=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver tx_queue_size="default" rx_queue_size="512"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver/></interface>
	</devices></domain>`
	got := virtioNICsWithoutTXQueueSize(xmlText)
	if len(got) != 3 {
		t.Fatalf("nics = %+v", got)
	}
	want := []string{"52:54:00:11:22:33", "52:54:00:00:00:05", "52:54:00:00:00:06"}
	for i, mac := range want {
		if got[i].MAC != mac || got[i].TXQueueSize != "" {
			t.Fatalf("nic %d = %+v", i, got[i])
		}
	}
	if virtioNICsWithoutTXQueueSize("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutTXQueueSize("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersDefaultTXDepthNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultTXDepthNICs": []defaultTXDepthNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaulttxdepthnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明发送队列深度", "52:54:00:11:22:33", "未写 MAC", "未写明", "不改队列", "tx_queue_size", "data-tip", "不是同一项"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaulttxdepthnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 tx_queue_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutIOMMU(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" iommu="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver iommu="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver iommu=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver iommu=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver iommu="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver iommu="off"/></interface>
		<iommu model="intel"/>
	</devices></domain>`
	got := virtioNICsWithoutIOMMU(xmlText)
	if len(got) != 5 {
		t.Fatalf("nics = %+v", got)
	}
	want := []untranslatedNIC{
		{MAC: "52:54:00:11:22:33", IOMMU: ""},
		{MAC: "52:54:00:00:00:04", IOMMU: "off"},
		{MAC: "52:54:00:00:00:06", IOMMU: ""},
		{MAC: "52:54:00:00:00:07", IOMMU: ""},
		{MAC: "52:54:00:00:00:08", IOMMU: "maybe"},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].IOMMU != item.IOMMU {
			t.Fatalf("nic %d = %+v, want %+v", i, got[i], item)
		}
	}
	if virtioNICsWithoutIOMMU("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutIOMMU("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersUntranslatedNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UntranslatedNICs": []untranslatedNIC{{MAC: "52:54:00:11:22:33", IOMMU: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiommunic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有打开地址翻译", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改驱动", "iommu", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noiommunic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 iommu 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutATS(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" ats="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver ats="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver ats=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver ats=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver ats="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver ats="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:09"/><model type="virtio"/><driver queues="4" name="vhost"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutATS(xmlText)
	if len(got) != 6 {
		t.Fatalf("nics = %+v", got)
	}
	want := []atsOffNIC{
		{MAC: "52:54:00:11:22:33", ATS: ""},
		{MAC: "52:54:00:00:00:04", ATS: "off"},
		{MAC: "52:54:00:00:00:06", ATS: ""},
		{MAC: "52:54:00:00:00:07", ATS: ""},
		{MAC: "52:54:00:00:00:08", ATS: "maybe"},
		{MAC: "52:54:00:00:00:09", ATS: ""},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].ATS != item.ATS {
			t.Fatalf("nic %d = %+v, want %+v", i, got[i], item)
		}
	}
	if virtioNICsWithoutATS("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutATS("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersATSOffNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"ATSOffNICs": []atsOffNIC{{MAC: "52:54:00:11:22:33", ATS: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noatsnic", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有打开地址类型服务", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改驱动", "ats", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "noatsnic", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 ats 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutHostNotifySkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" host_notify="yes"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver host_notify="  "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver event_idx="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutHostNotify(xmlText)
	if len(got) != 3 {
		t.Fatalf("notices = %#v", got)
	}
	want := []string{"52:54:00:11:22:33", "52:54:00:00:00:04", "52:54:00:00:00:05"}
	for i, mac := range want {
		if got[i].MAC != mac {
			t.Fatalf("notice %d = %#v", i, got[i])
		}
	}
	if virtioNICsWithoutHostNotify("  ") != nil {
		t.Fatal("blank xml")
	}
	if virtioNICsWithoutHostNotify("<domain>") != nil {
		t.Fatal("broken xml")
	}
}

func TestVMDetailRendersDefaultHostNotifyNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultHostNotifyNICs": []defaultHostNotifyNIC{{MAC: "52:54:00:11:22:33"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaulthostnotifynics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有写明主机通知", "52:54:00:11:22:33", "未写 MAC", "未写明", "不改驱动", "host_notify", "事件索引", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "defaulthostnotifynics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已填写 host_notify") {
		t.Fatalf("empty = %s", empty.String())
	}
}

func TestVirtioNICsWithoutRSSSkipOnAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" rss="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver rss="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver rss=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver rss=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver rss="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver rss="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:09"/><model type="virtio"/><driver queues="4" queue_size="256" name="vhost"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutRSS(xmlText)
	if len(got) != 6 {
		t.Fatalf("nics = %+v", got)
	}
	want := []rssOffNIC{
		{MAC: "52:54:00:11:22:33", RSS: ""},
		{MAC: "52:54:00:00:00:04", RSS: "off"},
		{MAC: "52:54:00:00:00:06", RSS: ""},
		{MAC: "52:54:00:00:00:07", RSS: ""},
		{MAC: "52:54:00:00:00:08", RSS: "maybe"},
		{MAC: "52:54:00:00:00:09", RSS: ""},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].RSS != item.RSS {
			t.Fatalf("nic %d = %+v, want %+v", i, got[i], item)
		}
	}
	if virtioNICsWithoutRSS("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutRSS("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersRSSOffNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"RSSOffNICs": []rssOffNIC{{MAC: "52:54:00:11:22:33", RSS: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "rssnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有打开接收扩展", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改驱动", "rss", "队列深度", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "rssnics", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 rss 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioNICsWithoutMergedRxOffSkipOffAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" mrg_rxbuf="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver mrg_rxbuf="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver mrg_rxbuf=" OFF "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver mrg_rxbuf=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver mrg_rxbuf="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver mrg_rxbuf="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:09"/><model type="virtio"/><driver host="off" guest="off" name="vhost"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutMergedRxOff(xmlText)
	if len(got) != 6 {
		t.Fatalf("nics = %+v", got)
	}
	want := []openMergedRxNIC{
		{MAC: "52:54:00:11:22:33", MergedRx: ""},
		{MAC: "52:54:00:00:00:04", MergedRx: "on"},
		{MAC: "52:54:00:00:00:06", MergedRx: ""},
		{MAC: "52:54:00:00:00:07", MergedRx: ""},
		{MAC: "52:54:00:00:00:08", MergedRx: "maybe"},
		{MAC: "52:54:00:00:00:09", MergedRx: ""},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].MergedRx != item.MergedRx {
			t.Fatalf("nic %d = %+v, want %+v", i, got[i], item)
		}
	}
	if virtioNICsWithoutMergedRxOff("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutMergedRxOff("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersOpenMergedRxNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenMergedRxNICs": []openMergedRxNIC{{MAC: "52:54:00:11:22:33", MergedRx: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openmergedrxnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有关闭合并接收", "52:54:00:11:22:33", "on", "未写 MAC", "未写明", "不改驱动", "mrg_rxbuf", "卸载", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "openmergedrxnics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已把 mrg_rxbuf 写成 off") {
		t.Fatalf("empty state missing: %s", empty.String())
	}
}

func TestVirtioNICsWithoutHashReportSkipOnAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<interface type="network"><mac address="52:54:00:11:22:33"/><model type="virtio"/></interface>
		<interface type="bridge"><mac address="52:54:00:AA:BB:CC"/><model type="virtio"/><driver name="vhost" rss="on" rss_hash_report="on"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:04"/><model type="virtio"/><driver rss_hash_report="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:05"/><model type="virtio"/><driver rss_hash_report=" ON "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:06"/><model type="virtio"/><driver rss_hash_report=" "/></interface>
		<interface type="network"><mac address="52:54:00:00:00:07"/><model type="virtio"/><driver/></interface>
		<interface type="network"><mac address="52:54:00:00:00:08"/><model type="virtio"/><driver rss_hash_report="maybe"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:01"/><model type="e1000e"/><driver rss_hash_report="off"/></interface>
		<interface type="network"><mac address="52:54:00:00:00:09"/><model type="virtio"/><driver rss="on" queues="4" name="vhost"/></interface>
	</devices></domain>`
	got := virtioNICsWithoutHashReport(xmlText)
	if len(got) != 6 {
		t.Fatalf("nics = %+v", got)
	}
	want := []hashReportOffNIC{
		{MAC: "52:54:00:11:22:33", HashReport: ""},
		{MAC: "52:54:00:00:00:04", HashReport: "off"},
		{MAC: "52:54:00:00:00:06", HashReport: ""},
		{MAC: "52:54:00:00:00:07", HashReport: ""},
		{MAC: "52:54:00:00:00:08", HashReport: "maybe"},
		{MAC: "52:54:00:00:00:09", HashReport: ""},
	}
	for i, item := range want {
		if got[i].MAC != item.MAC || got[i].HashReport != item.HashReport {
			t.Fatalf("nic %d = %+v, want %+v", i, got[i], item)
		}
	}
	if virtioNICsWithoutHashReport("  ") != nil {
		t.Fatal("blank XML was listed")
	}
	if virtioNICsWithoutHashReport("<domain>") != nil {
		t.Fatal("invalid XML was listed")
	}
}

func TestVMDetailRendersHashReportOffNICs(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"HashReportOffNICs": []hashReportOffNIC{{MAC: "52:54:00:11:22:33", HashReport: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "hashreportnics", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"网卡没有打开哈希上报", "52:54:00:11:22:33", "off", "未写 MAC", "未写明", "不改驱动", "rss_hash_report", "接收扩展", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	var empty strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&empty, "hashreportnics", pageData{Data: map[string]any{}}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(empty.String(), "都已把 rss_hash_report 写成 on") {
		t.Fatalf("empty state missing: %s", empty.String())
	}
}
