package common

import (
	"database/sql"
	"fmt"
	"strings"
)

// Execer is satisfied by both *sql.DB and *sql.Tx, allowing BatchExec to run
// inside or outside a transaction without changing its signature.
type Execer interface {
	Exec(query string, args ...any) (sql.Result, error)
}

// BatchExec runs a multi-value INSERT in chunks of chunkSize against any Execer
// (either a *sql.DB for auto-commit or a *sql.Tx for transactional inserts).
//
// baseQuery: "INSERT IGNORE INTO employees (...) VALUES "
// placeholder: "(?,?,?,?,?,?,?,?,?,?)"
// rows: [][]any — one inner slice per row
func BatchExec(db Execer, baseQuery, placeholder string, rows [][]any, chunkSize int) error {
	for i := 0; i < len(rows); i += chunkSize {
		end := min(i+chunkSize, len(rows))
		chunk := rows[i:end]

		placeholders := make([]string, len(chunk))
		args := make([]any, 0, len(chunk)*len(chunk[0]))
		for j, r := range chunk {
			placeholders[j] = placeholder
			args = append(args, r...)
		}

		query := baseQuery + strings.Join(placeholders, ",")
		if _, err := db.Exec(query, args...); err != nil {
			return fmt.Errorf("batch exec at offset %d: %w", i, err)
		}
	}
	return nil
}
