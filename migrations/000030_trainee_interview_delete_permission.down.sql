DELETE rp FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id
WHERE p.name='trainee_interviews.delete' AND p.guard_name='web';
DELETE usp FROM user_store_permissions usp JOIN permissions p ON p.id=usp.permission_id
WHERE p.name='trainee_interviews.delete' AND p.guard_name='web';
DELETE FROM permissions WHERE name='trainee_interviews.delete' AND guard_name='web';
