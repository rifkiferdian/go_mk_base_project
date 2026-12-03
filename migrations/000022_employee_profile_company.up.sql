ALTER TABLE employee_profiles ADD COLUMN company_name VARCHAR(150) NULL, ADD INDEX employee_profile_company (company_name);
