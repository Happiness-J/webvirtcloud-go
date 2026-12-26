package libvirt

import (
	"context"
	"errors"
	"sort"
	"sync"
	"testing"
)

func TestDomainUsesVolumeIncludesSnapshotBacking(t *testing.T) {
	domain := `<domain><devices>
		<disk type="file" device="disk"><source file="/pools/r919/top.qcow2"/><target dev="vda"/>
			<backingStore type="file"><source file="/pools/r919/base.qcow2"/><backingStore/></backingStore>
		</disk>
		<disk type="file" device="cdrom"><source file="/pools/r919/base.qcow2"/></disk>
	</devices></domain>`
	if !DomainUsesVolume(domain, "/pools/r919/top.qcow2") {
		t.Fatal("attached disk was not detected")
	}
	if !DomainUsesVolume(domain, "/pools/r919/base.qcow2") {
		t.Fatal("backing file was not detected")
	}
	if DomainUsesVolume(domain, "/pools/r919/other.qcow2") {
		t.Fatal("unrelated file was reported in use")
	}
	if DomainUsesVolume(domain, "/pools/r919/../base.qcow2") {
		t.Fatal("path traversal was accepted")
	}
	snapshot := `<domainsnapshot><disks><disk name="vda" snapshot="external">
		<source file="/pools/r919/top.qcow2"/>
		<backingStore type="file"><source file="/pools/r919/base.qcow2"/></backingStore>
	</disk></disks></domainsnapshot>`
	if !DomainUsesVolume(snapshot, "/pools/r919/base.qcow2") {
		t.Fatal("snapshot backing file was not detected")
	}
	empty := `<domain><devices><disk device="disk"><backingStore/></disk></devices></domain>`
	if DomainUsesVolume(empty, "/pools/r919/base.qcow2") {
		t.Fatal("empty backing store was treated as a reference")
	}
}

func TestVolumeUsersKeepsSnapshotChainReferences(t *testing.T) {
	domains := []Domain{{Name: "current"}, {Name: "chained"}, {Name: "idle"}}
	got, err := volumeUsers(context.Background(), "/pools/r919/base.qcow2", func(context.Context) ([]Domain, error) {
		return domains, nil
	}, func(_ context.Context, name string) (string, error) {
		if name == "current" {
			return `<domain><devices><disk device="disk"><source file="/pools/r919/base.qcow2"/></disk></devices></domain>`, nil
		}
		return `<domain><devices><disk device="disk"><source file="/pools/r919/other.qcow2"/></disk></devices></domain>`, nil
	}, func(_ context.Context, name string) ([]string, error) {
		if name != "chained" {
			return nil, nil
		}
		return []string{`<domainsnapshot><disks><disk name="vda"><backingStore><source file="/pools/r919/base.qcow2"/></backingStore></disk></disks></domainsnapshot>`}, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != "current" || got[1] != "chained" {
		t.Fatalf("users = %#v", got)
	}
}

func TestVolumeUsersFailsClosed(t *testing.T) {
	_, err := volumeUsers(context.Background(), "/pools/r919/base.qcow2", func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "unread"}}, nil
	}, func(context.Context, string) (string, error) {
		return "", errors.New("dumpxml failed")
	}, func(context.Context, string) ([]string, error) {
		t.Fatal("snapshots were read after a domain dump failed")
		return nil, nil
	})
	if err == nil {
		t.Fatal("unreadable domain was treated as unused")
	}
	_, err = volumeUsers(context.Background(), "/pools/r919/base.qcow2", func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk device="disk"><source file="/pools/other.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, errors.New("snapshot list failed")
	})
	if err == nil {
		t.Fatal("unreadable snapshot list was treated as unused")
	}
	if _, err = volumeUsers(context.Background(), "../base.qcow2", nil, nil, nil); err == nil {
		t.Fatal("invalid path was accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = volumeUsers(ctx, "/pools/r919/base.qcow2", func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "one"}}, nil
	}, func(context.Context, string) (string, error) {
		t.Fatal("domain XML was read after cancellation")
		return "", nil
	}, nil); err == nil {
		t.Fatal("cancelled scan reported the volume unused")
	}
}

