ALTER TABLE dependencies ADD COLUMN system TEXT NOT NULL DEFAULT '';

UPDATE dependencies SET system = 'NPM' WHERE system = '';

DROP INDEX idx_dependencies_name_version;

CREATE UNIQUE INDEX idx_dependencies_system_name_version
    ON dependencies(system, name, COALESCE(version, ''));
