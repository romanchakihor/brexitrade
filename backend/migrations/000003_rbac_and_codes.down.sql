DROP TABLE IF EXISTS admin_users;
DROP INDEX IF EXISTS idx_products_qr_code;
DROP INDEX IF EXISTS idx_products_barcode;
ALTER TABLE products
    DROP COLUMN IF EXISTS qr_code,
    DROP COLUMN IF EXISTS barcode;
