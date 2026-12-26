ALTER TABLE products
    ADD COLUMN IF NOT EXISTS barcode TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS qr_code TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_products_barcode
    ON products (LOWER(TRIM(barcode)))
    WHERE barcode <> '';

CREATE INDEX IF NOT EXISTS idx_products_qr_code
    ON products (LOWER(TRIM(qr_code)))
    WHERE qr_code <> '';

CREATE TABLE IF NOT EXISTS admin_users (
    id TEXT PRIMARY KEY,
    username TEXT NOT NULL,
    display_name TEXT NOT NULL DEFAULT '',
    role_label TEXT NOT NULL DEFAULT 'Адміністратор',
    password_hash TEXT NOT NULL,
    permissions JSONB NOT NULL DEFAULT '[]'::jsonb,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_admin_users_username_lower
    ON admin_users (LOWER(TRIM(username)));
