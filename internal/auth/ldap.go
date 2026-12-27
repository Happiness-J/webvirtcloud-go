package auth

import (
	"context"
	"crypto/tls"
	"fmt"
	"net"
	"strings"
	"time"

	ldap "github.com/go-ldap/ldap/v3"
)

// LDAPConfig configures optional directory authentication. When Enabled is
// false, local database authentication remains the only login path.
type LDAPConfig struct {
	Enabled      bool
	URL          string
	BindDN       string
	BindPassword string
	BaseDN       string
	UserFilter   string
	StartTLS     bool
	InsecureTLS  bool
	Timeout      time.Duration
}

// LDAPIdentity is the directory user matched by a successful bind.
type LDAPIdentity struct {
	DN       string
	Username string
}

// LDAPAuthenticator verifies a username and password against an LDAP directory.
type LDAPAuthenticator struct {
	cfg  LDAPConfig
	dial func(ctx context.Context, url string, tlsConfig *tls.Config) (ldapConn, error)
}

// PublicView is the directory configuration an administrator may see.
// Bind passwords are never included.
type PublicView struct {
	Enabled     bool
	URL         string
	BindDN      string
	BindSecret  bool
	BaseDN      string
	UserFilter  string
	StartTLS    bool
	InsecureTLS bool
	Timeout     string
}

type ldapConn interface {
	StartTLS(config *tls.Config) error
	SetTimeout(timeout time.Duration)
	Bind(username, password string) error
	Search(request *ldap.SearchRequest) (*ldap.SearchResult, error)
	Close() error
}

// NewLDAPAuthenticator validates configuration. A disabled configuration
// still returns an authenticator so operators can see the current settings.
func NewLDAPAuthenticator(cfg LDAPConfig) (*LDAPAuthenticator, error) {
	if !cfg.Enabled {
		if strings.TrimSpace(cfg.UserFilter) == "" {
			cfg.UserFilter = "(uid=%s)"
		}
		if cfg.Timeout <= 0 {
			cfg.Timeout = 5 * time.Second
		}
		return &LDAPAuthenticator{cfg: cfg, dial: dialLDAP}, nil
	}
	if strings.TrimSpace(cfg.URL) == "" || strings.TrimSpace(cfg.BaseDN) == "" || strings.TrimSpace(cfg.UserFilter) == "" {
		return nil, fmt.Errorf("LDAP URL、Base DN 和用户过滤器都不能为空")
	}
	if !strings.Contains(cfg.UserFilter, "%s") {
		return nil, fmt.Errorf("LDAP 用户过滤器必须包含一个 %%s 用户名占位符")
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = 5 * time.Second
	}
	return &LDAPAuthenticator{cfg: cfg, dial: dialLDAP}, nil
}

func (a *LDAPAuthenticator) Enabled() bool { return a != nil && a.cfg.Enabled }

// View returns the non-secret directory settings. A nil authenticator is disabled.
func (a *LDAPAuthenticator) View() PublicView {
	if a == nil {
		return PublicView{UserFilter: "(uid=%s)", Timeout: "5s"}
	}
	timeout := a.cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return PublicView{
		Enabled: a.cfg.Enabled, URL: a.cfg.URL, BindDN: a.cfg.BindDN,
		BindSecret: strings.TrimSpace(a.cfg.BindPassword) != "",
		BaseDN:     a.cfg.BaseDN, UserFilter: a.cfg.UserFilter,
		StartTLS: a.cfg.StartTLS, InsecureTLS: a.cfg.InsecureTLS,
		Timeout: timeout.String(),
	}
}

