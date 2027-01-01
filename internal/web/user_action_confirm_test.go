package web

import (
	"os"
	"strings"
	"testing"
)

func TestUserDangerActionsRequireGradedConfirm(t *testing.T) {
	data, err := os.ReadFile("templates/users.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(data)
	disable := `{{if not .User.Disabled}} data-confirm="确定禁用这个账号吗？该用户会立即无法登录，已有会话也会失效。"{{end}}`
	reset := `data-confirm="确定重置这个用户的密码吗？旧密码立即失效，该用户的登录会话和 API 令牌也会失效。"`
	if !strings.Contains(body, disable) {
		t.Fatal("disabling a user submits without the danger confirmation")
	}
	if !strings.Contains(body, `class="btn small{{if not .User.Disabled}} danger{{end}}"`) {
		t.Fatal("disable is not marked as the destructive side of the toggle")
	}
	if !strings.Contains(body, reset) {
		t.Fatal("password reset submits without the danger confirmation")
	}
	resetAt := strings.Index(body, reset)
	if resetAt < 0 || !strings.Contains(body[max(0, resetAt-80):resetAt], `class="btn small danger"`) {
		t.Fatal("password reset is not marked danger")
	}
	if strings.Contains(body, `{{if .User.Disabled}} data-confirm`) {
		t.Fatal("enabling a disabled account is treated as a danger confirmation")
	}
}

func TestAccountDangerActionsRequireGradedConfirm(t *testing.T) {
	security, err := os.ReadFile("templates/account_security.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(security)
	for _, want := range []string{
		`data-confirm="确定关闭验证器吗？关闭后只凭密码就能登录，当前会话也会退出。"`,
		`data-confirm="确定吊销这个 API 令牌吗？使用它的脚本会立即无法访问。"`,
		`{{if .Current}} data-confirm="确定退出当前会话吗？这个浏览器会立即回到登录页。"{{else}} data-confirm="确定退出这个会话吗？对应浏览器的下次请求会被拒绝。"{{end}}`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("account security submits without graded confirmation: %s", want)
		}
	}
	if strings.Contains(body, `>关闭验证器</button>`) && !strings.Contains(body, `class="btn danger" data-confirm="确定关闭验证器`) {
		t.Fatal("closing the authenticator is not marked danger")
	}
	users, err := os.ReadFile("templates/users.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(users), `data-confirm="确定更新这个账号的角色吗？权限会立刻按新角色生效。"`) {
		t.Fatal("role update submits without confirmation")
	}
	password, err := os.ReadFile("templates/account_password.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(password), `class="btn danger" data-confirm="确定修改密码吗？当前会话和 API 令牌都会失效，需要重新登录。"`) {
		t.Fatal("password change submits without danger confirmation")
	}
}
