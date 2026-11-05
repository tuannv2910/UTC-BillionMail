package rbac

import "testing"

func TestRemainsAdmin(t *testing.T) {
	if !RemainsAdmin([]int64{1, 2}, 1, false) {
		t.Error("another admin remains")
	}
	if RemainsAdmin([]int64{1}, 1, false) {
		t.Error("removing the only admin must fail")
	}
	if !RemainsAdmin([]int64{1}, 1, true) {
		t.Error("the only admin staying admin is fine")
	}
	if !RemainsAdmin([]int64{1}, 5, false) {
		t.Error("changing a non-admin keeps the admin")
	}
	if RemainsAdmin(nil, 5, false) {
		t.Error("no admins at all")
	}
}

func TestValidators(t *testing.T) {
	for _, ok := range []string{"bob", "jane.doe", "ops_team-1"} {
		if ValidateUsername(ok) != nil {
			t.Errorf("username %q should be valid", ok)
		}
	}
	for _, bad := range []string{"ab", "has space", "x@y", ""} {
		if ValidateUsername(bad) == nil {
			t.Errorf("username %q should be invalid", bad)
		}
	}
	if ValidatePassword("short") == nil || ValidatePassword("longenough") != nil {
		t.Error("password policy")
	}
	if ValidateRoleName("marketer") != nil || ValidateRoleName("a b") == nil {
		t.Error("role name policy")
	}
}

func TestRoleRowAccess(t *testing.T) {
	a := roleRow{RoleName: "viewer", Modules: "*", ReadOnly: 1}.access()
	if !a.ReadOnly || len(a.Modules) != 1 || a.Modules[0] != AllModules {
		t.Errorf("unexpected access %+v", a)
	}
}
