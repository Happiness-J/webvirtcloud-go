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

func TestLiveResourceCardKeepsNumberFlowMetrics(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		`<dd class="cpu"><number-flow></number-flow></dd>`,
		`<dd class="memory"><number-flow></number-flow></dd>`,
		`<dd class="disk"><number-flow></number-flow></dd>`,
		`<dd class="net"><number-flow></number-flow></dd>`,
		`data-metric="usage"`,
		`flow.setAttribute('data-value', next)`,
		`const plainNumber = Number.isFinite(numeric) && String(numeric) === next`,
		`if (!plainNumber || flow.textContent !== next) flow.textContent = next`,
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("live refresh missing %s", want)
		}
	}
	if strings.Contains(script, "memoryNode.textContent = memory") {
		t.Fatal("live refresh still writes metrics as plain text")
	}
	if strings.Contains(script, "#d5e0ea") {
		t.Fatal("live memory trend baseline uses a fixed light color")
	}
	if !strings.Contains(script, "getPropertyValue('--line')") {
		t.Fatal("live memory trend baseline does not use the theme line")
	}
}

func TestResourceGridDoesNotStretchASingleCard(t *testing.T) {
	data, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(data)
	if !strings.Contains(style, ".resource-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 1fr)); gap: 12px; }") {
		t.Fatal("one live card can still stretch across the board")
	}
	if strings.Contains(style, "repeat(auto-fit, minmax(260px, 1fr))") {
		t.Fatal("resource grid still uses auto-fit")
	}
	if !strings.Contains(style, `.resource-card dd number-flow { font-variant-numeric: tabular-nums; font-feature-settings: "tnum" 1; }`) {
		t.Fatal("resource metrics are not tabular")
	}
}
