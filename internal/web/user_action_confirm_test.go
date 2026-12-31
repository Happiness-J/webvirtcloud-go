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
