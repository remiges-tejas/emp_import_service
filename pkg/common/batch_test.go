package common

import (
	"database/sql"
	"errors"
	"strings"
	"testing"
)

type mockExecer struct {
	calls []string
	callN int
	errOn int // 1-indexed; 0 = never error
}

func (m *mockExecer) Exec(query string, _ ...any) (sql.Result, error) {
	m.callN++
	m.calls = append(m.calls, query)
	if m.errOn > 0 && m.callN == m.errOn {
		return nil, errors.New("mock exec error")
	}
	return mockResult{}, nil
}

type mockResult struct{}

func (mockResult) LastInsertId() (int64, error) { return 0, nil }
func (mockResult) RowsAffected() (int64, error) { return 0, nil }

func makeRows(n int) [][]any {
	rows := make([][]any, n)
	for i := range rows {
		rows[i] = []any{i, i * 2}
	}
	return rows
}

const base = "INSERT INTO t (a,b) VALUES "
const ph = "(?,?)"

func TestBatchExec(t *testing.T) {
	t.Run("single row produces one Exec call", func(t *testing.T) {
		m := &mockExecer{}
		if err := BatchExec(m, base, ph, makeRows(1), 100); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(m.calls) != 1 {
			t.Errorf("expected 1 call, got %d", len(m.calls))
		}
	})

	t.Run("rows split into correct number of chunks", func(t *testing.T) {
		m := &mockExecer{}
		// 10 rows, chunkSize 3 → ceil(10/3) = 4 calls
		if err := BatchExec(m, base, ph, makeRows(10), 3); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(m.calls) != 4 {
			t.Errorf("expected 4 calls, got %d", len(m.calls))
		}
	})

	t.Run("exact chunk boundary — no remainder chunk", func(t *testing.T) {
		m := &mockExecer{}
		if err := BatchExec(m, base, ph, makeRows(6), 3); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(m.calls) != 2 {
			t.Errorf("expected 2 calls, got %d", len(m.calls))
		}
	})

	t.Run("empty rows — zero Exec calls", func(t *testing.T) {
		m := &mockExecer{}
		if err := BatchExec(m, base, ph, nil, 100); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(m.calls) != 0 {
			t.Errorf("expected 0 calls, got %d", len(m.calls))
		}
	})

	t.Run("query contains base prefix and correct placeholder count", func(t *testing.T) {
		m := &mockExecer{}
		_ = BatchExec(m, base, ph, makeRows(3), 100)
		if !strings.HasPrefix(m.calls[0], base) {
			t.Errorf("query should start with base: %s", m.calls[0])
		}
		if strings.Count(m.calls[0], ph) != 3 {
			t.Errorf("expected 3 placeholders, got query: %s", m.calls[0])
		}
	})

	t.Run("Exec error is propagated", func(t *testing.T) {
		m := &mockExecer{errOn: 1}
		if err := BatchExec(m, base, ph, makeRows(5), 100); err == nil {
			t.Error("expected error to be propagated, got nil")
		}
	})

	t.Run("error on second chunk stops processing", func(t *testing.T) {
		m := &mockExecer{errOn: 2}
		err := BatchExec(m, base, ph, makeRows(10), 3)
		if err == nil {
			t.Error("expected error on second chunk, got nil")
		}
		if m.callN != 2 {
			t.Errorf("expected processing to stop at call 2, got %d calls", m.callN)
		}
	})
}
