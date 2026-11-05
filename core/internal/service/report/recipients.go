package report

import (
	"context"
	"encoding/csv"
	"fmt"
	"strings"
	"time"

	"github.com/gogf/gf/v2/frame/g"
)

// Per-recipient delivery report: one row per message handed to Postfix, with
// its final delivery status and open/click/complaint activity.

// Recipient statuses accepted by the filter.
const (
	StatusSent       = "sent"
	StatusBounced    = "bounced"
	StatusDeferred   = "deferred"
	StatusOpened     = "opened"
	StatusNotOpened  = "not_opened"
	StatusClicked    = "clicked"
	StatusComplained = "complained"
)

// MaxRange limits a query to 93 days so the report stays fast.
const MaxRange = 93 * 24 * 3600

// Filter selects report rows.
type Filter struct {
	TaskId   int
	Domain   string
	Status   string
	Keyword  string
	Start    int64
	End      int64
	Page     int
	PageSize int
}

// Row is one delivered (or attempted) message.
type Row struct {
	PostfixMessageId string `json:"postfix_message_id"`
	LogTime          int64  `json:"log_time"`
	Recipient        string `json:"recipient"`
	Sender           string `json:"sender"`
	TaskId           int    `json:"task_id"`
	TaskName         string `json:"task_name"`
	Subject          string `json:"subject"`
	Status           string `json:"status"`
	Dsn              string `json:"dsn"`
	Relay            string `json:"relay"`
	Description      string `json:"description"`
	MailProvider     string `json:"mail_provider"`
	Opens            int    `json:"opens"`
	FirstOpen        int64  `json:"first_open"`
	Clicks           int    `json:"clicks"`
	Complained       bool   `json:"complained"`
}

// Summary counts the rows matching the filter by outcome (status filter ignored).
type Summary struct {
	Total      int `json:"total"`
	Sent       int `json:"sent"`
	Bounced    int `json:"bounced"`
	Deferred   int `json:"deferred"`
	Opened     int `json:"opened"`
	Clicked    int `json:"clicked"`
	Complained int `json:"complained"`
}

const fromClause = ` FROM mailstat_send_mails sm
LEFT JOIN mailstat_senders s ON s.postfix_message_id = sm.postfix_message_id
LEFT JOIN mailstat_message_ids mi ON mi.postfix_message_id = sm.postfix_message_id
LEFT JOIN recipient_info ri ON ri.message_id = mi.message_id AND mi.message_id <> ''
LEFT JOIN email_tasks t ON t.id = ri.task_id`

const (
	openedExists    = `EXISTS (SELECT 1 FROM mailstat_opened o WHERE o.postfix_message_id = sm.postfix_message_id)`
	clickedExists   = `EXISTS (SELECT 1 FROM mailstat_clicked c WHERE c.postfix_message_id = sm.postfix_message_id)`
	complaintExists = `EXISTS (SELECT 1 FROM mailstat_complaints k WHERE k.postfix_message_id = sm.postfix_message_id)`
)

