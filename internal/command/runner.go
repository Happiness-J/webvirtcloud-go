package command

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode/utf8"

	"golang.org/x/sys/unix"

	"webvirtcloud-go/internal/config"
	"webvirtcloud-go/internal/remote"
)

type Runner struct {
	paths          map[string]string
	tools          []Tool
	sshPath        string
	remotePATH     string
	maxOutputBytes int
	maxArgs        int
	maxStdinBytes  int
	defaultTimeout time.Duration
	maxTimeout     time.Duration
}

func NewRunner(cfg config.Config) *Runner {
	defs := []struct {
		name     string
		path     string
		purpose  string
		required bool
	}{
		{"virsh", cfg.VirshBin, "libvirt 管理命令行", true},
		{"qemu-img", cfg.QemuImgBin, "QEMU 磁盘镜像工具（本机运行）", true},
		{"qemu-io", cfg.QemuIOBin, "QEMU 块设备 I/O 工具（本机运行）", true},
		{"qemu-nbd", cfg.QemuNbdBin, "QEMU NBD 服务/检查工具（本机运行）", true},
		{"qemu-storage-daemon", cfg.QemuStorageDaemonBin, "QEMU 独立存储守护进程（本机运行）", false},
		{"qemu-pr-helper", cfg.QemuPRHelperBin, "QEMU SCSI 持久保留 helper（本机运行）", false},
		{"qemu-trace-stap", cfg.QemuTraceStapBin, "QEMU SystemTap 跟踪工具（本机运行）", false},
		{"qemu-vmsr-helper", cfg.QemuVMSRHelperBin, "QEMU RAPL MSR helper（本机运行）", false},
		{"qemu-vnc", cfg.QemuVNCBin, "QEMU 独立 VNC 服务（本机运行）", false},
	}
	r := &Runner{
		paths:          make(map[string]string, len(defs)),
		remotePATH:     cfg.RemotePATH,
		maxOutputBytes: cfg.MaxOutputBytes,
		maxArgs:        cfg.MaxArgs,
		maxStdinBytes:  cfg.MaxStdinBytes,
		defaultTimeout: cfg.CommandTimeout,
		maxTimeout:     cfg.MaxTimeout,
	}
	if r.remotePATH == "" {
		r.remotePATH = config.DefaultRemotePATH
	}
	if sshPath, err := exec.LookPath(cfg.SSHBin); err == nil {
		r.sshPath = sshPath
	}
	for _, d := range defs {
		path, err := exec.LookPath(d.path)
		available := err == nil
		if available {
			r.paths[d.name] = path
		}
		r.tools = append(r.tools, Tool{Name: d.name, Path: path, Available: available, Required: d.required, Purpose: d.purpose})
	}
	for _, name := range config.VirtToolNames {
		configured := cfg.VirtBins[name]
		if configured == "" {
			configured = name
		}
		path, err := exec.LookPath(configured)
		available := err == nil
		if available {
			r.paths[name] = path
		}
		r.tools = append(r.tools, Tool{
			Name: name, Path: configured, Available: available, Required: false,
			Purpose: virtToolPurpose(name),
		})
	}
	return r
}

func virtToolPurpose(name string) string {
	switch {
	case name == "virt-install" || name == "virt-clone" || name == "virt-convert" || name == "virt-xml":
		return "virtinst：创建、克隆和编辑 libvirt 虚拟机"
	case name == "virt-admin" || name == "virt-host-validate" || name == "virt-qemu-run" ||
		name == "virt-login-shell" || name == "virt-xml-validate" ||
		name == "virt-pki-validate" || name == "virt-sanlock-cleanup":
		return "libvirt virt 辅助工具"
	case strings.HasPrefix(name, "virt-p2v"):
		return "virt-p2v：生成物理机迁移介质"
	case name == "virt-v2v" || strings.HasPrefix(name, "virt-v2v-"):
		return "virt-v2v：异构虚拟机迁移"
	case name == "virt-what":
		return "检测当前宿主机的虚拟化环境"
	case name == "virt-top":
		return "libvirt 资源监控（批处理模式）"
	case strings.HasPrefix(name, "virt-"), strings.HasPrefix(name, "libguestfs-"),
		name == "guestfish", name == "guestmount", name == "guestunmount":
		return "libguestfs：离线检查、修改和转换虚拟机磁盘"
	default:
		return "virt 工具"
	}
}

func (r *Runner) Tools() []Tool { return append([]Tool(nil), r.tools...) }

func (r *Runner) ToolAvailable(tool string) bool {
	_, ok := r.paths[tool]
	return ok
}

// SSHAvailable reports whether remote qemu+ssh targets can be reached through
// the configured OpenSSH client. Local-only host profiles do not depend on it.
func (r *Runner) SSHAvailable() bool { return r.sshPath != "" }

