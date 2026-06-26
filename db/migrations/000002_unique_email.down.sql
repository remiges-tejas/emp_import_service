ALTER TABLE employees DROP INDEX idx_unique_email;
ALTER TABLE employees ADD INDEX idx_email (email);
