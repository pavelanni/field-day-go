package visitorstore

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLastYearCountAt(t *testing.T) {
	// Field Day moved from June 28-29 in 2025 to June 27-28 in 2026.
	path := filepath.Join(t.TempDir(), "visitors.csv")
	data := "FirstName,CreatedAt\n" +
		"Sunday,2025-06-29T13:00:00Z\n" +
		"Saturday,2025-06-28T15:00:00-04:00\n" +
		"Same instant,2025-06-28T19:00:00Z\n"
	if err := os.WriteFile(path, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	history, err := LoadLastYear(path, "2026")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		now  string
		want int
	}{
		{"2026-06-27T18:59:59Z", 0},
		{"2026-06-27T19:00:00Z", 2},
		{"2026-06-28T08:59:59-04:00", 2},
		{"2026-06-28T09:00:00-04:00", 3},
	} {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}
		if got := history.CountAt(now); got != tc.want {
			t.Errorf("at %s: got %d, want %d", tc.now, got, tc.want)
		}
	}
}

func TestLastYearLongGap(t *testing.T) {
	// The fourth Saturdays in 2024 and 2025 were 53 weeks apart.
	path := filepath.Join(t.TempDir(), "last.csv")
	if err := os.WriteFile(path, []byte("created_at\n2024-06-22T18:30:00Z\n"), 0600); err != nil {
		t.Fatal(err)
	}
	history, err := LoadLastYear(path, "2025")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2025, time.June, 28, 18, 30, 0, 0, time.UTC)
	if history.CountAt(now.Add(-time.Second)) != 0 || history.CountAt(now) != 1 {
		t.Fatal("expected one arrival exactly at 18:30 UTC on Saturday")
	}
}

func TestLastYearInvalidCSV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.csv")
	for _, data := range []string{
		"FirstName\nTest\n",
		"CreatedAt\n",
		"CreatedAt\n2024-06-22T18:00:00Z\n",
		"CreatedAt\n2025-06-28T18:00:00Z\ninvalid\n",
		"FirstName,CreatedAt\nTest\n",
	} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadLastYear(path, "2026"); err == nil {
			t.Errorf("accepted invalid history %q", data)
		}
	}
}
