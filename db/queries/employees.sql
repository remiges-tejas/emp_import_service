-- name: GetEmployee :one
SELECT id, first_name, last_name, company_name, address, city, county, postal, phone, email, web, created_at, updated_at
FROM employees
WHERE id = ?;

-- name: ListEmployees :many
SELECT id, first_name, last_name, company_name, address, city, county, postal, phone, email, web, created_at, updated_at
FROM employees
ORDER BY id;

-- name: CreateEmployee :execresult
INSERT INTO employees (first_name, last_name, company_name, address, city, county, postal, phone, email, web)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: DeleteEmployee :exec
DELETE FROM employees
WHERE id = ?;
