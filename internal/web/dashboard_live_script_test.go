package web

import (
	"os"
	"strings"
	"testing"
)

func TestLiveResourceScriptLinksVMName(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if !strings.Contains(script, "'/hosts/' + encodeURIComponent(host.Host.ID) + '/vms/' + encodeURIComponent(vm.Name)") {
		t.Fatal("live refresh does not link the VM name")
	}
	if strings.Contains(script, "card.querySelector('strong').textContent = vm.Name") {
		t.Fatal("live refresh still replaces the VM name without a link")
	}
}
