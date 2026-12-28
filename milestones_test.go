package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/pavelanni/field-day-go/visitorstore"
)

func TestVisitorMilestonesUnavailable(t *testing.T) {
	server, err := NewServer(filepath.Join(t.TempDir(), "visitors.db"), "", "2026")
	if err != nil {
		t.Fatal(err)
	}
	if err := server.store.Close(); err != nil {
		t.Fatal(err)
	}

	for _, method := range []string{http.MethodGet, http.MethodPost} {
		w := httptest.NewRecorder()
		server.newVisitorHandler(w, httptest.NewRequest(method, "/new", nil))
		if w.Code != http.StatusInternalServerError || strings.Contains(w.Body.String(), "to go") {
			t.Errorf("%s: expected 500 without milestones, got %d", method, w.Code)
		}
	}
}

var (
	rowPattern = regexp.MustCompile(`(?s)<tr.*?</tr>`)
	tagPattern = regexp.MustCompile(`<[^>]*>`)
)

// milestoneRows returns the text of each table row with tags and extra whitespace removed.
func milestoneRows(body string) []string {
	var rows []string
	for _, row := range rowPattern.FindAllString(body, -1) {
		text := tagPattern.ReplaceAllString(row, " ")
		rows = append(rows, strings.Join(strings.Fields(text), " "))
	}
	return rows
}

func TestVisitorMilestones(t *testing.T) {
	server, err := NewServer(filepath.Join(t.TempDir(), "visitors.db"), "", "2026")
	if err != nil {
		t.Fatal(err)
	}
	defer server.store.Close()

	years := []string{
		"2021 141 (#2 nationwide)",
		"2022 111 (#4 nationwide)",
		"2023 132 (#3 nationwide)",
		"2024 96 (#11 nationwide)",
		"2025 114 (#7 nationwide)",
	}

	count := 0
	for _, tc := range []struct {
		total   int
		method  string
		status  int
		states  []string // one per entry in years
		heading string   // empty when no total is matched exactly
	}{
		{0, http.MethodGet, 200, []string{"141 to go", "111 to go", "132 to go", "96 to go", "114 to go"}, ""},
		{113, http.MethodGet, 200, []string{"28 to go", "Reached", "19 to go", "Reached", "1 to go"}, ""},
		{114, http.MethodGet, 200, []string{"27 to go", "Reached", "18 to go", "Reached", "Reached"}, "We reached the 2025 total!"},
		{114, http.MethodPost, 400, []string{"27 to go", "Reached", "18 to go", "Reached", "Reached"}, "We reached the 2025 total!"},
		{142, http.MethodGet, 200, []string{"Reached", "Reached", "Reached", "Reached", "Reached"}, ""},
	} {
		for count < tc.total {
			if err := server.store.SaveVisitor(visitorstore.Visitor{FirstName: "Test"}); err != nil {
				t.Fatal(err)
			}
			count++
		}
		w := httptest.NewRecorder()
		server.newVisitorHandler(w, httptest.NewRequest(tc.method, "/new", nil))
		if w.Code != tc.status {
			t.Fatalf("%s at %d: got %d", tc.method, count, w.Code)
		}
		body := w.Body.String()

		var want []string
		for i, year := range years {
			want = append(want, year+" "+tc.states[i])
		}
		if got := milestoneRows(body); !slices.Equal(got, want) {
			t.Errorf("%s at %d: rows\n got %q\nwant %q", tc.method, count, got, want)
		}

		headings := strings.Count(body, "We reached the")
		if tc.heading == "" && headings != 0 {
			t.Errorf("%s at %d: unexpected milestone heading", tc.method, count)
		}
		if tc.heading != "" && (headings != 1 || !strings.Contains(body, tc.heading)) {
			t.Errorf("%s at %d: want only heading %q", tc.method, count, tc.heading)
		}
	}
}
