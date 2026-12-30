package web

import (
	"os"
	"strings"
	"testing"
)

func TestHelpTipsCloseFromKeyboardAndOutside(t *testing.T) {
	data, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	script := string(data)
	for _, want := range []string{
		"function placeHelpTip",
		"function settleTipBox",
		"function scoreTipBox",
		"function textRegions",
		"function nodeLineBoxes",
		"const preferBelow = !aboveClear && (belowClear || (bounds.bottom - belowTop) > (rect.top - gap - clearTop))",
		"top: margin",
		"headerBottom + gap",
		"root.querySelectorAll('h1, h2, h3, p.hint')",
		"box.right > bounds.right + 0.5 || box.bottom > bounds.bottom + 0.5",
		"tip.style.setProperty('--tip-x'",
		"tip.style.setProperty('--tip-y'",
		"if (headingOverlap > 0) return 1000000000 + headingOverlap;",
		"const fitted = Math.min(height, Math.max(48, bounds.bottom - bounds.top))",
		"if (covered > 0) score += 1000000000 + covered;",
		"function gapBetween",
		"tip.style.setProperty('--tip-max-height', best.box.height + 'px')",
		"tip.style.setProperty('--tip-width', width + 'px')",
		"range.selectNodeContents(child)",
		"function tipHeight",
		"tip.classList.add('is-measuring')",
		"tip.tabIndex = 0",
		"tip.addEventListener('click'",
		"tip.dataset.tipWasFocused === '1'",
		"tip.addEventListener('mouseenter'",
		"tip.addEventListener('focus'",
		"event.key !== 'Escape'",
		"tip.blur()",
		"document.addEventListener('pointerdown'",
		"tip.contains(event.target)",
	} {
		if !strings.Contains(script, want) {
			t.Fatalf("help tips missing %s", want)
		}
	}
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, want := range []string{
		"overflow-wrap:anywhere",
		"width:var(--tip-width, min(260px, calc(100vw - 24px)))",
		"max-width:calc(100vw - 24px)",
		"translate(var(--tip-x, 0px), var(--tip-y, 0px))",
		".help-tip.is-measuring::after{visibility:hidden}",
		"@media (max-width: 640px)",
		"flex-wrap: wrap",
		".panel, .page-head, h1, h2 { overflow: visible; }",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("help tip layout missing %s", want)
		}
	}
}