func ValidateURI(uri string) error {
	if uri == "" {
		return fmt.Errorf("libvirt URI is required")
	}
	if len(uri) > 4096 {
		return fmt.Errorf("libvirt URI is too long")
	}
	if strings.ContainsAny(uri, "\x00\r\n\t") || strings.Contains(uri, "\\") {
		return fmt.Errorf("libvirt URI contains control characters")
	}
	u, err := url.Parse(uri)
	if err != nil || u.Scheme == "" {
		return fmt.Errorf("invalid libvirt URI")
	}
	if u.Fragment != "" {
		return fmt.Errorf("libvirt URI fragments are not allowed")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return fmt.Errorf("libvirt URI contains a malformed query")
	}
	if u.User != nil {
		if password, set := u.User.Password(); set || password != "" {
			return fmt.Errorf("passwords in libvirt URIs are not allowed; use SSH keys or libvirt auth files")
		}
	}
	allowedSchemes := map[string]bool{
		"qemu": true, "qemu+ssh": true, "qemu+unix": true, "qemu+tcp": true, "qemu+tls": true,
	}
	if !allowedSchemes[u.Scheme] {
		return fmt.Errorf("unsupported libvirt URI scheme: %s", u.Scheme)
	}
	if host := u.Hostname(); host != "" {
		if err := validateURIHost(host); err != nil {
			return err
		}
	}
	if u.User != nil {
		username := u.User.Username()
		if username != "" && !validSSHUsername(username) {
			return fmt.Errorf("libvirt URI username contains invalid characters")
		}
	}
	if strings.HasSuffix(u.Host, ":") {
		return fmt.Errorf("libvirt URI has an empty port")
	}
	if port := u.Port(); port != "" {
		n, err := strconv.Atoi(port)
		if err != nil || n < 1 || n > 65535 {
			return fmt.Errorf("libvirt URI port must be between 1 and 65535")
		}
	}
	path := u.EscapedPath()
	switch u.Scheme {
	case "qemu":
		if u.Host != "" || u.User != nil {
			return fmt.Errorf("local qemu URI must not contain a host")
		}
		if path != "/system" && path != "/session" {
			return fmt.Errorf("local qemu URI path must be /system or /session")
		}
	case "qemu+ssh":
		if u.Hostname() == "" || (net.ParseIP(u.Hostname()) != nil && net.ParseIP(u.Hostname()).IsUnspecified()) {
			return fmt.Errorf("qemu+ssh URI requires a hostname")
		}
		if path != "/system" && path != "/session" {
			return fmt.Errorf("qemu+ssh URI path must be /system or /session")
		}
	case "qemu+unix":
		if u.Host != "" || u.User != nil {
			return fmt.Errorf("qemu+unix URI must not contain a host")
		}
		if path != "/system" && path != "/session" {
			return fmt.Errorf("qemu+unix URI path must be /system or /session")
		}
	case "qemu+tcp", "qemu+tls":
		if u.Hostname() == "" {
			return fmt.Errorf("%s URI requires a hostname", u.Scheme)
		}
		if path != "/system" && path != "/session" {
			return fmt.Errorf("%s URI path must be /system or /session", u.Scheme)
		}
	}
	allowedQuery := map[string]bool{
		"keyfile": true, "known_hosts": true, "knownhosts": true, "socket": true,
		"pkipath": true, "tls_priority": true,
	}
	for key, values := range query {
		if !allowedQuery[key] {
			return fmt.Errorf("unsupported libvirt URI parameter %q", key)
		}
		if len(values) != 1 {
			return fmt.Errorf("libvirt URI parameter %q must appear once", key)
		}
		rawValue := values[0]
		value := strings.TrimSpace(rawValue)
		if value == "" || len(value) > 4096 || containsControl(rawValue) {
			return fmt.Errorf("libvirt URI parameter %q is invalid", key)
		}
		if key == "keyfile" || key == "socket" || key == "pkipath" || key == "known_hosts" || key == "knownhosts" {
			if !filepath.IsAbs(value) {
				return fmt.Errorf("libvirt URI parameter %q must be an absolute path", key)
			}
		}
	}
	return nil
}

// CheckSSHFiles explains a qemu+ssh URI before it is saved. keyfile and
// known_hosts stay optional. When present they must be absolute paths whose
// basename is a single file name. OpenSSH still reads the files itself.
// A path is not opened here. Host key mismatch is reported by OpenSSH as
// "Host key verification failed". An unanswered host fails after the SSH
// ConnectTimeout of 10 seconds. Other schemes are ignored.
func CheckSSHFiles(uri string) error {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "qemu+ssh" {
		return nil
	}
	query := u.Query()
	known := query.Get("known_hosts")
	if known == "" {
		known = query.Get("knownhosts")
	}
	if err := sshMaterialName(known, "known_hosts"); err != nil {
		return err
	}
	if err := sshMaterialName(query.Get("keyfile"), "私钥"); err != nil {
		return err
	}
	return nil
}

