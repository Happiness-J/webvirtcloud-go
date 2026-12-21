package console

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"webvirtcloud-go/internal/command"
	"webvirtcloud-go/internal/libvirt"
)

// SPICEViewerFile builds a virt-viewer connection file for remote-viewer.
// The password stays in the file and is never written to logs by this helper.
// A loopback or unspecified listener is reached through the management host
// only for qemu+ssh, where remote-viewer can open its own SSH tunnel.
func SPICEViewerFile(vmName, libvirtURI string, con libvirt.Console) (string, error) {
	if con.Type != "spice" {
		return "", fmt.Errorf("虚拟机没有 SPICE 控制台")
	}
	if err := command.ValidateURI(libvirtURI); err != nil {
		return "", fmt.Errorf("libvirt URI 无效: %w", err)
	}
	parsed, err := url.Parse(libvirtURI)
	if err != nil {
		return "", fmt.Errorf("解析 libvirt URI 失败: %w", err)
	}
	host, tunnel := spiceViewerHost(parsed, con.Address)
	if host == "" {
		return "", fmt.Errorf("无法确定 SPICE 连接地址")
	}
	port := con.TLSPort
	tls := port > 0
	if !tls {
		port = con.Port
	}
	if port < 1 || port > 65535 {
		return "", fmt.Errorf("SPICE 端口无效")
	}
	title := spiceViewerValue(vmName)
	if title == "" {
		title = "spice"
	}
	var b strings.Builder
	b.WriteString("[virt-viewer]\n")
	b.WriteString("type=spice\n")
	fmt.Fprintf(&b, "host=%s\n", spiceViewerValue(host))
	if tls {
		fmt.Fprintf(&b, "tls-port=%d\n", port)
	} else {
		fmt.Fprintf(&b, "port=%d\n", port)
	}
	if password := spiceViewerValue(con.Password); password != "" {
		fmt.Fprintf(&b, "password=%s\n", password)
	}
	if tunnel != "" {
		fmt.Fprintf(&b, "ssh-tunnel=%s\n", spiceViewerValue(tunnel))
	}
	fmt.Fprintf(&b, "title=%s\n", title)
	b.WriteString("delete-this-file=1\n")
	return b.String(), nil
}

func spiceViewerHost(parsed *url.URL, address string) (host, tunnel string) {
	address = strings.TrimSpace(address)
	switch parsed.Scheme {
	case "qemu", "qemu+unix":
		return localConsoleAddress(address, ""), ""
	case "qemu+ssh":
		if isLoopbackOrUnspecified(address) {
			target := sshTunnelTarget(parsed)
			if target == "" {
				return "", ""
			}
			return "127.0.0.1", target
		}
		return address, ""
	default:
		return "", ""
	}
}

func sshTunnelTarget(parsed *url.URL) string {
	host := parsed.Hostname()
	if host == "" || strings.ContainsAny(host, " \t\r\n") {
		return ""
	}
	user := parsed.User.Username()
	if user != "" {
		if strings.ContainsAny(user, " \t\r\n:@") {
			return ""
		}
		host = user + "@" + host
	}
	if port := parsed.Port(); port != "" {
		number, err := strconv.Atoi(port)
		if err != nil || number < 1 || number > 65535 {
			return ""
		}
		host += ":" + port
	}
	return host
}

func spiceViewerValue(value string) string {
	value = strings.ReplaceAll(value, "\r", "")
	value = strings.ReplaceAll(value, "\n", "")
	return strings.TrimSpace(value)
}

// ViewerFilename keeps the download name inside the VM name so the browser
// cannot be pointed at another path.
func ViewerFilename(vmName string) string {
	var b strings.Builder
	for _, r := range vmName {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	name := strings.Trim(b.String(), "._")
	if name == "" {
		name = "spice"
	}
	if len(name) > 80 {
		name = name[:80]
	}
	return name + ".vv"
}

// Reachable reports whether host is a usable connection target.
func Reachable(host string) bool {
	host = strings.TrimSpace(host)
	if host == "" {
		return false
	}
	if ip := net.ParseIP(host); ip != nil {
		return true
	}
	return !strings.ContainsAny(host, " \t\r\n/\\")
}

// RedactError removes a SPICE password if a caller included the secure XML in
// an error. Ordinary configuration errors do not contain the password.
func RedactError(err error) error {
	if err == nil {
		return nil
	}
	message := err.Error()
	if !strings.Contains(message, "passwd=") {
		return err
	}
	redacted := strings.Builder{}
	rest := message
	for {
		index := strings.Index(rest, "passwd=")
		if index < 0 {
			redacted.WriteString(rest)
			break
		}
		redacted.WriteString(rest[:index])
		redacted.WriteString("passwd=[redacted]")
		rest = rest[index+len("passwd="):]
		end := strings.IndexAny(rest, " \t\r\n\"'<>")
		if end < 0 {
			break
		}
		rest = rest[end:]
	}
	return fmt.Errorf("%s", redacted.String())
}
