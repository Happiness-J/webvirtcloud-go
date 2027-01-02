package web

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"webvirtcloud-go/internal/libvirt"
	"webvirtcloud-go/internal/store"
)

func TestPublicResourceHostsOmitConnectionSecret(t *testing.T) {
	live := []dashboardHostLive{{
		Host:    store.Host{ID: "host-1", Name: "compute", URICiphertext: "v2:secret-ciphertext", Description: "keep this off the wire"},
		Warning: "实时资源读取失败",
		Domains: []dashboardVMLive{{HostID: "host-1", Name: "guest", State: "running"}},
	}, {
		Host: store.Host{ID: "host-2", Name: "idle"},
	}}
	got := publicResourceHosts(live)
	if len(got) != 2 {
		t.Fatalf("hosts = %+v", got)
	}
	if got[0].ID != "host-1" || got[0].Name != "compute" || got[0].Warning != "实时资源读取失败" || len(got[0].Domains) != 1 {
		t.Fatalf("first host = %+v", got[0])
	}
	if got[1].Domains == nil {
		t.Fatal("empty domain list must encode as an array, not null")
	}
	var encodedBuf bytes.Buffer
	if err := json.NewEncoder(&encodedBuf).Encode(got); err != nil {
		t.Fatal(err)
	}
	encoded := strings.ToLower(encodedBuf.String())
	for _, secret := range []string{"uriciphertext", "v2:secret", "keep this off the wire", "description"} {
		if strings.Contains(encoded, secret) {
			t.Fatalf("resource payload leaked %q: %s", secret, encoded)
		}
	}
}

func TestFilterVMGroupsMatchesNameAndKeepsUnreadHost(t *testing.T) {
	groups := []vmGroup{
		{Host: store.Host{Name: "a"}, Domains: []libvirt.Domain{{Name: "web"}, {Name: "db"}}},
		{Host: store.Host{Name: "b"}, Domains: []libvirt.Domain{{Name: "mail"}}},
		{Host: store.Host{Name: "c"}, Err: "无法读取虚拟机清单，请检查主机连接或查看服务日志"},
	}
	got := filterVMGroups(groups, " WeB ")
	if len(got) != 2 || got[0].Domains[0].Name != "web" || len(got[0].Domains) != 1 || got[1].Err == "" {
		t.Fatalf("filtered = %+v", got)
	}
	if len(filterVMGroups(groups, "")) != len(groups) {
		t.Fatal("blank query changed the inventory")
	}
	if len(filterVMGroups(groups, "missing")) != 1 || filterVMGroups(groups, "missing")[0].Host.Name != "c" {
		t.Fatal("a failed host disappeared from an empty search")
	}
}

func TestVMListSearchRendersEmptyCopy(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "虚拟机", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Groups": []vmGroup{},
		"Query":  "missing",
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "没有符合筛选的虚拟机") || !strings.Contains(body, `value="missing"`) || !strings.Contains(body, `href="/vms"`) {
		t.Fatalf("search empty state missing: %s", body)
	}
	if strings.Contains(body, "还没有可管理的主机") || strings.Contains(body, "先添加主机") {
		t.Fatal("a search miss still says there is no host")
	}
}

func TestResourceHeadingKeepsItsWidthOnNarrowScreens(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	if !strings.Contains(style, ".panel-head h2 { margin: 0; flex: 0 0 auto; }") {
		t.Fatal("panel headings can still shrink to one character")
	}
	narrow := style[strings.Index(style, "@media (max-width: 640px)"):]
	if !strings.Contains(narrow, ".panel-head { align-items: flex-start; flex-wrap: wrap; }") {
		t.Fatal("narrow panel heads still keep the heading and note on one line")
	}
}

func TestNarrowPageActionsStayWithContent(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	start := strings.LastIndex(style, "@media (max-width: 960px)")
	if start < 0 {
		t.Fatal("narrow layout rules missing")
	}
	narrow := style[start:]
	if !strings.Contains(narrow, ".page-head { flex-direction: column; align-items: stretch; flex: 0 0 auto; }") {
		t.Fatal("narrow page heads still grow to fill the viewport")
	}
	if !strings.Contains(narrow, ".page-head > div:first-child { flex: 0 1 auto; }") {
		t.Fatal("narrow page head copy still uses a 520px flex basis")
	}
	if !strings.Contains(narrow, ".page-head .actions, .page-head > .btn, .page-head > a.btn { align-self: flex-start; }") {
		t.Fatal("narrow page actions are not grouped under the title")
	}
	if !strings.Contains(narrow, ".empty-state { scroll-margin-bottom: calc(72px + env(safe-area-inset-bottom)); }") {
		t.Fatal("empty states can still scroll under the bottom navigation")
	}
}