func sshMaterialName(path, label string) error {
	if path == "" {
		return nil
	}
	if !filepath.IsAbs(path) {
		return fmt.Errorf("SSH %s 必须是绝对路径", label)
	}
	if strings.Contains(path, "..") {
		return fmt.Errorf("SSH %s 路径无效", label)
	}
	base := filepath.Base(path)
	if base != path[strings.LastIndex(path, "/")+1:] {
		return fmt.Errorf("SSH %s 路径无效", label)
	}
	return nil
}
func containsControl(value string) bool {
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return true
		}
	}
	return false
}

func validateURIHost(host string) error {
	if host == "" || len(host) > 253 || !utf8.ValidString(host) {
		return fmt.Errorf("libvirt URI hostname is invalid")
	}
	if ip := net.ParseIP(host); ip != nil {
		if ip.IsUnspecified() {
			return fmt.Errorf("libvirt URI must not use an unspecified host address")
		}
		return nil
	}
	host = strings.TrimSuffix(host, ".")
	if host == "" || len(host) > 253 {
		return fmt.Errorf("libvirt URI hostname is invalid")
	}
	for _, label := range strings.Split(host, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return fmt.Errorf("libvirt URI hostname contains an invalid label")
		}
		for _, r := range label {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
				continue
			}
			return fmt.Errorf("libvirt URI hostname contains invalid characters")
		}
	}
	return nil
}

func validSSHUsername(username string) bool {
	if username == "" || len(username) > 64 || username[0] == '-' || username[0] == '.' {
		return false
	}
	for _, r := range username {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.' {
			continue
		}
		return false
	}
	return true
}

func (r *Runner) Validate(req Request) error {
	if _, known := toolNames[req.Tool]; !known {
		return fmt.Errorf("%w: %s", ErrUnknownTool, req.Tool)
	}
	if req.SSH == nil {
		if _, ok := r.paths[req.Tool]; !ok {
			return fmt.Errorf("%w: %s", ErrToolMissing, req.Tool)
		}
	} else {
		if r.sshPath == "" {
			return fmt.Errorf("%w: %s", ErrToolMissing, "ssh")
		}
		if err := req.SSH.Validate(); err != nil {
			return fmt.Errorf("%w: %v", ErrInvalidArgs, err)
		}
	}
	if len(req.Args) == 0 && !AllowsEmptyArgs(req.Tool) {
		return fmt.Errorf("%w: at least one argument is required", ErrInvalidArgs)
	}
	if len(req.Args) > r.maxArgs {
		return fmt.Errorf("%w: too many arguments (max %d)", ErrInvalidArgs, r.maxArgs)
	}
	total := 0
	for _, a := range req.Args {
		if strings.ContainsRune(a, 0) {
			return fmt.Errorf("%w: NUL byte in argument", ErrInvalidArgs)
		}
		total += len(a)
		if len(a) > 4096 {
			return fmt.Errorf("%w: argument is too long", ErrInvalidArgs)
		}
	}
	if total > 32*1024 {
		return fmt.Errorf("%w: arguments are too large", ErrInvalidArgs)
	}
	if req.Interactive && req.Stdin != "" {
		return fmt.Errorf("%w: interactive commands receive input through the stream", ErrInvalidArgs)
	}
	if len(req.Stdin) > r.maxStdinBytes {
		return fmt.Errorf("%w: stdin is too large", ErrInvalidArgs)
	}
	if UsesHostURI(req.Tool) {
		if req.Tool != "virsh" {
			if err := rejectConnectionOverride(req.Tool, req.Args); err != nil {
				return err
			}
		}
		if strings.TrimSpace(req.ConnectURI) == "" {
			return fmt.Errorf("%w: a libvirt connection URI is required for %s", ErrInvalidArgs, req.Tool)
		}
		if err := ValidateURI(req.ConnectURI); err != nil {
			return err
		}
		if req.ConnectURI != "" && strings.ContainsAny(req.ConnectURI, " \t\r\n\x00") {
			return fmt.Errorf("%w: invalid character in connection URI", ErrInvalidArgs)
		}
	}
	if req.Tool == "virsh" {
		for _, a := range req.Args {
			// GNU getopt accepts unambiguous long-option prefixes, so --con and
			// --conn can select --connect just as effectively as the full name.
			if a == "--" {
				break
			}
			longName := ""
			if strings.HasPrefix(a, "--") {
				longName, _, _ = strings.Cut(strings.TrimPrefix(a, "--"), "=")
			}
			if a == "-c" || strings.HasPrefix(a, "-c") || (longName != "" && strings.HasPrefix("connect", longName)) {
				return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
			}
			if strings.ContainsAny(a, "\r\n\x00") {
				return fmt.Errorf("%w: control character in argument", ErrInvalidArgs)
			}
		}
		if virshCommandOverridesConnection(req.Args) {
			return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
		}
	}
	if !UsesHostURI(req.Tool) && req.ConnectURI != "" {
		return fmt.Errorf("%w: %s 不接受 libvirt 连接 URI", ErrNotAllowed, req.Tool)
	}
	if blocked, reason := Blocked(req.Tool, req.Args); blocked && !serialConsoleSession(req) {
		return fmt.Errorf("%w: %s", ErrNotAllowed, reason)
	}
	if err := ValidateAsyncMode(req.Tool, req.Args); err != nil {
		return err
	}
	return nil
}

