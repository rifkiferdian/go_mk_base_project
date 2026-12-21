INSERT INTO permissions(name,guard_name,description)
VALUES ('trainee_interviews.delete','web','Menghapus hasil wawancara akhir trainee')
ON DUPLICATE KEY UPDATE description=VALUES(description);

INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r JOIN permissions p
 ON p.name='trainee_interviews.delete' AND p.guard_name='web'
WHERE r.name='superadmin' AND r.guard_name='web';