// TestServiceBind dials the configured directory and binds the service account.
// It does not search for or authenticate an end user.
func (a *LDAPAuthenticator) TestServiceBind(ctx context.Context) error {
	if a == nil || !a.cfg.Enabled {
		return fmt.Errorf("LDAP 未启用")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	conn, err := a.open(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()
	if strings.TrimSpace(a.cfg.BindDN) == "" {
		return fmt.Errorf("未配置服务账号，已跳过绑定")
	}
	if err := conn.Bind(a.cfg.BindDN, a.cfg.BindPassword); err != nil {
		return fmt.Errorf("LDAP 服务账号绑定失败")
	}
	return nil
}

// Authenticate searches for the username with the service bind, then verifies
// the submitted password by binding as the matched user.
func (a *LDAPAuthenticator) Authenticate(ctx context.Context, username, password string) (LDAPIdentity, error) {
	if a == nil || !a.cfg.Enabled {
		return LDAPIdentity{}, fmt.Errorf("LDAP 未启用")
	}
	if err := ctx.Err(); err != nil {
		return LDAPIdentity{}, err
	}
	if !validLDAPUsername(username) || password == "" {
		return LDAPIdentity{}, fmt.Errorf("LDAP 登录失败")
	}
	conn, err := a.open(ctx)
	if err != nil {
		return LDAPIdentity{}, err
	}
	defer conn.Close()
	if strings.TrimSpace(a.cfg.BindDN) == "" {
		return LDAPIdentity{}, fmt.Errorf("LDAP 服务账号绑定失败")
	}
	if err := conn.Bind(a.cfg.BindDN, a.cfg.BindPassword); err != nil {
		return LDAPIdentity{}, fmt.Errorf("LDAP 服务账号绑定失败")
	}
	filter := fmt.Sprintf(a.cfg.UserFilter, ldap.EscapeFilter(username))
	result, err := conn.Search(&ldap.SearchRequest{
		BaseDN:     a.cfg.BaseDN,
		Scope:      ldap.ScopeWholeSubtree,
		Filter:     filter,
		Attributes: []string{"uid", "sAMAccountName", "dn"},
		SizeLimit:  2,
		TimeLimit:  int(a.cfg.Timeout.Seconds()),
	})
	if err != nil || len(result.Entries) != 1 {
		return LDAPIdentity{}, fmt.Errorf("LDAP 登录失败")
	}
	entry := result.Entries[0]
	if err := conn.Bind(entry.DN, password); err != nil {
		return LDAPIdentity{}, fmt.Errorf("LDAP 登录失败")
	}
	return LDAPIdentity{DN: entry.DN, Username: username}, nil
}

func (a *LDAPAuthenticator) open(ctx context.Context) (ldapConn, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	timeout := a.cfg.Timeout
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	dialCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	conn, err := a.dial(dialCtx, a.cfg.URL, a.tlsConfig())
	if err != nil {
		if dialCtx.Err() != nil && ctx.Err() == nil {
			return nil, fmt.Errorf("连接 LDAP 失败: %w", context.DeadlineExceeded)
		}
		return nil, fmt.Errorf("连接 LDAP 失败: %w", err)
	}
	conn.SetTimeout(timeout)
	if a.cfg.StartTLS {
		if err := conn.StartTLS(a.tlsConfig()); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("LDAP StartTLS 失败: %w", err)
		}
	}
	return conn, nil
}

func (a *LDAPAuthenticator) tlsConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12, InsecureSkipVerify: a.cfg.InsecureTLS} // #nosec G402 -- insecure TLS is an explicit operator opt-in for private lab directories.
}

func dialLDAP(ctx context.Context, url string, tlsConfig *tls.Config) (ldapConn, error) {
	dialer := &net.Dialer{}
	if deadline, ok := ctx.Deadline(); ok {
		dialer.Deadline = deadline
	}
	return ldap.DialURL(url, ldap.DialWithDialer(dialer), ldap.DialWithTLSConfig(tlsConfig))
}

func validLDAPUsername(username string) bool {
	if len(username) < 1 || len(username) > 64 {
		return false
	}
	for _, r := range username {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '_' || r == '-' {
			continue
		}
		return false
	}
	return true
}