// serialConsoleSession is the built-in serial page, not a command-center job.
// virsh console stays blocked for asynchronous jobs because those jobs cannot
// own a terminal. The serial handler sets Interactive and passes no stdin.
func serialConsoleSession(req Request) bool {
	if !req.Interactive || req.Tool != "virsh" || req.Stdin != "" {
		return false
	}
	name := virshCommandName(req.Args)
	if name == "" || !strings.HasPrefix("console", name) {
		return false
	}
	for _, arg := range req.Args {
		if arg == "--force" || arg == "--resume" || strings.HasPrefix(arg, "--devname") {
			return false
		}
	}
	return true
}

func rejectConnectionOverride(tool string, args []string) error {
	shortConnect := hostURIFlags[tool]
	for index, arg := range args {
		if arg == "--" {
			if tool == "virt-admin" && index+1 < len(args) && isConnectCommand(args[index+1]) {
				return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
			}
			break
		}
		longName := ""
		if strings.HasPrefix(arg, "--") {
			longName, _, _ = strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		}
		if longName != "" && strings.HasPrefix("connect", longName) {
			return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
		}
		if shortConnect && arg != "-" && strings.HasPrefix(arg, "-c") {
			return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
		}
		if tool == "virt-admin" && !strings.HasPrefix(arg, "-") && isConnectCommand(arg) {
			return fmt.Errorf("%w: connection URI is managed by the host profile", ErrNotAllowed)
		}
		if strings.ContainsAny(arg, "\r\n\x00") {
			return fmt.Errorf("%w: control character in argument", ErrInvalidArgs)
		}
	}
	return nil
}

// virshCommandOverridesConnection looks for the built-in "connect" command,
// which changes the libvirt connection independently of --connect. Global
// options may precede the command and some of them consume a value.
func virshCommandOverridesConnection(args []string) bool {
	if isConnectCommand(virshCommandName(args)) {
		return true
	}
	// Keep a conservative argv scan as well. GNU getopt permits clustered short
	// flags such as -qc URI, so the command token alone is not sufficient.
	for _, arg := range args {
		if arg == "--" {
			break
		}
		longName := ""
		if strings.HasPrefix(arg, "--") {
			longName, _, _ = strings.Cut(strings.TrimPrefix(arg, "--"), "=")
		}
		if longName != "" && strings.HasPrefix("connect", longName) {
			return true
		}
		if arg != "-" && strings.HasPrefix(arg, "-") && !strings.HasPrefix(arg, "--") && strings.Contains(strings.TrimPrefix(arg, "-"), "c") {
			return true
		}
	}
	return false
}

// virshCommandName finds the command token after virsh global options. It is
// shared by the connection-override and blocked-command checks so option
// prefixes or clustered short flags cannot hide the effective command.
func virshCommandName(args []string) string {
	for index := 0; index < len(args); index++ {
		arg := args[index]
		if arg == "--" {
			if index+1 < len(args) {
				return args[index+1]
			}
			return ""
		}
		if arg == "-" || !strings.HasPrefix(arg, "-") {
			return arg
		}
		if strings.HasPrefix(arg, "--") {
			name, _, hasValue := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
			if !hasValue && virshLongOptionTakesValue(name) {
				index++
			}
			continue
		}
		// GNU getopt allows short flags to be clustered, and an option that
		// takes a value consumes either the rest of the cluster or the next
		// argv item. Parse that shape before deciding which token is the
		// command so a clustered -c cannot hide a connection override.
		rest := strings.TrimPrefix(arg, "-")
		for offset := 0; offset < len(rest); offset++ {
			option := rest[offset]
			if virshShortOptionTakesValue(option) {
				if offset == len(rest)-1 {
					index++
				}
				break
			}
		}
	}
	return ""
}

func isConnectCommand(command string) bool {
	// vshCommandOpt allows unique command-name prefixes. Reject every prefix
	// conservatively so an abbreviation cannot select connect indirectly.
	return command != "" && strings.HasPrefix("connect", command)
}

