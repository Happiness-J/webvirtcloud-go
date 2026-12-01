package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestBlankIODisksSkipOpticalAndExplicitIO(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver name="qemu" io="native"/><source file="/images/db.qcow2"/><target dev="vdb"/></disk>
		<disk type="block" device="DISK"><driver io=" "/><source dev="/dev/sdb"/><target dev="vdc"/></disk>
		<disk type="file" device="disk"><target dev="vdd"/></disk>
		<disk type="file" device="disk"><driver io="threads"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver io="io_uring"/><source file="/images/fast.qcow2"/><target dev="vdf"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><driver name="qemu"/><target dev=""/></disk>
	</devices></domain>`
	got := blankIODisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" {
		t.Fatalf("disks = %+v", got)
	}
	if blankIODisks(`<domain><devices><disk device="disk"><driver io="native"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit io mode was listed")
	}
	if blankIODisks(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if blankIODisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankIODisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankIODisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskIO": []blankIODisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskio", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘 IO 模式留空", "vda", "/images/web.qcow2", "不改 IO"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskio", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明 IO 模式") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBlankWriteErrorDisksSkipOpticalAndExplicitPolicy(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver name="qemu" error_policy="stop"/><source file="/images/db.qcow2"/><target dev="vdb"/></disk>
		<disk type="block" device="DISK"><driver error_policy=" "/><source dev="/dev/sdb"/><target dev="vdc"/></disk>
		<disk type="file" device="disk"><target dev="vdd"/></disk>
		<disk type="file" device="disk"><driver error_policy="enospace"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver error_policy="report"/><source file="/images/fast.qcow2"/><target dev="vdf"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><driver name="qemu"/><target dev=""/></disk>
	</devices></domain>`
	got := blankWriteErrorDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" {
		t.Fatalf("disks = %+v", got)
	}
	if blankWriteErrorDisks(`<domain><devices><disk device="disk"><driver error_policy="stop"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit write-error policy was listed")
	}
	if blankWriteErrorDisks(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if blankWriteErrorDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankWriteErrorDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankWriteErrorDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskWriteError": []blankWriteErrorDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskwerror", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘写错误策略留空", "vda", "/images/web.qcow2", "不改策略", "enospace"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskwerror", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明写错误策略") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBlankZeroesDisksSkipOpticalAndExplicitMode(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver name="qemu" detect_zeroes="unmap"/><source file="/images/db.qcow2"/><target dev="vdb"/></disk>
		<disk type="block" device="DISK"><driver detect_zeroes=" "/><source dev="/dev/sdb"/><target dev="vdc"/></disk>
		<disk type="file" device="disk"><target dev="vdd"/></disk>
		<disk type="file" device="disk"><driver detect_zeroes="on"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver detect_zeroes="off"/><source file="/images/fast.qcow2"/><target dev="vdf"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><driver name="qemu"/><target dev=""/></disk>
	</devices></domain>`
	got := blankZeroesDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" {
		t.Fatalf("disks = %+v", got)
	}
	if blankZeroesDisks(`<domain><devices><disk device="disk"><driver detect_zeroes="unmap"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit zero-detection mode was listed")
	}
	if blankZeroesDisks(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if blankZeroesDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankZeroesDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankZeroesDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskZeroes": []blankZeroesDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskzeroes", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有零块检测", "vda", "/images/web.qcow2", "不改磁盘", "unmap"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskzeroes", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明零块检测") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBlankStartupDisksSkipOpticalAndExplicitPolicy(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver name="qemu"/><source file="/images/db.qcow2" startupPolicy="requisite"/><target dev="vdb"/></disk>
		<disk type="block" device="DISK"><source dev="/dev/sdb" startupPolicy=" "/><target dev="vdc"/></disk>
		<disk type="file" device="disk"><target dev="vdd"/></disk>
		<disk type="file" device="disk"><source file="/images/opt.qcow2" startupPolicy="optional"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver startupPolicy="mandatory"/><source file="/images/fast.qcow2"/><target dev="vdf"/></disk>
		<disk type="file" device="cdrom"><source file="/images/boot.iso"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><source file="/images/none.qcow2"/><target dev=""/></disk>
	</devices></domain>`
	got := blankStartupDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" {
		t.Fatalf("disks = %+v", got)
	}
	if blankStartupDisks(`<domain><devices><disk device="disk"><source file="/images/db.qcow2" startupPolicy="optional"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit startup policy was listed")
	}
	if blankStartupDisks(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if blankStartupDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankStartupDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankStartupDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskStartup": []blankStartupDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskstartup", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有启动策略", "vda", "/images/web.qcow2", "不改策略", "requisite"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskstartup", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明启动策略") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestBlankCopyOnReadDisksSkipOpticalAndExplicitMode(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda"/></disk>
		<disk type="file" device="disk"><driver name="qemu" copy_on_read="on"/><source file="/images/db.qcow2"/><target dev="vdb"/></disk>
		<disk type="block" device="DISK"><driver copy_on_read=" "/><source dev="/dev/sdb"/><target dev="vdc"/></disk>
		<disk type="file" device="disk"><target dev="vdd"/></disk>
		<disk type="file" device="disk"><driver copy_on_read="off"/><target dev="vde"/></disk>
		<disk type="file" device="disk"><driver copy_on_read="off"/><source file="/images/fast.qcow2"/><target dev="vdf"/></disk>
		<disk type="file" device="cdrom"><driver name="qemu"/><target dev="sda"/></disk>
		<disk type="file" device="disk"><driver name="qemu"/><target dev=""/></disk>
	</devices></domain>`
	got := blankCopyOnReadDisks(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdc" || got[1].Source != "/dev/sdb" || got[2].Target != "vdd" {
		t.Fatalf("disks = %+v", got)
	}
	if blankCopyOnReadDisks(`<domain><devices><disk device="disk"><driver copy_on_read="on"/><target dev="vda"/></disk></devices></domain>`) != nil {
		t.Fatal("an explicit copy-on-read mode was listed")
	}
	if blankCopyOnReadDisks(`<domain><devices><disk device="cdrom"><target dev="sda"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if blankCopyOnReadDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if blankCopyOnReadDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersBlankCopyOnReadDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"BlankDiskCopyOnRead": []blankCopyOnReadDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskcopyonread", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有打开读时复制", "vda", "/images/web.qcow2", "不改磁盘", "copy_on_read"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "blankdiskcopyonread", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已写明读时复制") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestSingleQueueVirtioDisksSkipMultiQueueAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver name="qemu" queues="1"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver queues="4"/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver queues="2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queues="1"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver queues="1"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queues="1"/><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := singleQueueVirtioDisks(xmlText)
	if len(got) != 2 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].Queues != 1 || got[1].Target != "vdb" || got[1].Source != "/images/db.qcow2" || got[1].Queues != 1 {
		t.Fatalf("disks = %+v", got)
	}
	if singleQueueVirtioDisks(`<domain><devices><disk device="disk"><driver queues="2"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a multi-queue virtio disk was listed")
	}
	if singleQueueVirtioDisks(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if singleQueueVirtioDisks("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if singleQueueVirtioDisks("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersSingleQueueVirtioDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SingleQueueDisks": []singleQueueVirtioDisk{{Target: "vda", Source: "/images/web.qcow2", Queues: 1}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "singlequeuedisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘控制器仍是单队列", "vda", "/images/web.qcow2", "1 队列", "不改队列", "queues"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "singlequeuedisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都至少有 2 个队列") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutIOThreadSkipMappedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><iothreads>2</iothreads><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver name="qemu" iothread="0"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver iothread="1"/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver iothread="2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iothread=""/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver/><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutIOThread(xmlText)
	if len(got) != 2 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdb" || got[1].Source != "/images/db.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutIOThread(`<domain><devices><disk device="disk"><driver iothread="1"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a numbered virtio disk was listed")
	}
	if virtioDisksWithoutIOThread(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutIOThread("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutIOThread("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersUnnumberedIOThreadDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UnnumberedIOThreadDisks": []unnumberedIOThreadDisk{{Target: "vda", Source: "/images/web.qcow2"}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unnumberediothreaddisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有独立 IO 线程编号", "vda", "/images/web.qcow2", "不添加线程", "iothread"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "unnumberediothreaddisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 IO 线程编号") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutIOEventFDOffSkipClosedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ioeventfd="off"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver ioeventfd=" ON "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver ioeventfd=" OFF "/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ioeventfd=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ioeventfd="maybe"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver ioeventfd="on"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ioeventfd="on"/><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutIOEventFDOff(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].IOEventFD != "" || got[1].Target != "vdc" || got[1].Source != "/dev/sdc" || got[1].IOEventFD != "on" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].IOEventFD != "" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutIOEventFDOff(`<domain><devices><disk device="disk"><driver ioeventfd="off"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a closed virtio disk was listed")
	}
	if virtioDisksWithoutIOEventFDOff(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutIOEventFDOff("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutIOEventFDOff("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersOpenIOEventFDDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenIOEventFDDisks": []openIOEventFDDisk{{Target: "vda", Source: "/images/web.qcow2", IOEventFD: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openioeventfddisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有关闭 ioeventfd", "vda", "/images/web.qcow2", "on", "未写目标", "未写明", "不改磁盘", "ioeventfd", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openioeventfddisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 ioeventfd 写成 off") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutEventIdxOffSkipClosedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver event_idx="off"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver event_idx=" ON "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver event_idx=" OFF "/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver event_idx=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver event_idx="maybe"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver event_idx="on"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver event_idx="on"/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ioeventfd="off"/><source file="/images/io.qcow2"/><target dev="vdf" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutEventIdxOff(xmlText)
	if len(got) != 4 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].EventIdx != "" || got[1].Target != "vdc" || got[1].Source != "/dev/sdc" || got[1].EventIdx != "on" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].EventIdx != "" || got[3].Target != "vdf" || got[3].EventIdx != "" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutEventIdxOff(`<domain><devices><disk device="disk"><driver event_idx="off"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a closed virtio disk was listed")
	}
	if virtioDisksWithoutEventIdxOff(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutEventIdxOff("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutEventIdxOff("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersOpenEventIdxDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"OpenEventIdxDisks": []openEventIdxDisk{{Target: "vda", Source: "/images/web.qcow2", EventIdx: "on"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openeventidxdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有关闭事件索引", "vda", "/images/web.qcow2", "on", "未写目标", "未写明", "不改驱动", "event_idx", "ioeventfd", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "openeventidxdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 event_idx 写成 off") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutPackedOnSkipPackedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver packed="on"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver packed=" OFF "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver packed=" ON "/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver packed=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver packed="maybe"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver packed="off"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver packed="off"/><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutPackedOn(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].Packed != "" || got[1].Target != "vdc" || got[1].Source != "/dev/sdc" || got[1].Packed != "off" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].Packed != "" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutPackedOn(`<domain><devices><disk device="disk"><driver packed="on"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a packed virtio disk was listed")
	}
	if virtioDisksWithoutPackedOn(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutPackedOn("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutPackedOn("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersSplitRingDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SplitRingDisks": []splitRingDisk{{Target: "vda", Source: "/images/web.qcow2", Packed: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "splitringdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘队列没有用打包模式", "vda", "/images/web.qcow2", "off", "未写目标", "未写明", "不改队列", "packed", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "splitringdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 packed 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutPagePerVQSkipPagedAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver page_per_vq="on"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver page_per_vq=" OFF "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver page_per_vq=" ON "/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver page_per_vq=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver page_per_vq="maybe"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver page_per_vq="off"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver page_per_vq="off"/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver packed="on"/><source file="/images/packed.qcow2"/><target dev="vdf" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutPagePerVQ(xmlText)
	if len(got) != 4 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].PagePerVQ != "" || got[1].Target != "vdc" || got[1].Source != "/dev/sdc" || got[1].PagePerVQ != "off" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].PagePerVQ != "" || got[3].Target != "vdf" || got[3].Source != "/images/packed.qcow2" || got[3].PagePerVQ != "" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutPagePerVQ(`<domain><devices><disk device="disk"><driver page_per_vq="on"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a paged virtio disk was listed")
	}
	if virtioDisksWithoutPagePerVQ(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutPagePerVQ("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutPagePerVQ("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersSharedPageDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"SharedPageDisks": []sharedPageDisk{{Target: "vda", Source: "/images/web.qcow2", PagePerVQ: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedpagedisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有按队列分页", "vda", "/images/web.qcow2", "off", "未写目标", "未写明", "不改队列", "page_per_vq", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "sharedpagedisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 page_per_vq 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutQueueSizeSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queue_size="256"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver queue_size=" 1024 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver queue_size=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queue_size="default"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver queue_size=""/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver page_per_vq="on"/><source file="/images/paged.qcow2"/><target dev="vdf" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutQueueSize(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].QueueSize != "" || got[1].Target != "vde" || got[1].Source != "/images/blank.qcow2" || got[1].QueueSize != "" || got[2].Target != "vdf" || got[2].Source != "/images/paged.qcow2" || got[2].QueueSize != "" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutQueueSize(`<domain><devices><disk device="disk"><driver queue_size="128"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a sized virtio disk was listed")
	}
	if virtioDisksWithoutQueueSize(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutQueueSize("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutQueueSize("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultDepthDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultDepthDisks": []defaultDepthDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdepthdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明队列深度", "vda", "/images/web.qcow2", "未写目标", "未写明", "不改队列", "queue_size", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdepthdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 queue_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutIOMMUSkipOnAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iommu="on"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver iommu=" ON "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver iommu="off"/><source file="/images/off.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iommu=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iommu="off"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver iommu="off"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iommu="off"/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver iommu="maybe"/><source file="/images/maybe.qcow2"/><target dev="vdf" bus="virtio"/></disk>
		<iommu model="intel"/>
	</devices></domain>`
	got := virtioDisksWithoutIOMMU(xmlText)
	if len(got) != 4 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].IOMMU != "" || got[1].Target != "vdd" || got[1].Source != "/images/off.qcow2" || got[1].IOMMU != "off" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].IOMMU != "" || got[3].Target != "vdf" || got[3].Source != "/images/maybe.qcow2" || got[3].IOMMU != "maybe" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutIOMMU(`<domain><devices><disk device="disk"><driver iommu="on"/><target dev="vda" bus="virtio"/></disk><iommu model="virtio"/></devices></domain>`) != nil {
		t.Fatal("a translated virtio disk was listed")
	}
	if virtioDisksWithoutIOMMU(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutIOMMU("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutIOMMU("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersUntranslatedDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"UntranslatedDisks": []untranslatedDisk{{Target: "vda", Source: "/images/web.qcow2", IOMMU: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "untranslateddisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有打开地址翻译", "vda", "/images/web.qcow2", "off", "未写目标", "未写明", "不改驱动", "iommu", "没有 IOMMU", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "untranslateddisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 iommu 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutAIOSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2" io="native"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver aio="native"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver aio=" threads "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver aio=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver aio="io_uring"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver io="native"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver aio=""/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver io="threads"/><source file="/images/io.qcow2"/><target dev="vdf" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutAIO(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vde" || got[1].Source != "/images/blank.qcow2" || got[2].Target != "vdf" || got[2].Source != "/images/io.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutAIO(`<domain><devices><disk device="disk"><driver aio="native" io=""/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with aio was listed")
	}
	if virtioDisksWithoutAIO(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutAIO("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutAIO("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultAIODisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultAIODisks": []defaultAIODisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultaiodisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明异步模式", "vda", "/images/web.qcow2", "未写目标", "未写明", "不改驱动", "aio", "IO 模式留空", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultaiodisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 aio") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutATSSkipOnAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><driver name="qemu" type="qcow2" iommu="on"/><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ats="on" iommu="off"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver ats=" ON "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver ats="off"/><source file="/images/off.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ats=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ats="off"/><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><driver ats="off"/><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ats="off"/><target dev="" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver ats="maybe"/><source file="/images/maybe.qcow2"/><target dev="vdf" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutATS(xmlText)
	if len(got) != 4 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[0].ATS != "" || got[1].Target != "vdd" || got[1].Source != "/images/off.qcow2" || got[1].ATS != "off" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" || got[2].ATS != "" || got[3].Target != "vdf" || got[3].Source != "/images/maybe.qcow2" || got[3].ATS != "maybe" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutATS(`<domain><devices><disk device="disk"><driver ats="on" iommu="off"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with ats on was listed")
	}
	if virtioDisksWithoutATS(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutATS("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutATS("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersATSOffDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"ATSOffDisks": []atsOffDisk{{Target: "vda", Source: "/images/web.qcow2", ATS: "off"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "atsoffdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有打开地址类型服务", "vda", "/images/web.qcow2", "off", "未写目标", "未写明", "不改驱动", "ats", "地址翻译", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "atsoffdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已把 ats 写成 on") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutLogicalBlockSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio logical_block_size="512"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><blockio logical_block_size=" 4096 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><blockio physical_block_size="4096"/><source file="/images/phys.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio logical_block_size=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutLogicalBlock(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/phys.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutLogicalBlock(`<domain><devices><disk device="disk"><blockio logical_block_size="512" physical_block_size=""/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with a logical block size was listed")
	}
	if virtioDisksWithoutLogicalBlock(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutLogicalBlock("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutLogicalBlock("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultLogicalBlockDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultLogicalBlockDisks": []defaultLogicalBlockDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultlogicalblockdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明逻辑块大小", "vda", "/images/web.qcow2", "未写目标", "不改块大小", "logical_block_size", "物理块大小", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultlogicalblockdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 logical_block_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutPhysicalBlockSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio physical_block_size="4096"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><blockio physical_block_size=" 512 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><blockio logical_block_size="512"/><source file="/images/logical.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio physical_block_size=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutPhysicalBlock(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/logical.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutPhysicalBlock(`<domain><devices><disk device="disk"><blockio physical_block_size="4096" logical_block_size=""/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with a physical block size was listed")
	}
	if virtioDisksWithoutPhysicalBlock(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutPhysicalBlock("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutPhysicalBlock("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultPhysicalBlockDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultPhysicalBlockDisks": []defaultPhysicalBlockDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultphysicalblockdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明物理块大小", "vda", "/images/web.qcow2", "未写目标", "不改块大小", "physical_block_size", "逻辑块大小", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultphysicalblockdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 physical_block_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutDiscardGranularitySkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio discard_granularity="4096"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><blockio discard_granularity=" 65536 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver discard="unmap"/><blockio logical_block_size="512" physical_block_size="4096"/><source file="/images/unmap.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><blockio discard_granularity=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutDiscardGranularity(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/unmap.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutDiscardGranularity(`<domain><devices><disk device="disk"><driver discard="ignore"/><blockio discard_granularity="4096"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with discard granularity was listed")
	}
	if virtioDisksWithoutDiscardGranularity(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutDiscardGranularity("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutDiscardGranularity("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultDiscardGranularityDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultDiscardGranularityDisks": []defaultDiscardGranularityDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdiscardgranularitydisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明丢弃粒度", "vda", "/images/web.qcow2", "未写目标", "不改粒度", "discard_granularity", "空间回收", "逻辑块大小", "物理块大小", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultdiscardgranularitydisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 discard_granularity") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutMaxSectorsSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver max_sectors="2048"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver max_sectors=" 1024 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver discard="unmap" queue_size="256"/><blockio logical_block_size="512" physical_block_size="4096" discard_granularity="4096"/><source file="/images/sized.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver max_sectors=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutMaxSectors(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/sized.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutMaxSectors(`<domain><devices><disk device="disk"><driver max_sectors="2048"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with a sector cap was listed")
	}
	if virtioDisksWithoutMaxSectors(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutMaxSectors("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutMaxSectors("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultMaxSectorsDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultMaxSectorsDisks": []defaultMaxSectorsDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultmaxsectorsdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明扇区上限", "vda", "/images/web.qcow2", "未写目标", "不改扇区上限", "max_sectors", "逻辑块大小", "物理块大小", "丢弃粒度", "队列深度", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultmaxsectorsdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 max_sectors") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutMaxTransferSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver max_transfer="1048576"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver max_transfer=" 131072 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver max_sectors="2048" queue_size="256"/><blockio logical_block_size="512" physical_block_size="4096"/><source file="/images/sized.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver max_transfer=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutMaxTransfer(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/sized.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutMaxTransfer(`<domain><devices><disk device="disk"><driver max_transfer="1048576"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with a request size was listed")
	}
	if virtioDisksWithoutMaxTransfer(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutMaxTransfer("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutMaxTransfer("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultMaxTransferDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultMaxTransferDisks": []defaultMaxTransferDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultmaxtransferdisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明请求大小", "vda", "/images/web.qcow2", "未写目标", "不改请求大小", "max_transfer", "扇区上限", "块大小", "队列深度", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultmaxtransferdisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 max_transfer") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}

func TestVirtioDisksWithoutLogicalSectorSkipFilledAndNonVirtio(t *testing.T) {
	xmlText := `<domain><devices>
		<disk type="file" device="disk"><source file="/images/web.qcow2"/><target dev="vda" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver logical_sector_size="512"/><source file="/images/db.qcow2"/><target dev="vdb" bus="virtio"/></disk>
		<disk type="block" device="DISK"><driver logical_sector_size=" 4096 "/><source dev="/dev/sdc"/><target dev="vdc" bus="VIRTIO"/></disk>
		<disk type="file" device="disk"><driver max_sectors="2048"/><blockio logical_block_size="512" physical_block_size="4096"/><source file="/images/sized.qcow2"/><target dev="vdd" bus="virtio"/></disk>
		<disk type="file" device="disk"><driver logical_sector_size=" "/><source file="/images/blank.qcow2"/><target dev="vde" bus="virtio"/></disk>
		<disk type="file" device="disk"><source file="/images/sata.qcow2"/><target dev="sda" bus="sata"/></disk>
		<disk type="file" device="cdrom"><target dev="sdb" bus="virtio"/></disk>
		<disk type="file" device="disk"><target dev="" bus="virtio"/></disk>
	</devices></domain>`
	got := virtioDisksWithoutLogicalSector(xmlText)
	if len(got) != 3 || got[0].Target != "vda" || got[0].Source != "/images/web.qcow2" || got[1].Target != "vdd" || got[1].Source != "/images/sized.qcow2" || got[2].Target != "vde" || got[2].Source != "/images/blank.qcow2" {
		t.Fatalf("disks = %+v", got)
	}
	if virtioDisksWithoutLogicalSector(`<domain><devices><disk device="disk"><driver logical_sector_size="512"/><target dev="vda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("a disk with a logical sector was listed")
	}
	if virtioDisksWithoutLogicalSector(`<domain><devices><disk device="cdrom"><target dev="sda" bus="virtio"/></disk></devices></domain>`) != nil {
		t.Fatal("an optical drive was listed")
	}
	if virtioDisksWithoutLogicalSector("<not") != nil {
		t.Fatal("invalid XML was listed")
	}
	if virtioDisksWithoutLogicalSector("  ") != nil {
		t.Fatal("blank XML was listed")
	}
}

func TestVMDetailRendersDefaultLogicalSectorDisks(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"DefaultLogicalSectorDisks": []defaultLogicalSectorDisk{{Target: "vda", Source: "/images/web.qcow2"}, {}},
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultlogicalsectordisks", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"磁盘没有写明逻辑扇区", "vda", "/images/web.qcow2", "未写目标", "不改扇区", "logical_sector_size", "逻辑块大小", "物理块大小", "data-tip"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "defaultlogicalsectordisks", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "都已填写 logical_sector_size") {
		t.Fatalf("empty state missing: %s", rendered.String())
	}
}