// Normalize fills defaults and clamps the time range and paging.
func (f *Filter) Normalize(now time.Time) {
	if f.End <= 0 || f.End > now.Unix() {
		f.End = now.Unix()
	}
	if f.Start <= 0 || f.Start >= f.End {
		f.Start = f.End - 7*24*3600
	}
	if f.End-f.Start > MaxRange {
		f.Start = f.End - MaxRange
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.PageSize < 1 || f.PageSize > 200 {
		f.PageSize = 20
	}
	f.Domain = strings.TrimPrefix(strings.TrimSpace(f.Domain), "@")
	f.Keyword = strings.TrimSpace(f.Keyword)
}

// where builds the WHERE clause; withStatus=false ignores the status filter.
func (f Filter) where(withStatus bool) (string, []interface{}) {
	conds := []string{"sm.log_time >= ?", "sm.log_time <= ?"}
	args := []interface{}{f.Start, f.End}
	if f.TaskId > 0 {
		conds = append(conds, "ri.task_id = ?")
		args = append(args, f.TaskId)
	}
	if f.Domain != "" {
		conds = append(conds, "s.sender ILIKE ?")
		args = append(args, "%@"+escapeLike(f.Domain))
	}
	if f.Keyword != "" {
		conds = append(conds, "sm.recipient ILIKE ?")
		args = append(args, "%"+escapeLike(f.Keyword)+"%")
	}
	if withStatus {
		if c := statusCondition(f.Status); c != "" {
			conds = append(conds, c)
		}
	}
	return " WHERE " + strings.Join(conds, " AND "), args
}

func statusCondition(status string) string {
	switch status {
	case StatusSent:
		return "sm.status = 'sent'"
	case StatusBounced:
		return "sm.status = 'bounced'"
	case StatusDeferred:
		return "sm.status = 'deferred'"
	case StatusOpened:
		return openedExists
	case StatusNotOpened:
		return "sm.status = 'sent' AND NOT " + openedExists
	case StatusClicked:
		return clickedExists
	case StatusComplained:
		return complaintExists
	}
	return ""
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

const selectColumns = `SELECT sm.postfix_message_id, sm.log_time, sm.recipient, sm.status, sm.dsn, sm.relay,
 sm.description, sm.mail_provider,
 COALESCE(s.sender, '') AS sender,
 COALESCE(ri.task_id, 0) AS task_id,
 COALESCE(t.task_name, '') AS task_name,
 COALESCE(t.subject, '') AS subject,
 (SELECT COUNT(*) FROM mailstat_opened o WHERE o.postfix_message_id = sm.postfix_message_id) AS opens,
 COALESCE((SELECT MIN(o.log_time) FROM mailstat_opened o WHERE o.postfix_message_id = sm.postfix_message_id), 0) AS first_open,
 (SELECT COUNT(*) FROM mailstat_clicked c WHERE c.postfix_message_id = sm.postfix_message_id) AS clicks,
 ` + complaintExists + ` AS complained`

// ListSQL returns the paged list query and its arguments.
func (f Filter) ListSQL() (string, []interface{}) {
	where, args := f.where(true)
	args = append(args, f.PageSize, (f.Page-1)*f.PageSize)
	return selectColumns + fromClause + where + " ORDER BY sm.log_time_millis DESC LIMIT ? OFFSET ?", args
}

// CountSQL returns the count query for the list.
func (f Filter) CountSQL() (string, []interface{}) {
	where, args := f.where(true)
	return "SELECT COUNT(*)" + fromClause + where, args
}

// SummarySQL counts outcomes for the filter without its status condition.
func (f Filter) SummarySQL() (string, []interface{}) {
	where, args := f.where(false)
	return `SELECT COUNT(*) AS total,
 COUNT(*) FILTER (WHERE sm.status = 'sent') AS sent,
 COUNT(*) FILTER (WHERE sm.status = 'bounced') AS bounced,
 COUNT(*) FILTER (WHERE sm.status = 'deferred') AS deferred,
 COUNT(*) FILTER (WHERE ` + openedExists + `) AS opened,
 COUNT(*) FILTER (WHERE ` + clickedExists + `) AS clicked,
 COUNT(*) FILTER (WHERE ` + complaintExists + `) AS complained` + fromClause + where, args
}

// List returns one page of rows and the total count.
func List(ctx context.Context, f Filter) ([]Row, int, error) {
	f.Normalize(time.Now())
	countSQL, countArgs := f.CountSQL()
	total, err := g.DB().GetCount(ctx, countSQL, countArgs...)
	if err != nil {
		return nil, 0, err
	}
	rows := []Row{}
	if total == 0 {
		return rows, 0, nil
	}
	listSQL, listArgs := f.ListSQL()
	if err = g.DB().GetScan(ctx, &rows, listSQL, listArgs...); err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

// Summarize returns outcome counts for the filter.
func Summarize(ctx context.Context, f Filter) (Summary, error) {
	f.Normalize(time.Now())
	var s Summary
	q, args := f.SummarySQL()
	err := g.DB().GetScan(ctx, &s, q, args...)
	return s, err
}

// ExportLimit caps one CSV export.
const ExportLimit = 50000

// ExportCSV renders up to ExportLimit rows matching the filter as CSV.
func ExportCSV(ctx context.Context, f Filter) (string, error) {
	f.Normalize(time.Now())
	f.Page = 1
	f.PageSize = ExportLimit
	q, args := f.ListSQL()
	rows := []Row{}
	if err := g.DB().GetScan(ctx, &rows, q, args...); err != nil {
		return "", err
	}
	return RowsToCSV(rows), nil
}

// RowsToCSV writes the report rows as CSV with a header line.
func RowsToCSV(rows []Row) string {
	var b strings.Builder
	w := csv.NewWriter(&b)
	_ = w.Write([]string{"time", "recipient", "sender", "campaign_id", "campaign", "subject", "status", "dsn",
		"opens", "first_open", "clicks", "complained", "provider", "relay", "details"})
	for _, r := range rows {
		firstOpen := ""
		if r.FirstOpen > 0 {
			firstOpen = time.Unix(r.FirstOpen, 0).UTC().Format(time.RFC3339)
		}
		_ = w.Write([]string{
			time.Unix(r.LogTime, 0).UTC().Format(time.RFC3339),
			r.Recipient, r.Sender, fmt.Sprint(r.TaskId), r.TaskName, r.Subject, r.Status, r.Dsn,
			fmt.Sprint(r.Opens), firstOpen, fmt.Sprint(r.Clicks), fmt.Sprint(r.Complained),
			r.MailProvider, r.Relay, r.Description,
		})
	}
	w.Flush()
	return b.String()
}
