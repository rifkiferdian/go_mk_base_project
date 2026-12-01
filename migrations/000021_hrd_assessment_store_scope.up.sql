ALTER TABLE hrd_monthly_assessments ADD COLUMN store_id BIGINT UNSIGNED NULL AFTER employee_id,
 ADD KEY hrd_monthly_store_period (store_id,period_month),
 ADD CONSTRAINT hrd_monthly_store_fk FOREIGN KEY (store_id) REFERENCES stores(id);
-- Resolve only an unambiguous historical snapshot. Unknown stores remain NULL
-- and are visible only to superadmin until corrected.
UPDATE hrd_monthly_assessments h SET store_id=(SELECT MIN(s.id) FROM stores s WHERE s.name COLLATE utf8mb4_unicode_ci=h.store_name COLLATE utf8mb4_unicode_ci HAVING COUNT(*)=1) WHERE store_id IS NULL;
