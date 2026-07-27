-- Rollback for 0001_init.
-- Applied manually; the migration runner only executes *.up.sql files.

DROP TABLE IF EXISTS configs;