func TestMobileNavWrapsAndTablesScrollInsidePanels(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	start := strings.Index(style, "@media (max-width: 720px)")
	if start < 0 {
		t.Fatal("mobile layout rules missing")
	}
	end := strings.Index(style[start:], "@media (prefers-reduced-motion: reduce)")
	if end < 0 {
		t.Fatal("mobile layout rules have no closing query")
	}
	mobile := style[start : start+end]
	for _, rule := range []string{
		".topbar nav { order: 3; flex: 1 0 100%; flex-wrap: wrap; overflow: visible; }",
		".panel, .panel-body { min-width: 0; max-width: 100%; overflow-x: auto; }",
		".panel table, .panel-body table { width: max-content; min-width: 100%; }",
	} {
		if !strings.Contains(mobile, rule) {
			t.Fatalf("mobile CSS missing %s", rule)
		}
	}
	if strings.Contains(mobile, ".topbar nav { order: 3; flex: 1 0 100%; }") {
		t.Fatal("mobile nav still scrolls its items out of view")
	}
}

func TestJobSectionsStackAndVMStatusPillsWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".panel > h2 { display: block; width: 100%; margin: 18px 0 10px; clear: both; }",
		".panel > h2:first-child { margin-top: 0; }",
		".plain-list{display:block;width:100%;margin:8px 0 18px;padding-left:18px;color:var(--muted)}",
		".status-pills { display: flex; flex-wrap: wrap; gap: 4px 6px; align-items: center; max-width: 100%; white-space: normal; }",
		"td:has(.status-pills) { white-space: normal; }",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("layout CSS missing %s", rule)
		}
	}
	if strings.Contains(style, "h1, h2, h3 { display: flex;") {
		t.Fatal("section headings are still a nowrap flex row, so the next heading shares the list line")
	}
	jobs, err := os.ReadFile("templates/jobs.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(jobs)
	start := strings.Index(body, "启动仍失败")
	list := strings.Index(body, `class="plain-list"`)
	next := strings.Index(body, "最近失败归类")
	if start < 0 || list < start || next < list {
		t.Fatal("failed-start list is not a block between its heading and the next section")
	}
	vms, err := os.ReadFile("templates/vms.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(vms), `class="status-pills"`) {
		t.Fatal("vm status cell no longer uses wrapping pills")
	}
}

func TestJobListKeepsColumnsOnNarrowScreens(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".job-table-wrap { max-width: 100%; }",
		".job-table { width: max-content; min-width: 100%; }",
		".job-table th, .job-table td { white-space: nowrap; }",
		".job-table td:nth-child(6), .job-table td:nth-child(7),",
		"font-variant-numeric: tabular-nums;",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("job list CSS missing %s", rule)
		}
	}
	jobs, err := os.ReadFile("templates/jobs.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(jobs), `class="table-wrap job-table-wrap"><table class="job-table">`) {
		t.Fatal("job list no longer scrolls as its own table")
	}
}

func TestStorageTablesScrollInsideTheirWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".storage-table-wrap { max-width: 100%; }",
		".storage-table { width: max-content; min-width: 100%; }",
		".storage-table th, .storage-table td { white-space: nowrap; }",
		"font-variant-numeric: tabular-nums;",
		"font-variant-numeric: tabular-nums; text-align: right;",
		".storage-table td.actions { flex-wrap: nowrap; width: max-content; }",
		`html[data-density="comfortable"] .storage-table td.actions .btn.small { min-height: 44px; min-width: 44px; }`,
		".storage-table th, .storage-table td { height: var(--row-h); min-height: 0; line-height: normal; padding-top: 0; padding-bottom: 0; }",
		`html[data-density="comfortable"] .storage-table tr:has(td.actions .btn) td { height: auto; min-height: var(--row-h); }`,
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("storage table CSS missing %s", rule)
		}
	}
	page, err := os.ReadFile("templates/storage.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	if strings.Count(body, `class="table-wrap storage-table-wrap"><table class="storage-table">`) != 2 {
		t.Fatal("storage pool and volume lists no longer scroll as their own tables")
	}
	if strings.Contains(style, "  .storage-table td.actions .btn.small { min-height: 44px; min-width: 44px; }") {
		t.Fatal("compact storage rows still force 44px action buttons")
	}
}

func TestNetworkListScrollsInsideItsWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".network-table-wrap { max-width: 100%; }",
		".network-table { width: max-content; min-width: 100%; table-layout: auto; }",
		".network-table th, .network-table td { white-space: nowrap; }",
		".network-table td.actions { flex-wrap: nowrap; width: max-content; }",
		`html[data-density="comfortable"] .network-table td.actions .btn.small { min-height: 44px; min-width: 44px; }`,
		".network-table th, .network-table td { height: var(--row-h); min-height: 0; line-height: normal; padding-top: 0; padding-bottom: 0; }",
		`html[data-density="comfortable"] .network-table tr:has(td.actions .btn) td { height: auto; min-height: var(--row-h); }`,
		".address-table-wrap { max-width: 100%; }",
		".address-table { width: max-content; min-width: 100%; }",
		".address-table th, .address-table td { white-space: nowrap; }",
		".address-table td:first-child, .address-table th:first-child {",
		"font-variant-numeric: tabular-nums;",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("network table CSS missing %s", rule)
		}
	}
	page, err := os.ReadFile("templates/networks.html")
	if err != nil {
		t.Fatal(err)
	}
	body := string(page)
	if strings.Contains(style, "  .network-table td.actions .btn.small { min-height: 44px; min-width: 44px; }") {
		t.Fatal("compact network rows still force 44px action buttons")
	}
	if !strings.Contains(body, `class="table-wrap network-table-wrap"><table class="network-table">`) {
		t.Fatal("network list no longer scrolls as its own table")
	}
	if strings.Count(body, `class="table-wrap address-table-wrap"><table class="address-table">`) != 2 {
		t.Fatal("address and lease lists no longer scroll as their own tables")
	}
	stop := strings.Index(body, `value="net-destroy"`)
	if stop < 0 {
		t.Fatal("active network row no longer offers stop")
	}
	rowEnd := strings.Index(body[stop:], `{{else}}`)
	if rowEnd < 0 {
		t.Fatal("active network stop branch is unbounded")
	}
	branch := body[stop : stop+rowEnd]
	if strings.Contains(branch, `type="checkbox" name="confirm"`) || !strings.Contains(branch, `<input type="hidden" name="confirm" value="yes">`) {
		t.Fatal("network stop still requires a checkbox the change preview covers")
	}
}

func TestUserListScrollsInsideItsWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".user-table-wrap { max-width: 100%; }",
		".user-table { width: max-content; min-width: 100%; table-layout: auto; }",
		".user-table th, .user-table td { white-space: nowrap; }",
		".user-table td.actions { flex-wrap: nowrap; width: max-content; }",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("user table CSS missing %s", rule)
		}
	}
	page, err := os.ReadFile("templates/users.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `class="table-wrap user-table-wrap"><table class="user-table">`) {
		t.Fatal("user list no longer scrolls as its own table")
	}
}

func TestHostListScrollsInsideItsWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".host-table-wrap { max-width: 100%; }",
		".host-table { width: max-content; min-width: 100%; table-layout: auto; }",
		".host-table th, .host-table td { white-space: nowrap; }",
		".host-table td.actions { flex-wrap: nowrap; width: max-content; }",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("host table CSS missing %s", rule)
		}
	}
	page, err := os.ReadFile("templates/hosts.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `class="table-wrap host-table-wrap"><table class="host-table">`) {
		t.Fatal("host list no longer scrolls as its own table")
	}
}

