CREATE TABLE IF NOT EXISTS site_design (
    id INTEGER PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    hero_badge TEXT NOT NULL,
    hero_title TEXT NOT NULL,
    hero_subtitle TEXT NOT NULL,
    company_about TEXT NOT NULL,
    catalog_title TEXT NOT NULL,
    contact_phone TEXT NOT NULL,
    contact_email TEXT NOT NULL,
    contact_address TEXT NOT NULL,
    font_family TEXT NOT NULL DEFAULT 'Inter',
    base_font_size TEXT NOT NULL DEFAULT '16',
    hero_title_scale TEXT NOT NULL DEFAULT 'normal',
    hero_bg_image TEXT NOT NULL DEFAULT '',
    hero_overlay_opacity DOUBLE PRECISION NOT NULL DEFAULT 0.84,
    accent_theme TEXT NOT NULL DEFAULT 'emerald',
    store_bg_theme TEXT NOT NULL DEFAULT 'slate',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS categories (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    icon TEXT NOT NULL DEFAULT 'folder',
    subcategories JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_name_lower ON categories (LOWER(TRIM(name)));

CREATE TABLE IF NOT EXISTS products (
    id TEXT PRIMARY KEY,
    sku TEXT NOT NULL,
    name TEXT NOT NULL,
    category_id TEXT NOT NULL REFERENCES categories(id) ON UPDATE CASCADE,
    subcategory TEXT NOT NULL DEFAULT '',
    condition TEXT NOT NULL DEFAULT 'Вживаний',
    price INTEGER NOT NULL DEFAULT 0,
    discount_percent INTEGER NOT NULL DEFAULT 0,
    wholesale_price INTEGER NOT NULL DEFAULT 0,
    purchase_price INTEGER NOT NULL DEFAULT 0,
    shipping_cost INTEGER NOT NULL DEFAULT 0,
    repair_cost INTEGER NOT NULL DEFAULT 0,
    expense_note TEXT NOT NULL DEFAULT '',
    stock INTEGER NOT NULL DEFAULT 0,
    short_specs TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL DEFAULT '',
    images JSONB NOT NULL DEFAULT '[]'::jsonb,
    testing_passport JSONB NOT NULL DEFAULT '[]'::jsonb,
    upgrades JSONB NOT NULL DEFAULT '[]'::jsonb,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_products_sku_lower ON products (LOWER(TRIM(sku)));
CREATE INDEX IF NOT EXISTS idx_products_category_id ON products (category_id);

CREATE TABLE IF NOT EXISTS customers (
    id TEXT PRIMARY KEY,
    full_name TEXT NOT NULL,
    phone TEXT NOT NULL,
    preferred_delivery TEXT NOT NULL DEFAULT '',
    preferred_payment TEXT NOT NULL DEFAULT 'Післяплата',
    notes TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS orders (
    id TEXT PRIMARY KEY,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status TEXT NOT NULL DEFAULT 'Нове',
    customer_name TEXT NOT NULL,
    customer_phone TEXT NOT NULL,
    delivery_method TEXT NOT NULL,
    delivery_details TEXT NOT NULL DEFAULT '',
    payment_method TEXT NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    ttn_and_note TEXT NOT NULL DEFAULT '',
    total_amount INTEGER NOT NULL DEFAULT 0,
    total_cost INTEGER NOT NULL DEFAULT 0,
    total_profit INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders (status);

CREATE TABLE IF NOT EXISTS order_items (
    id BIGSERIAL PRIMARY KEY,
    order_id TEXT NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id TEXT NOT NULL DEFAULT '',
    sku TEXT NOT NULL,
    name TEXT NOT NULL,
    qty INTEGER NOT NULL DEFAULT 1,
    tier_label TEXT NOT NULL DEFAULT '',
    unit_price_with_upgrades INTEGER NOT NULL DEFAULT 0,
    unit_purchase_price INTEGER NOT NULL DEFAULT 0,
    unit_shipping_cost INTEGER NOT NULL DEFAULT 0,
    unit_repair_cost INTEGER NOT NULL DEFAULT 0,
    unit_upgrades_cost INTEGER NOT NULL DEFAULT 0,
    unit_cost INTEGER NOT NULL DEFAULT 0,
    selected_upgrades JSONB NOT NULL DEFAULT '[]'::jsonb
);

CREATE INDEX IF NOT EXISTS idx_order_items_order_id ON order_items (order_id);
