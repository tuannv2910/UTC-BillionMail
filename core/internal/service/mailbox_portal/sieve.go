package mailbox_portal

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Out-of-office replies are implemented with a Sieve "vacation" script that
// Dovecot runs on delivery (sieve = file:~/sieve;active=~/.dovecot.sieve).

const (
	scriptName  = "billionmail.sieve"
	activeLink  = ".dovecot.sieve"
	maxBodyLen  = 4000
	maxSubject  = 200
	vmailUID    = 150
	vmailGID    = 8
	minReplyGap = 1
	maxReplyGap = 30
)

var datePattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// AutoReply is the out-of-office configuration of one mailbox.
type AutoReply struct {
	Enabled   bool   `json:"enabled"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	StartDate string `json:"start_date" dc:"YYYY-MM-DD, optional"`
	EndDate   string `json:"end_date" dc:"YYYY-MM-DD, optional"`
	Days      int    `json:"days" dc:"Reply at most once per sender every N days"`
}

// Validate checks the configuration and fills defaults.
func (a *AutoReply) Validate() error {
	a.Subject = strings.TrimSpace(a.Subject)
	a.Body = strings.TrimSpace(strings.ReplaceAll(a.Body, "\r\n", "\n"))
	if a.Days == 0 {
		a.Days = 1
	}
	if !a.Enabled {
		return nil
	}
	if a.Body == "" {
		return errors.New("The reply message cannot be empty")
	}
	if len([]rune(a.Body)) > maxBodyLen {
		return fmt.Errorf("The reply message is limited to %d characters", maxBodyLen)
	}
	if len([]rune(a.Subject)) > maxSubject {
		return fmt.Errorf("The subject is limited to %d characters", maxSubject)
	}
	if a.Days < minReplyGap || a.Days > maxReplyGap {
		return fmt.Errorf("Reply interval must be between %d and %d days", minReplyGap, maxReplyGap)
	}
	for _, d := range []string{a.StartDate, a.EndDate} {
		if d == "" {
			continue
		}
		if !datePattern.MatchString(d) {
			return errors.New("Dates must use the YYYY-MM-DD format")
		}
		if _, err := time.Parse("2006-01-02", d); err != nil {
			return errors.New("Dates must use the YYYY-MM-DD format")
		}
	}
	if a.StartDate != "" && a.EndDate != "" && a.EndDate < a.StartDate {
		return errors.New("The end date must be after the start date")
	}
	return nil
}

// sieveQuote returns s as a Sieve quoted string.
func sieveQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// BuildVacationScript renders the Sieve script for a validated configuration.
func BuildVacationScript(from string, a AutoReply) string {
	var conds []string
	// Never answer messages Rspamd marked as spam.
	conds = append(conds, `not header :contains "X-Spam" "Yes"`)
	if a.StartDate != "" {
		conds = append(conds, `currentdate :value "ge" "date" `+sieveQuote(a.StartDate))
	}
	if a.EndDate != "" {
		conds = append(conds, `currentdate :value "le" "date" `+sieveQuote(a.EndDate))
	}

	var b strings.Builder
	b.WriteString("# Managed by BillionMail (out-of-office). Changes here are overwritten.\n")
	b.WriteString(`require ["vacation", "date", "relational"];` + "\n\n")
	b.WriteString("if allof(" + strings.Join(conds, ",\n         ") + ") {\n")
	b.WriteString(fmt.Sprintf("  vacation :days %d", a.Days))
	if a.Subject != "" {
		b.WriteString(" :subject " + sieveQuote(a.Subject))
	}
	if from != "" {
		b.WriteString(" :from " + sieveQuote(from))
	}
	b.WriteString(" " + sieveQuote(a.Body) + ";\n}\n")
	return b.String()
}

// mailHome returns the Dovecot home of a mailbox under the vmail root.
func mailHome(vmailRoot, domain, localPart string) (string, error) {
	if domain == "" || localPart == "" || strings.ContainsAny(domain+localPart, `/\`) ||
		strings.Contains(domain, "..") || strings.Contains(localPart, "..") {
		return "", errors.New("invalid mailbox path")
	}
	return filepath.Join(vmailRoot, domain, localPart), nil
}

// restoreBackup puts back the newest script that enabling the auto-reply set
// aside, so the user's own filters work again once it is turned off.
func restoreBackup(link string) error {
	matches, err := filepath.Glob(link + ".bak-*")
	if err != nil || len(matches) == 0 {
		return err
	}
	sort.Strings(matches)
	return os.Rename(matches[len(matches)-1], link)
}

// ApplyVacation writes (or removes) the managed script and the active link.
func ApplyVacation(vmailRoot, email, domain, localPart string, a AutoReply) error {
	home, err := mailHome(vmailRoot, domain, localPart)
	if err != nil {
		return err
	}
	link := filepath.Join(home, activeLink)
	target := filepath.Join("sieve", scriptName)

	if !a.Enabled {
		if dest, err := os.Readlink(link); err == nil && dest == target {
			if err := os.Remove(link); err != nil {
				return err
			}
			return restoreBackup(link)
		}
		return nil
	}

	sieveDir := filepath.Join(home, "sieve")
	if err := os.MkdirAll(sieveDir, 0o700); err != nil {
		return err
	}
	_ = os.Chown(home, vmailUID, vmailGID)
	_ = os.Chown(sieveDir, vmailUID, vmailGID)

	script := filepath.Join(sieveDir, scriptName)
	tmp := script + ".tmp"
	if err := os.WriteFile(tmp, []byte(BuildVacationScript(email, a)), 0o600); err != nil {
		return err
	}
	_ = os.Chown(tmp, vmailUID, vmailGID)
	if err := os.Rename(tmp, script); err != nil {
		return err
	}

	// Keep any other active script as a backup instead of overwriting it.
	if _, err := os.Lstat(link); err == nil {
		if dest, lerr := os.Readlink(link); lerr == nil && dest == target {
			return nil
		}
		backup := fmt.Sprintf("%s.bak-%d", link, time.Now().Unix())
		if err := os.Rename(link, backup); err != nil {
			return err
		}
	}
	if err := os.Symlink(target, link); err != nil {
		return err
	}
	_ = os.Lchown(link, vmailUID, vmailGID)
	return nil
}
