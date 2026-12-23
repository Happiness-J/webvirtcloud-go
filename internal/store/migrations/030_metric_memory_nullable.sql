-- A stored zero used to mean either "guest used no memory" or "the guest
-- did not report memory". Existing zeroes came from the unreported path, so
-- they become NULL. A later sample can store a measured zero.
ALTER TABLE metric_samples ALTER COLUMN memory_percent DROP NOT NULL;
ALTER TABLE metric_samples ALTER COLUMN memory_percent DROP DEFAULT;
UPDATE metric_samples SET memory_percent = NULL WHERE memory_percent = 0;
