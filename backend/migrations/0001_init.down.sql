-- 0001_init.down.sql
DROP TABLE IF EXISTS monitor_state;
DROP INDEX IF EXISTS idx_matched_certificates_keyword;
DROP INDEX IF EXISTS idx_matched_certificates_observed_at;
DROP TABLE IF EXISTS matched_certificates;
DROP TABLE IF EXISTS keywords;
