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
	if !strings.Contains(script, "'/hosts/' + encodeURIComponent(host.id) + '/vms/' + encodeURIComponent(vm.Name)") {
		t.Fatal("live refresh does not link the VM name")
	}
	if strings.Contains(script, "card.querySelector('strong').textContent = vm.Name") {
		t.Fatal("live refresh still replaces the VM name without a link")
	}
}

func TestLiveResourceScriptKeepsSelection(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if strings.Contains(script, "root.innerHTML = ''") {
		t.Fatal("live refresh still replaces the resource board")
	}
	for _, want := range []string{"data-vm", "if (name.textContent !== label)", "if (!seen.has(card.dataset.vm)) card.remove()"} {
		if !strings.Contains(script, want) {
			t.Fatalf("live refresh missing %s", want)
		}
	}
}

func TestLiveResourceScriptDoesNotHideReadFailure(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	if !strings.Contains(script, "domains.length === 0 && !host.Warning") {
		t.Fatal("live refresh still says a failed read has no running VMs")
	}
}