func virshLongOptionTakesValue(name string) bool {
	if name == "" {
		return false
	}
	valueOptions := []string{
		"connect", "debug", "escape", "keepalive-count", "keepalive-interval", "log",
	}
	flagOptions := []string{"echo", "help", "quiet", "readonly", "timing", "version"}
	valueMatch := false
	flagMatch := false
	for _, option := range valueOptions {
		if strings.HasPrefix(option, name) {
			valueMatch = true
			break
		}
	}
	for _, option := range flagOptions {
		if strings.HasPrefix(option, name) {
			flagMatch = true
			break
		}
	}
	return valueMatch && !flagMatch
}

func virshShortOptionTakesValue(option byte) bool {
	switch option {
	case 'c', 'd', 'e', 'k', 'K', 'l':
		return true
	}
	return false
}

var toolNames = map[string]struct{}{
	"virsh": {}, "qemu-img": {}, "qemu-io": {}, "qemu-nbd": {},
	"qemu-storage-daemon": {}, "qemu-pr-helper": {}, "qemu-trace-stap": {},
	"qemu-vmsr-helper": {}, "qemu-vnc": {},
}

// UsesHostURI reports whether a tool accepts a libvirt connection URI and
// should therefore be bound to the selected host profile. libguestfs and
// virtinst tools take the same global --connect option as virsh.
func UsesHostURI(tool string) bool {
	_, ok := hostURIFlags[tool]
	return ok
}

// hostURIFlags controls both injection and rejection of user-supplied
// connection options. The boolean records whether the tool's short -c also
// means --connect; virt-install's -c is --cdrom and must remain usable.
var hostURIFlags = map[string]bool{
	"virsh":      true,
	"virt-admin": true, "virt-install": false, "virt-clone": false,
	"virt-convert": false, "virt-xml": true,
	"virt-alignment-scan": true, "virt-cat": true, "virt-copy-in": true,
	"virt-copy-out": true, "virt-customize": true, "virt-df": true,
	"virt-diff": true, "virt-edit": true, "virt-filesystems": true,
	"virt-get-kernel": true, "virt-inspector": true,
	"virt-list-filesystems": true, "virt-list-partitions": true,
	"virt-log": true, "virt-ls": true, "virt-rescue": true,
	"virt-sysprep": true,
	"virt-tail":    true, "virt-tar": true, "virt-tar-in": true,
	"virt-tar-out": true, "virt-win-reg": true, "virt-top": true,
	"guestfish": true, "guestmount": true,
}

func init() {
	for _, name := range config.VirtToolNames {
		toolNames[name] = struct{}{}
	}
}

func (r *Runner) Run(ctx context.Context, req Request) (Result, error) {
	if err := r.Validate(req); err != nil {
		return Result{}, err
	}
	timeout := req.Timeout
	if timeout <= 0 {
		timeout = r.defaultTimeout
	}
	if timeout > r.maxTimeout {
		timeout = r.maxTimeout
	}
	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	argv := []string{}
	if req.Tool == "virsh" && req.ReadOnly {
		argv = append(argv, "--readonly")
	}
	if UsesHostURI(req.Tool) && req.ConnectURI != "" {
		argv = append(argv, "--connect", req.ConnectURI)
	}
	argv = append(argv, req.Args...)

	if req.SSH != nil {
		script := remote.ExecScript(r.remotePATH, append([]string{req.Tool}, argv...))
		var sshArgs []string
		var err error
		if req.Interactive {
			sshArgs, err = req.SSH.InteractiveCommandArgs(script)
		} else {
			sshArgs, err = req.SSH.CommandArgs(script)
		}
		if err != nil {
			return Result{}, err
		}
		display := append([]string{"ssh", req.SSH.Destination(), "--", req.Tool}, argv...)
		if req.Interactive {
			return r.runInteractive(runCtx, timeout, r.sshPath, sshArgs, req.Input, req.Output, display, req.HostID)
		}
		return r.runProcess(runCtx, timeout, r.sshPath, sshArgs, req.Stdin, display, req.HostID)
	}

	display := append([]string{req.Tool}, argv...)
	if req.Interactive {
		return r.runInteractive(runCtx, timeout, r.paths[req.Tool], argv, req.Input, req.Output, display, req.HostID)
	}
	return r.runProcess(runCtx, timeout, r.paths[req.Tool], argv, req.Stdin, display, req.HostID)
}

