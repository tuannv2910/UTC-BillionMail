package rbac

import (
	"reflect"
	"testing"
)

func TestAllows(t *testing.T) {
	admin := []RoleAccess{{Name: AdminRoleName}}
	marketer := []RoleAccess{{Name: "marketer", Modules: []string{ModuleMarketing, ModuleContacts}}}
	viewer := []RoleAccess{{Name: "viewer", Modules: []string{AllModules}, ReadOnly: true}}

	cases := []struct {
		name   string
		roles  []RoleAccess
		method string
		path   string
		want   bool
	}{
		{"admin anything", admin, "POST", "/api/account/delete", true},
		{"marketer task", marketer, "POST", "/api/batch_mail/tasks/create", true},
		{"marketer contacts", marketer, "GET", "/api/contact/group/list", true},
		{"marketer settings denied", marketer, "POST", "/api/settings/set_ssl", false},
		{"marketer reads domains", marketer, "GET", "/api/domains/get", true},
		{"marketer cannot edit domains", marketer, "POST", "/api/domains/create", false},
		{"askai shared", marketer, "POST", "/api/askai/chat", true},
		{"viewer reads", viewer, "GET", "/api/overview", true},
		{"viewer cannot write", viewer, "POST", "/api/batch_mail/tasks/create", false},
		{"viewer cannot see users", viewer, "GET", "/api/users/list", false},
		{"users module never granted", []RoleAccess{{Name: "x", Modules: []string{ModuleUsers, AllModules}}}, "GET", "/api/users/list", false},
		{"version always allowed", viewer, "GET", "/api/settings/get_version", true},
		{"me always allowed", []RoleAccess{{Name: "empty"}}, "GET", "/api/users/me", true},
		{"no roles", nil, "GET", "/api/overview", false},
		{"unknown segment", marketer, "GET", "/api/unknown/x", false},
	}
	for _, c := range cases {
		if got := Allows(c.roles, c.method, c.path); got != c.want {
			t.Errorf("%s: Allows(%s %s) = %v, want %v", c.name, c.method, c.path, got, c.want)
		}
	}
}

func TestPathSegment(t *testing.T) {
	for in, want := range map[string]string{
		"/api/contact/group/list": "contact",
		"/api/overview":           "overview",
		"/overview":               "",
	} {
		if got := PathSegment(in); got != want {
			t.Errorf("PathSegment(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestEffectiveModules(t *testing.T) {
	mods, ro := EffectiveModules([]RoleAccess{{Name: "v", Modules: []string{AllModules}, ReadOnly: true}})
	if !reflect.DeepEqual(mods, GrantableModules) || !ro {
		t.Errorf("viewer: got %v %v", mods, ro)
	}
	mods, ro = EffectiveModules([]RoleAccess{
		{Name: "a", Modules: []string{ModuleContacts}, ReadOnly: true},
		{Name: "b", Modules: []string{ModuleOverview}},
	})
	if !reflect.DeepEqual(mods, []string{ModuleOverview, ModuleContacts}) || ro {
		t.Errorf("mixed: got %v %v", mods, ro)
	}
	mods, _ = EffectiveModules([]RoleAccess{{Name: AdminRoleName}})
	if mods[len(mods)-1] != ModuleUsers {
		t.Errorf("admin should get users module: %v", mods)
	}
}

func TestNormalizeModules(t *testing.T) {
	got := NormalizeModules([]string{"contacts", " overview", "users", "bogus", "contacts", ""})
	if !reflect.DeepEqual(got, []string{"contacts", "overview"}) {
		t.Errorf("got %v", got)
	}
	if got := ParseModules(""); len(got) != 0 {
		t.Errorf("empty: %v", got)
	}
}
