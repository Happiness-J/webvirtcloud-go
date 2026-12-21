package console

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
)

func TestSPICEViewerFileLocal(t *testing.T) {
	body, err := SPICEViewerFile("desktop-1", "qemu:///system", libvirt.Console{
		Type: "spice", Address: "127.0.0.1", Port: 5901, Password: "spice-secret",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"[virt-viewer]", "type=spice", "host=127.0.0.1", "port=5901", "password=spice-secret", "title=desktop-1", "delete-this-file=1"} {
		if !strings.Contains(body, want) {
			t.Fatalf("viewer file missing %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "tls-port=") || strings.Contains(body, "ssh-tunnel=") {
		t.Fatalf("plain local file included an unexpected field:\n%s", body)
	}
}

func TestSPICEViewerFilePrefersTLSAndTunnelsLoopback(t *testing.T) {
	body, err := SPICEViewerFile("desk", "qemu+ssh://ops@kvm.example:2222/system", libvirt.Console{
		Type: "spice", Address: "0.0.0.0", Port: 5900, TLSPort: 5902, Password: "line\nsecret",
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(body, "host=127.0.0.1\n") || !strings.Contains(body, "tls-port=5902\n") || !strings.Contains(body, "ssh-tunnel=ops@kvm.example:2222\n") {
		t.Fatalf("tunnel file = %s", body)
	}
	if strings.Contains(body, "port=5900") || strings.Count(body, "password=") != 1 || strings.Contains(body, "line\nsecret") {
		t.Fatalf("password or plaintext port leaked:\n%s", body)
	}
	if !strings.Contains(body, "password=linesecret\n") {
		t.Fatalf("newline was not stripped from password:\n%s", body)
	}
}

func TestSPICEViewerFileRejectsRemotePlainAndMissingPort(t *testing.T) {
	if _, err := SPICEViewerFile("desk", "qemu+tcp://kvm.example/system", libvirt.Console{Type: "spice", Address: "10.0.0.8", Port: 5900}); err == nil {
		t.Fatal("plain remote SPICE was accepted")
	}
	if _, err := SPICEViewerFile("desk", "qemu:///system", libvirt.Console{Type: "spice", Address: "127.0.0.1"}); err == nil {
		t.Fatal("missing port was accepted")
	}
	if _, err := SPICEViewerFile("desk", "qemu:///system", libvirt.Console{Type: "vnc", Address: "127.0.0.1", Port: 5900}); err == nil {
		t.Fatal("VNC was accepted as a SPICE file")
	}
}

func TestViewerFilename(t *testing.T) {
	if got := ViewerFilename("desktop-1"); got != "desktop-1.vv" {
		t.Fatalf("filename = %s", got)
	}
	if got := ViewerFilename("../etc/passwd"); got != "etc_passwd.vv" {
		t.Fatalf("filename = %s", got)
	}
}
