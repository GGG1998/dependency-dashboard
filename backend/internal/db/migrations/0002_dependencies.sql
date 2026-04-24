CREATE TABLE dependencies (
    name            TEXT     NOT NULL,
    version         TEXT,
    openssf_score   REAL,
    last_updated_at DATETIME NOT NULL
);

CREATE UNIQUE INDEX idx_dependencies_name_version
    ON dependencies(name, COALESCE(version, ''));

CREATE INDEX idx_dependencies_openssf_score
    ON dependencies(openssf_score);
