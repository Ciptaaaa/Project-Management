package repositories

import (
	"strings"
	"testing"
)

func isAllowedColumn(column string) bool {
	for _, v := range allowedSortFields {
		if v == column {
			return true
		}
	}
	return false
}

func TestBuildSortClause_ValidInput(t *testing.T) {
	tests := []struct {
		name string
		sort string
		want string
	}{
		{"empty produces no clause", "", ""},
		{"id ascending", "id", "internal_id ASC"},
		{"id descending", "-id", "internal_id DESC"},
		{"name ascending", "name", "name ASC"},
		{"name descending", "-name", "name DESC"},
		{"email ascending", "email", "email ASC"},
		{"email descending", "-email", "email DESC"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := buildSortClause(tc.sort); got != tc.want {
				t.Errorf("buildSortClause(%q) = %q, want %q", tc.sort, got, tc.want)
			}
		})
	}
}

func TestBuildSortClause_RejectsAnythingOutsideTheAllowlist(t *testing.T) {
	rejected := []string{
		"password",
		"-password",
		"role",
		"deleted_at",
		"internal_id",
		"ID",
		"Name",
		"EMAIL",
		"-",
		"--id",
		" id",
		"id ",
		"id,name",
		"id;DROP TABLE users",
		"id; DELETE FROM users --",
		"name' OR '1'='1",
		"(SELECT password FROM users)",
		"id/**/UNION/**/SELECT/**/password/**/FROM/**/users",
		"1",
		"true",
	}

	for _, sort := range rejected {
		t.Run(sort, func(t *testing.T) {
			if got := buildSortClause(sort); got != "" {
				t.Errorf("buildSortClause(%q) = %q, want an empty string — this input reaches ORDER BY", sort, got)
			}
		})
	}
}

func TestBuildSortClause_OutputIsAlwaysSafe(t *testing.T) {
	inputs := []string{
		"", "id", "-id", "name", "-name", "email", "-email",
		"password", "id;--", "'", `"`, "(", ")", "id name", "-",
	}

	for _, sort := range inputs {
		got := buildSortClause(sort)
		if got == "" {
			continue
		}

		for _, forbidden := range []string{";", "'", `"`, "(", ")", "--", "/*", ","} {
			if strings.Contains(got, forbidden) {
				t.Errorf("buildSortClause(%q) = %q, it contains the dangerous character %q", sort, got, forbidden)
			}
		}

		if !strings.HasSuffix(got, " ASC") && !strings.HasSuffix(got, " DESC") {
			t.Errorf("buildSortClause(%q) = %q, want it to end in ASC or DESC", sort, got)
		}

		column := strings.TrimSuffix(strings.TrimSuffix(got, " ASC"), " DESC")
		if !isAllowedColumn(column) {
			t.Errorf("buildSortClause(%q) produced the column %q, which is not in allowedSortFields", sort, column)
		}
	}
}

func TestAllowedSortFields_ExposesNoSensitiveColumn(t *testing.T) {
	sensitive := []string{"password", "role", "deleted_at", "public_id"}

	for key, column := range allowedSortFields {
		for _, s := range sensitive {
			if key == s || column == s {
				t.Errorf("allowedSortFields maps %q -> %q, a sensitive column must not be sortable", key, column)
			}
		}
	}
}
