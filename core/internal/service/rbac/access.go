package rbac

import (
	"net/http"
	"sort"
	"strings"
)

// Module-based access control.
//
// A non-admin role lists the UI modules it may use and whether it is read-only.
// Every API path is mapped to one or more modules by its first segment
// (/api/<segment>/...). A request is allowed when one of the account's roles
// grants a matching module; read-only roles may only issue GET requests.

const (
	AdminRoleName = "admin"
	// AllModules in a role's module list grants every non-admin module.
	AllModules = "*"
)

// Module keys shared with the frontend (menu visibility).
const (
	ModuleOverview   = "overview"
	ModuleMarketing  = "marketing"
	ModuleContacts   = "contacts"
	ModuleDomains    = "domains"
	ModuleMailboxes  = "mailboxes"
	ModuleSMTP       = "smtp"
	ModuleReports    = "reports"
	ModuleAutomation = "automation"
	ModuleLogs       = "logs"
	ModuleSettings   = "settings"
	// ModuleUsers is reserved for admins and can never be granted to a role.
	ModuleUsers = "users"
)

// GrantableModules are the modules an admin can assign to a role, in menu order.
var GrantableModules = []string{
	ModuleOverview, ModuleMarketing, ModuleContacts, ModuleDomains, ModuleMailboxes,
	ModuleSMTP, ModuleReports, ModuleAutomation, ModuleLogs, ModuleSettings,
}

// segmentModules maps the first API path segment to the modules that may use it.
var segmentModules = map[string][]string{
	"overview":           {ModuleOverview},
	"batch_mail":         {ModuleMarketing},
	"email_template":     {ModuleMarketing},
	"inbox_placement":    {ModuleMarketing},
	"video_outreach":     {ModuleMarketing},
	"askai":              {ModuleMarketing, ModuleSettings},
	"file":               {ModuleMarketing, ModuleContacts, ModuleLogs, ModuleSettings},
	"contact":            {ModuleContacts, ModuleMarketing},
	"tags":               {ModuleContacts, ModuleMarketing},
	"subscribe":          {ModuleContacts},
	"subscription":       {ModuleContacts},
	"email_blacklist":    {ModuleContacts},
	"abnormal_recipient": {ModuleContacts},
	"domains":            {ModuleDomains},
	"multi_ip_domain":    {ModuleDomains},
	"send_limit":         {ModuleDomains, ModuleSettings},
	"domain_blocklist":   {ModuleDomains},
	"ssl":                {ModuleDomains, ModuleSettings},
	"mailbox":            {ModuleMailboxes},
	"relay":              {ModuleSMTP},
	"report":             {ModuleReports, ModuleOverview},
	"automation":         {ModuleAutomation},
	"webhook":            {ModuleAutomation, ModuleSettings},
	"operation_log":      {ModuleLogs},
	"settings":           {ModuleSettings},
	"postfix_queue":      {ModuleSettings},
	"mail_forward":       {ModuleSettings},
	"mail_bcc":           {ModuleSettings},
	"services":           {ModuleSettings},
	"docker_api":         {ModuleSettings},
	"api_key":            {ModuleSettings},
	"account":            {ModuleUsers},
	"role":               {ModuleUsers},
	"permission":         {ModuleUsers},
	"users":              {ModuleUsers},
}

// sharedReadSegments may be read (GET) by any signed-in account: they back
// pickers that appear on many pages (e.g. the domain selector).
var sharedReadSegments = map[string]bool{
	"domains": true,
}

// alwaysAllowedPaths are available to every signed-in account.
var alwaysAllowedPaths = map[string]bool{
	"/api/logout":                true,
	"/api/settings/get_version":  true,
	"/api/users/me":              true,
	"/api/users/change_password": true,
	"/api/languages/get":         true,
	"/api/languages/set":         true,
	"/api/refresh-token":         true,
	"/api/get_validate_code":     true,
	"/api/login":                 true,
	"/api/aapanel/sso":           true,
}

// RoleAccess is the access-relevant part of a role.
type RoleAccess struct {
	Name     string
	Modules  []string
	ReadOnly bool
}

// IsAdmin reports whether any role is the built-in admin role.
func IsAdmin(roles []RoleAccess) bool {
	for _, r := range roles {
		if r.Name == AdminRoleName {
			return true
		}
	}
	return false
}

// PathSegment returns the first segment after /api/.
func PathSegment(path string) string {
	p := strings.TrimPrefix(path, "/api/")
	if p == path {
		return ""
	}
	if i := strings.IndexByte(p, '/'); i >= 0 {
		p = p[:i]
	}
	return p
}

// ModulesForPath returns the modules that may use the given API path.
func ModulesForPath(path string) []string {
	return segmentModules[PathSegment(path)]
}

// Allows reports whether the roles permit the request.
func Allows(roles []RoleAccess, method, path string) bool {
	if IsAdmin(roles) {
		return true
	}
	if alwaysAllowedPaths[path] {
		return true
	}
	if len(roles) == 0 {
		return false
	}
	isRead := strings.EqualFold(method, http.MethodGet)
	segment := PathSegment(path)
	if isRead && sharedReadSegments[segment] {
		return true
	}
	needed := segmentModules[segment]
	for _, role := range roles {
		if role.ReadOnly && !isRead {
			continue
		}
		for _, m := range needed {
			if m == ModuleUsers {
				continue
			}
			if role.has(m) {
				return true
			}
		}
	}
	return false
}

func (r RoleAccess) has(module string) bool {
	for _, m := range r.Modules {
		if m == module || m == AllModules {
			return true
		}
	}
	return false
}

// EffectiveModules returns the modules the roles grant (for menu rendering)
// and whether every grant is read-only.
func EffectiveModules(roles []RoleAccess) (modules []string, readOnly bool) {
	if IsAdmin(roles) {
		return append(append([]string{}, GrantableModules...), ModuleUsers), false
	}
	set := map[string]bool{}
	readOnly = true
	for _, role := range roles {
		if !role.ReadOnly {
			readOnly = false
		}
		for _, m := range role.Modules {
			if m == AllModules {
				for _, gm := range GrantableModules {
					set[gm] = true
				}
				continue
			}
			set[m] = true
		}
	}
	if len(roles) == 0 {
		readOnly = false
	}
	for _, m := range GrantableModules {
		if set[m] {
			modules = append(modules, m)
		}
	}
	return modules, readOnly
}

// ParseModules converts the stored comma list into a clean module list,
// dropping unknown and admin-only modules.
func ParseModules(stored string) []string {
	return NormalizeModules(strings.Split(stored, ","))
}

// NormalizeModules keeps known grantable modules (or "*"), de-duplicated and sorted.
func NormalizeModules(in []string) []string {
	valid := map[string]bool{AllModules: true}
	for _, m := range GrantableModules {
		valid[m] = true
	}
	seen := map[string]bool{}
	out := []string{}
	for _, m := range in {
		m = strings.TrimSpace(m)
		if valid[m] && !seen[m] {
			seen[m] = true
			out = append(out, m)
		}
	}
	sort.Strings(out)
	return out
}
