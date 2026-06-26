package service

import (
	"strings"
	"testing"
)

func TestTruncate(t *testing.T) {
	tests := []struct {
		name  string
		input string
		max   int
		want  string
	}{
		{"below limit", "hello", 10, "hello"},
		{"at limit", "hello", 5, "hello"},
		{"above limit", "hello world", 5, "hello"},
		{"empty string", "", 5, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := truncate(tt.input, tt.max)
			if got != tt.want {
				t.Errorf("truncate(%q, %d) = %q; want %q", tt.input, tt.max, got, tt.want)
			}
		})
	}
}

func TestValidateHeaders(t *testing.T) {
	valid := []string{
		"first_name", "last_name", "company_name", "address",
		"city", "county", "postal", "phone", "email", "web",
	}

	t.Run("valid headers", func(t *testing.T) {
		if err := validateHeaders(valid); err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("extra trailing columns are allowed", func(t *testing.T) {
		extra := append(append([]string{}, valid...), "notes", "extra")
		if err := validateHeaders(extra); err != nil {
			t.Errorf("unexpected error with extra columns: %v", err)
		}
	})

	t.Run("too few columns", func(t *testing.T) {
		if err := validateHeaders(valid[:5]); err == nil {
			t.Error("expected error for too few columns, got nil")
		}
	})

	t.Run("wrong column name", func(t *testing.T) {
		bad := append([]string{}, valid...)
		bad[3] = "street"
		if err := validateHeaders(bad); err == nil {
			t.Error("expected error for wrong column name, got nil")
		}
	})

	t.Run("case-insensitive match", func(t *testing.T) {
		upper := make([]string, len(valid))
		for i, v := range valid {
			upper[i] = strings.ToUpper(v)
		}
		if err := validateHeaders(upper); err != nil {
			t.Errorf("expected case-insensitive match to pass: %v", err)
		}
	})
}

func TestParseRow(t *testing.T) {
	validRow := []string{
		"John", "Doe", "Acme Corp", "123 Main St",
		"Springfield", "IL", "62701", "555-1234", "john@acme.com", "acme.com",
	}

	t.Run("valid row", func(t *testing.T) {
		p, err := parseRow(validRow, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.FirstName != "John" || p.LastName != "Doe" || p.Email != "john@acme.com" {
			t.Errorf("unexpected parsed result: %+v", p)
		}
	})

	t.Run("trims whitespace from required fields", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[0] = "  John  "
		row[1] = "  Doe  "
		p, err := parseRow(row, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if p.FirstName != "John" || p.LastName != "Doe" {
			t.Errorf("whitespace not trimmed: first=%q last=%q", p.FirstName, p.LastName)
		}
	})

	t.Run("missing first_name", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[0] = ""
		if _, err := parseRow(row, 2); err == nil {
			t.Error("expected error for empty first_name, got nil")
		}
	})

	t.Run("missing last_name", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[1] = ""
		if _, err := parseRow(row, 2); err == nil {
			t.Error("expected error for empty last_name, got nil")
		}
	})

	t.Run("first_name exceeds max length", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[0] = strings.Repeat("a", maxFirstName+1)
		if _, err := parseRow(row, 2); err == nil {
			t.Error("expected error for first_name exceeding max length, got nil")
		}
	})

	t.Run("last_name exceeds max length", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[1] = strings.Repeat("b", maxLastName+1)
		if _, err := parseRow(row, 2); err == nil {
			t.Error("expected error for last_name exceeding max length, got nil")
		}
	})

	t.Run("email exceeds max length", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[8] = strings.Repeat("x", maxEmail+1)
		if _, err := parseRow(row, 2); err == nil {
			t.Error("expected error for email exceeding max length, got nil")
		}
	})

	t.Run("short row padded with empty strings", func(t *testing.T) {
		p, err := parseRow([]string{"Jane", "Smith"}, 2)
		if err != nil {
			t.Fatalf("unexpected error for short row: %v", err)
		}
		if p.FirstName != "Jane" || p.LastName != "Smith" {
			t.Errorf("unexpected result: %+v", p)
		}
		if p.Email != "" || p.Web != "" {
			t.Errorf("optional fields should be empty, got email=%q web=%q", p.Email, p.Web)
		}
	})

	t.Run("company_name silently truncated", func(t *testing.T) {
		row := append([]string{}, validRow...)
		row[2] = strings.Repeat("c", maxCompanyName+50)
		p, err := parseRow(row, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(p.CompanyName) != maxCompanyName {
			t.Errorf("company_name should be truncated to %d, got %d", maxCompanyName, len(p.CompanyName))
		}
	})
}
