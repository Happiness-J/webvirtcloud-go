package web

import (
	"os"
	"strings"
	"testing"
)

func TestConfirmScriptChecksFormBeforeDialog(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	validity := strings.Index(script, "form.checkValidity()")
	dialog := strings.Index(script, "showChangePreview")
	if validity < 0 || dialog < 0 || validity > dialog {
		t.Fatal("confirmation preview runs before native form validation")
	}
	if !strings.Contains(script, "连接已隐藏") || !strings.Contains(script, "已隐藏") {
		t.Fatal("preview does not hide connection or secret text")
	}
	if strings.Contains(script, "button.closest('section, form, body').prepend(dialog)") {
		t.Fatal("change preview is inserted inside the section that owns the clicked row")
	}
	if !strings.Contains(script, "const anchor = document.querySelector('main') || document.body;") || !strings.Contains(script, "anchor.parentElement.insertBefore(dialog, anchor)") {
		t.Fatal("change preview no longer opens ahead of the page, outside a scrolling row")
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(css), ".change-preview{position:sticky;") || strings.Contains(string(css), ".change-preview{position:static;") {
		t.Fatal("change preview still stays inside the table section")
	}
	if !strings.Contains(string(css), ".change-preview{position:fixed;z-index:40;") {
		t.Fatal("change preview is no longer fixed above the page content")
	}
}

func TestCreateFormExplainsPatternWithoutNativeValidation(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if !strings.Contains(script, "function fieldValueValid") || !strings.Contains(script, "请填写符合格式的数字") {
		t.Fatal("create form still relies on native validity for patterned numbers")
	}
	if !strings.Contains(script, "setCustomValidity") {
		t.Fatal("invalid create fields do not explain the problem")
	}
	if !strings.Contains(script, "error.textContent = ''") {
		t.Fatal("a later valid create submit leaves the previous error visible")
	}
}
