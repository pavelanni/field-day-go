package visitorstore

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// LastYear keeps only signup times, shifted to this year's Field Day weekend.
type LastYear struct {
	Year     int
	arrivals []time.Time
}

// ARRL Field Day starts at 1800 UTC on the fourth Saturday in June (June 22-28).
func fieldDayStart(year int) time.Time {
	d := time.Date(year, time.June, 22, 18, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, int(time.Saturday-d.Weekday()))
}

// LoadLastYear reads the timestamp column of a previous Field Day CSV export.
func LoadLastYear(path, eventYear string) (*LastYear, error) {
	event, err := time.Parse("2006", eventYear)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	r := csv.NewReader(f)
	header, err := r.Read()
	if err != nil {
		return nil, err
	}
	column := -1
	for i, name := range header {
		switch strings.TrimPrefix(name, "\uFEFF") {
		case "CreatedAt", "created_at":
			column = i
		}
	}
	if column < 0 {
		return nil, fmt.Errorf("missing CreatedAt or created_at column")
	}

	history := &LastYear{Year: event.Year() - 1}
	shift := fieldDayStart(event.Year()).Sub(fieldDayStart(history.Year))
	for row := 2; ; row++ {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		t, err := time.Parse(time.RFC3339, record[column])
		if err != nil || t.UTC().Year() != history.Year {
			return nil, fmt.Errorf("row %d: expected an RFC3339 timestamp from %d", row, history.Year)
		}
		history.arrivals = append(history.arrivals, t.Add(shift))
	}
	if len(history.arrivals) == 0 {
		return nil, fmt.Errorf("no visitor timestamps")
	}
	sort.Slice(history.arrivals, func(i, j int) bool {
		return history.arrivals[i].Before(history.arrivals[j])
	})
	return history, nil
}

// CountAt includes everyone who had signed in by the same point in last year's event.
func (h *LastYear) CountAt(now time.Time) int {
	return sort.Search(len(h.arrivals), func(i int) bool {
		return h.arrivals[i].After(now)
	})
}
