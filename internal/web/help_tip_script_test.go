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
		"const shiftedTop = rect.top - 24 - bubble;",
		"function bubbleCoversHint(rect, height, heading, anchorLeft, bubbleTop)",
		"function bubbleCoversHeading(rect, height, heading, anchorLeft, bubbleTop)",
		"const top = bubbleTop == null ? rect.top - height - 8 : bubbleTop;",
		"bubbleCoversHeading(rect, bubble, heading, placedLeft, placedTop)",
		"shiftedBubbleCoversEarlier(rect, bubble, heading, placedLeft, placedTop)",
		"function shiftedBubbleCoversEarlier",
		"if (box.top >= rect.top - 1) continue;",
		"tip.classList.add('tip-below');",
		"tip.classList.toggle('tip-left'",
		"--tip-shift",
		"tip-below",
		"!tip.classList.contains('tip-below') && !placeBeside",
		"(blockedAbove || coversPrevious || coversHintAbove) && !fitsRightOfHeading",
		"data-tip-side') === 'left' && (blockedAbove || leftCoversHeading || coversPrevious || coversHintAbove || besideStillCovers)",
		"fitsRightOfHeading",
		"function clearBesideLeft",
		"const besideLeft = clearBesideLeft(heading, rect, bubble, headingRight + 16, width);",
		"besideLeft + width <= window.innerWidth - margin",
		"(besideLeft - anchorLeft)",
		"placeBeside",
		"leftCoversHeading",
		"Math.min(rect.left, headingRight - width)",
		"headingTextRight(heading, rect.top, rect.right)",
		"closest('h1, h2, h3')",
		"function headingTextRight",
		"headingTextRight(node, box.top, box.right, bubbleHeight)",
		"const limit = reach > 0 ? tipRight + reach : tipRight + 8",
		"function paragraphTextRight",
		"paragraphTextRight(node, top, box.right, bubbleHeight)",
		"lines.sort((a, b) => a.top - b.top)",
		"const shortest = covered.reduce",
		"const bubbleHeight = tipHeight(tip)",
		"const reach = bubbleHeight > 0 ? bubbleHeight : 220",
		"function bubbleOverlapsLines",
		"lines.some((line) => line.top < bottom && line.top + 4 > top && !(right <= line.left || left >= line.right)",
		"function bubbleCoversHint",
		"function bubbleCoversHeading",
		"if (bubbleOverlapsLines(titles[i], top, bottom, left, right)) return true;",
		"coversPrevious",
		"besideStillCovers",
		"!besideStillCovers && (blockedAbove || underHeader || leftCoversHeading || coversPrevious || coversHintAbove || belowLeavesView || aboveLeavesView)",
		"querySelector('header.topbar')",
		"const underHeader = headerBottom > 0",
		"function keepTipInView",
		"anchorLeft + shown > window.innerWidth - 12",
		"coversPrevious || coversHintAbove || besideStillCovers)",
		"if (tip.classList.contains('tip-below')) nudgeTipBelowContent(tip, rect, width);",
		"else nudgeTipAboveContent(tip, rect, width, bubble);",
		"function nudgeTipAboveContent",
		"if (!heading || tip.classList.contains('tip-below')) return;",
		"const top = rect.top - bubbleHeight - 8;",
		"box.bottom > top && box.top < bottom",
		"if (shift > maxShift) return;",
		"tip.classList.toggle('tip-clear', tip.classList.contains('tip-below') && (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0) > 0);",
		"function nudgeTipBelowContent",
		"if (textRight > box.left && anchorLeft >= textRight) continue;",
		"const below = tip.classList.contains('tip-below')",
		"const anchorLeft = below ? rect.left : rect.left + (parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0);",
		"const top = below ? rect.top + 52 + (parseFloat(tip.style.getPropertyValue('--tip-drop')) || 0) : rect.bottom + 8",
		"rect.top + 52",
		"nudgeTipBelowContent(tip, rect, width);",
		"const reachBottom = top + bubbleHeight",
		"box.top >= reachBottom",
		"h1, h2, h3, p.hint",
		"node.getBoundingClientRect().top >= top - 1",
		"anchorLeft + width <= box.left || anchorLeft >= textRight",
		"const candidate = textRight + 16 - anchorLeft",
		"function paragraphLineRights",
		"function headingLineRights",
		"paragraphLineRights(node, top, bubbleHeight)",
		"headingLineRights(node, top, bubbleHeight)",
		"const textRight = lines.reduce((max, line) => Math.max(max, line.right), box.left);",
		"if (lines.every((line) => line.right <= box.left)) continue;",
		"const controls = [...node.querySelectorAll('button, a')].map((item) => item.getBoundingClientRect()).filter((item) => item.bottom > top && item.top < reachBottom);",
		"Math.max(...controls.map((item) => item.right)) + 16 - anchorLeft",
		"const overlapping = lines.filter((line) => !(anchorLeft + width <= box.left || anchorLeft >= line.right));",
		"if (overlapping.length > 0 && overlapping.length < lines.length)",
		"Math.max(...overlapping.map((line) => line.right)) + 16 - anchorLeft",
		"if (textRight > box.left && anchorLeft >= textRight) continue;",
		"querySelectorAll('button, a')",
		"lineRight = Math.max(lineRight, control.getBoundingClientRect().right)",
		"Math.min((parseFloat(tip.style.getPropertyValue('--tip-shift')) || 0) + shift, maxShift)",
		"if (shift > maxShift)",
		"--tip-drop",
		"const covered = [...targets, ...later].filter((node) => {",
		"return lines.some((line) => anchorLeft < line.right && anchorLeft + width > box.left)",
		"const floor = covered.length ? covered : targets",
		"const currentDrop = parseFloat(tip.style.getPropertyValue('--tip-drop')) || 0",
		"Math.max(currentDrop, drop)",
		"if (visibleDrop > currentDrop + 1) nudgeTipBelowContent(tip, rect, width);",
		"const visibleDrop = Math.min(Math.max(currentDrop, drop), Math.max(0, window.innerHeight - rect.top - 52 - bubbleHeight - 8));",
		"fitsRightOfHeading && (blockedAbove || underHeader || leftCoversHeading || coversPrevious || coversHintAbove || besideStillCovers || belowLeavesView || aboveLeavesView)",
		"Math.max(...floor.map((node) => node.getBoundingClientRect().bottom)) + 8 - (rect.top + 52)",
		"range.selectNodeContents(node)",
		"tip.classList.remove('tip-left', 'tip-below')",
		"data-tip-side",
		"function tipHeight",
		"probe.textContent = tip.getAttribute('data-tip')",
		"return Math.max(measured, wrapped);",
		"const belowLeavesView = roomBelow < bubble + 8;",
		"const aboveLeavesView = rect.top - 24 - bubble < 12;",
		"placedShift > 0 && heading && !aboveLeavesView",
		"if (movedTop < 12 && rect.left + nextShift + width <= window.innerWidth - 12) return;",
		"!fitsRightOfHeading && !belowLeavesView",
		"header.getBoundingClientRect()",
		"tip.tabIndex = 0",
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
		"calc(100vw - 24px)",
		"@media (max-width: 640px)",
		"flex-wrap: wrap",
		".help-tip.tip-left",
		".help-tip.tip-below",
		"top:calc(52px + var(--tip-drop, 0px))",
		".help-tip.tip-left.tip-below",
		"top:52px;bottom:auto;left:0;right:auto",
		".help-tip.tip-left.tip-below.tip-clear",
		"left:0;right:auto",
		"bottom:24px",
		"right:0",
	} {
		if !strings.Contains(style, want) {
			t.Fatalf("help tip layout missing %s", want)
		}
	}
}
