CREATE TABLE IF NOT EXISTS employees (
    id           BIGINT       NOT NULL AUTO_INCREMENT,
    first_name   VARCHAR(100) NOT NULL,
    last_name    VARCHAR(100) NOT NULL,
    company_name VARCHAR(200) NOT NULL DEFAULT '',
    address      VARCHAR(300) NOT NULL DEFAULT '',
    city         VARCHAR(100) NOT NULL DEFAULT '',
    county       VARCHAR(100) NOT NULL DEFAULT '',
    postal       VARCHAR(20)  NOT NULL DEFAULT '',
    phone        VARCHAR(30)  NOT NULL DEFAULT '',
    email        VARCHAR(200) NOT NULL DEFAULT '',
    web          VARCHAR(300) NOT NULL DEFAULT '',
    created_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_email (email),
    INDEX idx_city  (city)
);
