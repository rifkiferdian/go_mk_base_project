-- Rollback requires resolving same-day duplicates first; no history is deleted.
ALTER TABLE employee_reporting_lines
 ADD UNIQUE INDEX reporting_start_unique(employee_assignment_id,started_at),
 DROP INDEX reporting_start_index;