func TestVMListScrollsInsideItsWrap(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".vm-table-wrap { max-width: 100%; }",
		".vm-table { width: max-content; min-width: 100%; table-layout: auto; }",
		".vm-table th, .vm-table td { white-space: nowrap; }",
		".vm-table td.actions { flex-wrap: nowrap; width: max-content; }",
		".vm-table td:has(.status-pills) { white-space: normal; }",
		".vm-table .status-pills { max-width: min(28rem, 100%); }",
		"main .panel table.vm-table { width: max-content; min-width: 100%; }",
		"main .panel table.vm-table td:has(.status-pills) { white-space: normal; overflow-wrap: anywhere; width: 11rem; max-width: 11rem; }",
		`html[data-density="comfortable"] .vm-table td.actions .btn.small { min-height: 44px; min-width: 44px; }`,
		".vm-table th, .vm-table td { height: var(--row-h); min-height: 0; line-height: normal; padding-top: 0; padding-bottom: 0; }",
		`html[data-density="comfortable"] .vm-table tr:has(td.actions .btn) td { height: auto; min-height: var(--row-h); }`,
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("vm table CSS missing %s", rule)
		}
	}
	page, err := os.ReadFile("templates/vms.html")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(page), `<div class="table-wrap vm-table-wrap"><table class="vm-table">`) {
		t.Fatal("vm list no longer scrolls as its own table")
	}
	if !strings.Contains(string(page), `<span class="status-icon {{statusClass $domain.State}}" aria-hidden="true"></span>{{statusName $domain.State}}`) {
		t.Fatal("vm status pill is text only, without a status icon")
	}
	if !strings.Contains(style, ".vm-table .status-icon") {
		t.Fatal("vm status icon has no table style")
	}
	if !strings.Contains(style, ".vm-table .pill { box-sizing: border-box; height: 20px; padding: 0 8px; line-height: 18px; border-color: transparent; }") {
		t.Fatal("vm status pill still uses the loose padding that pushes a 36px row to 38px")
	}
	if !strings.Contains(string(page), `</table></div>`) {
		t.Fatal("vm table wrap is not closed")
	}
	if !strings.Contains(string(page), `<tr tabindex="0" data-vm-row>`) {
		t.Fatal("vm rows are not keyboard focusable")
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	body := string(script)
	for _, want := range []string{
		`document.querySelectorAll('.vm-table tbody tr[data-vm-row]')`,
		`event.key === 'ArrowDown'`,
		`event.key === 'ArrowUp'`,
		`event.key === 'Enter'`,
		`row.querySelector('a.vm-name')`,
	} {
		if !strings.Contains(body, want) {
			t.Fatalf("vm row keyboard script missing %s", want)
		}
	}
	if !strings.Contains(style, `.vm-table tbody tr[data-vm-row]:focus-visible`) {
		t.Fatal("focused vm row has no visible focus style")
	}
}

func TestVMDetailHeaderStaysBelowTheTopbar(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	rule := ".detail-sticky {\n  position: sticky; top: -26px; z-index: 13;"
	if !strings.Contains(style, rule) {
		t.Fatal("vm detail header is not sticky flush below the topbar")
	}
	if !strings.Contains(style, "html:has(.detail-sticky) main .panel { isolation: isolate; }") {
		t.Fatal("vm detail panels can paint above the sticky header")
	}
	if !strings.Contains(style, "  main .detail-sticky { top: -18px; }\n") {
		t.Fatal("vm detail sticky header ignores the narrow top padding")
	}
	if !strings.Contains(style, ".detail-sticky ~ [id],\n.detail-sticky ~ * [id] {\n  scroll-margin-top: 168px;") {
		if !strings.Contains(style, "@media (max-width: 720px) {\n  .detail-hero ~ [id], .detail-sticky ~ [id],\n  .detail-sticky ~ * [id] { scroll-margin-top: 340px; }\n}") {
			t.Fatal("vm detail sections do not clear the taller sticky header on a phone")
		}
		t.Fatal("vm detail sections reserve topbar space inside the scrolling main region")
	}
	page, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	hero := strings.Index(text, `<div class="page-head detail-hero">`)
	nav := strings.Index(text, `<nav class="detail-nav"`)
	sticky := strings.Index(text, `<div class="detail-sticky">`)
	if sticky < 0 || hero < sticky || nav < hero {
		t.Fatal("vm detail section nav does not follow its sticky header")
	}
}