// runInteractive gives the child a pseudoterminal. virsh console refuses to
// attach unless its stdin is a TTY, and the serial page has to forward bytes
// while the guest is still running instead of waiting for the process to exit.
func (r *Runner) runInteractive(runCtx context.Context, timeout time.Duration, path string, argv []string, input io.Reader, output io.Writer, display []string, hostID string) (Result, error) {
	if output == nil {
		return Result{}, fmt.Errorf("%w: interactive command requires an output writer", ErrInvalidArgs)
	}
	primary, replica, err := openPty()
	if err != nil {
		return Result{}, err
	}
	defer primary.Close()
	stdout := newLimitedBuffer(int64(r.maxOutputBytes))
	stderr := newLimitedBuffer(int64(r.maxOutputBytes))
	// #nosec G204 -- path is resolved from the fixed tool allowlist; argv is never shell-interpreted.
	cmd := exec.Command(path, argv...)
	// Stdin and stdout need separate descriptors. One shared descriptor lets a
	// line-oriented child read the bytes it just wrote before the panel's input
	// arrives.
	stdin, err := os.Open(replica.Name())
	if err != nil {
		_ = replica.Close()
		return Result{}, fmt.Errorf("open interactive input: %w", err)
	}
	stdoutFile, err := os.OpenFile(replica.Name(), os.O_WRONLY, 0)
	if err != nil {
		_ = stdin.Close()
		_ = replica.Close()
		return Result{}, fmt.Errorf("open interactive output: %w", err)
	}
	cmd.Stdin = stdin
	cmd.Stdout = stdoutFile
	cmd.Stderr = stderr
	cmd.Env = runnerEnv(hostID)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	cmd.WaitDelay = 5 * time.Second
	start := time.Now()
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		_ = stdoutFile.Close()
		_ = replica.Close()
		return Result{}, err
	}
	// Close every parent copy only after Start has duplicated the descriptors.
	// Closing them earlier leaves the child with a closed tty.
	if err := errors.Join(stdin.Close(), stdoutFile.Close(), replica.Close()); err != nil {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return Result{}, err
	}
	copyErr := make(chan error, 2)
	go func() {
		_, err := io.Copy(io.MultiWriter(output, stdout), primary)
		copyErr <- err
	}()
	go func() {
		if input == nil {
			copyErr <- nil
			return
		}
		_, err := io.Copy(primary, input)
		copyErr <- err
	}()
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	var waitErr error
	select {
	case waitErr = <-waitCh:
	case <-runCtx.Done():
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		waitErr = <-waitCh
	}
	_ = primary.Close()
	duration := time.Since(start)
	result := Result{
		Stdout:    sanitizeCommandText(stdout.String()),
		Stderr:    sanitizeCommandText(stderr.String()),
		Truncated: stdout.Truncated() || stderr.Truncated(),
		Duration:  duration,
		Command:   display,
	}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if waitErr != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return result, fmt.Errorf("command timed out after %s", timeout)
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			return result, context.Canceled
		}
		var exitErr *exec.ExitError
		if errors.As(waitErr, &exitErr) {
			return result, fmt.Errorf("command exited with code %d", exitErr.ExitCode())
		}
		return result, waitErr
	}
	return result, nil
}

func openPty() (*os.File, *os.File, error) {
	primary, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("open pseudoterminal: %w", err)
	}
	// Unlock the peer before opening it. A locked pty is not usable by the child.
	if err := unix.IoctlSetPointerInt(int(primary.Fd()), unix.TIOCSPTLCK, 0); err != nil {
		_ = primary.Close()
		return nil, nil, fmt.Errorf("unlock pseudoterminal: %w", err)
	}
	index, err := unix.IoctlGetInt(int(primary.Fd()), unix.TIOCGPTN)
	if err != nil {
		_ = primary.Close()
		return nil, nil, fmt.Errorf("name pseudoterminal: %w", err)
	}
	replica, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", index), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		_ = primary.Close()
		return nil, nil, fmt.Errorf("open pseudoterminal replica: %w", err)
	}
	return primary, replica, nil
}

func (r *Runner) runProcess(runCtx context.Context, timeout time.Duration, path string, argv []string, stdin string, display []string, hostID string) (Result, error) {
	stdout := newLimitedBuffer(int64(r.maxOutputBytes))
	stderr := newLimitedBuffer(int64(r.maxOutputBytes))
	// #nosec G204 -- path is resolved from the fixed tool allowlist; argv is never shell-interpreted.
	cmd := exec.Command(path, argv...)
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Env = runnerEnv(hostID)
	// The panel must not orphan a direct child if it is killed abruptly. A
	// daemonizing grandchild can still escape a process group, which is why
	// ValidateAsyncMode rejects the documented daemon/fork flags above.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	// If a descendant escapes the process group and keeps stdout/stderr open,
	// Wait must still return after the group has been killed.
	cmd.WaitDelay = 5 * time.Second

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return Result{}, err
	}
	waitCh := make(chan error, 1)
	go func() { waitCh <- cmd.Wait() }()
	var err error
	select {
	case err = <-waitCh:
	case <-runCtx.Done():
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		err = <-waitCh
	}
	duration := time.Since(start)
	result := Result{
		Stdout:    sanitizeCommandText(stdout.String()),
		Stderr:    sanitizeCommandText(stderr.String()),
		Truncated: stdout.Truncated() || stderr.Truncated(),
		Duration:  duration,
		Command:   display,
	}
	if cmd.ProcessState != nil {
		result.ExitCode = cmd.ProcessState.ExitCode()
	}
	if err != nil {
		if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
			return result, fmt.Errorf("command timed out after %s", timeout)
		}
		if errors.Is(runCtx.Err(), context.Canceled) {
			return result, context.Canceled
		}
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			return result, fmt.Errorf("command exited with code %d", exitErr.ExitCode())
		}
		return result, err
	}
	return result, nil
}

