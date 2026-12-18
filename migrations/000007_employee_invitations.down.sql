DROP TABLE employee_invitations;
DROP TABLE employees;
ALTER TABLE departments DROP CONSTRAINT departments_id_tenant_unique;
ALTER TABLE branches DROP CONSTRAINT branches_id_tenant_unique;
