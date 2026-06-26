package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"
	sqlcgen "employee-import/db/sqlc-gen"
	"employee-import/pkg/common"
)

var (
	ErrNotFound      = errors.New("employee not found")
	ErrDuplicateEmail = errors.New("email already in use by another employee")
)

// UpdateParams uses pointer fields so absent values leave the column unchanged.
type UpdateParams struct {
	ID          int64
	FirstName   *string
	LastName    *string
	CompanyName *string
	Address     *string
	City        *string
	County      *string
	Postal      *string
	Phone       *string
	Email       *string
	Web         *string
}

type EmployeeRepo struct {
	db *sql.DB
}

func NewEmployeeRepo(db *sql.DB) *EmployeeRepo {
	return &EmployeeRepo{db: db}
}

func (r *EmployeeRepo) GetAll(ctx context.Context) ([]sqlcgen.Employee, error) {
	return sqlcgen.New(r.db).ListEmployees(ctx)
}

func (r *EmployeeRepo) GetByID(ctx context.Context, id int64) (sqlcgen.Employee, error) {
	e, err := sqlcgen.New(r.db).GetEmployee(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return sqlcgen.Employee{}, ErrNotFound
	}
	return e, err
}

// BatchInsert commits each chunk of 100 rows independently.
// Combined with INSERT IGNORE + UNIQUE KEY on email, this makes the import
// idempotent: if the server crashes mid-import, Resume() re-runs from row 0
// and already-inserted rows are silently skipped. Progress is preserved across
// restarts — a crash at row 900 only re-inserts the last chunk, not all 1000.
func (r *EmployeeRepo) BatchInsert(params []sqlcgen.CreateEmployeeParams) error {
	rows := make([][]any, len(params))
	for i, p := range params {
		rows[i] = []any{
			p.FirstName, p.LastName, p.CompanyName, p.Address,
			p.City, p.County, p.Postal, p.Phone, p.Email, p.Web,
		}
	}
	return common.BatchExec(
		r.db,
		"INSERT IGNORE INTO employees (first_name,last_name,company_name,address,city,county,postal,phone,email,web) VALUES ",
		"(?,?,?,?,?,?,?,?,?,?)",
		rows,
		100,
	)
}

// Update performs a partial update; only non-nil fields are written.
// Dynamic SET clauses cannot be expressed in sqlc, so this is manual SQL.
func (r *EmployeeRepo) Update(ctx context.Context, arg UpdateParams) (sqlcgen.Employee, error) {
	sets, args := buildSetClause(arg)
	if len(sets) == 0 {
		return r.GetByID(ctx, arg.ID)
	}

	args = append(args, arg.ID)
	result, err := r.db.ExecContext(ctx,
		"UPDATE employees SET "+strings.Join(sets, ",")+",updated_at=NOW() WHERE id=?",
		args...,
	)
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return sqlcgen.Employee{}, ErrDuplicateEmail
		}
		return sqlcgen.Employee{}, fmt.Errorf("exec update: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return sqlcgen.Employee{}, err
	}
	if n == 0 {
		return sqlcgen.Employee{}, ErrNotFound
	}
	return r.GetByID(ctx, arg.ID)
}

// Delete removes an employee by ID, returning ErrNotFound when the row does not exist.
func (r *EmployeeRepo) Delete(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, "DELETE FROM employees WHERE id=?", id)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func buildSetClause(arg UpdateParams) ([]string, []any) {
	var sets []string
	var args []any
	if arg.FirstName != nil   { sets = append(sets, "first_name=?");   args = append(args, *arg.FirstName) }
	if arg.LastName != nil    { sets = append(sets, "last_name=?");    args = append(args, *arg.LastName) }
	if arg.CompanyName != nil { sets = append(sets, "company_name=?"); args = append(args, *arg.CompanyName) }
	if arg.Address != nil     { sets = append(sets, "address=?");      args = append(args, *arg.Address) }
	if arg.City != nil        { sets = append(sets, "city=?");         args = append(args, *arg.City) }
	if arg.County != nil      { sets = append(sets, "county=?");       args = append(args, *arg.County) }
	if arg.Postal != nil      { sets = append(sets, "postal=?");       args = append(args, *arg.Postal) }
	if arg.Phone != nil       { sets = append(sets, "phone=?");        args = append(args, *arg.Phone) }
	if arg.Email != nil       { sets = append(sets, "email=?");        args = append(args, *arg.Email) }
	if arg.Web != nil         { sets = append(sets, "web=?");          args = append(args, *arg.Web) }
	return sets, args
}
