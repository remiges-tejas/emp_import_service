ALTER TABLE employees DROP INDEX idx_email;
ALTER TABLE employees ADD UNIQUE KEY idx_unique_email (email);
