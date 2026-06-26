CREATE TABLE IF NOT EXISTS import_jobs (
    id         VARCHAR(36)   NOT NULL,
    status     VARCHAR(20)   NOT NULL DEFAULT 'queued',
    file_path  VARCHAR(500)  NOT NULL DEFAULT '',
    total      INT           NOT NULL DEFAULT 0,
    processed  INT           NOT NULL DEFAULT 0,
    failed     INT           NOT NULL DEFAULT 0,
    error_msg  TEXT,
    created_at TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_status (status)
);
