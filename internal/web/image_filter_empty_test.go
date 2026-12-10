package web

import (
	"strings"
	"testing"

	"webvirtcloud-go/internal/store"
)

func TestImageLibraryEmptyStateDistinguishesFilter(t *testing.T) {
	templates, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	filtered := pageData{Title: "镜像库", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{
		"Query": "zzz", "Category": "installer",
	}}
	var rendered strings.Builder
	if err := templates["images"].ExecuteTemplate(&rendered, "content", filtered); err != nil {
		t.Fatal(err)
	}
	body := rendered.String()
	if !strings.Contains(body, "没有符合筛选的镜像") {
		t.Fatal("filtered empty state missing: " + body)
	}
	if strings.Contains(body, "镜像库还是空的") {
		t.Fatal("filter looked like an empty library")
	}
	empty := pageData{Title: "镜像库", CSRF: "csrf", User: &store.User{Role: "viewer"}, Data: map[string]any{}}
	rendered.Reset()
	if err := templates["images"].ExecuteTemplate(&rendered, "content", empty); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(rendered.String(), "镜像库还是空的") {
		t.Fatal("true empty state missing")
	}
	if strings.Contains(rendered.String(), "没有符合筛选的镜像") {
		t.Fatal("true empty state used the filter copy")
	}
}
