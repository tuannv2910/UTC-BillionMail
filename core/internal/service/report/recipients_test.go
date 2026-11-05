package report

import (
	"strings"
	"testing"
	"time"
)

func TestNormalize(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	f := Filter{Domain: " @Example.com ", Page: 0, PageSize: 1000}
	f.Normalize(now)
	if f.End != now.Unix() || f.Start != now.Unix()-7*24*3600 {
		t.Errorf("default range: %d-%d", f.Start, f.End)
	}
	if f.Page != 1 || f.PageSize != 20 || f.Domain != "Example.com" {
		t.Errorf("unexpected %+v", f)
	}

	f = Filter{Start: 1, End: now.Unix()}
	f.Normalize(now)
	if f.End-f.Start != MaxRange {
		t.Errorf("range should be clamped, got %d", f.End-f.Start)
	}
}

func TestListSQL(t *testing.T) {
	f := Filter{TaskId: 7, Domain: "a.com", Keyword: "50%_x", Status: StatusNotOpened, Start: 10, End: 20, Page: 3, PageSize: 10}
	q, args := f.ListSQL()
	for _, want := range []string{"ri.task_id = ?", "s.sender ILIKE ?", "sm.recipient ILIKE ?", "NOT EXISTS (SELECT 1 FROM mailstat_opened", "LIMIT ? OFFSET ?"} {
		if !strings.Contains(q, want) {
			t.Errorf("query missing %q", want)
		}
	}
	if strings.Count(q, "?") != len(args) {
		t.Fatalf("placeholders %d != args %d", strings.Count(q, "?"), len(args))
	}
	if args[2] != 7 || args[3] != "%@a.com" || args[4] != `%50\%\_x%` || args[5] != 10 || args[6] != 20 {
		t.Errorf("unexpected args %v", args)
	}
}

func TestSummaryIgnoresStatus(t *testing.T) {
	q, args := Filter{Status: StatusBounced, Start: 1, End: 2}.SummarySQL()
	if strings.Contains(q, "WHERE sm.log_time >= ? AND sm.log_time <= ? AND sm.status") {
		t.Error("summary must not filter by status")
	}
	if strings.Count(q, "?") != len(args) {
		t.Errorf("placeholders mismatch")
	}
}

func TestUnknownStatusIgnored(t *testing.T) {
	q, _ := Filter{Status: "drop table", Start: 1, End: 2}.CountSQL()
	if strings.Contains(q, "drop") {
		t.Error("unknown status must not reach SQL")
	}
}

func TestRowsToCSV(t *testing.T) {
	out := RowsToCSV([]Row{{LogTime: 0, Recipient: "a@b.c", Status: "sent", Description: "ok, \"quoted\"", Opens: 2, FirstOpen: 60}})
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "time,recipient") {
		t.Fatalf("unexpected csv: %q", out)
	}
	if !strings.Contains(lines[1], `"ok, ""quoted"""`) || !strings.Contains(lines[1], "1970-01-01T00:01:00Z") {
		t.Errorf("row not escaped/formatted: %s", lines[1])
	}
}
