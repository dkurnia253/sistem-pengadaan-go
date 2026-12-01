ALTER TABLE cdt.companies
    ADD COLUMN IF NOT EXISTS logo_path TEXT NOT NULL DEFAULT '';

INSERT INTO cdt.modules (code, name, menu_group, sort_order) VALUES
    ('master_role', 'Master Role', 'Administration', 75)
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    menu_group = EXCLUDED.menu_group,
    sort_order = EXCLUDED.sort_order;

INSERT INTO cdt.roles (code, name, description)
VALUES
    ('DIREKTUR', 'Direktur', 'Akses baca seluruh modul; izin perubahan dikelola administrator'),
    ('MANAGER', 'Manager', 'Akses baca seluruh modul; izin perubahan dikelola administrator')
ON CONFLICT (code) DO NOTHING;

INSERT INTO cdt.role_permissions
    (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete)
SELECT id, 'master_role', TRUE, TRUE, TRUE, TRUE, TRUE
FROM cdt.roles
WHERE code = 'SUPERADMIN'
ON CONFLICT (role_id, module_code) DO UPDATE SET
    can_create = TRUE,
    can_read = TRUE,
    can_update = TRUE,
    can_cancel = TRUE,
    can_delete = TRUE;
