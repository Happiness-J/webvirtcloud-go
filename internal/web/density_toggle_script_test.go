package web

import (
	"os"
	"strings"
	"testing"
)

func TestDensityToggleFollowsDocumentDensity(t *testing.T) {
	scriptData, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(scriptData)
	observer := strings.Index(script, "new MutationObserver(paintDensityFromDocument)")
	paint := strings.Index(script, "const paintDensity = () => {")
	if paint < 0 || observer < 0 || observer < paint {
		t.Fatal("density label is painted only at load and click, so an external data-density change leaves the button text stale")
	}
	if !strings.Contains(script, "attributeFilter: ['data-density']") {
		t.Fatal("density observer does not watch the document density attribute")
	}
	if !strings.Contains(script, "localStorage.getItem('wvc-density')") || !strings.Contains(script, "localStorage.setItem('wvc-density', nextDensity)") {
		t.Fatal("density choice is not stored under wvc-density")
	}
	if !strings.Contains(script, "densityToggle.textContent = comfortable ? '舒适' : '紧凑'") || !strings.Contains(script, "densityToggle.setAttribute('aria-pressed', comfortable ? 'true' : 'false')") {
		t.Fatal("density button text and pressed state no longer share the current density")
	}

	page, err := os.ReadFile("templates/base.html")
	if err != nil {
		t.Fatal(err)
	}
	html := string(page)
	boot := strings.Index(html, `/static/density.js`)
	css := strings.Index(html, `/static/app.css`)
	if boot < 0 || css < 0 || boot < css {
		t.Fatal("density boot script is missing after the stylesheet")
	}
	if strings.Contains(html, "<script>") {
		t.Fatal("inline script is blocked by script-src 'self' and cannot set density before paint")
	}
	bootData, err := os.ReadFile("static/density.js")
	if err != nil {
		t.Fatal(err)
	}
	bootScript := string(bootData)
	if !strings.Contains(bootScript, `localStorage.getItem("wvc-density")`) || !strings.Contains(bootScript, `setAttribute("data-density"`) {
		t.Fatal("density boot script does not apply the stored density before the deferred app script")
	}
	if !strings.Contains(html, `id="density-toggle"`) || !strings.Contains(html, `aria-label="切换为舒适"`) {
		t.Fatal("density toggle is missing a name")
	}

	cssData, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	styles := string(cssData)
	for _, rule := range []string{
		"--row-h: 36px",
		"--cell-pad-y: 7px",
		`html[data-density="comfortable"]`,
		"--row-h: 44px",
		"--cell-pad-y: 11px",
		"height: var(--row-h)",
		"padding: var(--cell-pad-y) 10px",
		"min-height: var(--row-h)",
		"line-height: var(--row-h)",
	} {
		if !strings.Contains(styles, rule) {
			t.Fatalf("density stylesheet missing %s", rule)
		}
	}
	if strings.Contains(styles, "td { padding: 11px 10px") || strings.Contains(styles, "td { padding: 12px 10px") {
		t.Fatal("table cells still use a fixed vertical padding")
	}
	if strings.Contains(styles, "min-height: max(44px, var(--row-h))") || strings.Contains(styles, "line-height: max(44px, var(--row-h))") {
		t.Fatal("narrow viewports still force every table row to 44px, so compact density cannot stay at 36px")
	}
}
