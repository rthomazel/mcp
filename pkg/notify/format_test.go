package notify

import (
	"testing"
	"time"
)

func TestShortDate(t *testing.T) {
	if got := ShortDate(time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)); got != "26-12-07" {
		t.Fatalf("ShortDate = %q, want 26-12-07", got)
	}
}

func TestLastAnnounced(t *testing.T) {
	if got := LastAnnounced(nil); got != "" {
		t.Fatalf("LastAnnounced(nil) = %q, want empty", got)
	}

	date := time.Date(2026, 10, 9, 0, 0, 0, 0, time.UTC)
	if got := LastAnnounced(&date); got != " Last announced 26-10-09." {
		t.Fatalf("LastAnnounced = %q", got)
	}
}