func runnerEnv(hostID string) []string {
	allowed := map[string]bool{
		"PATH": true, "HOME": true, "USER": true, "LOGNAME": true, "TMPDIR": true,
		"TZ": true, "LANG": true, "LC_ALL": true, "LC_CTYPE": true,
		"SSH_AUTH_SOCK": true, "SSH_AGENT_PID": true, "XDG_RUNTIME_DIR": true,
	}
	// These families carry libvirt/QEMU/libguestfs runtime configuration such as
	// alternate appliance paths, libvirt auth files and QEMU dependency paths.
	// Keep the allowlist narrow so unrelated application secrets never leak into
	// child processes.
	prefixes := []string{"LIBVIRT_", "VIRSH_", "LIBGUESTFS_", "GUESTFS_", "VIRT_", "QEMU_"}
	var env []string
	if hostID != "" {
		env = append(env, "LIBVIRT_HOST_ID="+hostID)
	}
	for _, item := range os.Environ() {
		key, _, ok := strings.Cut(item, "=")
		if key == "LIBVIRT_HOST_ID" {
			continue
		}
		if !ok {
			continue
		}
		allowedKey := allowed[key]
		if !allowedKey {
			for _, prefix := range prefixes {
				if strings.HasPrefix(key, prefix) {
					allowedKey = true
					break
				}
			}
		}
		if allowedKey {
			env = append(env, item)
		}
	}
	// Deterministic locale avoids localized parser output. C.UTF-8 keeps
	// non-ASCII names intact; plain C makes libvirt replace them with bytes
	// that are then discarded as invalid snapshot names.
	env = replaceEnv(env, "LC_ALL", "C.UTF-8")
	env = replaceEnv(env, "LANG", "C.UTF-8")
	sort.Strings(env)
	return env
}

func replaceEnv(env []string, key, value string) []string {
	prefix := key + "="
	for i, item := range env {
		if strings.HasPrefix(item, prefix) {
			env[i] = prefix + value
			return env
		}
	}
	return append(env, prefix+value)
}

func sanitizeCommandText(value string) string {
	value = strings.ReplaceAll(value, "\x00", "")
	return strings.ToValidUTF8(value, "�")
}

type limitedBuffer struct {
	mu        sync.Mutex
	buf       bytes.Buffer
	limit     int64
	truncated bool
}

func newLimitedBuffer(limit int64) *limitedBuffer { return &limitedBuffer{limit: limit} }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	remaining := b.limit - int64(b.buf.Len())
	if remaining <= 0 {
		b.truncated = true
		return len(p), nil
	}
	if int64(len(p)) > remaining {
		_, _ = b.buf.Write(p[:remaining])
		b.truncated = true
		return len(p), nil
	}
	_, _ = b.buf.Write(p)
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

func (b *limitedBuffer) Truncated() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.truncated
}

func CommandLine(tool string, argv []string) string {
	parts := make([]string, 0, len(argv)+1)
	parts = append(parts, tool)
	for _, a := range redactSecretArgs(argv) {
		parts = append(parts, shellQuote(a))
	}
	return strings.Join(parts, " ")
}

// redactSecretArgs hides password and secret values before they are written
// into a job label, queue row, or command preview. File paths that name a
// secret stay visible; only the secret material is replaced.
func redactSecretArgs(argv []string) []string {
	if len(argv) == 0 {
		return argv
	}
	out := append([]string(nil), argv...)
	command := ""
	if !strings.HasPrefix(out[0], "-") {
		command = out[0]
	}
	for i := 0; i < len(out); i++ {
		arg := out[i]
		if arg == "--" {
			break
		}
		if command == "set-user-password" && i == 3 && !strings.HasPrefix(arg, "-") {
			out[i] = "[redacted]"
			continue
		}
		if command == "secret-set-value" && i > 1 && !strings.HasPrefix(arg, "-") && !previousIsFile(out, i) {
			out[i] = "[redacted]"
			continue
		}
		name, value, attached := splitSecretOption(arg)
		if name == "" {
			continue
		}
		if attached {
			out[i] = name + "=" + redactSecretValue(name, value)
			continue
		}
		if i+1 < len(out) && secretValueFollows(out[i+1]) {
			i++
			out[i] = redactSecretValue(name, out[i])
		}
	}
	return out
}

