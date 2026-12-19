package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestInvalidACPITableType(t *testing.T) {
	if invalidACPITableType(`<domain><os><acpi><table type="raw">/var/lib/libvirt/acpi/demo.dat</table></acpi></os></domain>`) {
		t.Fatal("raw is a usable acpi table type")
	}
	if invalidACPITableType(`<domain><os><acpi><table type=" RAWSET "></table></acpi></os></domain>`) {
		t.Fatal("trimmed rawset is a usable acpi table type")
	}
	if invalidACPITableType(`<domain><os><acpi><table type="Slic"></table><table type="msdm"></table></acpi></os></domain>`) {
		t.Fatal("case is ignored for slic and msdm")
	}
	if !invalidACPITableType(`<domain><os><acpi><table type=""></table></acpi></os></domain>`) {
		t.Fatal("empty type is not usable")
	}
	if !invalidACPITableType(`<domain><os><acpi><table type="   "></table></acpi></os></domain>`) {
		t.Fatal("blank type is not usable")
	}
	if !invalidACPITableType(`<domain><os><acpi><table type="sdt"></table></acpi></os></domain>`) {
		t.Fatal("sdt is not raw, rawset, slic, or msdm")
	}
	if !invalidACPITableType(`<domain><os><acpi><table type=" raw slic "></table></acpi></os></domain>`) {
		t.Fatal("combined values are not a single type")
	}
	if invalidACPITableType(`<domain><os><acpi><table>/var/lib/libvirt/acpi/demo.dat</table></acpi></os></domain>`) {
		t.Fatal("omitted type is not marked")
	}
	if invalidACPITableType(`<domain><os><acpi></acpi></os></domain>`) {
		t.Fatal("acpi without a table is not marked")
	}
	if invalidACPITableType(`<domain><os><loader stateless="maybe" type="pflash"/><acpi><table type="raw"></table></acpi></os></domain>`) {
		t.Fatal("a usable table type is not the loader stateless switch")
	}
	if invalidACPITableType(`<domain><os><acpi><table type="raw"><loader stateless=""></loader></table></acpi></os></domain>`) {
		t.Fatal("a nested loader is not an acpi table type")
	}
	if invalidACPITableType(`<domain><devices><disk device="disk"><acpi><table type=""></table></acpi></disk></devices></domain>`) {
		t.Fatal("a device acpi table is not the os acpi table")
	}
	if invalidACPITableType(`<domain><sysinfo type="smbios"><table type=""></table></sysinfo></domain>`) {
		t.Fatal("a table outside os acpi is not marked")
	}
	if !invalidACPITableType(`<domain><os><acpi><table type="raw"></table><table type="no"></table></acpi></os></domain>`) {
		t.Fatal("one unusable table among usable tables was missed")
	}
	if invalidACPITableType(`<domain></domain>`) {
		t.Fatal("domain without acpi is not marked")
	}
	if invalidACPITableType(`<domain><os><acpi><table type="raw"></os>`) {
		t.Fatal("unreadable definition is not marked")
	}
	if invalidACPITableType("  ") {
		t.Fatal("blank definition is not marked")
	}
}

func TestVMDetailRendersInvalidACPITableType(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	page := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{
		"InvalidACPITableType": true,
	}}
	var rendered strings.Builder
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidacpitabletype", page); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	for _, want := range []string{"没有写明 ACPI 表类型", "acpi", "table", "type", "不显示类型", "不改 ACPI 表", "data-tip", "没有写明固件加载器无状态"} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
	if strings.Contains(body, "<code>") || strings.Contains(body, "/var/lib/libvirt") || strings.Contains(body, ">sdt<") {
		t.Fatal("notice showed a table path or type as data")
	}
	empty := pageData{Title: "vm", CSRF: "csrf", User: &store.User{Role: "operator"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["vm_detail"].ExecuteTemplate(&rendered, "invalidacpitabletype", empty); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(rendered.String(), "已填写了 type") && strings.Contains(rendered.String(), "但仍没有可用 ACPI 表类型") {
		t.Fatal("empty data rendered the missing notice")
	}
	if !strings.Contains(rendered.String(), "没有 acpi 元素、没有 table 元素、没有 type 属性，或这台虚拟机的定义读不到。") {
		t.Fatal("empty data omitted the quiet state")
	}
}
