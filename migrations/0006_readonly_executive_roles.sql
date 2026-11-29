INSERT INTO cdt.roles (code, name, description)
VALUES
    ('DIREKTUR', 'Direktur', 'Akses baca seluruh modul; izin perubahan dikelola SUPERADMIN'),
    ('MANAGER', 'Manager', 'Akses baca seluruh modul; izin perubahan dikelola SUPERADMIN')
ON CONFLICT (code) DO UPDATE SET
    name = EXCLUDED.name,
    description = EXCLUDED.description;

INSERT INTO cdt.role_permissions
    (role_id, module_code, can_create, can_read, can_update, can_cancel, can_delete)
SELECT r.id, m.code, FALSE, TRUE, FALSE, FALSE, FALSE
FROM cdt.roles r
CROSS JOIN cdt.modules m
WHERE r.code IN ('DIREKTUR', 'MANAGER')
ON CONFLICT (role_id, module_code) DO UPDATE SET
    can_read = TRUE;
