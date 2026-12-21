DROP TABLE IF EXISTS trainee_interviews;
DELETE rp FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id
WHERE p.name IN ('trainee_interviews.view','trainee_interviews.manage') AND p.guard_name='web';
DELETE usp FROM user_store_permissions usp JOIN permissions p ON p.id=usp.permission_id
WHERE p.name IN ('trainee_interviews.view','trainee_interviews.manage') AND p.guard_name='web';
DELETE FROM permissions WHERE name IN ('trainee_interviews.view','trainee_interviews.manage') AND guard_name='web';