func TestVolumeReferencesKeepsDiskTarget(t *testing.T) {
	refs, err := volumeReferences(context.Background(), []string{"/pools/r919/top.qcow2", "/pools/r919/base.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk device="disk"><source file="/pools/r919/top.qcow2"/><target dev="vda"/>
			<backingStore><source file="/pools/r919/base.qcow2"/></backingStore></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	top := refs["/pools/r919/top.qcow2"]
	base := refs["/pools/r919/base.qcow2"]
	if len(top) != 1 || top[0].VM != "guest" || top[0].Target != "vda" {
		t.Fatalf("top = %#v", top)
	}
	if len(base) != 1 || base[0].Target != "vda" {
		t.Fatalf("base = %#v", base)
	}
	refs, err = volumeReferences(context.Background(), []string{"/pools/r919/base.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk device="disk"><source file="/pools/other.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return []string{`<domainsnapshot><disks><disk name="vda"><backingStore><source file="/pools/r919/base.qcow2"/></backingStore></disk></disks></domainsnapshot>`}, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs["/pools/r919/base.qcow2"]) != 1 || refs["/pools/r919/base.qcow2"][0].Target != "" {
		t.Fatalf("snapshot-only = %#v", refs)
	}
}

func TestBackingFilesFromInfoKeepsAbsoluteChain(t *testing.T) {
	got := backingFilesFromInfo(`image: /pools/r923/guest.qcow2
file format: qcow2
virtual size: 2 GiB (2147483648 bytes)
disk size: 196 KiB
backing file: /pools/r923/base.qcow2
backing file format: qcow2

image: /pools/r923/base.qcow2
file format: qcow2
virtual size: 2 GiB (2147483648 bytes)

image: /tmp/relative.qcow2
backing file: ../escape.qcow2
backing file: /pools/r923/base.qcow2
`)
	if len(got) != 1 || got[0] != "/pools/r923/base.qcow2" {
		t.Fatalf("chain = %#v", got)
	}
}

func TestBackingFilesFromInfoResolvesRelativeActualPath(t *testing.T) {
	got := backingFilesFromInfo(`image: /pools/r1022/other/top.qcow2
file format: qcow2
backing file: ../pool/base.qcow2 (actual path: /pools/r1022/other/../pool/base.qcow2)
backing file format: qcow2

image: /pools/r1022/other/../pool/base.qcow2
file format: qcow2
`)
	if len(got) != 1 || got[0] != "/pools/r1022/pool/base.qcow2" {
		t.Fatalf("relative chain = %#v", got)
	}
}

func TestVolumeDiskPathsIgnoresBackingAndBlockDevices(t *testing.T) {
	got := volumeDiskPaths(`<domain><devices>
		<disk type="file" device="disk"><source file="/pools/r923/guest.qcow2"/><target dev="vda"/>
			<backingStore type="file"><source file="/pools/r923/base.qcow2"/></backingStore>
		</disk>
		<disk type="block" device="disk"><source dev="/dev/disk/by-id/example"/></disk>
		<disk type="file" device="cdrom"><source file="/pools/r923/guest.iso"/></disk>
	</devices></domain>`)
	if len(got) != 2 || got[0] != "/pools/r923/guest.iso" || got[1] != "/pools/r923/guest.qcow2" {
		t.Fatalf("disks = %#v", got)
	}
}

func TestPoolReferenceUsersKeepsBackingChainAndFailsClosed(t *testing.T) {
	paths := []string{"/pools/r953/base.qcow2", "/pools/r953/idle.qcow2"}
	probed := make([]string, 2)
	got, err := poolReferenceUsers(context.Background(), paths, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}, {Name: "other"}}, nil
	}, func(_ context.Context, name string) (string, error) {
		if name == "guest" {
			return `<domain><devices><disk device="disk"><source file="/pools/r953/top.qcow2"/></disk></devices></domain>`, nil
		}
		return `<domain><devices><disk device="disk"><source file="/pools/r953/other.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, func(_ context.Context, name, disk string) ([]string, error) {
		if name == "guest" {
			probed[0] = disk
			if disk == "/pools/r953/top.qcow2" {
				return []string{"/pools/r953/base.qcow2"}, nil
			}
		}
		if name == "other" {
			probed[1] = disk
		}
		return nil, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "guest" {
		t.Fatalf("users = %#v", got)
	}
	if probed[0] != "/pools/r953/top.qcow2" || probed[1] != "/pools/r953/other.qcow2" {
		t.Fatalf("image probes = %#v", probed)
	}

	_, err = poolReferenceUsers(context.Background(), paths, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk device="disk"><source file="/pools/r953/top.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) ([]string, error) {
		return nil, errors.New("qemu-img info failed")
	}, nil)
	if err == nil {
		t.Fatal("unreadable backing chain was treated as an unused pool")
	}
	if _, err = poolReferenceUsers(context.Background(), nil, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDomainUsesVolumeKeepsLexicalDotDot(t *testing.T) {
	domain := `<domain><devices>
		<disk type="file" device="disk"><source file="/pools/images/../images/disk.qcow2"/><target dev="vda"/></disk>
		<disk type="dir" device="floppy"><source dir="/pools/images/other/../fatdir"/><target dev="fda"/></disk>
	</devices></domain>`
	if !DomainUsesVolume(domain, "/pools/images/disk.qcow2") {
		t.Fatal("lexical parent in a file path was treated as unused")
	}
	if !DomainUsesVolume(domain, "/pools/images/fatdir") {
		t.Fatal("lexical parent in a directory disk was treated as unused")
	}
	refs, err := volumeReferences(context.Background(), []string{"/pools/images/disk.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return domain, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := refs["/pools/images/disk.qcow2"]
	if len(got) != 1 || got[0].VM != "guest" || got[0].Target != "vda" {
		t.Fatalf("dotdot refs = %#v", got)
	}
	paths := volumeDiskPaths(domain)
	if len(paths) != 2 || paths[0] != "/pools/images/disk.qcow2" || paths[1] != "/pools/images/fatdir" {
		t.Fatalf("cleaned disk paths = %#v", paths)
	}
	snapshot := `<domainsnapshot><disks><disk name="vda"><source file="/pools/images/../images/base.qcow2"/></disk></disks></domainsnapshot>`
	if !DomainUsesVolume(snapshot, "/pools/images/base.qcow2") {
		t.Fatal("lexical parent in a snapshot was treated as unused")
	}
	if DomainUsesVolume(domain, "/pools/images/other") {
		t.Fatal("unresolved parent directory was reported in use")
	}
}

func TestDomainUsesVolumeIncludesDirectoryDisk(t *testing.T) {
	domain := `<domain><devices>
		<disk type="dir" device="floppy"><source dir="/pools/r1029/fatdir"/><target dev="fda"/></disk>
		<disk type="dir"><source dir="/pools/r1029/other/../fatdir"/></disk>
	</devices></domain>`
	if !DomainUsesVolume(domain, "/pools/r1029/fatdir") {
		t.Fatal("directory disk was not detected")
	}
	if DomainUsesVolume(domain, "/pools/r1029/other") {
		t.Fatal("unrelated directory was reported in use")
	}
	got := volumeDiskPaths(domain)
	if len(got) != 1 || got[0] != "/pools/r1029/fatdir" {
		t.Fatalf("directory disks = %#v", got)
	}
	refs, err := volumeReferences(context.Background(), []string{"/pools/r1029/fatdir"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return domain, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(refs["/pools/r1029/fatdir"]) != 1 || refs["/pools/r1029/fatdir"][0].VM != "guest" || refs["/pools/r1029/fatdir"][0].Target != "fda" {
		t.Fatalf("directory refs = %#v", refs)
	}
}

func TestVolumeReferencesKeepsNamedPoolVolume(t *testing.T) {
	domain := `<domain><devices>
		<disk type="volume" device="disk"><source pool="default" volume="web.qcow2"/><target dev="vda"/></disk>
		<disk type="volume" device="disk"><source pool="../default" volume="web.qcow2"/><target dev="vdb"/></disk>
	</devices></domain>`
	var resolvedMu sync.Mutex
	resolved := []string{}
	refs, err := volumeReferences(context.Background(), []string{"/var/lib/libvirt/images/web.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return domain, nil
	}, func(context.Context, string) ([]string, error) {
		return []string{`<domainsnapshot><disks><disk name="vdb"><source pool="default" volume="base.qcow2"/></disk></disks></domainsnapshot>`}, nil
	}, func(_ context.Context, pool, volume string) (string, error) {
		resolvedMu.Lock()
		resolved = append(resolved, pool+"/"+volume)
		resolvedMu.Unlock()
		if pool == "default" && volume == "web.qcow2" {
			return "/var/lib/libvirt/images/web.qcow2", nil
		}
		if pool == "default" && volume == "base.qcow2" {
			return "/var/lib/libvirt/images/base.qcow2", nil
		}
		return "", errors.New("unexpected volume")
	})
	if err != nil {
		t.Fatal(err)
	}
	got := refs["/var/lib/libvirt/images/web.qcow2"]
	if len(got) != 1 || got[0].VM != "guest" || got[0].Target != "vda" {
		t.Fatalf("named volume = %#v", got)
	}
	sort.Strings(resolved)
	if len(resolved) != 2 || resolved[0] != "default/base.qcow2" || resolved[1] != "default/web.qcow2" {
		t.Fatalf("resolved = %#v", resolved)
	}
	if DomainUsesVolume(domain, "/var/lib/libvirt/images/web.qcow2") {
		t.Fatal("unresolved pool volume was treated as a path")
	}
}

func TestVolumeReferencesFailsClosedWhenPoolVolumeCannotResolve(t *testing.T) {
	domain := `<domain><devices><disk type="volume"><source pool="default" volume="web.qcow2"/></disk></devices></domain>`
	_, err := volumeReferences(context.Background(), []string{"/var/lib/libvirt/images/web.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return domain, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) (string, error) {
		return "", errors.New("vol-path failed")
	})
	if err == nil {
		t.Fatal("unresolved pool volume was treated as unused")
	}
	_, err = volumeReferences(context.Background(), []string{"/var/lib/libvirt/images/web.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return domain, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, nil)
	if err == nil {
		t.Fatal("missing resolver treated a named volume as unused")
	}
}

func TestPoolReferenceUsersKeepsNamedPoolVolume(t *testing.T) {
	got, err := poolReferenceUsers(context.Background(), []string{"/var/lib/libvirt/images/web.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk type="volume" device="disk"><source pool="default" volume="web.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) (string, error) {
		return "/var/lib/libvirt/images/web.qcow2", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "guest" {
		t.Fatalf("users = %#v", got)
	}
	_, err = poolReferenceUsers(context.Background(), []string{"/var/lib/libvirt/images/web.qcow2"}, func(context.Context) ([]Domain, error) {
		return []Domain{{Name: "guest"}}, nil
	}, func(context.Context, string) (string, error) {
		return `<domain><devices><disk type="volume"><source pool="default" volume="web.qcow2"/></disk></devices></domain>`, nil
	}, func(context.Context, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) ([]string, error) {
		return nil, nil
	}, func(context.Context, string, string) (string, error) {
		return "", errors.New("vol-path failed")
	})
	if err == nil {
		t.Fatal("unresolved pool volume was treated as an unused pool")
	}
}
