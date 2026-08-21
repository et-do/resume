package main

import (
	"strings"
	"testing"
)

func TestParseDate(t *testing.T) {
	t.Parallel()

	valid := []string{"2024", "2024-03", "2024-03-09", "1999-12-31"}
	for _, s := range valid {
		if _, err := parseDate(s); err != nil {
			t.Errorf("parseDate(%q) = error %v, want success", s, err)
		}
	}

	invalid := []string{"24", "2024-3", "2024/03", "March 2024", "2024-13", "2024-02-30", ""}
	for _, s := range invalid {
		if _, err := parseDate(s); err == nil {
			t.Errorf("parseDate(%q) = success, want error", s)
		}
	}
}

func TestValidateAcceptsMinimalResume(t *testing.T) {
	t.Parallel()

	r := &Resume{
		Basics: Basics{Name: "Ada Lovelace", Label: "Analyst", Email: "ada@example.com"},
		Work: []Work{{
			Name:       "Analytical Engine Co",
			Position:   "Programmer",
			StartDate:  "1843",
			Highlights: []string{"Wrote the first algorithm."},
		}},
	}

	if ps := validate(r); len(ps) != 0 {
		t.Fatalf("validate() = %v, want no problems", ps)
	}
}

func TestValidateReportsProblems(t *testing.T) {
	t.Parallel()

	r := &Resume{
		Basics: Basics{Name: "", Label: "", Email: "not-an-email"},
		Work: []Work{{
			Name:      "Acme",
			Position:  "Engineer",
			StartDate: "2024-06",
			EndDate:   "2023-01", // before start
			URL:       "acme.com", // missing scheme
			Summary:   "ok",
		}},
	}

	want := []string{
		"basics.name",
		"basics.label",
		"basics.email",
		"work[0].url",
		"work[0].endDate",
	}

	var got []string
	for _, p := range validate(r) {
		got = append(got, p.field)
	}
	joined := strings.Join(got, "\n")

	for _, field := range want {
		if !strings.Contains(joined, field) {
			t.Errorf("validate() did not report %s; got %v", field, got)
		}
	}
}
