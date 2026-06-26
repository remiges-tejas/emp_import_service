package repository

import (
	"testing"
)

func TestBuildSetClause(t *testing.T) {
	str := func(s string) *string { return &s }

	t.Run("all nil — no sets generated", func(t *testing.T) {
		sets, args := buildSetClause(UpdateParams{ID: 1})
		if len(sets) != 0 {
			t.Errorf("expected 0 sets, got %d: %v", len(sets), sets)
		}
		if len(args) != 0 {
			t.Errorf("expected 0 args, got %d", len(args))
		}
	})

	t.Run("single field produces one set and one arg", func(t *testing.T) {
		sets, args := buildSetClause(UpdateParams{ID: 1, Email: str("a@b.com")})
		if len(sets) != 1 || sets[0] != "email=?" {
			t.Errorf("unexpected sets: %v", sets)
		}
		if len(args) != 1 || args[0] != "a@b.com" {
			t.Errorf("unexpected args: %v", args)
		}
	})

	t.Run("sets and args lengths always match", func(t *testing.T) {
		params := UpdateParams{
			ID:        42,
			FirstName: str("John"),
			LastName:  str("Doe"),
			Email:     str("j@d.com"),
			City:      str("London"),
		}
		sets, args := buildSetClause(params)
		if len(sets) != len(args) {
			t.Errorf("sets (%d) and args (%d) length mismatch", len(sets), len(args))
		}
		if len(sets) != 4 {
			t.Errorf("expected 4 sets, got %d: %v", len(sets), sets)
		}
	})

	t.Run("all fields provided — 10 sets", func(t *testing.T) {
		params := UpdateParams{
			ID:          1,
			FirstName:   str("a"),
			LastName:    str("b"),
			CompanyName: str("c"),
			Address:     str("d"),
			City:        str("e"),
			County:      str("f"),
			Postal:      str("g"),
			Phone:       str("h"),
			Email:       str("i"),
			Web:         str("j"),
		}
		sets, args := buildSetClause(params)
		if len(sets) != 10 {
			t.Errorf("expected 10 sets, got %d", len(sets))
		}
		if len(args) != 10 {
			t.Errorf("expected 10 args, got %d", len(args))
		}
	})
}
