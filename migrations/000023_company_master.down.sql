ALTER TABLE employee_profiles ADD COLUMN company_name VARCHAR(150) NULL, ADD INDEX employee_profile_company(company_name);
UPDATE employee_profiles p JOIN companies c ON c.id=p.company_id SET p.company_name=c.name;
ALTER TABLE employee_profiles DROP FOREIGN KEY employee_profile_company_fk, DROP COLUMN company_id;
DROP TABLE companies;
DELETE rp FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE p.name IN ('companies.view','companies.create','companies.update','companies.delete');
DELETE usp FROM user_store_permissions usp JOIN permissions p ON p.id=usp.permission_id WHERE p.name IN ('companies.view','companies.create','companies.update','companies.delete');
DELETE FROM permissions WHERE name IN ('companies.view','companies.create','companies.update','companies.delete');