func TestVMDetailSectionNavScrollsOnNarrowScreens(t *testing.T) {
	css, err := os.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	style := string(css)
	for _, rule := range []string{
		".detail-sticky {\n  position: sticky; top: -26px; z-index: 13;",
		".detail-sticky .detail-nav { position: static; top: auto; margin-top: 0; }",
		"flex-wrap: nowrap; overflow-x: auto; overscroll-behavior-x: contain;",
		"scroll-padding-inline: 16px;",
		".detail-hero + .detail-nav a { flex: 0 0 auto; white-space: nowrap; min-height: 36px; font-size: 13px; }",
		`.detail-hero + .detail-nav a[aria-current="location"] {`,
		"box-shadow: inset 0 -2px 0 var(--brand);",
	} {
		if !strings.Contains(style, rule) {
			t.Fatalf("vm detail nav CSS missing %s", rule)
		}
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(script)
	for _, part := range []string{
		"function bindDetailNav(nav)",
		`item.link.setAttribute('aria-current', 'location')`,
		"prefers-reduced-motion: reduce",
		"const gutter = 16;",
		"const fits = linkBox.width <= Math.max(0, navBox.width - gutter * 2);",
		"const edge = fits ? gutter : 0;",
		"nav.getBoundingClientRect()",
		"link.getBoundingClientRect()",
		"nav.scrollWidth - nav.clientWidth",
		"nav.scrollLeft = next;",
		"Math.abs(box.scrollTop - Number(nav.dataset.pinnedTop || 0)) > 48",
		"box.scrollHeight - box.clientHeight",
		"stickyBox.bottom + 16",
		"parseFloat(getComputedStyle(item.section).marginTop) || 0",
		"nav.closest('.detail-sticky')",
		"history.pushState(null, '', href)",
		"if (href && location.hash !== href) history.replaceState(null, '', href);",
		"const heading = item.section.querySelector('h2, h3') || item.section;",
		"nav.dataset.pinned = item.section.id",
		"document.querySelectorAll('.detail-nav').forEach(bindDetailNav);",
	} {
		if !strings.Contains(source, part) {
			t.Fatalf("vm detail nav script missing %s", part)
		}
	}
	page, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	text := string(page)
	hero := strings.Index(text, `<div class="page-head detail-hero">`)
	nav := strings.Index(text, `<nav class="detail-nav"`)
	sticky := strings.Index(text, `<div class="detail-sticky">`)
	if sticky < 0 || hero < sticky || nav < hero {
		t.Fatal("vm detail section nav does not follow its sticky header")
	}
	content := text[strings.Index(text, `{{define "content"}}`):]
	if strings.Contains(content, `{{template "vmwarnings"`) {
		t.Fatal("vm detail renders the connection warning both in the page flash and again in the body")
	}
	for _, href := range []string{"#vm-power", "#vm-snapshots", "#vm-devices", "#vm-network", "#vm-checkpoints", "#vm-history", "#vm-xml"} {
		if !strings.Contains(text, `<a href="`+href+`">`) {
			t.Fatalf("section nav missing %s", href)
		}
	}
	order := []string{"#vm-power", "#vm-devices", "#vm-checkpoints", "#vm-snapshots", "#vm-network", "#vm-history", "#vm-xml"}
	previous := -1
	for _, href := range order {
		at := strings.Index(text, `<a href="`+href+`">`)
		if at < previous {
			t.Fatalf("section nav %s is before an earlier section", href)
		}
		previous = at
	}
	for _, id := range []string{"vm-checkpoints", "vm-snapshots"} {
		section := strings.Index(text, `<section class="panel" id="`+id+`">`)
		heading := strings.Index(text, `id="`+id+`"`)
		if section < 0 || heading != section+len(`<section class="panel" `) {
			t.Fatalf("section %s is not the scroll target", id)
		}
	}
}

func TestResourceChartsUseOneAccent(t *testing.T) {
	page, err := os.ReadFile("templates/vm_detail.html")
	if err != nil {
		t.Fatal(err)
	}
	history := string(page)
	start := strings.Index(history, `id="vm-history"`)
	if start < 0 {
		t.Fatal("vm history section missing")
	}
	section := history[start:]
	if end := strings.Index(section, "</section>"); end >= 0 {
		section = section[:end]
	}
	if strings.Contains(section, "data-color") {
		t.Fatal("vm history charts keep per-series colors")
	}
	script, err := os.ReadFile("static/app.js")
	if err != nil {
		t.Fatal(err)
	}
	source := string(script)
	for _, banned := range []string{"#2f80ed", "#27ae60", "#f2994a", "#eb5757", "#9b51e0", "#2d9cdb", "dataset.color"} {
		if strings.Contains(source, banned) {
			t.Fatalf("resource charts still use %s", banned)
		}
	}
	want := `getComputedStyle(document.documentElement).getPropertyValue('--brand').trim()`
	if strings.Count(source, want) < 2 {
		t.Fatal("live resource and history strokes do not both use the brand accent")
	}
}

func TestVMGroupReadFailureUsesErrorEmptyState(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "虚拟机", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"Groups": []vmGroup{{Host: store.Host{ID: "host", Name: "空机", Enabled: true}, Err: "无法读取虚拟机清单，请检查主机连接或查看服务日志"}},
	}}
	var rendered strings.Builder
	if err := templates["vms"].ExecuteTemplate(&rendered, "base", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "暂时读不到这台主机的虚拟机") || !strings.Contains(body, "empty-state-error") || !strings.Contains(body, "无法读取虚拟机清单") {
		t.Fatalf("read failure empty state missing: %s", body)
	}
	if strings.Contains(body, "这台主机还没有虚拟机") {
		t.Fatal("a failed inventory still says the host has no VMs")
	}
}
