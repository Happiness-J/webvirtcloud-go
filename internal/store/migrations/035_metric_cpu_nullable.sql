-- A stored zero used to mean either "the guest was idle" or "no previous
-- CPU time existed yet". Existing zeroes came from that first sample, so
-- they become NULL. A later interval can store a measured zero.
ALTER TABLE metric_samples ALTER COLUMN cpu_percent DROP NOT NULL;
ALTER TABLE metric_samples ALTER COLUMN cpu_percent DROP DEFAULT;
UPDATE metric_samples SET cpu_percent = NULL WHERE cpu_percent = 0;
