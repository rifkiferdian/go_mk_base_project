-- SPV can open special reports; the application restricts rows to subordinates.
START TRANSACTION;
INSERT INTO roles(name,guard_name,description)
VALUES('supervisor','web','Supervisor / SPV')
ON DUPLICATE KEY UPDATE name=VALUES(name);
INSERT INTO permissions(name,guard_name,description)
VALUES('trainee_assessment_reports.view','web','Melihat laporan penilaian trainee')
ON DUPLICATE KEY UPDATE description=VALUES(description);
INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p
WHERE r.name IN ('supervisor','spv') AND r.guard_name='web'
AND p.name='trainee_assessment_reports.view' AND p.guard_name='web';
COMMIT;
