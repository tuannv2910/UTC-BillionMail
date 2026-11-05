package mailbox_portal

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestValidate(t *testing.T) {
	ok := AutoReply{Enabled: true, Body: " Away ", StartDate: "2026-11-01", EndDate: "2026-11-10"}
	if err := ok.Validate(); err != nil || ok.Days != 1 || ok.Body != "Away" {
		t.Fatalf("valid config rejected: %v %+v", err, ok)
	}
	for name, a := range map[string]AutoReply{
		"empty body":   {Enabled: true},
		"bad date":     {Enabled: true, Body: "x", StartDate: "01/11/2026"},
		"invalid date": {Enabled: true, Body: "x", StartDate: "2026-02-31"},
		"end < start":  {Enabled: true, Body: "x", StartDate: "2026-11-10", EndDate: "2026-11-01"},
		"days":         {Enabled: true, Body: "x", Days: 99},
	} {
		if a.Validate() == nil {
			t.Errorf("%s should fail", name)
		}
	}
	if err := (&AutoReply{Enabled: false}).Validate(); err != nil {
		t.Errorf("disabled config needs no body: %v", err)
	}
}

func TestBuildVacationScript(t *testing.T) {
	s := BuildVacationScript("me@a.com", AutoReply{
		Subject: `Out "now"`, Body: "Line 1\nC:\\path", Days: 3, StartDate: "2026-11-01",
	})
	for _, want := range []string{
		`require ["vacation", "date", "relational"];`,
		`not header :contains "X-Spam" "Yes"`,
		`currentdate :value "ge" "date" "2026-11-01"`,
		`vacation :days 3 :subject "Out \"now\"" :from "me@a.com" "Line 1` + "\n" + `C:\\path";`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("script missing %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, `"le"`) {
		t.Error("no end date given")
	}
}

func TestMailHomeRejectsTraversal(t *testing.T) {
	for _, c := range [][2]string{{"..", "x"}, {"a.com", "../x"}, {"a/b", "x"}, {"", "x"}} {
		if _, err := mailHome("/v", c[0], c[1]); err == nil {
			t.Errorf("%v should be rejected", c)
		}
	}
	if p, err := mailHome("/v", "a.com", "bob"); err != nil || p != filepath.Join("/v", "a.com", "bob") {
		t.Errorf("got %s %v", p, err)
	}
}

func TestApplyVacation(t *testing.T) {
	root := t.TempDir()
	home := filepath.Join(root, "a.com", "bob")
	if err := os.MkdirAll(home, 0o755); err != nil {
		t.Fatal(err)
	}
	// a pre-existing active script must be kept as a backup
	if err := os.WriteFile(filepath.Join(home, activeLink), []byte("keep;"), 0o600); err != nil {
		t.Fatal(err)
	}
	a := AutoReply{Enabled: true, Body: "Away", Days: 1}
	if err := ApplyVacation(root, "bob@a.com", "a.com", "bob", a); err != nil {
		t.Fatal(err)
	}
	dest, err := os.Readlink(filepath.Join(home, activeLink))
	if err != nil || dest != filepath.Join("sieve", scriptName) {
		t.Fatalf("active link: %q %v", dest, err)
	}
	if matches, _ := filepath.Glob(filepath.Join(home, activeLink+".bak-*")); len(matches) != 1 {
		t.Errorf("expected one backup, got %v", matches)
	}
	// re-applying is idempotent
	if err := ApplyVacation(root, "bob@a.com", "a.com", "bob", a); err != nil {
		t.Fatal(err)
	}
	// disabling removes our link and restores the user's own script
	if err := ApplyVacation(root, "bob@a.com", "a.com", "bob", AutoReply{}); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(filepath.Join(home, activeLink)); err != nil || string(b) != "keep;" {
		t.Errorf("backup not restored: %q %v", b, err)
	}
	if matches, _ := filepath.Glob(filepath.Join(home, activeLink+".bak-*")); len(matches) != 0 {
		t.Errorf("backup should be moved back, got %v", matches)
	}
	// with no backup, disabling just removes the link
	if err := os.Remove(filepath.Join(home, activeLink)); err != nil {
		t.Fatal(err)
	}
	if err := ApplyVacation(root, "bob@a.com", "a.com", "bob", a); err != nil {
		t.Fatal(err)
	}
	if err := ApplyVacation(root, "bob@a.com", "a.com", "bob", AutoReply{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(filepath.Join(home, activeLink)); !os.IsNotExist(err) {
		t.Error("active link should be removed when disabled")
	}
}
