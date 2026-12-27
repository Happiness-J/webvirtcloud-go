package auth

import (
	"context"
	"crypto/tls"
	"strings"
	"testing"
	"time"

	ldap "github.com/go-ldap/ldap/v3"
)

type fakeLDAPConn struct {
	binds    []string
	startTLS bool
	entries  []*ldap.Entry
}

func (f *fakeLDAPConn) StartTLS(*tls.Config) error {
	f.startTLS = true
	return nil
}

func (f *fakeLDAPConn) SetTimeout(time.Duration) {}

func (f *fakeLDAPConn) Bind(username, password string) error {
	f.binds = append(f.binds, username)
	if password == "wrong" {
		return errFakeBind
	}
	return nil
}

func (f *fakeLDAPConn) Search(*ldap.SearchRequest) (*ldap.SearchResult, error) {
	return &ldap.SearchResult{Entries: f.entries}, nil
}

type recordingLDAPConn struct {
	fakeLDAPConn
	last *ldap.SearchRequest
}

func (f *recordingLDAPConn) Search(request *ldap.SearchRequest) (*ldap.SearchResult, error) {
	f.last = request
	return f.fakeLDAPConn.Search(request)
}

func (f *fakeLDAPConn) Close() error { return nil }

var errFakeBind = errString("bind rejected")

type errString string

func (e errString) Error() string { return string(e) }

func TestLDAPViewOmitsBindPassword(t *testing.T) {
	authn, err := NewLDAPAuthenticator(LDAPConfig{
		Enabled: true, URL: "ldap://127.0.0.1:389", BindDN: "cn=service,dc=example,dc=com",
		BindPassword: "directory-secret", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)",
	})
	if err != nil {
		t.Fatal(err)
	}
	view := authn.View()
	if !view.BindSecret || strings.Contains(view.URL+view.BindDN+view.BaseDN, "directory-secret") {
		t.Fatalf("view leaked or lost secret state: %#v", view)
	}
}

func TestLDAPAuthenticateProvisionsMatchedUser(t *testing.T) {
	conn := &fakeLDAPConn{entries: []*ldap.Entry{{DN: "uid=dir963,dc=example,dc=com"}}}
	authn := &LDAPAuthenticator{
		cfg:  LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BindDN: "cn=service,dc=example,dc=com", BindPassword: "directory-secret", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)", Timeout: time.Second},
		dial: func(context.Context, string, *tls.Config) (ldapConn, error) { return conn, nil },
	}
	identity, err := authn.Authenticate(context.Background(), "dir963", "right")
	if err != nil {
		t.Fatal(err)
	}
	if identity.Username != "dir963" || identity.DN != "uid=dir963,dc=example,dc=com" {
		t.Fatalf("identity = %#v", identity)
	}
	if _, err := authn.Authenticate(context.Background(), "dir963", "wrong"); err == nil || !strings.Contains(err.Error(), "LDAP 登录失败") {
		t.Fatalf("wrong password = %v", err)
	}
}

func TestServiceBindWithoutAccountDoesNotClaimOutage(t *testing.T) {
	authn := &LDAPAuthenticator{cfg: LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389"}, dial: func(context.Context, string, *tls.Config) (ldapConn, error) {
		return &fakeLDAPConn{}, nil
	}}
	err := authn.TestServiceBind(context.Background())
	if err == nil || !strings.Contains(err.Error(), "未配置服务账号") {
		t.Fatalf("error = %v", err)
	}
}

func TestLDAPConfigRejectsMissingPlaceholder(t *testing.T) {
	_, err := NewLDAPAuthenticator(LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BaseDN: "dc=example,dc=com", UserFilter: "(uid=*)"})
	if err == nil || !strings.Contains(err.Error(), "占位符") {
		t.Fatalf("error = %v", err)
	}
}

func TestLDAPAuthenticateErrorOmitsPassword(t *testing.T) {
	authn := &LDAPAuthenticator{cfg: LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)"}, dial: func(context.Context, string, *tls.Config) (ldapConn, error) {
		return nil, errString("dial refused")
	}}
	_, err := authn.Authenticate(context.Background(), "dir963", "submitted-directory-secret")
	if err == nil || strings.Contains(err.Error(), "submitted-directory-secret") || !strings.Contains(err.Error(), "连接 LDAP 失败") {
		t.Fatalf("error = %v", err)
	}
}

func TestLDAPDialUsesConfiguredDeadline(t *testing.T) {
	var saw time.Duration
	authn := &LDAPAuthenticator{
		cfg: LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BindDN: "cn=service,dc=example,dc=com", BindPassword: "secret", Timeout: 2 * time.Second},
		dial: func(ctx context.Context, url string, tlsConfig *tls.Config) (ldapConn, error) {
			deadline, ok := ctx.Deadline()
			if !ok {
				t.Fatal("dial context has no deadline")
			}
			saw = time.Until(deadline)
			if url != "ldap://127.0.0.1:389" || tlsConfig.MinVersion != tls.VersionTLS12 || tlsConfig.InsecureSkipVerify {
				t.Fatalf("dial args url=%s tls=%#v", url, tlsConfig)
			}
			return nil, errString("dial refused")
		},
	}
	err := authn.TestServiceBind(context.Background())
	if err == nil || !strings.Contains(err.Error(), "连接 LDAP 失败") || strings.Contains(err.Error(), "secret") {
		t.Fatalf("error = %v", err)
	}
	if saw < 1500*time.Millisecond || saw > 2*time.Second {
		t.Fatalf("deadline remaining = %s", saw)
	}
}

func TestLDAPFilterEscapesUsernameAndRejectsEmptyServiceBind(t *testing.T) {
	conn := &recordingLDAPConn{fakeLDAPConn: fakeLDAPConn{entries: []*ldap.Entry{{DN: "uid=ada,dc=example,dc=com"}}}}
	authn := &LDAPAuthenticator{
		cfg:  LDAPConfig{Enabled: true, URL: "ldap://127.0.0.1:389", BaseDN: "dc=example,dc=com", UserFilter: "(uid=%s)", Timeout: time.Second},
		dial: func(context.Context, string, *tls.Config) (ldapConn, error) { return conn, nil },
	}
	if _, err := authn.Authenticate(context.Background(), "ada", "right"); err == nil || !strings.Contains(err.Error(), "LDAP 服务账号绑定失败") {
		t.Fatalf("empty service bind = %v", err)
	}
	authn.cfg.BindDN = "cn=service,dc=example,dc=com"
	authn.cfg.BindPassword = "directory-secret"
	authn.cfg.UserFilter = "(&(uid=%s)(objectClass=person))"
	if _, err := authn.Authenticate(context.Background(), "a)(uid=*", "right"); err == nil || !strings.Contains(err.Error(), "LDAP 登录失败") {
		t.Fatalf("injection username = %v", err)
	}
	if conn.last != nil {
		t.Fatal("unsafe username reached the directory filter")
	}
	identity, err := authn.Authenticate(context.Background(), "ada", "right")
	if err != nil {
		t.Fatal(err)
	}
	if identity.DN != "uid=ada,dc=example,dc=com" || conn.last == nil || conn.last.Filter != "(&(uid=ada)(objectClass=person))" || conn.last.SizeLimit != 2 {
		t.Fatalf("identity=%#v filter=%#v", identity, conn.last)
	}
}
