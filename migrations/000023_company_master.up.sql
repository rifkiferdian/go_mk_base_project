CREATE TABLE companies (
 id BIGINT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
 code VARCHAR(50) NOT NULL UNIQUE,
 name VARCHAR(150) NOT NULL UNIQUE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
INSERT INTO companies(code,name)
SELECT CONCAT('pt-',MIN(employee_id)),UPPER(TRIM(company_name)) FROM employee_profiles
WHERE NULLIF(TRIM(company_name),'') IS NOT NULL GROUP BY UPPER(TRIM(company_name));
ALTER TABLE employee_profiles ADD COLUMN company_id BIGINT UNSIGNED NULL,
 ADD CONSTRAINT employee_profile_company_fk FOREIGN KEY (company_id) REFERENCES companies(id);
UPDATE employee_profiles p JOIN companies c ON c.name=UPPER(TRIM(p.company_name)) SET p.company_id=c.id;
ALTER TABLE employee_profiles DROP INDEX employee_profile_company, DROP COLUMN company_name;
INSERT INTO permissions(name,guard_name,description) VALUES
('companies.view','web','Melihat master PT'),('companies.create','web','Menambah PT'),
('companies.update','web','Mengubah PT'),('companies.delete','web','Menghapus PT')
ON DUPLICATE KEY UPDATE description=VALUES(description);
INSERT IGNORE INTO role_permissions(role_id,permission_id)
SELECT r.id,p.id FROM roles r CROSS JOIN permissions p WHERE r.name='superadmin' AND p.name LIKE 'companies.%';