func previousIsFile(args []string, index int) bool {
	if index == 0 {
		return false
	}
	previous := args[index-1]
	return previous == "--file" || strings.HasPrefix(previous, "--file=")
}

func secretValueFollows(value string) bool {
	return value != "" && !strings.HasPrefix(value, "-")
}

func splitSecretOption(arg string) (name, value string, attached bool) {
	if !strings.HasPrefix(arg, "--") || arg == "--" {
		return "", "", false
	}
	body, value, attached := strings.Cut(strings.TrimPrefix(arg, "--"), "=")
	switch body {
	case "password", "root-password", "secret":
		return "--" + body, value, attached
	default:
		return "", "", false
	}
}

func redactSecretValue(name, value string) string {
	if name == "--secret" {
		left, right, found := strings.Cut(value, ",")
		if found && left != "" && !strings.Contains(left, ":") {
			return "[redacted]," + right
		}
		return "[redacted]"
	}
	user, selector, found := strings.Cut(value, ":")
	if !found || user == "" || strings.ContainsAny(user, " \t") {
		return "[redacted]"
	}
	kind, _, _ := strings.Cut(selector, ":")
	switch kind {
	case "password", "file", "random":
		return user + ":" + kind + ":[redacted]"
	default:
		return user + ":[redacted]"
	}
}

// RedactLabel hides secret arguments inside a stored command label. Labels are
// truncated for the queue, so a missing closing quote is still redacted.
func RedactLabel(tool, label string) string {
	fields := splitLabel(label)
	if len(fields) == 0 || (tool != "" && fields[0] != tool) {
		return label
	}
	redacted := CommandLine(fields[0], fields[1:])
	if redacted == "" {
		return label
	}
	return redacted
}

func splitLabel(label string) []string {
	var fields []string
	var current strings.Builder
	quoted := false
	for i := 0; i < len(label); i++ {
		switch label[i] {
		case '\'':
			if quoted && i+3 < len(label) && label[i:i+4] == `'\''` {
				current.WriteByte('\'')
				i += 3
				continue
			}
			quoted = !quoted
		case ' ', '\t':
			if quoted {
				current.WriteByte(label[i])
				continue
			}
			if current.Len() > 0 {
				fields = append(fields, current.String())
				current.Reset()
			}
		default:
			current.WriteByte(label[i])
		}
	}
	if current.Len() > 0 {
		fields = append(fields, current.String())
	}
	return fields
}

// RedactOutput removes secret material that a guest tool echoes into the
// saved task log. Ordinary command output is unchanged.
func RedactOutput(tool string, args []string, output string) string {
	if output == "" {
		return output
	}
	for _, secret := range secretMaterial(tool, args) {
		if len(secret) < 4 {
			continue
		}
		output = strings.ReplaceAll(output, secret, "[redacted]")
	}
	return output
}

func secretMaterial(tool string, args []string) []string {
	var secrets []string
	command := ""
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		command = args[0]
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			break
		}
		if command == "set-user-password" && i == 3 && !strings.HasPrefix(arg, "-") {
			secrets = append(secrets, arg)
			continue
		}
		if tool == "virsh" && command == "secret-set-value" && i > 1 && !strings.HasPrefix(arg, "-") && !previousIsFile(args, i) {
			secrets = append(secrets, arg)
			continue
		}
		name, value, attached := splitSecretOption(arg)
		if name == "" {
			continue
		}
		if !attached {
			if i+1 >= len(args) || !secretValueFollows(args[i+1]) {
				continue
			}
			i++
			value = args[i]
		}
		secrets = append(secrets, secretPieces(name, value)...)
	}
	return secrets
}

func secretPieces(name, value string) []string {
	if name == "--secret" {
		left, _, found := strings.Cut(value, ",")
		if found {
			return []string{left}
		}
		return []string{value}
	}
	user, selector, found := strings.Cut(value, ":")
	if !found {
		return []string{value}
	}
	kind, secret, hasSecret := strings.Cut(selector, ":")
	switch kind {
	case "password":
		if hasSecret && secret != "" {
			return []string{secret}
		}
		return nil
	case "file":
		return nil
	case "random":
		return nil
	default:
		if user != "" && selector != "" {
			return []string{selector}
		}
		return []string{value}
	}
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	if !strings.ContainsAny(s, " \t\n'\"\\$`;&|<>(){}[]*?!") {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'"
}
