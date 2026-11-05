package public

import (
	"os"
	"regexp"
	"time"
)

var timezoneNamePattern = regexp.MustCompile(`^[A-Za-z0-9/_+\-]+$`)

// AppTimezone is the IANA name of the server timezone (the TZ variable of the container),
// falling back to UTC. Charts group by this zone so their buckets match the times in the tables.
func AppTimezone() string {
	tz := os.Getenv("TZ")
	if tz == "" {
		tz = time.Local.String()
	}
	if tz == "" || tz == "Local" || !timezoneNamePattern.MatchString(tz) || !IsValidTimezone(tz) {
		return "UTC"
	}
	return tz
}

// SQLLocalTimestamp converts a unix-seconds SQL expression to a timestamp in AppTimezone,
// independent of the PostgreSQL session timezone.
func SQLLocalTimestamp(unixExpr string) string {
	return "(TO_TIMESTAMP(" + unixExpr + ") AT TIME ZONE '" + AppTimezone() + "')"
}
