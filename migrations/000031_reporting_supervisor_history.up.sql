-- Permit successive supervisor changes on the same date, preserving every row.
-- Keep employee_current_supervisor_unique: only one current supervisor per placement.
ALTER TABLE employee_reporting_lines
 DROP INDEX reporting_start_unique,
 ADD INDEX reporting_start_index(employee_assignment_id,started_at);
